package tui

import (
	"fmt"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mini-page/TheSecretJuice/modules/sniprun/internal/security"
	"github.com/mini-page/TheSecretJuice/modules/sniprun/internal/store"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/charts"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/theme"
)

// SelectedAction reports what the user chose to execute on exit.
type SelectedAction struct {
	Alias   string
	Command string
	Args    string
}

type model struct {
	styles     theme.Styles
	st         *store.Store
	entries    []*store.Entry
	categories []string
	catIdx     int
	cursor     int
	width      int
	height     int

	filter    textinput.Model
	filtering bool

	// Inline add form
	adding   bool
	addStep  int // 0=alias, 1=command, 2=category, 3=desc
	addInput textinput.Model
	newAlias string
	newCmd   string
	newCat   string

	notice string
	action *SelectedAction
}

// Run launches the interactive Bubble Tea snippet browser.
func Run(st *store.Store, initialQuery string) (*SelectedAction, error) {
	fi := textinput.New()
	fi.Placeholder = "fuzzy filter alias, command, description..."
	fi.SetValue(initialQuery)
	fi.CharLimit = 80

	ai := textinput.New()
	ai.CharLimit = 240

	m := model{
		styles:   theme.DefaultStyles(),
		st:       st,
		filter:   fi,
		addInput: ai,
		width:    104,
		height:   30,
	}
	m.reload()
	final, err := tea.NewProgram(m, tea.WithAltScreen()).Run()
	if err != nil {
		return nil, err
	}
	return final.(model).action, nil
}

func (m *model) reload() {
	m.entries = m.st.List()
	cats := []string{"All"}
	seen := map[string]bool{}
	for _, e := range m.entries {
		c := e.Category
		if c == "" {
			c = "quick"
		}
		if !seen[c] {
			cats = append(cats, c)
			seen[c] = true
		}
	}
	m.categories = cats
	if m.catIdx >= len(m.categories) {
		m.catIdx = 0
	}
}

func (m model) filtered() []*store.Entry {
	q := strings.ToLower(strings.TrimSpace(m.filter.Value()))
	cat := "All"
	if m.catIdx >= 0 && m.catIdx < len(m.categories) {
		cat = m.categories[m.catIdx]
	}
	var out []*store.Entry
	for _, e := range m.entries {
		ec := e.Category
		if ec == "" {
			ec = "quick"
		}
		if cat != "All" && ec != cat {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(e.Alias+" "+e.Command+" "+e.Description+" "+ec), q) {
			continue
		}
		out = append(out, e)
	}
	return out
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		if m.adding {
			switch msg.String() {
			case "esc":
				m.adding = false
				m.addInput.Blur()
				return m, nil
			case "enter":
				val := strings.TrimSpace(m.addInput.Value())
				switch m.addStep {
				case 0:
					if val == "" {
						return m, nil
					}
					m.newAlias = val
					m.addStep = 1
					m.addInput.SetValue("")
					m.addInput.Placeholder = "command to execute..."
				case 1:
					if val == "" {
						return m, nil
					}
					m.newCmd = val
					m.addStep = 2
					m.addInput.SetValue("quick")
					m.addInput.Placeholder = "category (git, sys, docker, ...)"
				case 2:
					m.newCat = val
					m.addStep = 3
					m.addInput.SetValue("")
					m.addInput.Placeholder = "short description (optional)"
				case 3:
					if err := m.st.Save(m.newAlias, m.newCmd, val, m.newCat); err != nil {
						m.notice = "Error: " + err.Error()
					} else {
						m.notice = "Saved snip: " + m.newAlias
						m.reload()
					}
					m.adding = false
					m.addInput.Blur()
				}
				return m, nil
			default:
				var cmd tea.Cmd
				m.addInput, cmd = m.addInput.Update(msg)
				return m, cmd
			}
		}

		if m.filtering {
			switch msg.String() {
			case "esc", "enter":
				m.filtering = false
				m.filter.Blur()
				m.cursor = 0
				return m, nil
			default:
				var cmd tea.Cmd
				m.filter, cmd = m.filter.Update(msg)
				m.cursor = 0
				return m, cmd
			}
		}

		list := m.filtered()
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			return m, tea.Quit
		case "/":
			m.filtering = true
			m.filter.Focus()
			return m, textinput.Blink
		case "a":
			m.adding = true
			m.addStep = 0
			m.addInput.SetValue("")
			m.addInput.Placeholder = "alias name (e.g. git-sync)"
			m.addInput.Focus()
			return m, textinput.Blink
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(list)-1 {
				m.cursor++
			}
		case "tab", "right", "l":
			if len(m.categories) > 0 {
				m.catIdx = (m.catIdx + 1) % len(m.categories)
				m.cursor = 0
			}
		case "shift+tab", "left", "h":
			if len(m.categories) > 0 {
				m.catIdx = (m.catIdx - 1 + len(m.categories)) % len(m.categories)
				m.cursor = 0
			}
		case "d":
			if len(list) > 0 && m.cursor < len(list) {
				al := list[m.cursor].Alias
				if m.st.Remove(al) {
					m.notice = "Removed snip: " + al
					m.reload()
				}
			}
		case "c":
			if len(list) > 0 && m.cursor < len(list) {
				if err := clipboard.WriteAll(list[m.cursor].Command); err == nil {
					m.notice = "Copied command for " + list[m.cursor].Alias
				}
			}
		case "enter":
			if len(list) > 0 && m.cursor < len(list) {
				chosen := list[m.cursor]
				m.action = &SelectedAction{Alias: chosen.Alias, Command: chosen.Command}
				return m, tea.Quit
			}
		}
	}
	return m, nil
}

