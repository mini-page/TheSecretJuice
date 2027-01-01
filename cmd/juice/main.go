package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/charts"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/helpui"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/manifest"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/safety"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/state"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/telemetry"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/theme"
)

const juiceVersion = "4.0.1"

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	repoRoot := manifest.ResolveRepoRoot()
	cfg, _ := state.Load()
	theme.SetTheme(cfg.Theme)
	tel, _ := telemetry.Open()
	if tel != nil {
		defer tel.Close()
	}

	if len(args) == 0 {
		return launchDashboard(repoRoot, cfg, tel)
	}

	action := strings.ToLower(args[0])
	rest := args[1:]

	switch action {
	case "dashboard", "tui", "bar", "shop":
		return launchDashboard(repoRoot, cfg, tel)
	case "shortcuts", "aliases":
		return cmdShortcuts(repoRoot, cfg, tel)
	case "version", "--version", "-v":
		fmt.Println("TheSecretJuice v" + juiceVersion)
		return 0
	case "--juice-health":
		fmt.Println("ok v" + juiceVersion)
		return 0
	case "help", "-help", "--help", "-h":
		return cmdHelp(repoRoot, cfg, tel, rest)
	case "list", "ls", "status":
		return cmdList(repoRoot, cfg, tel, rest)
	case "enable", "on":
		return cmdToggle(repoRoot, cfg, tel, rest, true)
	case "disable", "off":
		return cmdToggle(repoRoot, cfg, tel, rest, false)
	case "add", "install":
		return cmdAdd(repoRoot, cfg, tel, rest)
	case "remove", "rm", "uninstall":
		return cmdRemove(repoRoot, cfg, tel, rest)
	case "update", "upgrade":
		return cmdUpdate(repoRoot, cfg, tel, rest)
	case "run":
		return cmdRun(repoRoot, cfg, tel, rest)
	case "scan":
		return cmdRun(repoRoot, cfg, tel, append([]string{"pdfy", "scan"}, rest...))
	case "doctor", "check":
		return cmdDoctor(repoRoot, cfg, tel, rest)
	case "timings", "stats", "metrics":
		return cmdTimings(repoRoot, cfg, tel, rest)
	case "logs":
		return cmdLogs(tel, rest)
	case "plugin":
		return cmdPlugin(repoRoot, cfg, tel, rest)
	case "shell":
		return cmdShell(repoRoot, cfg, tel, rest)
	case "theme":
		return cmdTheme(cfg, rest)
	case "record-boot":
		return cmdRecordBoot(tel, rest)
	default:
		// Allow shorthand: `juice <module> [args...]`
		rts := resolveModulesAndRuntime(repoRoot, cfg, tel)
		mods := make([]manifest.ModuleManifest, len(rts))
		for i, rt := range rts {
			mods[i] = rt.Manifest
		}
		if m, ok := manifest.Find(mods, action); ok {
			return runModuleBinary(m, repoRoot, rest, "juice")
		}
		fmt.Fprintf(os.Stderr, "Unknown command or module: %s\nRun 'juice-help' to explore commands.\n", args[0])
		return 1
	}
}

func launchDashboard(repoRoot string, cfg *state.Config, tel *telemetry.Store) int {
	m := newDashModel(repoRoot, cfg, tel)
	p := tea.NewProgram(m, tea.WithAltScreen())
	final, err := p.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Dashboard failed (try 'juice list' or 'juice doctor'): %v\n", err)
		return 1
	}
	fm := final.(dashModel)
	if fm.action.RunModule != "" {
		return cmdRun(repoRoot, cfg, tel, []string{fm.action.RunModule})
	}
	if fm.action.OpenHelp != "" {
		return cmdHelp(repoRoot, cfg, tel, []string{fm.action.OpenHelp})
	}
	return 0
}

