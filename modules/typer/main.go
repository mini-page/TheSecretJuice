package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/helpui"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/manifest"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/telemetry"
)

type screen int

const (
	screenDashboard screen = iota
	screenActiveTest
	screenPause
	screenResults
	screenAnalysis
)

type dashboardTab int

const (
	tabPractice dashboardTab = iota
	tabNewTest
	tabStats
	tabSettings
	tabBrowser
)

// Main Model
type Model struct {
	// Configuration and history
	settings ConfigSettings
	history  *History

	// Application state
	currentScreen screen
	width         int
	height        int

	// Dashboard state
	activeTab dashboardTab
	focusPane bool // false: left sidebar focused, true: right pane focused

	// New Test configuration state
	newTestRow   int // 0: Duration, 1: Content, 2: Difficulty, 3: Source, 4: Start Test Button
	durIndex     int // 15s, 30s, 60s, 120s
	contentIndex int // Words, Quotes, Markov
	diffIndex    int // Easy, Normal, Hard
	sourceIndex  int // Built-In, API, Custom

	// Active Test state
	targetText     string
	typedText      string
	startTime      time.Time
	elapsedSeconds int
	timerActive    bool
	errorsCount    int
	backspaces     int
	combo          int
	maxCombo       int
	mistakesMap    map[int]bool   // tracks if index had mistake
	troubleMap     map[string]int // character -> count

	// Results & Analysis state
	resultsCursor int // 0: Retry, 1: Next, 2: Analysis/Stats, 3: Home
	lastSession   Session

	// Stats screen state
	statsPeriod    int // 0: Today, 1: Week, 2: Month, 3: All Time
	statsBtnCursor int // 0: Export, 1: Home

	// Settings screen state
	settingsRow      int // 0: Theme, 1: Sounds, 2: Cursor, 3: Live WPM, 4: Font, 5: Save Button
	settingsTheme    int // Catppuccin, Nord, Dracula, Matrix, Light
	settingsSounds   bool
	settingsCursor   int // Block, Line, Underline
	settingsLiveWPM  bool
	settingsFontSize int // Small, Normal, Large

	// Browser state
	browserTab         int // 0: Quotes, 1: Books, 2: Programming, 3: Custom
	browserCursor      int // Quote list cursor
	browserMessage     string
	browserMsgTime     time.Time
	browserInput       textinput.Model
	browserInputActive bool

	// Scroll state
	paneScrollOffset int

	// Stats Export state
	exportMessage string
	exportMsgTime time.Time
}

// Tick message for active test timer
type tickMsg time.Time

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func initialModel() Model {
	settings := LoadSettings()
	hist, _ := LoadHistory()

	// Theme mapping
	themeIdx := 0
	themes := []string{"Catppuccin", "Nord", "Dracula", "Matrix", "Light"}
	for i, t := range themes {
		if t == settings.Theme {
			themeIdx = i
			break
		}
	}

	cursorIdx := 0
	if settings.CursorStyle == "Line" {
		cursorIdx = 1
	} else if settings.CursorStyle == "Underline" {
		cursorIdx = 2
	}

	fontIdx := 1
	if settings.FontSize == "Small" {
		fontIdx = 0
	} else if settings.FontSize == "Large" {
		fontIdx = 2
	}

	ti := textinput.New()
	ti.Placeholder = "Type/paste custom text here & Enter to save"
	ti.CharLimit = 2000
	ti.Width = 50

	return Model{
		settings:           settings,
		history:            hist,
		currentScreen:      screenDashboard,
		activeTab:          tabPractice,
		focusPane:          false,
		newTestRow:         0,
		durIndex:           1, // 30s
		contentIndex:       0, // Words
		diffIndex:          1, // Normal
		sourceIndex:        0, // Built-In
		mistakesMap:        make(map[int]bool),
		troubleMap:         make(map[string]int),
		settingsTheme:      themeIdx,
		settingsSounds:     settings.Sounds,
		settingsCursor:     cursorIdx,
		settingsLiveWPM:    settings.LiveWPM,
		settingsFontSize:   fontIdx,
		browserInput:       ti,
		browserInputActive: false,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tickMsg:
		if m.currentScreen == screenActiveTest && m.timerActive {
			m.elapsedSeconds++
			limit := m.getDurationLimit()
			if m.elapsedSeconds >= limit {
				m.completeTest()
				return m, nil
			}
			return m, tick()
		}
		return m, nil

	case tea.KeyMsg:
		keyStr := msg.String()
		if keyStr == "ctrl+c" {
			return m, tea.Quit
		}

		// Forward key events to custom text input when active in Browser panel
		if m.currentScreen == screenDashboard && m.browserInputActive && m.activeTab == tabBrowser && m.browserTab == 2 {
			if keyStr == "enter" {
				m.browserInputActive = false
				m.browserInput.Blur()
				h, _ := getHistoryFilePath()
				customPath := strings.Replace(h, "history.json", "custom_text.txt", 1)
				val := m.browserInput.Value()
				if val == "" {
					val = "The quick brown fox jumps over the lazy dog."
				}
				_ = os.WriteFile(customPath, []byte(val), 0644)
				m.targetText = val
				m.sourceIndex = 2
				m.browserMessage = "Saved custom text!"
				m.browserMsgTime = time.Now()
				return m, nil
			} else if keyStr == "esc" {
				m.browserInputActive = false
				m.browserInput.Blur()
				return m, nil
			}
			var cmd tea.Cmd
			m.browserInput, cmd = m.browserInput.Update(msg)
			return m, cmd
		}

		// Handle standard screen key bindings
		switch m.currentScreen {
		case screenDashboard:
			return m.handleDashboardKeys(keyStr)
		case screenActiveTest:
			return m.handleActiveTestKeys(keyStr)
		case screenPause:
			return m.handlePauseKeys(keyStr)
		case screenResults:
			return m.handleResultsKeys(keyStr)
		case screenAnalysis:
			return m.handleAnalysisKeys(keyStr)
		}
	}

	return m, nil
}

func (m *Model) getDurationLimit() int {
	durations := []int{15, 30, 60, 120}
	if m.durIndex >= 0 && m.durIndex < len(durations) {
		return durations[m.durIndex]
	}
	return 30
}

func (m *Model) generateTargetText() {
	m.typedText = ""
	m.errorsCount = 0
	m.backspaces = 0
	m.combo = 0
	m.maxCombo = 0
	m.elapsedSeconds = 0
	m.timerActive = false
	m.mistakesMap = make(map[int]bool)
	m.troubleMap = make(map[string]int)

	contentTypes := []string{"Words", "Quotes", "Markov"}
	cType := contentTypes[m.contentIndex]

	difficulties := []string{"Easy", "Normal", "Hard"}
	diff := difficulties[m.diffIndex]

	// Source selection
	if m.sourceIndex == 0 { // Built-In
		switch cType {
		case "Quotes":
			q := GetRandomQuote()
			m.targetText = q.Text + " — " + q.Author
		case "Words":
			count := 25
			if diff == "Easy" {
				count = 15
			} else if diff == "Hard" {
				count = 45
			}
			m.targetText = GetRandomWords(count)
		case "Markov":
			count := 25
			if diff == "Easy" {
				count = 15
			} else if diff == "Hard" {
				count = 40
			}
			m.targetText = GenerateMarkovText(count)
		}
	} else if m.sourceIndex == 2 { // Custom
		// Load custom text
		h, _ := getHistoryFilePath()
		customPath := strings.Replace(h, "history.json", "custom_text.txt", 1)
		if data, err := os.ReadFile(customPath); err == nil && len(data) > 0 {
			m.targetText = string(data)
		} else {
			m.targetText = "The quick brown fox jumps over the lazy dog."
		}
	} else { // API (Simulated API)
		q := GetRandomQuote()
		m.targetText = q.Text + " (" + q.Author + ")"
	}

	// Apply difficulty filter
	if diff == "Easy" {
		m.targetText = strings.ToLower(m.targetText)
		var clean strings.Builder
		for _, r := range m.targetText {
			if (r >= 'a' && r <= 'z') || r == ' ' {
				clean.WriteRune(r)
			}
		}
		m.targetText = clean.String()
		for strings.Contains(m.targetText, "  ") {
			m.targetText = strings.ReplaceAll(m.targetText, "  ", " ")
		}
		m.targetText = strings.TrimSpace(m.targetText)
	} else if diff == "Hard" {
		wordsList := strings.Fields(m.targetText)
		for i, w := range wordsList {
			if rand.Float32() < 0.15 {
				wordsList[i] = w + ";"
			} else if rand.Float32() < 0.08 {
				wordsList[i] = "\"" + w + "\""
			}
		}
		m.targetText = strings.Join(wordsList, " ")
	}
}

