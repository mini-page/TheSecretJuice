package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mini-page/TheSecretJuice/modules/winbatched"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/charts"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/helpui"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/manifest"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/safety"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/sysmetrics"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/telemetry"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/theme"
)

const version = "2.0.1"

type scriptItem struct {
	Name  string
	Group string
	Ext   string
	Path  string
	Risk  safety.Level
}

func materializeEmbeddedScripts(dst string) error {
	marker := filepath.Join(dst, ".version")
	if b, err := os.ReadFile(marker); err == nil && strings.TrimSpace(string(b)) == version {
		return nil
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	err := fs.WalkDir(winbatched.ScriptsFS, "scripts", func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel := strings.TrimPrefix(p, "scripts")
		rel = strings.TrimPrefix(rel, "/")
		if rel == "" {
			return nil
		}
		outPath := filepath.Join(dst, filepath.FromSlash(rel))
		if d.IsDir() {
			return os.MkdirAll(outPath, 0o755)
		}
		if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
			return err
		}
		data, err := winbatched.ScriptsFS.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(outPath, data, 0o644)
	})
	if err != nil {
		return err
	}
	return os.WriteFile(marker, []byte(version+"\n"), 0o644)
}

func scriptsRoot() string {
	repo := manifest.ResolveRepoRoot()
	if repo != "" {
		cand := filepath.Join(repo, "modules", "winbatched", "scripts")
		if info, err := os.Stat(cand); err == nil && info.IsDir() {
			return cand
		}
	}
	if exe, err := os.Executable(); err == nil {
		cand := filepath.Join(filepath.Dir(exe), "scripts")
		if info, err := os.Stat(cand); err == nil && info.IsDir() {
			return cand
		}
	}
	embeddedDir := filepath.Join(manifest.ResolveDataDir(), "winbatched-scripts", version)
	if err := materializeEmbeddedScripts(embeddedDir); err == nil {
		return embeddedDir
	}
	return "scripts"
}

