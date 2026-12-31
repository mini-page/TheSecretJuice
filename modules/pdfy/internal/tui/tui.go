package tui

import (
	"fmt"
	"strings"

	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mini-page/TheSecretJuice/modules/pdfy/internal/scanner"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/charts"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/theme"
)

var reportTabs = []string{"Summary", "Findings", "IOCs", "Structure"}
var sevFilters = []string{"ALL", "CRITICAL", "HIGH", "MEDIUM", "LOW", "INFO"}

type model struct {
	styles   theme.Styles
	report   scanner.ScanReport
	batch    *scanner.BatchReport
	tab      int
	sevIdx   int
	cursor   int
	width    int
	height   int
	notice   string
}

// RunSingle launches the interactive structured report TUI for a single file.
func RunSingle(rep scanner.ScanReport) error {
	m := model{
		styles: theme.DefaultStyles(),
		report: rep,
		width:  106,
		height: 32,
	}
	_, err := tea.NewProgram(m, tea.WithAltScreen()).Run()
	return err
}

// RunBatch launches an interactive browser for a directory scan result.
func RunBatch(batch scanner.BatchReport) error {
	m := model{
		styles: theme.DefaultStyles(),
		batch:  &batch,
		width:  106,
		height: 32,
	}
	if len(batch.Reports) > 0 {
		m.report = batch.Reports[0]
	}
	_, err := tea.NewProgram(m, tea.WithAltScreen()).Run()
	return err
}

func (m model) Init() tea.Cmd { return nil }

func (m model) filteredFindings() []scanner.Finding {
	f := sevFilters[m.sevIdx]
	if f == "ALL" {
		return m.report.Findings
	}
	var out []scanner.Finding
	for _, item := range m.report.Findings {
		if string(item.Severity) == f {
			out = append(out, item)
		}
	}
	return out
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "esc":
			if m.batch != nil && m.tab > 0 {
				m.tab = 0
				m.cursor = 0
				return m, nil
			}
			return m, tea.Quit
		case "tab", "right", "l":
			m.tab = (m.tab + 1) % len(reportTabs)
			m.cursor = 0
		case "shift+tab", "left", "h":
			m.tab = (m.tab - 1 + len(reportTabs)) % len(reportTabs)
			m.cursor = 0
		case "1", "2", "3", "4":
			m.tab = int(msg.String()[0] - '1')
			m.cursor = 0
		case "f":
			m.sevIdx = (m.sevIdx + 1) % len(sevFilters)
			m.cursor = 0
			m.notice = "Filter: " + sevFilters[m.sevIdx]
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			m.cursor++
		case "c":
			txt := m.report.Hashes.SHA256
			if m.tab == 1 {
				ff := m.filteredFindings()
				if len(ff) > 0 && m.cursor < len(ff) {
					txt = ff[m.cursor].RuleID + ": " + ff[m.cursor].Title + " | " + ff[m.cursor].Evidence
				}
			}
			if err := clipboard.WriteAll(txt); err == nil {
				m.notice = "Copied to clipboard"
			}
		case "e":
			if out, err := scanner.ExportReport(m.report, "md"); err == nil {
				m.notice = "Exported: " + out
			} else {
				m.notice = "Export error: " + err.Error()
			}
		case "enter":
			if m.batch != nil && m.tab == 0 && len(m.batch.Reports) > 0 && m.cursor < len(m.batch.Reports) {
				m.report = m.batch.Reports[m.cursor]
				m.tab = 1
				m.cursor = 0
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
		s.Title.Render("◆ PDFy v2 Threat Analyzer") + "  " + s.StatusBadge(m.report.Verdict) +
			s.Muted.Render(fmt.Sprintf("   %s  •  %d/100  •  %.2fms", m.report.FileName, m.report.Score, m.report.DurationMs)),
	)

	var tabs []string
	for i, name := range reportTabs {
		lbl := fmt.Sprintf("%d %s", i+1, name)
		if i == m.tab {
			tabs = append(tabs, s.TabActive.Render(lbl))
		} else {
			tabs = append(tabs, s.Tab.Render(lbl))
		}
	}

	bodyH := max(10, h-7)
	var body string
	switch m.tab {
	case 0:
		if m.batch != nil {
			body = m.viewBatch(w, bodyH)
		} else {
			body = m.viewSummary(w, bodyH)
		}
	case 1:
		body = m.viewFindings(w, bodyH)
	case 2:
		body = m.viewIOCs(w, bodyH)
	case 3:
		body = m.viewStructure(w, bodyH)
	}

	notice := ""
	if m.notice != "" {
		notice = s.Subtitle.Render("  ✓ "+m.notice) + "\n"
	}
	footer := notice + s.FooterBar.Width(w).Render(s.RenderKeyHints(
		"1-4/Tab", "views",
		"↑↓/jk", "navigate",
		"f", "severity filter",
		"c", "copy",
		"e", "export md",
		"q", "quit",
	))
	return hdr + "\n" + strings.Join(tabs, " ") + "\n" + body + "\n" + footer
}

