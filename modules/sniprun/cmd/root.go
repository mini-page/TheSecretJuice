package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/mini-page/TheSecretJuice/modules/sniprun/internal/security"
	"github.com/mini-page/TheSecretJuice/modules/sniprun/internal/snip"
	"github.com/mini-page/TheSecretJuice/modules/sniprun/internal/store"
	"github.com/mini-page/TheSecretJuice/modules/sniprun/internal/tui"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/helpui"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/manifest"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/telemetry"
	"github.com/spf13/cobra"
)

const snipVersion = "2.0.0"

func buildSnipHelp() manifest.HelpSpec {
	return manifest.HelpSpec{
		Title:   "sniprun (snips) — Command Snippet Runner & TUI",
		Tagline: "Zoxide-style command alias DB, Bubble Tea browser & offline safety analysis",
		Usage:   "snips [alias | command... alias | subcommand]",
		Commands: []manifest.CommandSpec{
			{Name: "tui", Usage: "snips | snips tui | snips search [q]", Category: "Browse", Summary: "Launch interactive Bubble Tea snippet browser"},
			{Name: "quick-save", Usage: "snips <command...> \"<Alias>\"", Category: "Save", Summary: "Quickly bind a long command to a short alias", Examples: []string{`snips git status -sb "gs"`}},
			{Name: "save", Usage: "snips save <alias> <command>", Category: "Save", Summary: "Save a snippet into ~/.sniprun/snips.db.json"},
			{Name: "run", Usage: "snips run <name> [args...]", Category: "Execute", Summary: "Run a saved or YAML snip with static safety check", Risk: "warning"},
			{Name: "list", Usage: "snips list [--category <cat>]", Category: "Browse", Summary: "List snippets ranked by frecency"},
			{Name: "explain", Usage: "snips explain <name>", Category: "Inspect", Summary: "Print snippet details and safety findings"},
			{Name: "remove", Usage: "snips remove <name> [--force]", Category: "Manage", Summary: "Remove a snippet", Risk: "warning"},
			{Name: "export/import", Usage: "snips export/import <file.json>", Category: "Manage", Summary: "Backup or merge snippet DB"},
		},
		GlobalFlags: []manifest.FlagSpec{
			{Name: "-help, --help", Description: "Open interactive TUI help"},
			{Name: "--plain", Description: "Plain text output"},
			{Name: "--json", Description: "JSON output"},
			{Name: "--version", Description: "Print version"},
		},
		Shortcuts: []manifest.ShortcutSpec{
			{Key: "/", Action: "Fuzzy filter"},
			{Key: "Tab / ←→", Action: "Switch categories"},
			{Key: "a", Action: "Add snippet inline"},
			{Key: "d", Action: "Delete snippet"},
			{Key: "c", Action: "Copy command"},
			{Key: "Enter", Action: "Run snippet (with safety gate)"},
		},
	}
}

