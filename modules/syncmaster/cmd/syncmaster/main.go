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
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/helpui"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/manifest"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/safety"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/sysmetrics"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/telemetry"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/theme"
)

const version = "2.0.0"

type Profile struct {
	Name        string `json:"Name"`
	Source      string `json:"Source"`
	Destination string `json:"Destination"`
	Type        string `json:"Type"` // OneWay | Mirror | TwoWay | Restore
}

func configDir() string {
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".syncmaster")
}

func loadProfiles() []Profile {
	raw, err := os.ReadFile(filepath.Join(configDir(), "profiles.json"))
	if err != nil {
		return nil
	}
	var list []Profile
	if err := json.Unmarshal(raw, &list); err != nil {
		var single Profile
		if json.Unmarshal(raw, &single) == nil && single.Name != "" {
			return []Profile{single}
		}
	}
	return list
}

func saveProfiles(list []Profile) error {
	dir := configDir()
	_ = os.MkdirAll(dir, 0o755)
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "profiles.json"), data, 0o644)
}

func runRobocopy(src, dst, mode string, dryRun, force bool, threads int) int {
	if threads <= 0 {
		threads = 8
	}
	if mode == "Mirror" && !dryRun && !force {
		if !safety.Confirm("MIRROR deletes files in '" + dst + "' not present in '" + src + "'. Proceed?") {
			fmt.Println("Cancelled.")
			return 0
		}
	}
	logDir := filepath.Join(configDir(), "logs")
	_ = os.MkdirAll(logDir, 0o755)
	logFile := filepath.Join(logDir, "sync_"+time.Now().Format("20060102_150405")+".log")

	args := []string{src, dst}
	switch mode {
	case "Mirror":
		args = append(args, "/MIR")
	case "TwoWay":
		args = append(args, "/E", "/XO")
	default:
		args = append(args, "/E")
	}
	args = append(args, "/DCOPY:DAT", "/FFT", "/R:3", "/W:5", "/MT:"+strconv.Itoa(threads), "/NP", "/TEE", "/LOG+:"+logFile)
	if dryRun {
		args = append(args, "/L")
		fmt.Println("[DRY-RUN] Previewing:", "robocopy "+strings.Join(args, " "))
	}
	cmd := exec.Command("robocopy", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err := cmd.Run()
	exitCode := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			exitCode = ee.ExitCode()
		} else {
			fmt.Fprintf(os.Stderr, "robocopy failed: %v\n", err)
			return 1
		}
	}
	// If TwoWay, perform reverse pass with /XO (newest wins).
	if mode == "TwoWay" && exitCode < 8 {
		rev := []string{dst, src, "/E", "/XO", "/DCOPY:DAT", "/FFT", "/R:3", "/W:5", "/MT:" + strconv.Itoa(threads), "/NP", "/TEE", "/LOG+:" + logFile}
		if dryRun {
			rev = append(rev, "/L")
		}
		rcmd := exec.Command("robocopy", rev...)
		rcmd.Stdout = os.Stdout
		rcmd.Stderr = os.Stderr
		if rerr := rcmd.Run(); rerr != nil {
			if ee, ok := rerr.(*exec.ExitError); ok && ee.ExitCode() >= 8 {
				exitCode = ee.ExitCode()
			}
		}
	}
	if exitCode < 8 {
		fmt.Printf("\n  Sync OK (robocopy code %d) • log: %s\n", exitCode, logFile)
		return 0
	}
	fmt.Fprintf(os.Stderr, "\n  Sync errors (robocopy code %d) • check log: %s\n", exitCode, logFile)
	return exitCode
}