func (m *Model) startActiveTest() {
	m.generateTargetText()
	m.currentScreen = screenActiveTest
}

func (m *Model) completeTest() {
	m.timerActive = false
	elapsed := m.elapsedSeconds
	if elapsed <= 0 {
		elapsed = 1
	}

	totalChars := len(m.typedText)
	if totalChars == 0 {
		totalChars = 1
	}

	correctChars := 0
	for i := 0; i < len(m.typedText); i++ {
		if i < len(m.targetText) && m.typedText[i] == m.targetText[i] {
			correctChars++
		}
	}

	accuracy := (float64(correctChars) / float64(totalChars)) * 100.0
	wpm := (float64(correctChars) / 5.0) / (float64(elapsed) / 60.0)
	rawWpm := (float64(totalChars) / 5.0) / (float64(elapsed) / 60.0)

	contentTypes := []string{"Words", "Quotes", "Markov"}
	difficulties := []string{"Easy", "Normal", "Hard"}

	s := Session{
		WPM:         math.Round(wpm*100) / 100,
		RawWPM:      math.Round(rawWpm*100) / 100,
		Accuracy:    math.Round(accuracy*10) / 10,
		Errors:      m.errorsCount,
		Characters:  totalChars,
		Duration:    elapsed,
		Date:        time.Now(),
		Content:     contentTypes[m.contentIndex],
		Difficulty:  difficulties[m.diffIndex],
		Backspaces:  m.backspaces,
		TroubleKeys: m.troubleMap,
	}

	m.lastSession = s
	_ = SaveSession(s)
	if m.history != nil {
		m.history.Sessions = append(m.history.Sessions, s)
	}

	m.resultsCursor = 0
	m.currentScreen = screenResults
}

// ─── Dashboard Key Handler (Sidebar & Panes) ──────────────────────────────────
func (m *Model) getPaneInnerHeight() int {
	desiredHeight := m.height - 6
	if desiredHeight < 14 {
		desiredHeight = 14
	}
	innerHeight := desiredHeight - 4
	if innerHeight < 10 {
		innerHeight = 10
	}
	return innerHeight
}

func (m Model) handleDashboardKeys(key string) (Model, tea.Cmd) {
	// Global Quit at Dashboard when browser input is not active
	if !m.browserInputActive && (key == "q" || key == "ctrl+q") {
		return m, tea.Quit
	}

	if !m.focusPane {
		// Focused on Left Sidebar
		switch key {
		case "up", "k":
			m.activeTab = (m.activeTab - 1 + 5) % 5
			m.paneScrollOffset = 0
		case "down", "j":
			m.activeTab = (m.activeTab + 1) % 5
			m.paneScrollOffset = 0
		case "right", "l", "tab", "enter":
			m.focusPane = true
			m.newTestRow = 0
			m.settingsRow = 0
			m.browserCursor = 0
			m.statsBtnCursor = 1 // default focus Home button in stats
			m.paneScrollOffset = 0
		case "esc":
			return m, tea.Quit
		}
	} else {
		// Focused on Right Panel
		switch key {
		case "esc":
			m.focusPane = false
			m.paneScrollOffset = 0
			return m, nil
		case "ctrl+d", "pgdown":
			m.paneScrollOffset += 3
			return m, nil
		case "ctrl+u", "pgup":
			m.paneScrollOffset -= 3
			if m.paneScrollOffset < 0 {
				m.paneScrollOffset = 0
			}
			return m, nil
		}

		// Distribute keypresses depending on active tab
		switch m.activeTab {
		case tabPractice:
			if key == "enter" || key == "space" {
				m.startActiveTest()
				return m, tick()
			}

		case tabNewTest:
			switch key {
			case "up", "k":
				if m.newTestRow > 0 {
					m.newTestRow--
				}
			case "down", "j":
				if m.newTestRow < 4 {
					m.newTestRow++
				}
			case "tab":
				m.newTestRow = (m.newTestRow + 1) % 5
			case "enter":
				if m.newTestRow == 4 { // Start Custom Test
					m.startActiveTest()
					return m, tick()
				}
			case "right", "l":
				switch m.newTestRow {
				case 0:
					if m.durIndex < 3 {
						m.durIndex++
					}
				case 1:
					if m.contentIndex < 2 {
						m.contentIndex++
					}
				case 2:
					if m.diffIndex < 2 {
						m.diffIndex++
					}
				case 3:
					if m.sourceIndex < 2 {
						m.sourceIndex++
					}
				}
			case "left":
				switch m.newTestRow {
				case 0:
					if m.durIndex > 0 {
						m.durIndex--
					}
				case 1:
					if m.contentIndex > 0 {
						m.contentIndex--
					}
				case 2:
					if m.diffIndex > 0 {
						m.diffIndex--
					}
				case 3:
					if m.sourceIndex > 0 {
						m.sourceIndex--
					}
				}
			}

		case tabStats:
			switch key {
			case "up", "k", "down", "j", "tab":
				// Swap focus between period tabs and bottom export buttons
				if m.statsBtnCursor == -1 {
					m.statsBtnCursor = 1 // Focus Home button
				} else {
					m.statsBtnCursor = -1 // Focus Period tabs
				}
			case "left":
				if m.statsBtnCursor == -1 { // Period Tabs
					if m.statsPeriod > 0 {
						m.statsPeriod--
					}
				} else { // Buttons
					if m.statsBtnCursor > 0 {
						m.statsBtnCursor--
					}
				}
			case "right":
				if m.statsBtnCursor == -1 {
					if m.statsPeriod < 3 {
						m.statsPeriod++
					}
				} else {
					if m.statsBtnCursor < 1 {
						m.statsBtnCursor++
					}
				}
			case "enter":
				if m.statsBtnCursor == 0 { // Export CSV
					home, _ := os.UserHomeDir()
					dest := fmt.Sprintf("%s/typer_stats_export.csv", home)
					if err := ExportCSV(m.history, dest); err == nil {
						m.exportMessage = fmt.Sprintf("Exported CSV: %s", dest)
					} else {
						m.exportMessage = "Export failed!"
					}
					m.exportMsgTime = time.Now()
				} else if m.statsBtnCursor == 1 { // Home / Back to sidebar
					m.focusPane = false
					m.paneScrollOffset = 0
				}
			}

		case tabSettings:
			switch key {
			case "up", "k":
				if m.settingsRow > 0 {
					m.settingsRow--
				}
			case "down", "j":
				if m.settingsRow < 5 {
					m.settingsRow++
				}
			case "tab":
				m.settingsRow = (m.settingsRow + 1) % 6
			case "right", "l":
				switch m.settingsRow {
				case 0:
					if m.settingsTheme < 4 {
						m.settingsTheme++
						themes := []string{"Catppuccin", "Nord", "Dracula", "Matrix", "Light"}
						m.settings.Theme = themes[m.settingsTheme]
					}
				case 1:
					m.settingsSounds = !m.settingsSounds
				case 2:
					if m.settingsCursor < 2 {
						m.settingsCursor++
					}
				case 3:
					m.settingsLiveWPM = !m.settingsLiveWPM
				case 4:
					if m.settingsFontSize < 2 {
						m.settingsFontSize++
					}
				}
			case "left":
				switch m.settingsRow {
				case 0:
					if m.settingsTheme > 0 {
						m.settingsTheme--
						themes := []string{"Catppuccin", "Nord", "Dracula", "Matrix", "Light"}
						m.settings.Theme = themes[m.settingsTheme]
					}
				case 1:
					m.settingsSounds = !m.settingsSounds
				case 2:
					if m.settingsCursor > 0 {
						m.settingsCursor--
					}
				case 3:
					m.settingsLiveWPM = !m.settingsLiveWPM
				case 4:
					if m.settingsFontSize > 0 {
						m.settingsFontSize--
					}
				}
			case "enter":
				if m.settingsRow == 5 { // Save
					themes := []string{"Catppuccin", "Nord", "Dracula", "Matrix", "Light"}
					cursors := []string{"Block", "Line", "Underline"}
					fonts := []string{"Small", "Normal", "Large"}

					newSettings := ConfigSettings{
						Theme:       themes[m.settingsTheme],
						Sounds:      m.settingsSounds,
						CursorStyle: cursors[m.settingsCursor],
						LiveWPM:     m.settingsLiveWPM,
						FontSize:    fonts[m.settingsFontSize],
					}

					_ = SaveSettings(newSettings)
					m.settings = newSettings
					m.focusPane = false
					m.paneScrollOffset = 0
				}
			}

		case tabBrowser:
			switch key {
			case "left":
				if m.browserTab > 0 {
					m.browserTab--
					m.browserCursor = 0
					m.paneScrollOffset = 0
				}
			case "right":
				if m.browserTab < 2 {
					m.browserTab++
					m.browserCursor = 0
					m.paneScrollOffset = 0
				}
			case "up", "k":
				if m.browserTab == 2 {
					break
				}
				if m.browserCursor > 0 {
					m.browserCursor--
					if m.browserCursor < m.paneScrollOffset {
						m.paneScrollOffset = m.browserCursor
					}
				}
			case "down", "j":
				if m.browserTab == 2 {
					break
				}
				max := 0
				if m.browserTab == 0 {
					max = len(quotes)
				} else if m.browserTab == 1 {
					max = len(programmingSnippets)
				}
				if m.browserCursor < max-1 {
					m.browserCursor++
					innerHeight := m.getPaneInnerHeight()
					if m.browserCursor >= m.paneScrollOffset+innerHeight {
						m.paneScrollOffset = m.browserCursor - innerHeight + 1
					}
				}
			case "enter":
				switch m.browserTab {
				case 0: // Quotes
					q := quotes[m.browserCursor]
					m.targetText = q.Text + " — " + q.Author
					m.sourceIndex = 2
					m.browserMessage = "Locked active quote!"
					m.browserMsgTime = time.Now()
				case 1: // Programming
					m.targetText = programmingSnippets[m.browserCursor]
					m.sourceIndex = 2
					m.browserMessage = "Locked active code block!"
					m.browserMsgTime = time.Now()
				case 2: // Custom
					m.browserInputActive = true
					m.browserInput.Focus()
					// Load current custom text
					h, _ := getHistoryFilePath()
					customPath := strings.Replace(h, "history.json", "custom_text.txt", 1)
					if data, err := os.ReadFile(customPath); err == nil && len(data) > 0 {
						m.browserInput.SetValue(string(data))
					} else {
						m.browserInput.SetValue("")
					}
				}
			}
		}
	}

	return m, nil
}

