package main

import (
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/helpui"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/manifest"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/telemetry"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/theme"
)

const version = "2.0.0"

func gitOut(args ...string) string {
	out, err := exec.Command("git", args...).CombinedOutput()
	if err != nil {
		return strings.TrimSpace(string(out))
	}
	return strings.TrimRight(string(out), "\r\n")
}

func main() {
	t0 := time.Now()
	args := os.Args[1:]
	if slices.Contains(args, "--juice-health") {
		fmt.Println("ok v" + version)
		return
	}
	if slices.Contains(args, "--version") {
		fmt.Println("jgit v" + version)
		return
	}
	if len(args) > 0 && (args[0] == "-help" || args[0] == "--help" || args[0] == "-h" || args[0] == "help") {
		_, _ = helpui.ShowToolHelp(manifest.HelpSpec{
			Title:   "jgit (g) — Interactive Git TUI",
			Tagline: "Status, diff, graph log, branches & conventional commit helper",
			Usage:   "jgit [tui | status | log | commit <type> <msg> | branch]",
			Commands: []manifest.CommandSpec{
				{Name: "tui", Usage: "g | jgit", Category: "Interactive", Summary: "Open Bubble Tea Git view"},
				{Name: "status", Usage: "jgit status", Category: "Inspect", Summary: "Short branch + file status"},
				{Name: "log", Usage: "jgit log", Category: "Inspect", Summary: "Decorated commit graph"},
				{Name: "commit", Usage: "jgit commit <type> <message>", Category: "Write", Summary: "Conventional commit shortcut"},
				{Name: "branch", Usage: "jgit branch", Category: "Branches", Summary: "List branches"},
			},
		}, helpui.Options{Plain: slices.Contains(args, "--plain"), JSON: slices.Contains(args, "--json")})
		return
	}

	if len(args) == 0 || strings.EqualFold(args[0], "tui") {
		_, _ = tea.NewProgram(newGitModel(), tea.WithAltScreen()).Run()
		return
	}
	switch strings.ToLower(args[0]) {
	case "status":
		fmt.Println(gitOut("status", "-sb"))
	case "log":
		fmt.Println(gitOut("log", "--graph", "--oneline", "--decorate", "-n", "25"))
	case "branch":
		fmt.Println(gitOut("branch", "-vv"))
	case "commit":
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "Usage: jgit commit <feat|fix|chore|docs|refactor|test> <message>")
			os.Exit(1)
		}
		msg := fmt.Sprintf("%s: %s", args[1], strings.Join(args[2:], " "))
		fmt.Println(gitOut("commit", "-m", msg))
	default:
		cmd := exec.Command("git", args...)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		_ = cmd.Run()
	}
	telemetry.RecordRunBestEffort("git", "jgit "+args[0], float64(time.Since(t0).Microseconds())/1000.0, 0, "standalone")
}

type gitModel struct {
	styles   theme.Styles
	tab      int
	status   []string
	logLines []string
	branches []string
	cursor   int
	width    int
	height   int
	notice   string
}