func cmdHelp(repoRoot string, cfg *state.Config, tel *telemetry.Store, args []string) int {
	plain := slices.Contains(args, "--plain")
	asJSON := slices.Contains(args, "--json")
	var target string
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			target = a
			break
		}
	}

	rts := resolveModulesAndRuntime(repoRoot, cfg, tel)
	entries := toHelpEntries(rts)
	coreCmds := juiceCoreCommands()
	master := &helpui.MasterContext{JuiceCommands: coreCmds, Modules: entries}

	if target != "" {
		mods := make([]manifest.ModuleManifest, len(rts))
		for i, rt := range rts {
			mods[i] = rt.Manifest
		}
		if m, ok := manifest.Find(mods, target); ok {
			res, err := helpui.ShowToolHelp(m.Help, helpui.Options{Plain: plain, JSON: asJSON, Master: master})
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
			if res.RunCmd != "" {
				return run(strings.Fields(strings.TrimPrefix(res.RunCmd, "juice ")))
			}
			return 0
		}
		fmt.Fprintf(os.Stderr, "No module found for '%s'. Run 'juice-help' to list all modules.\n", target)
		return 1
	}

	res, err := helpui.ShowMasterHelp(coreCmds, entries, helpui.Options{Plain: plain, JSON: asJSON})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if res.RunCmd != "" {
		return run(strings.Fields(strings.TrimPrefix(res.RunCmd, "juice ")))
	}
	return 0
}

func cmdList(repoRoot string, cfg *state.Config, tel *telemetry.Store, args []string) int {
	rts := resolveModulesAndRuntime(repoRoot, cfg, tel)
	if slices.Contains(args, "--json") {
		data, _ := json.MarshalIndent(rts, "", "  ")
		fmt.Println(string(data))
		return 0
	}
	fmt.Println(theme.Banner("TheSecretJuice v"+juiceVersion+" :: Modules", "Repo: "+repoRoot))
	fmt.Printf("  %-13s %-9s %-13s %-7s %-8s %s\n", "MODULE", "STATUS", "CATEGORY", "RUNS", "AVG", "DESCRIPTION")
	fmt.Println("  " + strings.Repeat("─", 76))
	for _, rt := range rts {
		avg := "-"
		if rt.Stat.Runs > 0 {
			avg = theme.HumanDuration(rt.Stat.AvgMs)
		}
		fmt.Printf("  %-13s %-9s %-13s %-7d %-8s %s\n",
			rt.Manifest.Name, rt.Status, rt.Manifest.Category, rt.Stat.Runs, avg, rt.Manifest.Description)
	}
	fmt.Println()
	return 0
}

func cmdToggle(repoRoot string, cfg *state.Config, tel *telemetry.Store, args []string, on bool) int {
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "Usage: juice %s <module...>\n", map[bool]string{true: "enable", false: "disable"}[on])
		return 1
	}
	rts := resolveModulesAndRuntime(repoRoot, cfg, tel)
	mods := make([]manifest.ModuleManifest, len(rts))
	for i, rt := range rts {
		mods[i] = rt.Manifest
	}
	for _, raw := range args {
		if strings.EqualFold(raw, "all") {
			for _, m := range mods {
				cfg.SetEnabled(m.Name, on)
			}
			continue
		}
		m, ok := manifest.Find(mods, raw)
		if !ok {
			fmt.Fprintf(os.Stderr, "Unknown module: %s\n", raw)
			continue
		}
		cfg.SetEnabled(m.Name, on)
		label := "OFF"
		if on {
			label = "ON"
		}
		fmt.Printf("  [%s] %s\n", label, m.Name)
	}
	if err := cfg.Save(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to save state: %v\n", err)
		return 1
	}
	rts = resolveModulesAndRuntime(repoRoot, cfg, tel)
	if p, err := writeShellCache(repoRoot, cfg, rts); err == nil {
		fmt.Printf("  Shell shim cache refreshed: %s\n", p)
	}
	return 0
}