// ─── Active Test Key Handler ──────────────────────────────────────────────────
func (m Model) handleActiveTestKeys(key string) (Model, tea.Cmd) {
	if key == "esc" {
		m.timerActive = false
		m.currentScreen = screenPause
		m.resultsCursor = 0
		return m, nil
	}
	if key == "ctrl+r" || key == "tab" {
		m.startActiveTest()
		return m, tick()
	}
	if key == "ctrl+n" {
		m.startActiveTest()
		return m, tick()
	}

	var cmd tea.Cmd
	if !m.timerActive && len(m.typedText) == 0 {
		m.startTime = time.Now()
		m.timerActive = true
		cmd = tick()
	}

	if key == "backspace" {
		if len(m.typedText) > 0 {
			m.typedText = m.typedText[:len(m.typedText)-1]
			m.backspaces++
			if m.combo > 0 {
				m.combo--
			}
		}
	} else if len(key) == 1 || key == "space" {
		char := key
		if key == "space" {
			char = " "
		}

		currIdx := len(m.typedText)
		if currIdx < len(m.targetText) {
			m.typedText += char
			expectedChar := string(m.targetText[currIdx])

			if char == expectedChar {
				m.combo++
				if m.combo > m.maxCombo {
					m.maxCombo = m.combo
				}
			} else {
				m.errorsCount++
				m.combo = 0
				m.mistakesMap[currIdx] = true
				m.troubleMap[expectedChar]++

				// Premium Sound indicator (bell beep on mistype)
				if m.settings.Sounds {
					fmt.Print("\a")
				}
			}
		}

		if len(m.typedText) >= len(m.targetText) {
			m.completeTest()
			return m, nil
		}
	}

	return m, cmd
}

// ─── Pause Overlay Key Handler ────────────────────────────────────────────────
func (m Model) handlePauseKeys(key string) (Model, tea.Cmd) {
	switch key {
	case "left", "h", "up", "k":
		if m.resultsCursor > 0 {
			m.resultsCursor--
		}
	case "right", "l", "down", "j":
		if m.resultsCursor < 2 {
			m.resultsCursor++
		}
	case "tab":
		m.resultsCursor = (m.resultsCursor + 1) % 3
	case "enter":
		switch m.resultsCursor {
		case 0: // Resume
			m.timerActive = true
			m.currentScreen = screenActiveTest
			return m, tick()
		case 1: // Restart
			m.startActiveTest()
			return m, tick()
		case 2: // Quit
			m.currentScreen = screenDashboard
		}
	case "esc":
		m.timerActive = true
		m.currentScreen = screenActiveTest
		return m, tick()
	case "q":
		m.currentScreen = screenDashboard
	}
	return m, nil
}

// ─── Results Key Handler ──────────────────────────────────────────────────────
func (m Model) handleResultsKeys(key string) (Model, tea.Cmd) {
	switch key {
	case "left", "h":
		if m.resultsCursor > 0 {
			m.resultsCursor--
		}
	case "right", "l":
		if m.resultsCursor < 3 {
			m.resultsCursor++
		}
	case "tab":
		m.resultsCursor = (m.resultsCursor + 1) % 4
	case "enter":
		switch m.resultsCursor {
		case 0: // Retry
			m.startActiveTest()
			return m, tick()
		case 1: // Next
			m.startActiveTest()
			return m, tick()
		case 2: // Stats (Analysis)
			m.currentScreen = screenAnalysis
			m.resultsCursor = 0 // focus Home in analysis
		case 3: // Home
			m.currentScreen = screenDashboard
		}
	case "q", "esc":
		m.currentScreen = screenDashboard
	}
	return m, nil
}

