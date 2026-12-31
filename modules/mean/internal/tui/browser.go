package tui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mini-page/TheSecretJuice/modules/mean/internal/api"
	"github.com/mini-page/TheSecretJuice/modules/mean/internal/cache"
	"github.com/mini-page/TheSecretJuice/modules/mean/internal/models"
)

var browseSources = []string{"All", "Cached", "Offline", "Starred", "History"}

type browseWordLoadedMsg struct {
	word *models.Word
	err  error
}

type browserModel struct {
	db        *cache.DB
	words     []string
	srcIdx    int
	cursor    int
	filter    textinput.Model
	filtering bool
	active    *models.Word
	isFav     bool
	loading   bool
	notice    string
	width     int
	height    int
}

// StartBrowser opens a dedicated full-screen A-Z Dictionary Browser TUI.
func StartBrowser(db *cache.DB, initialQuery string) error {
	fi := textinput.New()
	fi.Placeholder = "filter or press Enter to look up online..."
	fi.SetValue(initialQuery)
	fi.CharLimit = 80
	m := browserModel{
		db:     db,
		filter: fi,
		width:  106,
		height: 32,
	}
	m.reload()
	if len(m.words) > 0 {
		m.loadLocal(m.words[0])
	}
	_, err := tea.NewProgram(m, tea.WithAltScreen()).Run()
	return err
}

func (m *browserModel) reload() {
	src := strings.ToLower(browseSources[m.srcIdx])
	q := strings.TrimSpace(m.filter.Value())
	words, _ := m.db.BrowseWords(q, src, 250)

	// Always include built-in offline seed words under All/Offline when matching.
	if src == "all" || src == "offline" {
		seen := map[string]bool{}
		for _, w := range words {
			seen[strings.ToLower(w)] = true
		}
		ql := strings.ToLower(q)
		for k := range api.OfflineSeed {
			if (ql == "" || strings.Contains(k, ql)) && !seen[k] {
				words = append(words, k)
				seen[k] = true
			}
		}
		sort.Strings(words)
	}
	m.words = words
	if m.cursor >= len(m.words) {
		m.cursor = max(0, len(m.words)-1)
	}
}

func (m *browserModel) loadLocal(word string) {
	if word == "" {
		m.active = nil
		return
	}
	if w, err := m.db.GetWord(word); err == nil && w != nil {
		m.active = w
		m.isFav, _ = m.db.IsFavorite(w.Word)
		return
	}
	if w, err := m.db.GetOfflineWord(word); err == nil && w != nil {
		m.active = w
		m.isFav, _ = m.db.IsFavorite(w.Word)
		return
	}
	if seed, ok := api.LookupOfflineSeed(word); ok {
		m.active = seed
		m.isFav, _ = m.db.IsFavorite(seed.Word)
		return
	}
	m.active = &models.Word{Word: word, Source: "not-cached"}
	m.isFav, _ = m.db.IsFavorite(word)
}

func (m browserModel) lookupOnlineCmd(word string) tea.Cmd {
	return func() tea.Msg {
		w, err := api.Lookup(word)
		if err == nil && w != nil {
			_ = m.db.SaveWord(w)
			_ = m.db.AddHistory(w.Word)
		}
		return browseWordLoadedMsg{word: w, err: err}
	}
}

func (m browserModel) Init() tea.Cmd { return nil }

func (m browserModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case browseWordLoadedMsg:
		m.loading = false
		if msg.err != nil {
			m.notice = "Lookup failed: " + msg.err.Error()
		} else if msg.word != nil {
			m.active = msg.word
			m.isFav, _ = m.db.IsFavorite(msg.word.Word)
			m.notice = fmt.Sprintf("Loaded '%s' from %s", msg.word.Word, msg.word.Source)
			m.reload()
		}
	case tea.KeyMsg:
		if m.filtering {
			switch msg.String() {
			case "esc":
				m.filtering = false
				m.filter.Blur()
				return m, nil
			case "enter":
				m.filtering = false
				m.filter.Blur()
				m.reload()
				if len(m.words) > 0 {
					m.loadLocal(m.words[0])
					return m, nil
				}
				q := strings.TrimSpace(m.filter.Value())
				if q != "" {
					m.loading = true
					m.notice = "Searching free dictionary fallback chain for '" + q + "'..."
					return m, m.lookupOnlineCmd(q)
				}
				return m, nil
			default:
				var cmd tea.Cmd
				m.filter, cmd = m.filter.Update(msg)
				m.reload()
				return m, cmd
			}
		}

		switch msg.String() {
		case "ctrl+c", "q", "esc":
			return m, tea.Quit
		case "/":
			m.filtering = true
			m.filter.Focus()
			return m, textinput.Blink
		case "tab", "right", "l":
			m.srcIdx = (m.srcIdx + 1) % len(browseSources)
			m.cursor = 0
			m.reload()
			if len(m.words) > 0 {
				m.loadLocal(m.words[0])
			}
		case "shift+tab", "left", "h":
			m.srcIdx = (m.srcIdx - 1 + len(browseSources)) % len(browseSources)
			m.cursor = 0
			m.reload()
			if len(m.words) > 0 {
				m.loadLocal(m.words[0])
			}
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
				m.loadLocal(m.words[m.cursor])
			}
		case "down", "j":
			if m.cursor < len(m.words)-1 {
				m.cursor++
				m.loadLocal(m.words[m.cursor])
			}
		case "enter", "r":
			if len(m.words) > 0 && m.cursor < len(m.words) {
				target := m.words[m.cursor]
				m.loading = true
				m.notice = "Fetching '" + target + "' via free dictionary fallback chain..."
				return m, m.lookupOnlineCmd(target)
			}
		case "s":
			if m.active != nil {
				if m.isFav {
					_ = m.db.RemoveFavorite(m.active.Word)
					m.isFav = false
					m.notice = "Unstarred " + m.active.Word
				} else {
					_ = m.db.AddFavorite(m.active.Word)
					m.isFav = true
					m.notice = "Starred " + m.active.Word
				}
			}
		case "c":
			if m.active != nil && len(m.active.Definitions) > 0 {
				txt := fmt.Sprintf("%s: %s", m.active.Word, m.active.Definitions[0].Meaning)
				if err := clipboard.WriteAll(txt); err == nil {
					m.notice = "Copied definition"
				}
			}
		}
	}
	return m, nil
}