var (
	configDir string
	rootCmd   = &cobra.Command{
		Use:   "sniprun [alias | command... alias]",
		Short: "Zoxide-style command snippet runner & alias database",
		Args:  cobra.ArbitraryArgs,
		Run: func(cmd *cobra.Command, args []string) {
			t0 := time.Now()
			if len(args) == 0 || args[0] == "tui" {
				runInteractiveSearch("")
				return
			}
			st, err := store.Open(GetConfigDir())
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error opening snip DB: %v\n", err)
				os.Exit(1)
			}
			if len(args) == 1 {
				if entry, ok := st.Get(args[0]); ok {
					executeChecked(entry.Command)
					_ = st.RecordUse(entry.Alias)
					telemetry.RecordRunBestEffort("sniprun", "snips "+entry.Alias, float64(time.Since(t0).Microseconds())/1000.0, 0, "standalone")
					return
				}
				if s, _, err := snip.FindSnip(GetConfigDir(), args[0]); err == nil {
					if err := s.Execute(nil, false); err != nil {
						fmt.Fprintf(os.Stderr, "Execution failed: %v\n", err)
						os.Exit(1)
					}
					telemetry.RecordRunBestEffort("sniprun", "snips "+args[0], float64(time.Since(t0).Microseconds())/1000.0, 0, "standalone")
					return
				}
				fmt.Fprintf(os.Stderr, "Snip '%s' not found. Run 'snips' or 'snips list'.\n", args[0])
				os.Exit(1)
			}
			if entry, ok := st.Get(args[0]); ok {
				full := entry.Command + " " + strings.Join(args[1:], " ")
				executeChecked(full)
				_ = st.RecordUse(entry.Alias)
				telemetry.RecordRunBestEffort("sniprun", "snips "+entry.Alias, float64(time.Since(t0).Microseconds())/1000.0, 0, "standalone")
				return
			}
			if s, _, err := snip.FindSnip(GetConfigDir(), args[0]); err == nil {
				if err := s.Execute(args[1:], false); err != nil {
					fmt.Fprintf(os.Stderr, "Execution failed: %v\n", err)
					os.Exit(1)
				}
				return
			}
			alias := strings.TrimSpace(args[len(args)-1])
			command := strings.TrimSpace(strings.Join(args[:len(args)-1], " "))
			if err := st.Save(alias, command, "", "quick"); err != nil {
				fmt.Fprintf(os.Stderr, "Failed to save snip: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Saved snip '%s' -> %s\n", alias, command)
		},
	}
)

func executeChecked(command string) {
	vr, _ := security.ValidateCommand(command)
	if vr != nil && vr.RiskLevel == security.RiskDangerous {
		fmt.Fprintf(os.Stderr, "BLOCKED by local safety analyzer: %s\nCommand: %s\n", vr.Reason, command)
		os.Exit(1)
	}
	if vr != nil && vr.RiskLevel == security.RiskWarning {
		if !security.PromptUserConfirmation(command, vr.Reason) {
			fmt.Println("Cancelled.")
			return
		}
	}
	_ = executeCommandLine(command)
}

func executeCommandLine(command string) error {
	fmt.Printf("Executing: %s\n", command)
	var c *exec.Cmd
	if runtime.GOOS == "windows" {
		c = exec.Command("powershell", "-NoProfile", "-Command", command)
	} else {
		c = exec.Command("sh", "-c", command)
	}
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	err := c.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Execution failed: %v\n", err)
		os.Exit(1)
	}
	return nil
}

func runInteractiveSearch(query string) {
	initConfig()
	st, err := store.Open(GetConfigDir())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening snip DB: %v\n", err)
		os.Exit(1)
	}
	act, err := tui.Run(st, query)
	if err != nil || act == nil {
		return
	}
	executeChecked(act.Command)
	_ = st.RecordUse(act.Alias)
}

func Execute() error {
	args := os.Args[1:]
	if slices.Contains(args, "--juice-health") {
		fmt.Println("ok v" + snipVersion)
		return nil
	}
	if slices.Contains(args, "--version") {
		fmt.Println("sniprun v" + snipVersion)
		return nil
	}
	if len(args) > 0 && (args[0] == "-help" || args[0] == "--help" || args[0] == "-h" || args[0] == "help") {
		_, _ = helpui.ShowToolHelp(buildSnipHelp(), helpui.Options{
			Plain: slices.Contains(args, "--plain"),
			JSON:  slices.Contains(args, "--json"),
		})
		return nil
	}
	return rootCmd.Execute()
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.PersistentFlags().StringVar(&configDir, "config", "", "config directory (default is $HOME/.sniprun)")
}

func initConfig() {
	if configDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting home directory: %v\n", err)
			os.Exit(1)
		}
		configDir = filepath.Join(home, ".sniprun")
	}
	for _, dir := range []string{
		configDir,
		filepath.Join(configDir, "snips", "local"),
		filepath.Join(configDir, "snips", "community"),
	} {
		_ = os.MkdirAll(dir, 0o755)
	}
}

func GetConfigDir() string {
	return configDir
}
