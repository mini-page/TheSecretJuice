package helpui

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/manifest"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/theme"
)

// ModuleEntry pairs a manifest with live runtime status for the Master Help TUI.
type ModuleEntry struct {
	Manifest manifest.ModuleManifest `json:"manifest"`
	Status   string                  `json:"status"` // ACTIVE | OFF | PENDING | BROKEN | EXT-DEP
	BinPath  string                  `json:"bin_path,omitempty"`
}

// Options controls rendering mode and interactive actions.
type Options struct {
	Plain   bool
	JSON    bool
	OnRun   func(cmd string) error
	Master  *MasterContext
}

// MasterContext enables jumping between a tool's help and Master Juice Help.
type MasterContext struct {
	JuiceCommands []manifest.CommandSpec
	Modules       []ModuleEntry
}

// Result reports whether the user picked a command to run upon exiting the help TUI.
type Result struct {
	RunCmd   string
	OpenHelp string
}

// isTTY is implemented per-platform in tty_windows.go / tty_other.go.

// ShowToolHelp renders interactive Bubble Tea help for a single tool (standalone `-help` or `juice-help <name>`).
func ShowToolHelp(spec manifest.HelpSpec, opts Options) (Result, error) {
	if opts.JSON {
		data, err := json.MarshalIndent(spec, "", "  ")
		if err != nil {
			return Result{}, err
		}
		fmt.Println(string(data))
		return Result{}, nil
	}
	if opts.Plain || !isTTY() {
		fmt.Print(RenderToolPlain(spec))
		return Result{}, nil
	}
	m := newToolModel(spec, opts.Master)
	p := tea.NewProgram(m, tea.WithAltScreen())
	final, err := p.Run()
	if err != nil {
		fmt.Print(RenderToolPlain(spec))
		return Result{}, nil
	}
	fm := final.(helpModel)
	return fm.result, nil
}

// ShowMasterHelp renders interactive Master Help for all Juice commands and modules.
func ShowMasterHelp(juiceCmds []manifest.CommandSpec, modules []ModuleEntry, opts Options) (Result, error) {
	if opts.JSON {
		payload := struct {
			Commands []manifest.CommandSpec `json:"commands"`
			Modules  []ModuleEntry          `json:"modules"`
		}{Commands: juiceCmds, Modules: modules}
		data, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			return Result{}, err
		}
		fmt.Println(string(data))
		return Result{}, nil
	}
	if opts.Plain || !isTTY() {
		fmt.Print(RenderMasterPlain(juiceCmds, modules))
		return Result{}, nil
	}
	m := newMasterModel(juiceCmds, modules)
	p := tea.NewProgram(m, tea.WithAltScreen())
	final, err := p.Run()
	if err != nil {
		fmt.Print(RenderMasterPlain(juiceCmds, modules))
		return Result{}, nil
	}
	fm := final.(helpModel)
	return fm.result, nil
}

// RenderToolPlain produces crisp non-interactive help output for pipes and scripts.
func RenderToolPlain(spec manifest.HelpSpec) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%s\n", spec.Title))
	if spec.Tagline != "" {
		sb.WriteString(fmt.Sprintf("  %s\n", spec.Tagline))
	}
	sb.WriteString("\n")
	if spec.Usage != "" {
		sb.WriteString(fmt.Sprintf("USAGE:\n  %s\n\n", spec.Usage))
	}
	if len(spec.Commands) > 0 {
		sb.WriteString("COMMANDS:\n")
		for _, c := range spec.Commands {
			sb.WriteString(fmt.Sprintf("  %-24s %s\n", c.Name, c.Summary))
			if c.Usage != "" && c.Usage != c.Name {
				sb.WriteString(fmt.Sprintf("    usage: %s\n", c.Usage))
			}
			for _, f := range c.Flags {
				sb.WriteString(fmt.Sprintf("      %-20s %s\n", f.Name, f.Description))
			}
		}
		sb.WriteString("\n")
	}
	if len(spec.GlobalFlags) > 0 {
		sb.WriteString("GLOBAL FLAGS:\n")
		for _, f := range spec.GlobalFlags {
			sb.WriteString(fmt.Sprintf("  %-24s %s\n", f.Name, f.Description))
		}
		sb.WriteString("\n")
	}
	if len(spec.Shortcuts) > 0 {
		sb.WriteString("TUI SHORTCUTS:\n")
		for _, sh := range spec.Shortcuts {
			sb.WriteString(fmt.Sprintf("  %-18s %s\n", sh.Key, sh.Action))
		}
		sb.WriteString("\n")
	}
	if len(spec.Notes) > 0 {
		sb.WriteString("NOTES:\n")
		for _, n := range spec.Notes {
			sb.WriteString(fmt.Sprintf("  - %s\n", n))
		}
	}
	return sb.String()
}