func newGitModel() gitModel {
	m := gitModel{styles: theme.DefaultStyles(), width: 100, height: 30}
	m.refresh()
	return m
}
func (m *gitModel) refresh() {
	raw := gitOut("status", "--porcelain")
	if raw == "" {
		m.status = nil
	} else {
		m.status = strings.Split(raw, "\n")
	}
	l := gitOut("log", "--graph", "--oneline", "--decorate", "-n", "25")
	if l != "" {
		m.logLines = strings.Split(l, "\n")
	}
	b := gitOut("branch", "--no-color")
	if b != "" {
		m.branches = strings.Split(b, "\n")
	}
}
func (m gitModel) Init() tea.Cmd { return nil }
func (m gitModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			return m, tea.Quit
		case "1", "2", "3":
			m.tab = int(msg.String()[0] - '1')
			m.cursor = 0
		case "tab", "right", "l":
			m.tab = (m.tab + 1) % 3
			m.cursor = 0
		case "shift+tab", "left", "h":
			m.tab = (m.tab - 1 + 3) % 3
			m.cursor = 0
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			m.cursor++
		case "s":
			if m.tab == 0 && len(m.status) > 0 && m.cursor < len(m.status) {
				file := strings.TrimSpace(m.status[m.cursor][2:])
				_ = exec.Command("git", "add", "--", file).Run()
				m.refresh()
				m.notice = "Staged: " + file
			}
		case "u":
			if m.tab == 0 && len(m.status) > 0 && m.cursor < len(m.status) {
				file := strings.TrimSpace(m.status[m.cursor][2:])
				_ = exec.Command("git", "reset", "HEAD", "--", file).Run()
				m.refresh()
				m.notice = "Unstaged: " + file
			}
		case "R":
			m.refresh()
			m.notice = "Refreshed"
		case "enter":
			if m.tab == 2 && len(m.branches) > 0 && m.cursor < len(m.branches) {
				br := strings.TrimSpace(strings.TrimPrefix(m.branches[m.cursor], "*"))
				m.notice = gitOut("checkout", br)
				m.refresh()
			}
		}
	}
	return m, nil
}
func (m gitModel) View() string {
	s := m.styles
	w, h := max(70, m.width), max(20, m.height)
	hdr := s.HeaderBar.Width(w).Render(s.Title.Render("◆ jgit (g)") + s.Muted.Render("  •  "+gitOut("branch", "--show-current")))
	tabs := []string{"1 Status & Diff", "2 Graph Log", "3 Branches"}
	tLine := ""
	for i, t := range tabs {
		if i == m.tab {
			tLine += s.TabActive.Render(t) + " "
		} else {
			tLine += s.Tab.Render(t) + " "
		}
	}
	bodyH := max(10, h-7)
	var body string
	switch m.tab {
	case 0:
		if len(m.status) == 0 {
			body = s.Panel.Width(w - 2).Height(bodyH).Render(s.Subtitle.Render("  Working tree clean!"))
		} else {
			if m.cursor >= len(m.status) {
				m.cursor = len(m.status) - 1
			}
			leftW := max(26, int(float64(w)*0.38))
			rightW := max(28, w-leftW-4)
			var list []string
			for i, line := range m.status {
				if i == m.cursor {
					list = append(list, s.Selected.Width(leftW-2).Render(" "+line))
				} else {
					list = append(list, " "+line)
				}
			}
			file := strings.TrimSpace(m.status[m.cursor][2:])
			diff := gitOut("diff", "--", file)
			if diff == "" {
				diff = gitOut("diff", "--cached", "--", file)
			}
			if diff == "" {
				diff = "(untracked or binary file)"
			}
			dl := strings.Split(diff, "\n")
			if len(dl) > bodyH-3 {
				dl = dl[:bodyH-3]
			}
			body = lipgloss.JoinHorizontal(lipgloss.Top,
				s.PanelAct.Width(leftW).Height(bodyH).Render(strings.Join(list, "\n")),
				" ",
				s.Panel.Width(rightW).Height(bodyH).Render(strings.Join(dl, "\n")),
			)
		}
	case 1:
		body = s.PanelAct.Width(w - 2).Height(bodyH).Render(strings.Join(m.logLines, "\n"))
	case 2:
		if m.cursor >= len(m.branches) && len(m.branches) > 0 {
			m.cursor = len(m.branches) - 1
		}
		var list []string
		for i, br := range m.branches {
			if i == m.cursor {
				list = append(list, s.Selected.Width(w-6).Render("  "+br))
			} else {
				list = append(list, "  "+br)
			}
		}
		body = s.PanelAct.Width(w - 2).Height(bodyH).Render(strings.Join(list, "\n"))
	}
	notice := ""
	if m.notice != "" {
		notice = s.Subtitle.Render("  ✓ "+m.notice) + "\n"
	}
	footer := notice + s.FooterBar.Width(w).Render(s.RenderKeyHints("1-3/Tab", "tabs", "↑↓/jk", "move", "s/u", "stage/unstage", "Enter", "checkout", "R", "refresh", "q", "quit"))
	return hdr + "\n" + tLine + "\n" + body + "\n" + footer
}