// ─── Analysis Key Handler ─────────────────────────────────────────────────────
func (m Model) handleAnalysisKeys(key string) (Model, tea.Cmd) {
	switch key {
	case "left", "h", "right", "l", "tab":
		if m.resultsCursor == 0 {
			m.resultsCursor = 3 // Home
		} else {
			m.resultsCursor = 0 // Retry
		}
	case "enter":
		if m.resultsCursor == 0 { // Retry
			m.startActiveTest()
			return m, tick()
		} else { // Home
			m.currentScreen = screenDashboard
		}
	case "esc":
		m.currentScreen = screenResults
		m.resultsCursor = 2 // focus Stats in results
	case "q":
		m.currentScreen = screenDashboard
	}
	return m, nil
}

// ─── View Rendering ───────────────────────────────────────────────────────────

func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return "Initializing premium typer TUI..."
	}

	var content string
	switch m.currentScreen {
	case screenDashboard:
		content = m.renderDashboard()
	case screenActiveTest:
		content = m.renderActiveTest(false)
	case screenPause:
		content = m.renderActiveTest(true)
	case screenResults:
		content = m.renderResults()
	case screenAnalysis:
		content = m.renderAnalysis()
	}

	t := GetTheme(m.settings.Theme)

	// Draw Status Line for shortcuts
	var shortcuts string
	switch m.currentScreen {
	case screenDashboard:
		if m.activeTab == tabBrowser && m.browserInputActive {
			shortcuts = " Enter: Save & Select │ Esc: Cancel │ Paste custom text directly"
		} else if m.focusPane {
			shortcuts = " Esc/←: Sidebar │ Tab/↑/↓: Navigate Pane │ Ctrl+U/D: Scroll Pane │ Enter: Select"
		} else {
			shortcuts = " q/Esc: Quit │ Tab/Enter/→: Focus Pane │ ↑/↓: Navigate Sidebar"
		}
	case screenActiveTest:
		shortcuts = " Esc: Pause │ Tab/Ctrl+R: Restart │ Ctrl+N: Skip Text │ Ctrl+C: Quit"
	case screenPause:
		shortcuts = " Tab: Move Focus │ Enter: Select │ Esc: Resume"
	case screenResults:
		shortcuts = " Tab: Move Focus │ Enter: Select │ q/Esc: Home"
	case screenAnalysis:
		shortcuts = " Tab: Move Focus │ Enter: Select │ Esc/q: Back to Results"
	}

	// Create status line matching content width exactly
	contentWidth := lipgloss.Width(content)
	statusStyle := lipgloss.NewStyle().
		Foreground(t.Bg).
		Background(t.Primary).
		Bold(true).
		Padding(0, 2).
		Width(contentWidth)

	statusLine := statusStyle.Render(shortcuts)
	content = content + "\n\n" + statusLine

	// Center content vertically and horizontally matching screen boundaries
	hDiff := m.height - lipgloss.Height(content)
	vPadding := ""
	if hDiff > 0 {
		vPadding = strings.Repeat("\n", hDiff/2)
	}

	wDiff := m.width - lipgloss.Width(content)
	hPadding := ""
	if wDiff > 0 {
		hPadding = strings.Repeat(" ", wDiff/2)
	}

	lines := strings.Split(content, "\n")
	for i, line := range lines {
		lines[i] = hPadding + line
	}
	content = strings.Join(lines, "\n")

	// Apply global foreground style (transparency maintained!)
	styledBg := lipgloss.NewStyle().
		Foreground(t.Fg).
		Render(vPadding + content)

	return styledBg
}

func scrollContent(content string, innerHeight int, scrollOffset int, innerWidth int, fixedLines int) string {
	lines := strings.Split(content, "\n")
	totalLines := len(lines)

	// Strip trailing empty lines to calculate total height correctly
	for totalLines > 0 && lines[totalLines-1] == "" {
		totalLines--
	}
	if totalLines == 0 {
		return ""
	}
	lines = lines[:totalLines]

	if totalLines <= innerHeight {
		return content
	}

	// Safety check for fixed lines bounds
	if fixedLines < 0 {
		fixedLines = 0
	}
	if fixedLines >= innerHeight {
		fixedLines = innerHeight - 1
	}

	header := lines[:fixedLines]
	scrollable := lines[fixedLines:]

	scrollableHeight := innerHeight - fixedLines
	if scrollableHeight <= 0 {
		return content
	}

	maxOffset := len(scrollable) - scrollableHeight
	if maxOffset < 0 {
		maxOffset = 0
	}
	if scrollOffset > maxOffset {
		scrollOffset = maxOffset
	}
	if scrollOffset < 0 {
		scrollOffset = 0
	}

	visibleScrollable := scrollable[scrollOffset : scrollOffset+scrollableHeight]

	// Draw premium visual scrollbar aligned right for the scrollable region
	thumbHeight := int(math.Max(1, math.Round(float64(scrollableHeight)*float64(scrollableHeight)/float64(len(scrollable)))))
	if thumbHeight >= scrollableHeight {
		thumbHeight = scrollableHeight - 1
	}

	scrollPercent := 0.0
	if maxOffset > 0 {
		scrollPercent = float64(scrollOffset) / float64(maxOffset)
	}
	availableTrack := scrollableHeight - thumbHeight
	thumbStart := int(math.Round(scrollPercent * float64(availableTrack)))

	resultLines := make([]string, innerHeight)
	
	// Draw fixed header lines (padded to match pane layout width)
	for i := 0; i < fixedLines; i++ {
		line := header[i]
		visibleLen := lipgloss.Width(line)
		padding := innerWidth - visibleLen
		if padding > 0 {
			line = line + strings.Repeat(" ", padding)
		}
		resultLines[i] = line
	}

	// Draw visible scrollable content with scrollbar indicator
	for i := 0; i < scrollableHeight; i++ {
		line := visibleScrollable[i]

		visibleLen := lipgloss.Width(line)
		padding := innerWidth - visibleLen - 2
		if padding > 0 {
			line = line + strings.Repeat(" ", padding)
		}

		sbChar := "░"
		if i >= thumbStart && i < thumbStart+thumbHeight {
			sbChar = "█"
		}

		resultLines[fixedLines+i] = line + " " + sbChar
	}

	return strings.Join(resultLines, "\n")
}

func (m Model) renderButton(label string, focused bool, selected bool) string {
	t := GetTheme(m.settings.Theme)
	
	style := lipgloss.NewStyle().Padding(0, 1)
	
	if selected {
		style = style.Foreground(t.Success).Bold(true)
		if focused {
			return style.
				Border(lipgloss.RoundedBorder()).
				BorderForeground(t.Primary).
				Background(t.Primary).
				Foreground(t.Bg).
				Render(label + " ◉")
		}
		return style.
			Border(lipgloss.NormalBorder()).
			BorderForeground(t.Success).
			Render(label + " ◉")
	}

	if focused {
		return style.
			Border(lipgloss.RoundedBorder()).
			BorderForeground(t.Primary).
			Foreground(t.Primary).
			Bold(true).
			Render(label)
	}

	return style.
		Border(lipgloss.NormalBorder()).
		BorderForeground(t.Muted).
		Foreground(t.Muted).
		Render(label)
}