func main() {
	t0 := time.Now()
	args := os.Args[1:]
	if slices.Contains(args, "--juice-health") {
		fmt.Println("ok v" + version)
		return
	}
	if slices.Contains(args, "--version") {
		fmt.Println("syncmaster v" + version)
		return
	}
	if len(args) > 0 && (args[0] == "-help" || args[0] == "--help" || args[0] == "-h" || args[0] == "help") {
		_, _ = helpui.ShowToolHelp(manifest.HelpSpec{
			Title:   "SyncMaster v2 — Robocopy Sync TUI",
			Tagline: "One-Way, Mirror, Two-Way & Restore with profiles and dry-run previews",
			Usage:   "syncmaster [tui | oneway | mirror | twoway | restore | profiles | drives]",
			Commands: []manifest.CommandSpec{
				{Name: "tui", Usage: "syncmaster", Category: "Interactive", Summary: "Open SyncMaster Bubble Tea dashboard"},
				{Name: "oneway", Usage: "syncmaster oneway <src> <dst> [--dry-run]", Category: "Sync", Summary: "One-way copy"},
				{Name: "mirror", Usage: "syncmaster mirror <src> <dst> [--dry-run] [--force]", Category: "Sync", Summary: "Mirror copy (deletes extra destination files)", Risk: "warning"},
				{Name: "twoway", Usage: "syncmaster twoway <a> <b> [--dry-run]", Category: "Sync", Summary: "Bidirectional newest-wins sync"},
				{Name: "restore", Usage: "syncmaster restore <backup> <dst> [--dry-run]", Category: "Sync", Summary: "Restore from backup"},
				{Name: "profiles", Usage: "syncmaster profiles | profile save|run", Category: "Profiles", Summary: "Manage ~/.syncmaster/profiles.json"},
				{Name: "drives", Usage: "syncmaster drives", Category: "Inspect", Summary: "Show drives & free space"},
			},
		}, helpui.Options{Plain: slices.Contains(args, "--plain"), JSON: slices.Contains(args, "--json")})
		return
	}

	if len(args) == 0 || strings.EqualFold(args[0], "tui") {
		runSyncTUI()
		return
	}

	dryRun := slices.Contains(args, "--dry-run") || slices.Contains(args, "-WhatIf")
	force := slices.Contains(args, "--force")
	var pos []string
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			pos = append(pos, a)
		}
	}
	code := 0
	switch strings.ToLower(pos[0]) {
	case "oneway", "restore":
		if len(pos) < 3 {
			fmt.Fprintln(os.Stderr, "Usage: syncmaster oneway <src> <dst> [--dry-run]")
			code = 1
		} else {
			code = runRobocopy(pos[1], pos[2], "OneWay", dryRun, force, 8)
		}
	case "mirror":
		if len(pos) < 3 {
			fmt.Fprintln(os.Stderr, "Usage: syncmaster mirror <src> <dst> [--dry-run] [--force]")
			code = 1
		} else {
			code = runRobocopy(pos[1], pos[2], "Mirror", dryRun, force, 8)
		}
	case "twoway":
		if len(pos) < 3 {
			fmt.Fprintln(os.Stderr, "Usage: syncmaster twoway <dirA> <dirB> [--dry-run]")
			code = 1
		} else {
			code = runRobocopy(pos[1], pos[2], "TwoWay", dryRun, force, 8)
		}
	case "drives":
		snap := sysmetrics.Collect()
		for _, d := range snap.Disks {
			fmt.Printf("  %-4s  %.1f GB free / %.1f GB total (%.1f%% used)\n", d.Path, d.FreeGB, d.TotalGB, d.UsedPct)
		}
	case "profiles":
		ps := loadProfiles()
		if len(ps) == 0 {
			fmt.Println("No saved profiles yet in", filepath.Join(configDir(), "profiles.json"))
		}
		for _, p := range ps {
			fmt.Printf("  %-18s [%-7s] %s -> %s\n", p.Name, p.Type, p.Source, p.Destination)
		}
	case "profile":
		if len(pos) >= 6 && strings.EqualFold(pos[1], "save") {
			ps := loadProfiles()
			ps = append(ps, Profile{Name: pos[2], Source: pos[3], Destination: pos[4], Type: pos[5]})
			if err := saveProfiles(ps); err != nil {
				fmt.Fprintln(os.Stderr, err)
				code = 1
			} else {
				fmt.Println("Saved profile:", pos[2])
			}
		} else if len(pos) >= 3 && strings.EqualFold(pos[1], "run") {
			found := false
			for _, p := range loadProfiles() {
				if strings.EqualFold(p.Name, pos[2]) {
					code = runRobocopy(p.Source, p.Destination, p.Type, dryRun, force, 8)
					found = true
					break
				}
			}
			if !found {
				fmt.Fprintf(os.Stderr, "Profile not found: %s\n", pos[2])
				code = 1
			}
		} else {
			fmt.Fprintln(os.Stderr, "Usage: syncmaster profile save <name> <src> <dst> <OneWay|Mirror|TwoWay> | profile run <name>")
			code = 1
		}
	default:
		fmt.Fprintf(os.Stderr, "Unknown command '%s'. Run 'syncmaster -help'.\n", pos[0])
		code = 1
	}
	telemetry.RecordRunBestEffort("syncmaster", "sync "+pos[0], float64(time.Since(t0).Microseconds())/1000.0, code, "standalone")
	os.Exit(code)
}