// RenderMasterPlain produces clean non-interactive master help.
func RenderMasterPlain(juiceCmds []manifest.CommandSpec, modules []ModuleEntry) string {
	var sb strings.Builder
	sb.WriteString("TheSecretJuice v4 — Native TUI Control Suite\n\n")
	sb.WriteString("CORE COMMANDS:\n")
	for _, c := range juiceCmds {
		sb.WriteString(fmt.Sprintf("  %-28s %s\n", c.Usage, c.Summary))
	}
	sb.WriteString("\nMODULES:\n")
	for _, e := range modules {
		sb.WriteString(fmt.Sprintf("  %-14s [%-7s] %-13s %s\n", e.Manifest.Name, e.Status, e.Manifest.Category, e.Manifest.Description))
	}
	sb.WriteString("\nTIP: Run 'juice-help <module>' or '<module> -help' for interactive tool help.\n")
	return sb.String()
}

type mode int

const (
	modeMaster mode = iota
	modeTool
)

type helpModel struct {
	mode       mode
	styles     theme.Styles
	width      int
	height     int
	filter     textinput.Model
	filtering  bool
	notice     string
	cursor     int
	catIdx     int
	categories []string

	// Tool view state
	spec manifest.HelpSpec

	// Master view state
	master *MasterContext
	result Result
}

func newBaseFilter() textinput.Model {
	ti := textinput.New()
	ti.Placeholder = "filter commands, flags, modules..."
	ti.CharLimit = 80
	return ti
}

func newToolModel(spec manifest.HelpSpec, master *MasterContext) helpModel {
	cats := collectToolCategories(spec.Commands)
	return helpModel{
		mode:       modeTool,
		styles:     theme.DefaultStyles(),
		filter:     newBaseFilter(),
		spec:       spec,
		categories: cats,
		master:     master,
		width:      100,
		height:     30,
	}
}

func newMasterModel(cmds []manifest.CommandSpec, modules []ModuleEntry) helpModel {
	mc := &MasterContext{JuiceCommands: cmds, Modules: modules}
	cats := []string{"All", "Juice Core"}
	seen := map[string]bool{}
	for _, e := range modules {
		c := e.Manifest.Category
		if c != "" && !seen[c] {
			cats = append(cats, c)
			seen[c] = true
		}
	}
	return helpModel{
		mode:       modeMaster,
		styles:     theme.DefaultStyles(),
		filter:     newBaseFilter(),
		master:     mc,
		categories: cats,
		width:      100,
		height:     30,
	}
}

func collectToolCategories(cmds []manifest.CommandSpec) []string {
	cats := []string{"All"}
	seen := map[string]bool{}
	for _, c := range cmds {
		if c.Category != "" && !seen[c.Category] {
			cats = append(cats, c.Category)
			seen[c.Category] = true
		}
	}
	return cats
}

func (m helpModel) Init() tea.Cmd { return nil }

type listRow struct {
	isModule bool
	cmd      manifest.CommandSpec
	mod      ModuleEntry
}

func (m helpModel) filteredRows() []listRow {
	q := strings.ToLower(strings.TrimSpace(m.filter.Value()))
	activeCat := "All"
	if m.catIdx >= 0 && m.catIdx < len(m.categories) {
		activeCat = m.categories[m.catIdx]
	}

	var rows []listRow
	if m.mode == modeTool {
		for _, c := range m.spec.Commands {
			if activeCat != "All" && c.Category != activeCat {
				continue
			}
			if q != "" && !strings.Contains(strings.ToLower(c.Name+" "+c.Summary+" "+c.Usage+" "+c.Details), q) {
				continue
			}
			rows = append(rows, listRow{cmd: c})
		}
		return rows
	}

	if m.master == nil {
		return nil
	}
	if activeCat == "All" || activeCat == "Juice Core" {
		for _, c := range m.master.JuiceCommands {
			if q != "" && !strings.Contains(strings.ToLower(c.Name+" "+c.Usage+" "+c.Summary), q) {
				continue
			}
			rows = append(rows, listRow{cmd: c})
		}
	}
	if activeCat != "Juice Core" {
		for _, e := range m.master.Modules {
			if activeCat != "All" && e.Manifest.Category != activeCat {
				continue
			}
			if q != "" && !strings.Contains(strings.ToLower(e.Manifest.Name+" "+e.Manifest.Description+" "+strings.Join(e.Manifest.Commands, " ")), q) {
				continue
			}
			rows = append(rows, listRow{isModule: true, mod: e})
		}
	}
	return rows
}