func (m model) viewSummary(w, h int) string {
	s := m.styles
	r := m.report
	scoreColor := s.Palette.Success
	if r.Score >= 75 {
		scoreColor = s.Palette.Danger
	} else if r.Score >= 25 {
		scoreColor = s.Palette.Warning
	}

	var lines []string
	lines = append(lines, s.SectionHdr.Render("Verdict & Risk Score"))
	lines = append(lines, fmt.Sprintf("  %s   %s  %d/100 (confidence: %s)",
		s.StatusBadge(r.Verdict),
		charts.ProgressBar(float64(r.Score), 100, 28, scoreColor),
		r.Score, r.Confidence,
	))
	lines = append(lines, "")
	lines = append(lines, s.SectionHdr.Render("File Identity"))
	mismatchTxt := "no"
	if r.TypeMismatch {
		mismatchTxt = "YES — SPOOFING ALERT!"
	}
	lines = append(lines, fmt.Sprintf("  Name       : %s", r.FileName))
	lines = append(lines, fmt.Sprintf("  Detected   : %s (%s)  |  Declared: %s  |  Mismatch: %s", r.DetectedType, r.TypeCategory, r.DeclaredExt, mismatchTxt))
	lines = append(lines, fmt.Sprintf("  Size       : %d bytes  |  Entropy: %.2f / 8.00  |  %s", r.FileSize, r.Entropy, charts.ProgressBar(r.Entropy, 8, 16, s.Palette.Secondary)))
	lines = append(lines, fmt.Sprintf("  SHA-256    : %s", r.Hashes.SHA256))
	lines = append(lines, fmt.Sprintf("  SHA-1      : %s", r.Hashes.SHA1))
	lines = append(lines, fmt.Sprintf("  MD5        : %s", r.Hashes.MD5))
	lines = append(lines, "")

	crit, high, med, low := 0, 0, 0, 0
	for _, f := range r.Findings {
		switch f.Severity {
		case scanner.SevCritical:
			crit++
		case scanner.SevHigh:
			high++
		case scanner.SevMedium:
			med++
		case scanner.SevLow:
			low++
		}
	}
	lines = append(lines, s.SectionHdr.Render("Findings Breakdown"))
	lines = append(lines, charts.HBarChart([]charts.BarItem{
		{Label: "CRITICAL", Value: float64(crit), Color: s.Palette.Danger},
		{Label: "HIGH", Value: float64(high), Color: s.Palette.Danger},
		{Label: "MEDIUM", Value: float64(med), Color: s.Palette.Warning},
		{Label: "LOW", Value: float64(low), Color: s.Palette.Info},
	}, 10, 22))
	if len(r.Metadata) > 0 {
		lines = append(lines, "")
		lines = append(lines, s.SectionHdr.Render("Document Metadata"))
		for k, v := range r.Metadata {
			lines = append(lines, fmt.Sprintf("  %-12s: %s", k, v))
		}
	}
	return s.PanelAct.Width(w - 2).Height(h).Render(strings.Join(lines, "\n"))
}

func (m model) viewBatch(w, h int) string {
	s := m.styles
	b := m.batch
	var lines []string
	lines = append(lines, s.SectionHdr.Render(fmt.Sprintf("Directory Scan Summary — %s (%d files in %.1fms)", b.TargetDir, b.TotalFiles, b.DurationMs)))
	lines = append(lines, fmt.Sprintf("  CLEAN: %d   LOW: %d   SUSPICIOUS: %d   HIGH: %d   MALICIOUS: %d   ERRORS: %d", b.Clean, b.LowRisk, b.Suspicious, b.HighRisk, b.Malicious, b.Errors))
	lines = append(lines, s.Muted.Render("  "+strings.Repeat("─", max(40, w-8))))
	if m.cursor >= len(b.Reports) && len(b.Reports) > 0 {
		m.cursor = len(b.Reports) - 1
	}
	limit := min(len(b.Reports), max(5, h-6))
	for i := 0; i < limit; i++ {
		r := b.Reports[i]
		row := fmt.Sprintf("  %-11s %3d/100  %-12s  %-28s  %d findings", r.Verdict, r.Score, r.DetectedType, theme.PadRight(r.FileName, 28), len(r.Findings))
		if i == m.cursor {
			lines = append(lines, s.Selected.Width(w-4).Render(row))
		} else {
			lines = append(lines, s.Text.Render(row))
		}
	}
	lines = append(lines, "", s.Muted.Render("  Press Enter on a file to inspect its findings, IOCs & structure."))
	return s.PanelAct.Width(w - 2).Height(h).Render(strings.Join(lines, "\n"))
}