func (m model) View() string {
	s := m.styles
	w := max(70, m.width)
	h := max(20, m.height)

	hdr := s.HeaderBar.Width(w).Render(
		s.Title.Render("◆ sniprun (snips)") + s.Muted.Render(fmt.Sprintf("  •  %d saved snip(s)  •  local static safety active", len(m.entries))),
	)

	var tabs []string
	for i, c := range m.categories {
		if i == m.catIdx {
			tabs = append(tabs, s.TabActive.Render(c))
		} else {
			tabs = append(tabs, s.Tab.Render(c))
		}
	}

	bar := ""
	if m.adding {
		labels := []string{"New Alias", "Command", "Category", "Description"}
		bar = "\n" + s.Key.Render(" + "+labels[m.addStep]+": ") + m.addInput.View()
	} else if m.filtering || m.filter.Value() != "" {
		bar = "\n" + s.Key.Render(" / ") + m.filter.View()
	}

	list := m.filtered()
	if m.cursor >= len(list) && len(list) > 0 {
		m.cursor = len(list) - 1
	}

	maxUse := 1
	for _, e := range m.entries {
		if e.UseCount > maxUse {
			maxUse = e.UseCount
		}
	}

	bodyH := max(10, h-8)
	leftW := max(28, int(float64(w)*0.42))
	rightW := max(28, w-leftW-4)

	var leftLines []string
	if len(list) == 0 {
		leftLines = append(leftLines, s.Muted.Render("  No snips yet. Press 'a' to add one!"))
	} else {
		start := 0
		rowsFit := bodyH - 3
		if m.cursor >= rowsFit {
			start = m.cursor - rowsFit + 1
		}
		end := min(len(list), start+rowsFit)
		for i := start; i < end; i++ {
			e := list[i]
			row := fmt.Sprintf("  %-20s %3dx", theme.PadRight(e.Alias, 20), e.UseCount)
			if i == m.cursor {
				leftLines = append(leftLines, s.Selected.Width(leftW-2).Render(row))
			} else {
				leftLines = append(leftLines, s.Text.Render(row))
			}
		}
	}
	left := s.PanelAct.Width(leftW).Height(bodyH).Render(s.SectionHdr.Render("Saved Snips") + "\n" + strings.Join(leftLines, "\n"))

	var right string
	if len(list) == 0 {
		right = s.Muted.Render("Save fast from CLI:\n  snips git status -sb \"gs\"\n  snips winget upgrade --all \"win-up\"")
	} else {
		e := list[m.cursor]
		vr, _ := security.ValidateCommand(e.Command)
		lines := []string{
			s.Title.Render(e.Alias) + "  " + s.StatusBadge(string(vr.RiskLevel)),
			s.Muted.Render("Category: " + e.Category + fmt.Sprintf("  •  Used: %d time(s)", e.UseCount)),
			"  " + charts.ProgressBar(float64(e.UseCount), float64(maxUse), max(12, rightW-10), s.Palette.Secondary),
			"",
			s.SectionHdr.Render("Command"),
			s.Key.Width(rightW - 4).Render(e.Command),
		}
		if e.Description != "" {
			lines = append(lines, "", s.SectionHdr.Render("Description"), s.Text.Width(rightW-4).Render(e.Description))
		}
		lines = append(lines, "", s.SectionHdr.Render("Local Safety Check"), s.Muted.Width(rightW-4).Render(vr.Reason))
		if !e.LastUsed.IsZero() {
			lines = append(lines, "", s.Muted.Render("Last used: "+e.LastUsed.Format("2006-01-02 15:04")))
		}
		right = strings.Join(lines, "\n")
	}
	rightPane := s.Panel.Width(rightW).Height(bodyH).Render(right)

	notice := ""
	if m.notice != "" {
		notice = s.Subtitle.Render("  ✓ "+m.notice) + "\n"
	}
	footer := notice + s.FooterBar.Width(w).Render(s.RenderKeyHints(
		"↑↓/jk", "select",
		"←→/Tab", "category",
		"/", "filter",
		"a", "add",
		"d", "delete",
		"c", "copy",
		"Enter", "run",
		"q", "quit",
	))

	return hdr + "\n" + strings.Join(tabs, " ") + bar + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, left, " ", rightPane) + "\n" + footer
}