func (m helpModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case tea.KeyMsg:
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

		rows := m.filteredRows()
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "esc":
			if m.mode == modeTool && m.master != nil {
				m.mode = modeMaster
				m.categories = []string{"All", "Juice Core"}
				seen := map[string]bool{}
				for _, e := range m.master.Modules {
					if e.Manifest.Category != "" && !seen[e.Manifest.Category] {
						m.categories = append(m.categories, e.Manifest.Category)
						seen[e.Manifest.Category] = true
					}
				}
				m.catIdx = 0
				m.cursor = 0
				m.filter.SetValue("")
				return m, nil
			}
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
			if m.cursor < len(rows)-1 {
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
		case "m":
			if m.mode == modeTool && m.master != nil {
				m.mode = modeMaster
				m.catIdx = 0
				m.cursor = 0
				m.filter.SetValue("")
				m.notice = "Switched to Master Juice Help"
			}
		case "c":
			if len(rows) > 0 && m.cursor < len(rows) {
				r := rows[m.cursor]
				txt := r.cmd.Usage
				if r.isModule {
					txt = r.mod.Manifest.Binary
				}
				if txt == "" {
					txt = r.cmd.Name
				}
				if err := clipboard.WriteAll(txt); err == nil {
					m.notice = "Copied: " + txt
				} else {
					m.notice = "Copy failed (no clipboard)"
				}
			}
		case "enter":
			if len(rows) > 0 && m.cursor < len(rows) {
				r := rows[m.cursor]
				if r.isModule {
					// Open that module's sub-help view right inside the TUI!
					m.spec = r.mod.Manifest.Help
					m.mode = modeTool
					m.categories = collectToolCategories(m.spec.Commands)
					m.catIdx = 0
					m.cursor = 0
					m.filter.SetValue("")
					m.notice = "Opened help for " + r.mod.Manifest.Name
					return m, nil
				}
				if r.cmd.RunnableCmd != "" {
					m.result = Result{RunCmd: r.cmd.RunnableCmd}
					return m, tea.Quit
				}
				m.notice = "No direct auto-run; press 'c' to copy usage"
			}
		}
	}
	return m, nil
}

func (m helpModel) View() string {
	s := m.styles
	w := max(60, m.width)
	h := max(18, m.height)

	// Header
	title := "TheSecretJuice :: Master Help & Command Navigator"
	sub := "Explore all Juice commands and independent module sub-helps"
	if m.mode == modeTool {
		title = m.spec.Title + " :: Interactive Help"
		sub = m.spec.Tagline
	}
	hdr := s.HeaderBar.Width(w).Render(
		s.Title.Render("◆ "+title) + "\n" + s.Muted.Render(sub),
	)

	// Category Tabs
	var tabParts []string
	for i, c := range m.categories {
		if i == m.catIdx {
			tabParts = append(tabParts, s.TabActive.Render(c))
		} else {
			tabParts = append(tabParts, s.Tab.Render(c))
		}
	}
	tabs := strings.Join(tabParts, " ")

	// Filter bar
	filterView := ""
	if m.filtering || m.filter.Value() != "" {
		filterView = "\n" + s.Key.Render(" / ") + m.filter.View()
	}

	// Main split panes
	rows := m.filteredRows()
	if m.cursor >= len(rows) && len(rows) > 0 {
		m.cursor = len(rows) - 1
	}

	bodyH := max(8, h-9)
	leftW := max(28, int(float64(w)*0.42))
	rightW := max(28, w-leftW-4)

	var leftLines []string
	if len(rows) == 0 {
		leftLines = append(leftLines, s.Muted.Render("  No matching commands or modules."))
	} else {
		start := 0
		maxItems := bodyH - 2
		if m.cursor >= maxItems {
			start = m.cursor - maxItems + 1
		}
		end := min(len(rows), start+maxItems)
		for i := start; i < end; i++ {
			r := rows[i]
			var line string
			if r.isModule {
				badge := s.StatusBadge(r.mod.Status)
				label := theme.PadRight(r.mod.Manifest.Name, max(10, leftW-18))
				line = fmt.Sprintf(" %s %s", label, badge)
			} else {
				icon := "›"
				if r.cmd.Risk == "dangerous" {
					icon = "!"
				} else if r.cmd.Risk == "warning" {
					icon = "△"
				}
				line = fmt.Sprintf(" %s %s", icon, theme.PadRight(r.cmd.Name, max(10, leftW-7)))
			}
			if i == m.cursor {
				leftLines = append(leftLines, s.Selected.Width(leftW-2).Render(line))
			} else {
				leftLines = append(leftLines, s.Text.Render(line))
			}
		}
	}
	leftPane := s.PanelAct.Width(leftW).Height(bodyH).Render(
		s.SectionHdr.Render("Commands & Modules") + "\n" + strings.Join(leftLines, "\n"),
	)

	// Right detail pane
	var detail string
	if len(rows) == 0 {
		detail = s.Muted.Render("Try clearing your search filter with '/'.")
	} else {
		detail = m.renderDetail(rows[m.cursor], rightW-4)
	}
	rightPane := s.Panel.Width(rightW).Height(bodyH).Render(detail)

	body := lipgloss.JoinHorizontal(lipgloss.Top, leftPane, " ", rightPane)

	// Notice / shortcuts footer
	hints := []string{
		"↑↓/jk", "navigate",
		"←→/Tab", "category",
		"/", "search",
		"c", "copy",
		"Enter", "inspect/run",
	}
	if m.mode == modeTool && m.master != nil {
		hints = append(hints, "Esc/m", "master help")
	}
	hints = append(hints, "q", "quit")

	statusLine := ""
	if m.notice != "" {
		statusLine = s.Subtitle.Render("  ✓ "+m.notice) + "\n"
	}
	footer := statusLine + s.FooterBar.Width(w).Render(s.RenderKeyHints(hints...))

	return hdr + "\n" + tabs + filterView + "\n" + body + "\n" + footer
}