type syncModel struct {
	styles   theme.Styles
	profiles []Profile
	cursor   int
	tab      int
	runProf  *Profile
	dryRun   bool
	width    int
	height   int
}

func (m syncModel) Init() tea.Cmd { return nil }
func (m syncModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			return m, tea.Quit
		case "tab", "right", "l":
			m.tab = (m.tab + 1) % 3
		case "shift+tab", "left", "h":
			m.tab = (m.tab - 1 + 3) % 3
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.profiles)-1 {
				m.cursor++
			}
		case "d":
			if m.tab == 0 && m.cursor < len(m.profiles) {
				p := m.profiles[m.cursor]
				m.runProf = &p
				m.dryRun = true
				return m, tea.Quit
			}
		case "enter":
			if m.tab == 0 && m.cursor < len(m.profiles) {
				p := m.profiles[m.cursor]
				m.runProf = &p
				return m, tea.Quit
			}
		}
	}
	return m, nil
}
func (m syncModel) View() string {
	s := m.styles
	w, h := max(70, m.width), max(18, m.height)
	hdr := s.HeaderBar.Width(w).Render(s.Title.Render("◆ SyncMaster v2") + s.Muted.Render("  •  Robocopy Sync TUI"))
	tabs := []string{"1 Profiles", "2 Drives", "3 Logs"}
	tLine := ""
	for i, t := range tabs {
		if i == m.tab {
			tLine += s.TabActive.Render(t) + " "
		} else {
			tLine += s.Tab.Render(t) + " "
		}
	}
	var body string
	switch m.tab {
	case 0:
		if len(m.profiles) == 0 {
			body = s.Muted.Render("  No profiles saved yet.\n  Add one via: syncmaster profile save Docs C:\\Docs E:\\Docs OneWay")
		} else {
			var lines []string
			for i, p := range m.profiles {
				row := fmt.Sprintf("  %-18s [%-7s] %s -> %s", p.Name, p.Type, p.Source, p.Destination)
				if i == m.cursor {
					lines = append(lines, s.Selected.Width(w-6).Render(row))
				} else {
					lines = append(lines, s.Text.Render(row))
				}
			}
			body = strings.Join(lines, "\n")
		}
	case 1:
		var lines []string
		for _, d := range sysmetrics.Collect().Disks {
			lines = append(lines, fmt.Sprintf("  %-4s  %.1f GB free / %.1f GB total (%.1f%% used)", d.Path, d.FreeGB, d.TotalGB, d.UsedPct))
		}
		body = strings.Join(lines, "\n")
	case 2:
		entries, _ := os.ReadDir(filepath.Join(configDir(), "logs"))
		if len(entries) == 0 {
			body = s.Muted.Render("  No sync logs yet in " + filepath.Join(configDir(), "logs"))
		} else {
			var lines []string
			for i := len(entries) - 1; i >= 0 && len(lines) < 15; i-- {
				lines = append(lines, "  • "+entries[i].Name())
			}
			body = strings.Join(lines, "\n")
		}
	}
	panel := s.PanelAct.Width(w - 2).Height(max(10, h-7)).Render(body)
	footer := s.FooterBar.Width(w).Render(s.RenderKeyHints("Tab", "views", "↑↓/jk", "select", "d", "dry-run", "Enter", "run", "q", "quit"))
	return hdr + "\n" + tLine + "\n" + panel + "\n" + footer
}

func runSyncTUI() {
	m := syncModel{styles: theme.DefaultStyles(), profiles: loadProfiles(), width: 96, height: 26}
	final, err := tea.NewProgram(m, tea.WithAltScreen()).Run()
	if err != nil {
		return
	}
	fm := final.(syncModel)
	if fm.runProf != nil {
		_ = runRobocopy(fm.runProf.Source, fm.runProf.Destination, fm.runProf.Type, fm.dryRun, false, 8)
	}
}