func cmdAdd(repoRoot string, cfg *state.Config, tel *telemetry.Store, args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: juice add <module...|all|path>")
		return 1
	}
	// Check if adding an external plugin folder path directly.
	if len(args) == 1 {
		p := filepath.Join(args[0], "juice.module.json")
		if _, err := os.Stat(p); err == nil {
			cfg.AddExternalPlugin(args[0])
			_ = cfg.Save()
			fmt.Printf("  Registered external plugin: %s\n", args[0])
			args = []string{filepath.Base(args[0])}
		}
	}

	rts := resolveModulesAndRuntime(repoRoot, cfg, tel)
	var targets []moduleRuntime
	if slices.ContainsFunc(args, func(s string) bool { return strings.EqualFold(s, "all") }) {
		targets = rts
	} else {
		mods := make([]manifest.ModuleManifest, len(rts))
		for i, rt := range rts {
			mods[i] = rt.Manifest
		}
		for _, a := range args {
			if m, ok := manifest.Find(mods, a); ok {
				for _, rt := range rts {
					if rt.Manifest.Name == m.Name {
						targets = append(targets, rt)
						break
					}
				}
			} else {
				fmt.Fprintf(os.Stderr, "Unknown module: %s\n", a)
			}
		}
	}

	if len(targets) == 0 {
		return 1
	}
	deployDir := resolveDeployBinDir(repoRoot)
	failed := 0
	for _, rt := range targets {
		verb := "Building"
		if rt.Manifest.Dir == "" {
			verb = "Downloading"
		}
		fmt.Printf("  %-11s %-14s ... ", verb, rt.Manifest.Name)
		bin, dur, err := buildModule(rt.Manifest, repoRoot, deployDir)
		if err != nil {
			fmt.Printf("FAIL\n%v\n", err)
			failed++
			continue
		}
		cfg.SetEnabled(rt.Manifest.Name, true)
		cfg.RegisterBin(rt.Manifest.Name, bin)
		hr := checkModuleHealth(rt.Manifest, bin)
		if tel != nil {
			_ = tel.RecordHealth(hr)
		}
		fmt.Printf("OK (%s) -> %s [%s]\n", theme.HumanDuration(float64(dur.Milliseconds())), bin, hr.Status)
	}
	_ = cfg.Save()
	rts = resolveModulesAndRuntime(repoRoot, cfg, tel)
	_, _ = writeShellCache(repoRoot, cfg, rts)
	if failed > 0 {
		return 1
	}
	return 0
}

func cmdRemove(repoRoot string, cfg *state.Config, tel *telemetry.Store, args []string) int {
	purge := slices.Contains(args, "--purge")
	yes := slices.Contains(args, "--yes") || slices.Contains(args, "-y")
	var names []string
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			names = append(names, a)
		}
	}
	if len(names) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: juice remove <module...> [--purge] [--yes]")
		return 1
	}
	rts := resolveModulesAndRuntime(repoRoot, cfg, tel)
	for _, n := range names {
		var found *moduleRuntime
		for i := range rts {
			if strings.EqualFold(rts[i].Manifest.Name, n) {
				found = &rts[i]
				break
			}
		}
		if found == nil {
			fmt.Fprintf(os.Stderr, "Unknown module: %s\n", n)
			continue
		}
		if found.BinPath != "" {
			if err := os.Remove(found.BinPath); err == nil {
				fmt.Printf("  Removed binary: %s\n", found.BinPath)
			}
		}
		cfg.UnregisterBin(found.Manifest.Name)
		cfg.SetEnabled(found.Manifest.Name, false)
		if purge && found.Manifest.Source == "external" {
			if yes || safety.Confirm("Unregister external plugin '"+found.Manifest.Name+"'?") {
				cfg.RemoveExternalPlugin(found.Manifest.Dir)
				fmt.Printf("  Unregistered external plugin: %s\n", found.Manifest.Dir)
			}
		} else {
			fmt.Printf("  Disabled & uninstalled '%s' (source preserved at %s)\n", found.Manifest.Name, found.Manifest.Dir)
		}
	}
	_ = cfg.Save()
	rts = resolveModulesAndRuntime(repoRoot, cfg, tel)
	_, _ = writeShellCache(repoRoot, cfg, rts)
	return 0
}