func discoverScripts(root string) []scriptItem {
	var out []scriptItem
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(d.Name()))
		if ext != ".bat" && ext != ".cmd" && ext != ".ps1" {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		grp := filepath.Dir(rel)
		if grp == "." {
			grp = "root"
		}
		if strings.EqualFold(grp, "lib") {
			return nil
		}
		raw, _ := os.ReadFile(p)
		rep := safety.Check(string(raw))
		out = append(out, scriptItem{
			Name:  strings.TrimSuffix(d.Name(), filepath.Ext(d.Name())),
			Group: grp,
			Ext:   ext,
			Path:  p,
			Risk:  rep.Level,
		})
		return nil
	})
	sort.Slice(out, func(i, j int) bool {
		if out[i].Group != out[j].Group {
			return out[i].Group < out[j].Group
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func runScript(it scriptItem) int {
	raw, _ := os.ReadFile(it.Path)
	rep := safety.Check(string(raw))
	if rep.Level != safety.Safe {
		fmt.Printf("\n[%s] %s (%s)\n", strings.ToUpper(string(rep.Level)), it.Name, it.Path)
		for _, f := range rep.Findings {
			fmt.Printf("  - [%s] %s\n", f.Rule, f.Reason)
		}
		if !safety.Confirm("Run this script anyway?") {
			fmt.Println("Cancelled.")
			return 0
		}
	}
	var cmd *exec.Cmd
	if it.Ext == ".ps1" {
		cmd = exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", it.Path)
	} else {
		cmd = exec.Command("cmd", "/c", it.Path)
	}
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return ee.ExitCode()
		}
		return 1
	}
	return 0
}

func printSys() {
	snap := sysmetrics.Collect()
	fmt.Println(theme.Banner("System Snapshot (native Go)", fmt.Sprintf("%s/%s • %d CPUs • up %s", snap.OS, snap.Arch, snap.CPUs, snap.Uptime.Round(time.Second))))
	fmt.Println("  " + charts.Meter("RAM", snap.MemUsedPct, 6, 28) + fmt.Sprintf("  %.1f / %.1f GB", snap.MemUsedGB, snap.MemTotalGB))
	for _, d := range snap.Disks {
		fmt.Println("  " + charts.Meter(d.Path, d.UsedPct, 6, 28) + fmt.Sprintf("  %.1f GB free", d.FreeGB))
	}
	fmt.Println()
}

func printNet() {
	snap := sysmetrics.Collect()
	fmt.Println(theme.Banner("Network Interfaces (native Go)", "Active non-loopback adapters"))
	for _, ni := range snap.Interfaces {
		fmt.Printf("  %-24s %s\n", ni.Name, strings.Join(ni.Addrs, ", "))
	}
	fmt.Println()
}

func printTools() {
	fmt.Println(theme.Banner("Developer CLI Inventory", "Instant PATH scan"))
	tools := []string{"git", "go", "rustc", "cargo", "python", "node", "npm", "bun", "fzf", "eza", "zoxide", "bat", "rg", "yt-dlp", "robocopy", "cipher"}
	for _, t := range tools {
		if p, err := exec.LookPath(t); err == nil {
			fmt.Printf("  [OK]      %-10s %s\n", t, p)
		} else {
			fmt.Printf("  [MISSING] %-10s\n", t)
		}
	}
	fmt.Println()
}

func main() {
	t0 := time.Now()
	args := os.Args[1:]
	if slices.Contains(args, "--juice-health") {
		fmt.Println("ok v" + version)
		return
	}
	if slices.Contains(args, "--version") {
		fmt.Println("winbatched v" + version)
		return
	}
	if len(args) > 0 && (args[0] == "-help" || args[0] == "--help" || args[0] == "-h" || args[0] == "help") {
		_, _ = helpui.ShowToolHelp(manifest.HelpSpec{
			Title:   "WinBatched v2 — Windows Toolkit & Native Diagnostics",
			Tagline: "Instant native sys/net/tools probes + Bubble Tea launcher with risk badges",
			Usage:   "winbatched [tui | sys | net | tools | list | <script>]",
			Commands: []manifest.CommandSpec{
				{Name: "tui", Usage: "winbatched", Category: "Interactive", Summary: "Browse grouped scripts with source preview & risk badges"},
				{Name: "sys", Usage: "winbatched sys", Category: "Diagnostics", Summary: "Native RAM/disk/CPU/uptime snapshot"},
				{Name: "net", Usage: "winbatched net", Category: "Diagnostics", Summary: "Native active interfaces & IPs"},
				{Name: "tools", Usage: "winbatched tools", Category: "Diagnostics", Summary: "Scan installed CLI/dev tools"},
				{Name: "list", Usage: "winbatched list", Category: "Browse", Summary: "List all scripts by group"},
			},
		}, helpui.Options{Plain: slices.Contains(args, "--plain"), JSON: slices.Contains(args, "--json")})
		return
	}

	root := scriptsRoot()
	scripts := discoverScripts(root)

	if len(args) == 0 || strings.EqualFold(args[0], "tui") {
		runTUI(scripts)
		return
	}

	code := 0
	cmd := strings.ToLower(args[0])
	switch cmd {
	case "sys":
		printSys()
	case "net":
		printNet()
	case "tools":
		printTools()
	case "list":
		if slices.Contains(args[1:], "--json") {
			data, _ := json.MarshalIndent(scripts, "", "  ")
			fmt.Println(string(data))
		} else {
			for _, it := range scripts {
				fmt.Printf("  %-16s %-26s [%-9s] %s\n", it.Group, it.Name, strings.ToUpper(string(it.Risk)), it.Ext)
			}
		}
	default:
		found := false
		for _, it := range scripts {
			if strings.EqualFold(it.Name, args[0]) {
				code = runScript(it)
				found = true
				break
			}
		}
		if !found {
			fmt.Fprintf(os.Stderr, "Unknown command or script '%s'. Run 'winbatched -help'.\n", args[0])
			code = 1
		}
	}
	telemetry.RecordRunBestEffort("winbatched", "wb "+cmd, float64(time.Since(t0).Microseconds())/1000.0, code, "standalone")
	os.Exit(code)
}

type wbModel struct {
	styles    theme.Styles
	items     []scriptItem
	filter    textinput.Model
	filtering bool
	cursor    int
	chosen    *scriptItem
	width     int
	height    int
}

func (m wbModel) filtered() []scriptItem {
	q := strings.ToLower(strings.TrimSpace(m.filter.Value()))
	if q == "" {
		return m.items
	}
	var out []scriptItem
	for _, it := range m.items {
		if strings.Contains(strings.ToLower(it.Group+" "+it.Name+" "+it.Ext), q) {
			out = append(out, it)
		}
	}
	return out
}

func (m wbModel) Init() tea.Cmd { return nil }
func (m wbModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyMsg:
		if m.filtering {
			switch msg.String() {
			case "esc", "enter":
				m.filtering = false
				m.filter.Blur()
			default:
				var cmd tea.Cmd
				m.filter, cmd = m.filter.Update(msg)
				m.cursor = 0
				return m, cmd
			}
			return m, nil
		}
		list := m.filtered()
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			return m, tea.Quit
		case "/":
			m.filtering = true
			m.filter.Focus()
			return m, textinput.Blink
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(list)-1 {
				m.cursor++
			}
		case "enter":
			if len(list) > 0 && m.cursor < len(list) {
				cp := list[m.cursor]
				m.chosen = &cp
				return m, tea.Quit
			}
		}
	}
	return m, nil
}
func (m wbModel) View() string {
	s := m.styles
	w, h := max(72, m.width), max(20, m.height)
	hdr := s.HeaderBar.Width(w).Render(s.Title.Render("◆ WinBatched v2") + s.Muted.Render(fmt.Sprintf("  •  %d Windows scripts  •  live risk preview", len(m.items))))
	fLine := ""
	if m.filtering || m.filter.Value() != "" {
		fLine = "\n  / " + m.filter.View()
	}
	list := m.filtered()
	if m.cursor >= len(list) && len(list) > 0 {
		m.cursor = len(list) - 1
	}
	bodyH := max(10, h-7)
	leftW := max(28, int(float64(w)*0.40))
	rightW := max(28, w-leftW-4)

	var left []string
	start := 0
	if m.cursor >= bodyH-3 {
		start = m.cursor - (bodyH - 4)
	}
	for i := start; i < min(len(list), start+bodyH-2); i++ {
		it := list[i]
		row := fmt.Sprintf("  %-12s %s", theme.PadRight(it.Group, 12), theme.PadRight(it.Name, max(10, leftW-18)))
		if i == m.cursor {
			left = append(left, s.Selected.Width(leftW-2).Render(row))
		} else {
			left = append(left, s.Text.Render(row))
		}
	}
	preview := s.Muted.Render("Select a script to inspect source & risk badge.")
	if len(list) > 0 {
		it := list[m.cursor]
		raw, _ := os.ReadFile(it.Path)
		lines := strings.Split(string(raw), "\n")
		if len(lines) > bodyH-5 {
			lines = lines[:bodyH-5]
		}
		preview = s.Title.Render(it.Name+it.Ext) + "  " + s.StatusBadge(string(it.Risk)) + "\n" +
			s.Muted.Render(it.Path) + "\n\n" +
			s.Text.Width(rightW-4).Render(strings.Join(lines, "\n"))
	}
	footer := s.FooterBar.Width(w).Render(s.RenderKeyHints("↑↓/jk", "select", "/", "filter", "Enter", "run (checks risk)", "q", "quit"))
	return hdr + fLine + "\n" + lipgloss.JoinHorizontal(lipgloss.Top,
		s.PanelAct.Width(leftW).Height(bodyH).Render(strings.Join(left, "\n")),
		" ",
		s.Panel.Width(rightW).Height(bodyH).Render(preview),
	) + "\n" + footer
}

func runTUI(items []scriptItem) {
	fi := textinput.New()
	fi.Placeholder = "filter scripts..."
	m := wbModel{styles: theme.DefaultStyles(), items: items, filter: fi, width: 104, height: 30}
	final, err := tea.NewProgram(m, tea.WithAltScreen()).Run()
	if err != nil {
		return
	}
	fm := final.(wbModel)
	if fm.chosen != nil {
		_ = runScript(*fm.chosen)
	}
}