func (m model) viewFindings(w, h int) string {
	s := m.styles
	ff := m.filteredFindings()
	if len(ff) == 0 {
		return s.Panel.Width(w - 2).Height(h).Render(s.Subtitle.Render("  No findings matching filter: " + sevFilters[m.sevIdx]))
	}
	if m.cursor >= len(ff) {
		m.cursor = len(ff) - 1
	}
	leftW := max(30, int(float64(w)*0.45))
	rightW := max(28, w-leftW-4)
	var list []string
	list = append(list, s.SectionHdr.Render("Findings ["+sevFilters[m.sevIdx]+"]"))
	for i, f := range ff {
		row := fmt.Sprintf(" %-8s %s", f.Severity, theme.PadRight(f.Title, max(12, leftW-13)))
		if i == m.cursor {
			list = append(list, s.Selected.Width(leftW-2).Render(row))
		} else {
			list = append(list, s.Text.Render(row))
		}
	}
	cur := ff[m.cursor]
	detail := strings.Join([]string{
		s.StatusBadge(string(cur.Severity)) + "  " + s.Title.Render(cur.RuleID),
		s.Bold.Render(cur.Title),
		s.Muted.Render("Category: " + cur.Category + "  •  Location: " + cur.Location),
		"",
		s.SectionHdr.Render("Evidence"),
		s.Key.Width(rightW - 4).Render(cur.Evidence),
		"",
		s.SectionHdr.Render("Why it matters"),
		s.Text.Width(rightW - 4).Render(cur.Explanation),
		"",
		s.SectionHdr.Render("Recommended action"),
		s.Subtitle.Width(rightW - 4).Render(cur.Recommendation),
	}, "\n")
	return lipgloss.JoinHorizontal(lipgloss.Top,
		s.PanelAct.Width(leftW).Height(h).Render(strings.Join(list, "\n")),
		" ",
		s.Panel.Width(rightW).Height(h).Render(detail),
	)
}

func (m model) viewIOCs(w, h int) string {
	s := m.styles
	i := m.report.IOCs
	var lines []string
	add := func(title string, items []string) {
		lines = append(lines, s.SectionHdr.Render(fmt.Sprintf("%s (%d)", title, len(items))))
		if len(items) == 0 {
			lines = append(lines, s.Muted.Render("  none"))
		} else {
			for _, it := range items {
				lines = append(lines, "  • "+s.Key.Render(it))
			}
		}
		lines = append(lines, "")
	}
	add("URLs", i.URLs)
	add("Domains", i.Domains)
	add("IP Addresses", i.IPs)
	add("Emails", i.Emails)
	add("LOLBins", i.LOLBins)
	add("Windows Paths", i.Paths)
	return s.Panel.Width(w - 2).Height(h).Render(strings.Join(lines, "\n"))
}

func (m model) viewStructure(w, h int) string {
	s := m.styles
	var lines []string
	lines = append(lines, s.SectionHdr.Render(fmt.Sprintf("Internal Structure (%d items)", len(m.report.Structure))))
	if len(m.report.Structure) == 0 {
		lines = append(lines, s.Muted.Render("  (flat file — no nested streams/archives/PE sections)"))
	}
	for i, n := range m.report.Structure {
		if i >= h-4 {
			lines = append(lines, s.Muted.Render(fmt.Sprintf("  ... and %d more", len(m.report.Structure)-i)))
			break
		}
		flag := ""
		if n.Flag != "" {
			flag = "  " + s.StatusBadge(n.Flag)
		}
		ent := ""
		if n.Entropy > 0 {
			ent = fmt.Sprintf("  ent=%.2f", n.Entropy)
		}
		lines = append(lines, fmt.Sprintf("  %-42s %-10s %8dB%s%s", theme.PadRight(n.Path, 42), theme.PadRight(n.Kind, 10), n.Size, ent, flag))
	}
	return s.Panel.Width(w - 2).Height(h).Render(strings.Join(lines, "\n"))
}