func cmdUpdate(repoRoot string, cfg *state.Config, tel *telemetry.Store, args []string) int {
	if len(args) == 0 || strings.EqualFold(args[0], "all") {
		rts := resolveModulesAndRuntime(repoRoot, cfg, tel)
		var built []string
		for _, rt := range rts {
			if rt.BinPath != "" || rt.Enabled {
				built = append(built, rt.Manifest.Name)
			}
		}
		if len(built) == 0 {
			fmt.Println("No modules built yet. Run 'juice add all'.")
			return 0
		}
		return cmdAdd(repoRoot, cfg, tel, built)
	}
	return cmdAdd(repoRoot, cfg, tel, args)
}

func cmdRun(repoRoot string, cfg *state.Config, tel *telemetry.Store, args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: juice run <module> [args...]")
		return 1
	}
	rts := resolveModulesAndRuntime(repoRoot, cfg, tel)
	mods := make([]manifest.ModuleManifest, len(rts))
	for i, rt := range rts {
		mods[i] = rt.Manifest
	}
	m, ok := manifest.Find(mods, args[0])
	if !ok {
		fmt.Fprintf(os.Stderr, "Unknown module: %s\n", args[0])
		return 1
	}
	return runModuleBinary(m, repoRoot, args[1:], "juice")
}

func cmdDoctor(repoRoot string, cfg *state.Config, tel *telemetry.Store, args []string) int {
	rts := resolveModulesAndRuntime(repoRoot, cfg, tel)
	type docItem struct {
		Name    string   `json:"name"`
		Status  string   `json:"status"`
		Binary  string   `json:"binary,omitempty"`
		Missing []string `json:"missing_deps,omitempty"`
		Health  string   `json:"health,omitempty"`
	}
	var items []docItem
	brokenCount := 0
	for _, rt := range rts {
		hr := checkModuleHealth(rt.Manifest, rt.BinPath)
		if tel != nil && rt.BinPath != "" {
			_ = tel.RecordHealth(hr)
		}
		status := rt.Status
		if rt.Enabled && hr.Status == "broken" {
			status = "BROKEN"
			brokenCount++
		}
		items = append(items, docItem{
			Name:    rt.Manifest.Name,
			Status:  status,
			Binary:  rt.BinPath,
			Missing: rt.Missing,
			Health:  hr.Message,
		})
	}
	if slices.Contains(args, "--json") {
		data, _ := json.MarshalIndent(items, "", "  ")
		fmt.Println(string(data))
		if brokenCount > 0 {
			return 1
		}
		return 0
	}

	fmt.Println(theme.Banner("TheSecretJuice :: Doctor Audit", "Data dir: "+manifest.ResolveDataDir()))
	fmt.Printf("  %-13s %-9s %s\n", "MODULE", "STATUS", "DETAIL")
	fmt.Println("  " + strings.Repeat("─", 70))
	for _, it := range items {
		detail := it.Health
		if len(it.Missing) > 0 {
			detail += " | missing ext deps: " + strings.Join(it.Missing, ", ")
		}
		fmt.Printf("  %-13s %-9s %s\n", it.Name, it.Status, detail)
	}
	fmt.Println("\n  External Tools:")
	for _, dep := range []string{"git", "go", "eza", "fzf", "zoxide", "bat", "rg", "yt-dlp", "robocopy", "cipher"} {
		p, err := exec.LookPath(dep)
		if err == nil {
			fmt.Printf("    [OK]      %-10s %s\n", dep, p)
		} else {
			fmt.Printf("    [MISSING] %-10s (optional)\n", dep)
		}
	}
	fmt.Println()
	if brokenCount > 0 {
		return 1
	}
	return 0
}