// ─── Dashboard Render (Left Sidebar + Right Pane) ────────────────────────────
func (m Model) renderDashboard() string {
	t := GetTheme(m.settings.Theme)
	
	// Create responsive layout widths
	sidebarWidth := 20
	paneWidth := 78

	// Left Sidebar Views
	var sidebarBuilder strings.Builder
	sidebarBuilder.WriteString(lipgloss.NewStyle().Foreground(t.Primary).Bold(true).Render("  ⚡ TYPER ⚡  ") + "\n")
	sidebarBuilder.WriteString(lipgloss.NewStyle().Foreground(t.Muted).Italic(true).Render("  Fast. Simple.  ") + "\n\n")

	tabsList := []string{
		" Practice",
		" Configure Run",
		" Analytics",
		" Settings",
		" Browse Texts",
	}

	for i, tabName := range tabsList {
		isSelected := m.activeTab == dashboardTab(i)
		sidebarFocused := !m.focusPane

		style := lipgloss.NewStyle().Padding(0, 1)
		if isSelected {
			if sidebarFocused {
				sidebarBuilder.WriteString(style.Background(t.Primary).Foreground(t.Bg).Bold(true).Render("▶" + tabName) + "\n")
			} else {
				sidebarBuilder.WriteString(style.Foreground(t.Primary).Bold(true).Render("●" + tabName) + "\n")
			}
		} else {
			sidebarBuilder.WriteString(style.Foreground(t.Fg).Render(" " + tabName) + "\n")
		}
		sidebarBuilder.WriteString("\n")
	}

	// Right Pane Views
	var paneContent string
	switch m.activeTab {
	case tabPractice:
		paneContent = m.renderPanePractice()
	case tabNewTest:
		paneContent = m.renderPaneNewTest()
	case tabStats:
		paneContent = m.renderPaneStats()
	case tabSettings:
		paneContent = m.renderPaneSettings()
	case tabBrowser:
		paneContent = m.renderPaneBrowser()
	}

	// Border coloring based on active focus pane
	sidebarBorderColor := t.Muted
	paneBorderColor := t.Muted
	if m.focusPane {
		paneBorderColor = t.Primary
	} else {
		sidebarBorderColor = t.Primary
	}

	// Create base styles without height to measure content first
	sidebarStyle := lipgloss.NewStyle().
		Width(sidebarWidth).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(sidebarBorderColor).
		Padding(1, 1)

	paneStyle := lipgloss.NewStyle().
		Width(paneWidth).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(paneBorderColor).
		Padding(1, 2)

	// Measure natural heights
	tempSidebar := sidebarStyle.Render(sidebarBuilder.String())
	tempPane := paneStyle.Render(paneContent)

	sbH := lipgloss.Height(tempSidebar)
	pnlH := lipgloss.Height(tempPane)

	maxH := sbH
	if pnlH > maxH {
		maxH = pnlH
	}

	// Scale to fit terminal window height compactly, keeping it scrollable and saving space
	desiredHeight := m.height - 6
	if desiredHeight > 18 {
		desiredHeight = 18
	}
	if desiredHeight < 14 {
		desiredHeight = 14
	}

	// Subtract borders (2) and padding (2) to get the inner height
	innerHeight := desiredHeight - 4
	if innerHeight < 10 {
		innerHeight = 10
	}

	// Apply scrolling to right pane content
	fixed := 2
	if m.activeTab == tabBrowser || m.activeTab == tabStats {
		fixed = 4
	}
	paneContent = scrollContent(paneContent, innerHeight, m.paneScrollOffset, paneWidth-4, fixed)

	// Set actual matching heights on styles
	sidebarStyle = sidebarStyle.Height(innerHeight)
	paneStyle = paneStyle.Height(innerHeight)

	sidebarView := sidebarStyle.Render(sidebarBuilder.String())
	rightPaneView := paneStyle.Render(paneContent)

	// Combine Left and Right with spacing and no vertical divider line
	dashboard := lipgloss.JoinHorizontal(lipgloss.Top, sidebarView, "   ", rightPaneView)
	
	return dashboard
}

func formatTimeAgo(t time.Time) string {
	diff := time.Since(t)
	if diff.Seconds() < 60 {
		return "just now"
	}
	if diff.Minutes() < 60 {
		return fmt.Sprintf("%.0fm ago", diff.Minutes())
	}
	if diff.Hours() < 24 {
		return fmt.Sprintf("%.0fh ago", diff.Hours())
	}
	return t.Format("Jan _2")
}

func renderFormRow(label string, labelWidth int, labelColor lipgloss.Color, buttons ...string) string {
	paddedLabel := lipgloss.NewStyle().
		Foreground(labelColor).
		Width(labelWidth).
		Render(label)

	var rowElements []string
	rowElements = append(rowElements, paddedLabel, " ")

	for i, btn := range buttons {
		if i > 0 {
			rowElements = append(rowElements, " ")
		}
		rowElements = append(rowElements, btn)
	}

	return lipgloss.JoinHorizontal(lipgloss.Center, rowElements...)
}

func (m Model) renderPanePractice() string {
	t := GetTheme(m.settings.Theme)
	var b strings.Builder

	b.WriteString(lipgloss.NewStyle().Foreground(t.Accent).Bold(true).Render("QUICK PRACTICE RUN") + "\n\n")
	b.WriteString(lipgloss.NewStyle().Foreground(t.Fg).Render("Start typing instantly with your last saved test settings.") + "\n\n")
	
	b.WriteString(lipgloss.NewStyle().Foreground(t.Muted).Render(" Last Session Run Metrics:") + "\n")
	if len(m.history.Sessions) > 0 {
		last := m.history.Sessions[len(m.history.Sessions)-1]
		b.WriteString(fmt.Sprintf("  WPM:      %s\n", lipgloss.NewStyle().Foreground(t.Success).Bold(true).Render(fmt.Sprintf("%.0f WPM", last.WPM))))
		b.WriteString(fmt.Sprintf("  Accuracy: %.1f%%\n", last.Accuracy))
		b.WriteString(fmt.Sprintf("  Time:     %s ago\n\n", formatTimeAgo(last.Date)))
	} else {
		b.WriteString("  No runs logged yet. Let's do your first run!\n\n")
	}

	btnFocused := m.focusPane
	b.WriteString(lipgloss.JoinHorizontal(lipgloss.Center, " ", m.renderButton("Start Run (Space)", btnFocused, false)) + "\n")
	return b.String()
}

func (m Model) renderPaneNewTest() string {
	t := GetTheme(m.settings.Theme)
	var b strings.Builder

	b.WriteString(lipgloss.NewStyle().Foreground(t.Accent).Bold(true).Render("CONFIGURE CUSTOM RUN") + "\n\n")

	rowFocused := func(r int) bool { return m.focusPane && m.newTestRow == r }

	// Duration row
	b.WriteString(renderFormRow("Duration:", 10, t.Fg,
		m.renderButton("15s", rowFocused(0) && m.durIndex == 0, m.durIndex == 0),
		m.renderButton("30s", rowFocused(0) && m.durIndex == 1, m.durIndex == 1),
		m.renderButton("60s", rowFocused(0) && m.durIndex == 2, m.durIndex == 2),
		m.renderButton("120s", rowFocused(0) && m.durIndex == 3, m.durIndex == 3),
	) + "\n")

	// Content row
	b.WriteString(renderFormRow("Content:", 10, t.Fg,
		m.renderButton("Words", rowFocused(1) && m.contentIndex == 0, m.contentIndex == 0),
		m.renderButton("Quotes", rowFocused(1) && m.contentIndex == 1, m.contentIndex == 1),
		m.renderButton("Markov", rowFocused(1) && m.contentIndex == 2, m.contentIndex == 2),
	) + "\n")

	// Difficulty row
	b.WriteString(renderFormRow("Diff:", 10, t.Fg,
		m.renderButton("Easy", rowFocused(2) && m.diffIndex == 0, m.diffIndex == 0),
		m.renderButton("Normal", rowFocused(2) && m.diffIndex == 1, m.diffIndex == 1),
		m.renderButton("Hard", rowFocused(2) && m.diffIndex == 2, m.diffIndex == 2),
	) + "\n")

	// Source row
	b.WriteString(renderFormRow("Source:", 10, t.Fg,
		m.renderButton("Built-In", rowFocused(3) && m.sourceIndex == 0, m.sourceIndex == 0),
		m.renderButton("API", rowFocused(3) && m.sourceIndex == 1, m.sourceIndex == 1),
		m.renderButton("Custom", rowFocused(3) && m.sourceIndex == 2, m.sourceIndex == 2),
	) + "\n")

	b.WriteString(lipgloss.JoinHorizontal(lipgloss.Center, "           ", m.renderButton("Start Custom Run", rowFocused(4), false)) + "\n")
	return b.String()
}