func (m helpModel) renderDetail(r listRow, w int) string {
	s := m.styles
	var parts []string

	if r.isModule {
		mm := r.mod.Manifest
		parts = append(parts, s.Title.Render(mm.Name)+"  "+s.StatusBadge(r.mod.Status))
		parts = append(parts, s.Muted.Render(mm.Category+"  •  v"+mm.Version))
		parts = append(parts, "")
		parts = append(parts, s.Text.Width(w).Render(mm.Description))
		parts = append(parts, "")
		parts = append(parts, s.SectionHdr.Render("Commands"))
		parts = append(parts, s.Key.Render(strings.Join(mm.Commands, ", ")))
		if len(mm.Aliases) > 0 {
			parts = append(parts, "")
			parts = append(parts, s.SectionHdr.Render("Aliases"))
			parts = append(parts, s.Text.Render(strings.Join(mm.Aliases, ", ")))
		}
		if len(mm.ExternalDeps) > 0 {
			parts = append(parts, "")
			parts = append(parts, s.SectionHdr.Render("External Dependencies"))
			parts = append(parts, s.Muted.Render(strings.Join(mm.ExternalDeps, ", ")))
		}
		if r.mod.BinPath != "" {
			parts = append(parts, "")
			parts = append(parts, s.Muted.Render("Binary: "+r.mod.BinPath))
		}
		parts = append(parts, "")
		parts = append(parts, s.Subtitle.Render("Press Enter to open full '"+mm.Name+"' interactive help."))
		return strings.Join(parts, "\n")
	}

	c := r.cmd
	titleLine := s.Title.Render(c.Name)
	if c.Risk != "" && c.Risk != "safe" {
		titleLine += "  " + s.StatusBadge(c.Risk)
	}
	parts = append(parts, titleLine)
	if c.Usage != "" {
		parts = append(parts, s.Key.Render("Usage: ")+s.Text.Render(c.Usage))
	}
	parts = append(parts, "")
	parts = append(parts, s.Text.Width(w).Render(c.Summary))
	if c.Details != "" {
		parts = append(parts, "")
		parts = append(parts, s.Muted.Width(w).Render(c.Details))
	}
	if len(c.Flags) > 0 {
		parts = append(parts, "")
		parts = append(parts, s.SectionHdr.Render("Flags"))
		for _, f := range c.Flags {
			def := ""
			if f.Default != "" {
				def = " (default: " + f.Default + ")"
			}
			parts = append(parts, fmt.Sprintf("  %s  %s",
				s.Key.Render(theme.PadRight(f.Name, 18)),
				s.Muted.Render(f.Description+def),
			))
		}
	}
	if len(c.Examples) > 0 {
		parts = append(parts, "")
		parts = append(parts, s.SectionHdr.Render("Examples"))
		for _, ex := range c.Examples {
			parts = append(parts, "  "+s.Subtitle.Render("$ "+ex))
		}
	}
	if m.mode == modeTool && len(m.spec.Shortcuts) > 0 {
		parts = append(parts, "")
		parts = append(parts, s.SectionHdr.Render("TUI Shortcuts"))
		for _, sh := range m.spec.Shortcuts {
			parts = append(parts, fmt.Sprintf("  %s  %s",
				s.Key.Render(theme.PadRight(sh.Key, 14)),
				s.Muted.Render(sh.Action),
			))
		}
	}
	return strings.Join(parts, "\n")
}