func cmdTimings(repoRoot string, cfg *state.Config, tel *telemetry.Store, args []string) int {
	days := 30
	for i := 0; i < len(args)-1; i++ {
		if args[i] == "--days" {
			if n, err := strconv.Atoi(args[i+1]); err == nil && n > 0 {
				days = n
			}
		}
	}
	if tel == nil {
		fmt.Fprintln(os.Stderr, "Telemetry database unavailable.")
		return 1
	}
	stats, _, err := tel.ModuleStats(days)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Println(theme.Banner(fmt.Sprintf("TheSecretJuice :: Timings (%dd)", days), "SQLite: "+telemetry.DBPath()))
	var items []charts.BarItem
	for _, rt := range resolveModulesAndRuntime(repoRoot, cfg, tel) {
		st, ok := stats[rt.Manifest.Name]
		if !ok || st.Runs == 0 {
			continue
		}
		items = append(items, charts.BarItem{
			Label: rt.Manifest.Name,
			Value: st.AvgMs,
			Text:  fmt.Sprintf("avg %s | p95 %s | %d runs | %d err", theme.HumanDuration(st.AvgMs), theme.HumanDuration(st.P95Ms), st.Runs, st.Errors),
			Color: theme.Active.Secondary,
		})
	}
	fmt.Println(charts.HBarChart(items, 12, 22))
	boots, _ := tel.RecentBoots(10)
	if len(boots) > 0 {
		fmt.Println("\n  Recent Shell Boots:")
		for _, b := range boots {
			fmt.Printf("    %s  %-6s  %s\n", b.RecordedAt.Format("01-02 15:04"), b.Shell, theme.HumanDuration(b.TotalMs))
		}
	}
	fmt.Println()
	return 0
}

func cmdLogs(tel *telemetry.Store, args []string) int {
	if tel == nil {
		fmt.Fprintln(os.Stderr, "Telemetry database unavailable.")
		return 1
	}
	mod := ""
	limit := 25
	for i := 0; i < len(args)-1; i++ {
		if args[i] == "--module" {
			mod = args[i+1]
		}
		if args[i] == "--limit" {
			if n, err := strconv.Atoi(args[i+1]); err == nil && n > 0 {
				limit = n
			}
		}
	}
	runs, err := tel.RecentRuns(limit, mod)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if len(runs) == 0 {
		fmt.Println("No execution logs recorded yet.")
		return 0
	}
	for _, r := range runs {
		fmt.Printf("%s  %-11s %-26s %8s  exit=%d  via=%s\n",
			r.StartedAt.Format("2006-01-02 15:04:05"), r.Module, theme.PadRight(r.Command, 26), theme.HumanDuration(r.DurationMs), r.ExitCode, r.InvokedVia)
	}
	return 0
}

func cmdPlugin(repoRoot string, cfg *state.Config, tel *telemetry.Store, args []string) int {
	if len(args) < 2 || !strings.EqualFold(args[0], "create") {
		fmt.Fprintln(os.Stderr, "Usage: juice plugin create <name>")
		return 1
	}
	dir, err := scaffoldModule(repoRoot, args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Printf("  Created standalone module at: %s\n", dir)
	fmt.Printf("  Next: juice add %s  &&  juice-help %s\n", args[1], args[1])
	_ = cfg
	_ = tel
	return 0
}

func cmdShell(repoRoot string, cfg *state.Config, tel *telemetry.Store, args []string) int {
	if len(args) < 2 || !strings.EqualFold(args[0], "init") {
		fmt.Fprintln(os.Stderr, "Usage: juice shell init pwsh|bash|zsh")
		return 1
	}
	rts := resolveModulesAndRuntime(repoRoot, cfg, tel)
	fmt.Print(generateShellScript(args[1], rts, resolveDeployBinDir(repoRoot), repoRoot))
	return 0
}

func cmdTheme(cfg *state.Config, args []string) int {
	if len(args) == 0 {
		fmt.Println("Active theme:", cfg.Theme, "(options: juice, nord, catppuccin)")
		return 0
	}
	cfg.Theme = strings.ToLower(args[0])
	theme.SetTheme(cfg.Theme)
	if err := cfg.Save(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Println("Theme set to:", cfg.Theme)
	return 0
}

func cmdRecordBoot(tel *telemetry.Store, args []string) int {
	if tel == nil || len(args) < 2 {
		return 0
	}
	ms, err := strconv.ParseFloat(args[1], 64)
	if err != nil {
		return 1
	}
	breakdown := "{}"
	if len(args) >= 3 {
		breakdown = args[2]
	}
	_ = tel.RecordBoot(telemetry.BootSample{Shell: args[0], TotalMs: ms, BreakdownJSON: breakdown})
	return 0
}