func (m Model) renderPaneStats() string {
	t := GetTheme(m.settings.Theme)
	var b strings.Builder

	b.WriteString(lipgloss.NewStyle().Foreground(t.Accent).Bold(true).Render("ANALYTICS SUMMARY") + "\n\n")

	// Period Selector Tabs
	periods := []string{"Today", "Week", "Month", "All Time"}
	var tabsJoined []string
	for i, per := range periods {
		focused := m.focusPane && m.statsBtnCursor == -1 && m.statsPeriod == i
		selected := m.statsPeriod == i
		if i > 0 {
			tabsJoined = append(tabsJoined, " ")
		}
		tabsJoined = append(tabsJoined, m.renderButton(per, focused, selected))
	}
	b.WriteString(" " + lipgloss.JoinHorizontal(lipgloss.Top, tabsJoined...) + "\n\n")

	// Load Data
	summary := GetStatsForPeriod(m.history, periods[m.statsPeriod])
	hours := float64(summary.TotalTimeSec) / 3600.0

	b.WriteString(fmt.Sprintf("  Runs Logged:   %d\n", summary.TotalTests))
	b.WriteString(fmt.Sprintf("  Highest WPM:   %.0f\n", summary.BestWPM))
	b.WriteString(fmt.Sprintf("  Avg speed:     %.0f WPM\n", summary.AverageWPM))
	b.WriteString(fmt.Sprintf("  Time spent:    %.2fh\n\n", hours))

	// Export message notification
	if m.exportMessage != "" && time.Since(m.exportMsgTime) < 5*time.Second {
		b.WriteString(" " + lipgloss.NewStyle().Foreground(t.Success).Render(m.exportMessage) + "\n")
	} else {
		b.WriteString("\n")
	}

	focusedBtn := func(idx int) bool { return m.focusPane && m.statsBtnCursor == idx }
	b.WriteString(" " + lipgloss.JoinHorizontal(lipgloss.Top,
		m.renderButton("Export CSV", focusedBtn(0), false),
		" ",
		m.renderButton("Return", focusedBtn(1), false),
	) + "\n")
	return b.String()
}

func (m Model) renderPaneSettings() string {
	t := GetTheme(m.settings.Theme)
	var b strings.Builder

	b.WriteString(lipgloss.NewStyle().Foreground(t.Accent).Bold(true).Render("SYSTEM SETTINGS") + "\n\n")

	rowFocused := func(r int) bool { return m.focusPane && m.settingsRow == r }

	// Theme
	b.WriteString(renderFormRow("Theme:", 10, t.Fg,
		m.renderButton("Catppuccin", rowFocused(0) && m.settingsTheme == 0, m.settingsTheme == 0),
		m.renderButton("Nord", rowFocused(0) && m.settingsTheme == 1, m.settingsTheme == 1),
		m.renderButton("Dracula", rowFocused(0) && m.settingsTheme == 2, m.settingsTheme == 2),
		m.renderButton("Matrix", rowFocused(0) && m.settingsTheme == 3, m.settingsTheme == 3),
		m.renderButton("Light", rowFocused(0) && m.settingsTheme == 4, m.settingsTheme == 4),
	) + "\n")

	// Sounds
	b.WriteString(renderFormRow("Sounds:", 10, t.Fg,
		m.renderButton("ON", rowFocused(1) && m.settingsSounds, m.settingsSounds),
		m.renderButton("OFF", rowFocused(1) && !m.settingsSounds, !m.settingsSounds),
	) + "\n")

	// Cursor
	b.WriteString(renderFormRow("Cursor:", 10, t.Fg,
		m.renderButton("Block", rowFocused(2) && m.settingsCursor == 0, m.settingsCursor == 0),
		m.renderButton("Line", rowFocused(2) && m.settingsCursor == 1, m.settingsCursor == 1),
		m.renderButton("Underline", rowFocused(2) && m.settingsCursor == 2, m.settingsCursor == 2),
	) + "\n")

	// Live WPM
	b.WriteString(renderFormRow("LiveWPM:", 10, t.Fg,
		m.renderButton("ON", rowFocused(3) && m.settingsLiveWPM, m.settingsLiveWPM),
		m.renderButton("OFF", rowFocused(3) && !m.settingsLiveWPM, !m.settingsLiveWPM),
	) + "\n")

	// Font Size
	b.WriteString(renderFormRow("Font:", 10, t.Fg,
		m.renderButton("Small", rowFocused(4) && m.settingsFontSize == 0, m.settingsFontSize == 0),
		m.renderButton("Normal", rowFocused(4) && m.settingsFontSize == 1, m.settingsFontSize == 1),
		m.renderButton("Large", rowFocused(4) && m.settingsFontSize == 2, m.settingsFontSize == 2),
	) + "\n")

	b.WriteString(lipgloss.JoinHorizontal(lipgloss.Center, "          ", m.renderButton("Save Configurations", rowFocused(5), false)) + "\n")
	return b.String()
}