func (m browserModel) View() string {
	w := max(70, m.width)
	h := max(20, m.height)
	cachedN, offN := m.db.OfflineCount()

	hdrStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC")).Padding(0, 1)
	muted := lipgloss.NewStyle().Foreground(lipgloss.Color("#8B949E"))
	border := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#30363D")).Padding(0, 1)
	borderAct := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#C084FC")).Padding(0, 1)
	sel := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#E6EDF3")).Background(lipgloss.Color("#1F2630"))
	tabAct := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#0D1117")).Background(lipgloss.Color("#C084FC")).Padding(0, 2)
	tabOff := lipgloss.NewStyle().Foreground(lipgloss.Color("#8B949E")).Padding(0, 2)

	hdr := hdrStyle.Render("◆ mean v2 :: Dictionary Browser") +
		muted.Render(fmt.Sprintf("   cached:%d  offline:%d  (fallbacks: dictionaryapi -> wiktionary -> datamuse -> seed)", cachedN, offN))

	var tabs []string
	for i, s := range browseSources {
		if i == m.srcIdx {
			tabs = append(tabs, tabAct.Render(s))
		} else {
			tabs = append(tabs, tabOff.Render(s))
		}
	}

	filterRow := ""
	if m.filtering || m.filter.Value() != "" {
		filterRow = "\n  / " + m.filter.View()
	}

	bodyH := max(10, h-8)
	leftW := max(24, int(float64(w)*0.30))
	rightW := max(32, w-leftW-4)

	var listLines []string
	if len(m.words) == 0 {
		listLines = append(listLines, muted.Render("  No words yet. Press '/' to search & fetch!"))
	} else {
		rowsFit := bodyH - 2
		start := 0
		if m.cursor >= rowsFit {
			start = m.cursor - rowsFit + 1
		}
		end := min(len(m.words), start+rowsFit)
		for i := start; i < end; i++ {
			line := "  " + m.words[i]
			if i == m.cursor {
				listLines = append(listLines, sel.Width(leftW-2).Render(line))
			} else {
				listLines = append(listLines, line)
			}
		}
	}
	leftPane := borderAct.Width(leftW).Height(bodyH).Render(strings.Join(listLines, "\n"))

	detail := muted.Render("Select a word to inspect its meaning, pronunciation, synonyms & source.")
	if m.active != nil {
		star := ""
		if m.isFav {
			star = " ★"
		}
		badge := lipgloss.NewStyle().Foreground(lipgloss.Color("#22D3EE")).Render("[" + m.active.Source + "]")
		lines := []string{
			lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#E6EDF3")).Render(strings.ToUpper(m.active.Word)+star) + "  " + badge,
		}
		if m.active.Pronunciation != "" {
			lines = append(lines, muted.Render(m.active.Pronunciation))
		}
		lines = append(lines, "")
		if len(m.active.Definitions) == 0 {
			lines = append(lines, muted.Render("Press Enter to fetch full definition online via fallback chain."))
		} else {
			for idx, d := range m.active.Definitions {
				if idx >= 8 {
					break
				}
				lines = append(lines, lipgloss.NewStyle().Foreground(lipgloss.Color("#4ADE80")).Render(d.PartOfSpeech))
				lines = append(lines, lipgloss.NewStyle().Width(rightW-4).Render(fmt.Sprintf("  %d. %s", idx+1, d.Meaning)))
				if d.Example != "" {
					lines = append(lines, muted.Width(rightW-4).Render(fmt.Sprintf("     \"%s\"", d.Example)))
				}
			}
		}
		if len(m.active.Synonyms) > 0 {
			lines = append(lines, "", lipgloss.NewStyle().Foreground(lipgloss.Color("#C084FC")).Render("Synonyms: ")+strings.Join(m.active.Synonyms, ", "))
		}
		if len(m.active.Antonyms) > 0 {
			lines = append(lines, lipgloss.NewStyle().Foreground(lipgloss.Color("#F59E0B")).Render("Antonyms: ")+strings.Join(m.active.Antonyms, ", "))
		}
		if m.active.Etymology != "" {
			lines = append(lines, "", muted.Width(rightW-4).Render("Origin: "+m.active.Etymology))
		}
		detail = strings.Join(lines, "\n")
	}
	rightPane := border.Width(rightW).Height(bodyH).Render(detail)

	notice := ""
	if m.notice != "" {
		notice = lipgloss.NewStyle().Foreground(lipgloss.Color("#22D3EE")).Render("  "+m.notice) + "\n"
	}
	footer := notice + muted.Render("  ↑↓/jk move  •  ←→/Tab source  •  / search  •  Enter fetch online  •  s star  •  c copy  •  q quit")
	return hdr + "\n" + strings.Join(tabs, " ") + filterRow + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, leftPane, " ", rightPane) + "\n" + footer
}
