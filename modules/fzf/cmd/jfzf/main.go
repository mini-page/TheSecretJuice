package main

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/helpui"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/manifest"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/telemetry"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/theme"
)

const version = "2.0.0"

func listFiles(dir string) []string {
	var out []string
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			n := d.Name()
			if n == ".git" || n == "node_modules" || n == "dist" || len(out) > 2500 {
				return filepath.SkipDir
			}
			return nil
		}
		out = append(out, p)
		return nil
	})
	return out
}

func listProcs() []string {
	out, err := exec.Command("tasklist", "/NH", "/FO", "CSV").Output()
	if err != nil {
		return nil
	}
	var res []string
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			res = append(res, line)
		}
	}
	return res
}

type fzModel struct {
	styles theme.Styles
	title  string
	items  []string
	filter textinput.Model
	cursor int
	picked string
	width  int
	height int
}

func (m fzModel) filtered() []string {
	q := strings.ToLower(strings.TrimSpace(m.filter.Value()))
	if q == "" {
		return m.items
	}
	var out []string
	for _, it := range m.items {
		if strings.Contains(strings.ToLower(it), q) {
			out = append(out, it)
		}
	}
	return out
}
func (m fzModel) Init() tea.Cmd { return textinput.Blink }
func (m fzModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyMsg:
		list := m.filtered()
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit
		case "up", "ctrl+p":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "ctrl+n":
			if m.cursor < len(list)-1 {
				m.cursor++
			}
		case "enter":
			if len(list) > 0 && m.cursor < len(list) {
				m.picked = list[m.cursor]
			}
			return m, tea.Quit
		default:
			var cmd tea.Cmd
			m.filter, cmd = m.filter.Update(msg)
			m.cursor = 0
			return m, cmd
		}
	}
	return m, nil
}
func (m fzModel) View() string {
	s := m.styles
	w, h := max(68, m.width), max(18, m.height)
	list := m.filtered()
	if m.cursor >= len(list) && len(list) > 0 {
		m.cursor = len(list) - 1
	}
	hdr := s.HeaderBar.Width(w).Render(s.Title.Render("◆ jfzf — "+m.title) + s.Muted.Render(fmt.Sprintf("  (%d/%d)", len(list), len(m.items))))
	var rows []string
	rowsFit := max(6, h-7)
	start := 0
	if m.cursor >= rowsFit {
		start = m.cursor - rowsFit + 1
	}
	for i := start; i < min(len(list), start+rowsFit); i++ {
		if i == m.cursor {
			rows = append(rows, s.Selected.Width(w-6).Render("  "+list[i]))
		} else {
			rows = append(rows, "  "+list[i])
		}
	}
	panel := s.PanelAct.Width(w - 2).Height(max(8, h-6)).Render(strings.Join(rows, "\n"))
	return hdr + "\n  > " + m.filter.View() + "\n" + panel + "\n" + s.FooterBar.Width(w).Render(s.RenderKeyHints("↑↓", "move", "Enter", "select & copy", "Esc", "cancel"))
}

func main() {
	t0 := time.Now()
	args := os.Args[1:]
	if slices.Contains(args, "--juice-health") {
		fmt.Println("ok v" + version)
		return
	}
	if slices.Contains(args, "--version") {
		fmt.Println("jfzf v" + version)
		return
	}
	if len(args) > 0 && (args[0] == "-help" || args[0] == "--help" || args[0] == "-h" || args[0] == "help") {
		_, _ = helpui.ShowToolHelp(manifest.HelpSpec{
			Title:   "jfzf (fz) — Native Fuzzy Finder",
			Tagline: "Fuzzy file picker & process browser without external deps",
			Usage:   "jfzf [files [dir] | procs]",
			Commands: []manifest.CommandSpec{
				{Name: "files", Usage: "fz | jfzf files [dir]", Category: "Search", Summary: "Fuzzy-search files and copy path"},
				{Name: "procs", Usage: "jfzf procs", Category: "System", Summary: "Fuzzy-search running processes"},
			},
		}, helpui.Options{Plain: slices.Contains(args, "--plain"), JSON: slices.Contains(args, "--json")})
		return
	}

	mode := "files"
	dir := "."
	if len(args) > 0 {
		if strings.EqualFold(args[0], "procs") {
			mode = "procs"
		} else if strings.EqualFold(args[0], "files") && len(args) > 1 {
			dir = args[1]
		} else {
			dir = args[0]
		}
	}
	var items []string
	title := "Files in " + dir
	if mode == "procs" {
		items = listProcs()
		title = "Running Processes"
	} else {
		items = listFiles(dir)
	}
	fi := textinput.New()
	fi.Placeholder = "type to fuzzy filter..."
	fi.Focus()
	final, err := tea.NewProgram(fzModel{styles: theme.DefaultStyles(), title: title, items: items, filter: fi, width: 100, height: 28}, tea.WithAltScreen()).Run()
	if err == nil {
		p := final.(fzModel).picked
		if p != "" {
			_ = clipboard.WriteAll(p)
			fmt.Println(p)
		}
	}
	telemetry.RecordRunBestEffort("fzf", "jfzf "+mode, float64(time.Since(t0).Microseconds())/1000.0, 0, "standalone")
}