func (m Model) renderPaneBrowser() string {
	t := GetTheme(m.settings.Theme)
	var b strings.Builder

	b.WriteString(lipgloss.NewStyle().Foreground(t.Accent).Bold(true).Render("BROWSE TEXT DATA") + "\n\n")

	tabs := []string{"Quotes", "Programming", "Custom"}
	var tabsJoined []string
	for i, tab := range tabs {
		selected := m.browserTab == i
		if i > 0 {
			tabsJoined = append(tabsJoined, " ")
		}
		tabsJoined = append(tabsJoined, m.renderButton(tab, false, selected))
	}
	b.WriteString(" " + lipgloss.JoinHorizontal(lipgloss.Top, tabsJoined...) + "\n\n")

	if m.browserTab == 0 { // Quotes
		for i, q := range quotes {
			focused := m.focusPane && m.browserCursor == i
			indicator := "  "
			if focused {
				indicator = "▶ "
			}
			line := fmt.Sprintf("%s%-14s : \"%.32s...\"", indicator, q.Author, q.Text)
			if focused {
				b.WriteString(" " + lipgloss.NewStyle().Foreground(t.Primary).Bold(true).Render(line) + "\n")
			} else {
				b.WriteString(" " + line + "\n")
			}
		}
	} else if m.browserTab == 1 { // Programming
		for i, p := range programmingSnippets {
			focused := m.focusPane && m.browserCursor == i
			indicator := "  "
			if focused {
				indicator = "▶ "
			}
			firstLine := strings.TrimSpace(strings.Split(p, "\n")[0])
			line := fmt.Sprintf("%sSnippet %2d : %.38s", indicator, i+1, firstLine)
			if focused {
				b.WriteString(" " + lipgloss.NewStyle().Foreground(t.Primary).Bold(true).Render(line) + "\n")
			} else {
				b.WriteString(" " + line + "\n")
			}
		}
	} else if m.browserTab == 2 { // Custom
		if m.browserInputActive {
			b.WriteString("  Enter/Paste Custom Text:\n\n")
			b.WriteString("  " + m.browserInput.View() + "\n\n")
			b.WriteString("  [ Press Enter to Save and Select ]\n")
			b.WriteString("  [ Press Esc to Cancel ]\n")
		} else {
			b.WriteString("  Pasted texts will be saved for typing runs.\n\n")
			b.WriteString("  Press [Enter] to paste or edit custom text.\n\n")
			h, _ := getHistoryFilePath()
			customPath := strings.Replace(h, "history.json", "custom_text.txt", 1)
			if data, err := os.ReadFile(customPath); err == nil && len(data) > 0 {
				b.WriteString("  Currently Saved Custom Text:\n")
				// Show lines
				lines := strings.Split(string(data), "\n")
				for idx, l := range lines {
					if idx >= 4 {
						b.WriteString("    ...\n")
						break
					}
					b.WriteString(fmt.Sprintf("    %s\n", l))
				}
			} else {
				b.WriteString("  No custom text saved yet.\n")
			}
		}
	}

	b.WriteString("\n")
	if m.browserMessage != "" && time.Since(m.browserMsgTime) < 3*time.Second {
		b.WriteString("  " + lipgloss.NewStyle().Foreground(t.Success).Render(m.browserMessage) + "\n")
	} else {
		b.WriteString("\n")
	}

	return b.String()
}

// ─── Active Test Screen Rendering ─────────────────────────────────────────────
func (m Model) renderActiveTest(isPaused bool) string {
	t := GetTheme(m.settings.Theme)
	var b strings.Builder

	// Calculate stats
	wpm := 0.0
	acc := 100.0
	elapsed := m.elapsedSeconds
	if elapsed <= 0 {
		elapsed = 1
	}

	typedLen := len(m.typedText)
	if typedLen > 0 {
		correctChars := 0
		for i := 0; i < typedLen; i++ {
			if i < len(m.targetText) && m.typedText[i] == m.targetText[i] {
				correctChars++
			}
		}
		acc = (float64(correctChars) / float64(typedLen)) * 100.0
		wpm = (float64(correctChars) / 5.0) / (float64(elapsed) / 60.0)
	}

	limit := m.getDurationLimit()
	timeLeft := limit - m.elapsedSeconds
	if timeLeft < 0 {
		timeLeft = 0
	}

	// ─── Header Panel ───
	wpmStr := fmt.Sprintf("%.0f WPM", wpm)
	if !m.settings.LiveWPM {
		wpmStr = "---"
	}
	b.WriteString(fmt.Sprintf(" Time Remaining: %2ds  │  Speed: %7s  │  Acc: %5.1f%%  │  Combo: x%d\n",
		timeLeft, wpmStr, acc, m.combo))

	b.WriteString(lipgloss.NewStyle().Foreground(t.Muted).Render("────────────────────────────────────────────────────────────────────────────") + "\n\n")

	if isPaused {
		// Centered overlay modal
		b.WriteString("                                                                            \n")
		b.WriteString("                                 PAUSED                                     \n")
		b.WriteString("                                                                            \n")
		
		buttonsRow := lipgloss.JoinHorizontal(lipgloss.Top,
			m.renderButton("Resume Run", m.resultsCursor == 0, false),
			"      ",
			m.renderButton("Restart", m.resultsCursor == 1, false),
			"      ",
			m.renderButton("Quit Test", m.resultsCursor == 2, false),
		)
		b.WriteString(lipgloss.JoinHorizontal(lipgloss.Center, "             ", buttonsRow) + "\n")
		b.WriteString("                                                                            \n")
	} else {
		// Active Typing Text layout
		const textWidth = 72
		var line strings.Builder
		lineWidth := 0

		wordsList := strings.Fields(m.targetText)
		charIndex := 0

		for _, word := range wordsList {
			if lineWidth+len(word)+1 > textWidth {
				b.WriteString("  " + line.String() + "\n")
				line.Reset()
				lineWidth = 0
			}

			if lineWidth > 0 {
				spaceIdx := charIndex
				spaceStr := " "
				if spaceIdx < typedLen {
					if m.typedText[spaceIdx] == ' ' {
						line.WriteString(lipgloss.NewStyle().Foreground(t.Success).Render(spaceStr))
					} else {
						line.WriteString(lipgloss.NewStyle().Background(t.Danger).Foreground(t.Bg).Render(" "))
					}
				} else if spaceIdx == typedLen {
					line.WriteString(lipgloss.NewStyle().Background(t.Primary).Foreground(t.Bg).Render(" "))
				} else {
					line.WriteString(lipgloss.NewStyle().Foreground(t.Muted).Render(spaceStr))
				}
				charIndex++
				lineWidth++
			}

			for i := 0; i < len(word); i++ {
				idx := charIndex + i
				charStr := string(word[i])

				if idx < typedLen {
					if m.typedText[idx] == word[i] {
						line.WriteString(lipgloss.NewStyle().Foreground(t.Success).Render(charStr))
					} else {
						line.WriteString(lipgloss.NewStyle().Foreground(t.Danger).Underline(true).Render(charStr))
					}
				} else if idx == typedLen {
					// Draw premium active block cursor
					cursorStyle := lipgloss.NewStyle().Background(t.Primary).Foreground(t.Bg)
					if m.settings.CursorStyle == "Line" {
						cursorStyle = lipgloss.NewStyle().Foreground(t.Primary).Bold(true)
					} else if m.settings.CursorStyle == "Underline" {
						cursorStyle = cursorStyle.Underline(true)
					}
					line.WriteString(cursorStyle.Render(charStr))
				} else {
					line.WriteString(lipgloss.NewStyle().Foreground(t.Muted).Render(charStr))
				}
			}
			charIndex += len(word)
			lineWidth += len(word)
		}

		if line.Len() > 0 {
			b.WriteString("  " + line.String() + "\n")
		}
		b.WriteString("\n")
	}

	b.WriteString(lipgloss.NewStyle().Foreground(t.Muted).Render("────────────────────────────────────────────────────────────────────────────") + "\n")

	// Modern Block Progress bar
	progressWidth := 74
	progressChars := int((float64(typedLen) / float64(len(m.targetText))) * float64(progressWidth))
	if progressChars > progressWidth {
		progressChars = progressWidth
	}
	if progressChars < 0 {
		progressChars = 0
	}

	progressBar := lipgloss.NewStyle().Foreground(t.Success).Render(strings.Repeat("█", progressChars)) +
		lipgloss.NewStyle().Foreground(t.Muted).Render(strings.Repeat("░", progressWidth-progressChars))
	b.WriteString(" " + progressBar + "\n")

	b.WriteString(lipgloss.NewStyle().Foreground(t.Muted).Render("────────────────────────────────────────────────────────────────────────────") + "\n")
	
	// Actions bar
	b.WriteString("  Esc: Pause  │  Tab / Ctrl+R: Restart  │  Ctrl+N: Skip Text  │  Ctrl+C: Quit\n")

	panelContent := b.String()
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(t.Primary).
		Padding(1, 2).
		Width(78).
		Render(panelContent)
}

// ─── Results Screen Render ───────────────────────────────────────────────────
func (m Model) renderResults() string {
	t := GetTheme(m.settings.Theme)
	var b strings.Builder

	b.WriteString(lipgloss.NewStyle().Foreground(t.Primary).Bold(true).Render(" 🏁 TEST RUN RESULTS ") + "\n")
	b.WriteString(lipgloss.NewStyle().Foreground(t.Muted).Render("────────────────────────────────────────────────────────────────────────────") + "\n\n")

	b.WriteString(fmt.Sprintf("   Words Per Minute (WPM):   %s\n", lipgloss.NewStyle().Foreground(t.Success).Bold(true).Render(fmt.Sprintf("%.0f WPM", m.lastSession.WPM))))
	b.WriteString(fmt.Sprintf("   Raw Speed:                %.0f WPM\n", m.lastSession.RawWPM))
	b.WriteString(fmt.Sprintf("   Keystroke Accuracy:       %.1f%%\n", m.lastSession.Accuracy))
	b.WriteString(fmt.Sprintf("   Typing Errors / Typos:    %d\n", m.lastSession.Errors))
	b.WriteString(fmt.Sprintf("   Backspaces Typed:         %d\n", m.lastSession.Backspaces))
	b.WriteString(fmt.Sprintf("   Session Duration:         %d sec\n\n", m.lastSession.Duration))

	b.WriteString(lipgloss.NewStyle().Foreground(t.Muted).Render("────────────────────────────────────────────────────────────────────────────") + "\n\n")

	// Buttons joined horizontally
	buttonsRow := lipgloss.JoinHorizontal(lipgloss.Top,
		m.renderButton("Retry Run", m.resultsCursor == 0, false),
		"  ",
		m.renderButton("Next Text", m.resultsCursor == 1, false),
		"  ",
		m.renderButton("Error Diagnostics", m.resultsCursor == 2, false),
		"  ",
		m.renderButton("Quit Home", m.resultsCursor == 3, false),
	)
	b.WriteString("  " + buttonsRow + "\n")

	panelContent := b.String()
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(t.Muted).
		Padding(1, 2).
		Width(78).
		Render(panelContent)
}

// ─── Session Analysis Screen Render ───────────────────────────────────────────
func (m Model) renderAnalysis() string {
	t := GetTheme(m.settings.Theme)
	var b strings.Builder

	b.WriteString(lipgloss.NewStyle().Foreground(t.Primary).Bold(true).Render(" 🔍 ERROR DIAGNOSTICS & HEATMAP ") + "\n")
	b.WriteString(lipgloss.NewStyle().Foreground(t.Muted).Render("────────────────────────────────────────────────────────────────────────────") + "\n\n")

	// Aggregated WPMs
	bestWpm := m.lastSession.WPM
	avgWpm := m.lastSession.WPM
	lowWpm := m.lastSession.WPM

	if m.history != nil && len(m.history.Sessions) > 0 {
		lowWpm = 999.0
		totalWPM := 0.0
		for _, s := range m.history.Sessions {
			totalWPM += s.WPM
			if s.WPM > bestWpm {
				bestWpm = s.WPM
			}
			if s.WPM < lowWpm {
				lowWpm = s.WPM
			}
		}
		avgWpm = totalWPM / float64(len(m.history.Sessions))
	}

	errorRate := 0.0
	if m.lastSession.Characters > 0 {
		errorRate = (float64(m.lastSession.Errors) / float64(m.lastSession.Characters)) * 100.0
	}

	b.WriteString("  Speed Profile:\n")
	b.WriteString(fmt.Sprintf("   Peak Speed:     %.0f WPM\n", bestWpm))
	b.WriteString(fmt.Sprintf("   Avg Session:    %.0f WPM\n", avgWpm))
	b.WriteString(fmt.Sprintf("   Low Session:    %.0f WPM\n\n", lowWpm))

	b.WriteString(fmt.Sprintf("  Errors Rate:     %.1f%%\n\n", errorRate))

	b.WriteString("  Troubled Character Keys (Mis-press counts):\n")
	// Sort
	type item struct {
		k string
		v int
	}
	var sorted []item
	for k, v := range m.lastSession.TroubleKeys {
		sorted = append(sorted, item{k, v})
	}
	if len(sorted) > 1 {
		for i := 0; i < len(sorted); i++ {
			for j := i + 1; j < len(sorted); j++ {
				if sorted[j].v > sorted[i].v {
					sorted[i], sorted[j] = sorted[j], sorted[i]
				}
			}
		}
	}

	if len(sorted) > 0 {
		limit := 4
		if len(sorted) < limit {
			limit = len(sorted)
		}
		var output []string
		for i := 0; i < limit; i++ {
			charLabel := sorted[i].k
			if charLabel == " " {
				charLabel = "[Space]"
			}
			output = append(output, fmt.Sprintf("'%s' (%d typos)", charLabel, sorted[i].v))
		}
		b.WriteString("   " + strings.Join(output, "  │  ") + "\n\n")
	} else {
		b.WriteString("   No typos recorded. Perfect run!\n\n")
	}

	b.WriteString(lipgloss.NewStyle().Foreground(t.Muted).Render("────────────────────────────────────────────────────────────────────────────") + "\n\n")

	// Buttons joined horizontally
	buttonsRow := lipgloss.JoinHorizontal(lipgloss.Top,
		m.renderButton("Retry Run", m.resultsCursor == 0, false),
		"  ",
		m.renderButton("Quit Home", m.resultsCursor == 3, false),
	)
	b.WriteString("  " + buttonsRow + "\n")

	panelContent := b.String()
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(t.Muted).
		Padding(1, 2).
		Width(78).
		Render(panelContent)
}

func main() {
	const version = "1.3.0"
	start := time.Now()
	args := os.Args[1:]
	if slices.Contains(args, "--juice-health") {
		fmt.Println("ok v" + version)
		return
	}
	if slices.Contains(args, "--version") || slices.Contains(args, "-v") {
		fmt.Println("typer v" + version)
		return
	}
	if len(args) > 0 && (args[0] == "-help" || args[0] == "--help" || args[0] == "-h" || args[0] == "help") {
		_, _ = helpui.ShowToolHelp(manifest.HelpSpec{
			Title:   "typer — Terminal Typing Speed TUI",
			Tagline: "Offline-first typing game, themes & trouble-key analytics",
			Usage:   "typer [flags]",
			Commands: []manifest.CommandSpec{
				{Name: "start", Usage: "typer", Category: "Play", Summary: "Launch interactive typing speed test dashboard", Examples: []string{"typer"}},
			},
			GlobalFlags: []manifest.FlagSpec{
				{Name: "-help, --help", Description: "Open interactive TUI help"},
				{Name: "--plain", Description: "Plain text output"},
				{Name: "--json", Description: "JSON output"},
				{Name: "--version", Description: "Print version"},
			},
			Shortcuts: []manifest.ShortcutSpec{
				{Key: "←→ / h l / Tab", Action: "Switch controls & tabs"},
				{Key: "↑↓ / j k", Action: "Navigate rows"},
				{Key: "Enter", Action: "Start / Select"},
				{Key: "Esc", Action: "Pause / Back"},
				{Key: "Ctrl+R", Action: "Restart test"},
				{Key: "Ctrl+N", Action: "Next text"},
			},
		}, helpui.Options{
			Plain: slices.Contains(args, "--plain"),
			JSON:  slices.Contains(args, "--json"),
		})
		return
	}
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	_, err := p.Run()
	code := 0
	if err != nil {
		fmt.Printf("Error running premium typer TUI: %v\n", err)
		code = 1
	}
	telemetry.RecordRunBestEffort("typer", "typer", float64(time.Since(start).Microseconds())/1000.0, code, "standalone")
}
