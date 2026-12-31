package main

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/charts"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/state"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/sysmetrics"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/telemetry"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/theme"
)

var dashTabs = []string{"Overview", "Modules", "Timings & Graphs", "Doctor & Pending", "Logs & Scans"}

type dashAction struct {
	RunModule string
	OpenHelp  string
}

type dashTickMsg time.Time

type dashModel struct {
	styles   theme.Styles
	width    int
	height   int
	tab      int
	cursor   int
	repoRoot string
	cfg      *state.Config
	tel      *telemetry.Store

	// Live data
	modules    []moduleRuntime
	snap       sysmetrics.Snapshot
	stats      map[string]telemetry.ModuleStat
	allSamples []float64
	daily      []telemetry.DailyBucket
	boots      []telemetry.BootSample
	runs       []telemetry.RunRecord
	scans      []telemetry.ScanRecord
	deps       map[string]bool

	// Command palette overlay
	paletteOpen  bool
	paletteInput textinput.Model
	paletteCur   int

	notice string
	action dashAction
}

func newDashModel(repoRoot string, cfg *state.Config, tel *telemetry.Store) dashModel {
	pi := textinput.New()
	pi.Placeholder = "type module or command to run..."
	pi.CharLimit = 64
	m := dashModel{
		styles:       theme.DefaultStyles(),
		width:        110,
		height:       34,
		repoRoot:     repoRoot,
		cfg:          cfg,
		tel:          tel,
		paletteInput: pi,
	}
	m.refresh()
	return m
}

func (m *dashModel) refresh() {
	m.modules = resolveModulesAndRuntime(m.repoRoot, m.cfg, m.tel)
	m.snap = sysmetrics.Collect()
	if m.tel != nil {
		m.stats, m.allSamples, _ = m.tel.ModuleStats(30)
		m.daily, _ = m.tel.DailyActivity(14)
		m.boots, _ = m.tel.RecentBoots(20)
		m.runs, _ = m.tel.RecentRuns(35, "")
		m.scans, _ = m.tel.RecentScans(20)
	}
	m.deps = map[string]bool{}
	for _, dep := range []string{"git", "eza", "fzf", "zoxide", "bat", "rg", "yt-dlp", "go", "robocopy", "cipher"} {
		_, err := exec.LookPath(dep)
		m.deps[dep] = err == nil
	}
}

func dashTick() tea.Cmd {
	return tea.Tick(5*time.Second, func(t time.Time) tea.Msg { return dashTickMsg(t) })
}

func (m dashModel) Init() tea.Cmd { return dashTick() }

func (m dashModel) paletteMatches() []moduleRuntime {
	q := strings.ToLower(strings.TrimSpace(m.paletteInput.Value()))
	var out []moduleRuntime
	for _, rt := range m.modules {
		if q == "" || strings.Contains(strings.ToLower(rt.Manifest.Name+" "+rt.Manifest.Description+" "+strings.Join(rt.Manifest.Commands, " ")), q) {
			out = append(out, rt)
		}
	}
	return out
}

func (m dashModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case dashTickMsg:
		m.snap = sysmetrics.Collect()
		return m, dashTick()
	case tea.KeyMsg:
		if m.paletteOpen {
			matches := m.paletteMatches()
			switch msg.String() {
			case "esc":
				m.paletteOpen = false
				m.paletteInput.Blur()
				return m, nil
			case "up", "ctrl+p":
				if m.paletteCur > 0 {
					m.paletteCur--
				}
				return m, nil
			case "down", "ctrl+n":
				if m.paletteCur < len(matches)-1 {
					m.paletteCur++
				}
				return m, nil
			case "enter":
				if len(matches) > 0 && m.paletteCur < len(matches) {
					picked := matches[m.paletteCur]
					m.action = dashAction{RunModule: picked.Manifest.Name}
					return m, tea.Quit
				}
				m.paletteOpen = false
				return m, nil
			default:
				var cmd tea.Cmd
				m.paletteInput, cmd = m.paletteInput.Update(msg)
				m.paletteCur = 0
				return m, cmd
			}
		}

		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "/", "ctrl+k":
			m.paletteOpen = true
			m.paletteInput.SetValue("")
			m.paletteInput.Focus()
			m.paletteCur = 0
			return m, textinput.Blink
		case "tab", "right", "l":
			m.tab = (m.tab + 1) % len(dashTabs)
			m.cursor = 0
		case "shift+tab", "left", "h":
			m.tab = (m.tab - 1 + len(dashTabs)) % len(dashTabs)
			m.cursor = 0
		case "1", "2", "3", "4", "5":
			m.tab = int(msg.String()[0] - '1')
			m.cursor = 0
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.tab == 1 && m.cursor < len(m.modules)-1 {
				m.cursor++
			}
		case "R":
			m.refresh()
			m.notice = "Refreshed telemetry & system metrics"
		case "e":
			if m.tab == 1 && m.cursor < len(m.modules) {
				name := m.modules[m.cursor].Manifest.Name
				m.cfg.SetEnabled(name, true)
				_ = m.cfg.Save()
				m.refresh()
				_, _ = writeShellCache(m.repoRoot, m.cfg, m.modules)
				m.notice = "Enabled module: " + name
			}
		case "d":
			if m.tab == 1 && m.cursor < len(m.modules) {
				name := m.modules[m.cursor].Manifest.Name
				m.cfg.SetEnabled(name, false)
				_ = m.cfg.Save()
				m.refresh()
				_, _ = writeShellCache(m.repoRoot, m.cfg, m.modules)
				m.notice = "Disabled module: " + name
			}
		case "i", "u":
			if m.tab == 1 && m.cursor < len(m.modules) {
				rt := m.modules[m.cursor]
				deploy := resolveDeployBinDir(m.repoRoot)
				bin, dur, err := buildModule(rt.Manifest, m.repoRoot, deploy)
				if err != nil {
					msg := strings.Split(strings.TrimSpace(err.Error()), "\n")[0]
					verb := "Build"
					if rt.Manifest.Dir == "" {
						verb = "Download"
					}
					m.notice = fmt.Sprintf("%s failed (%s): %s", verb, rt.Manifest.Name, msg)
				} else {
					m.cfg.RegisterBin(rt.Manifest.Name, bin)
					_ = m.cfg.Save()
					if m.tel != nil {
						_ = m.tel.RecordHealth(checkModuleHealth(rt.Manifest, bin))
					}
					m.refresh()
					verb := "Built"
					if rt.Manifest.Dir == "" {
						verb = "Downloaded"
					}
					m.notice = fmt.Sprintf("%s %s in %s", verb, rt.Manifest.Name, theme.HumanDuration(float64(dur.Milliseconds())))
				}
			}
		case "t":
			if m.tab == 1 && m.cursor < len(m.modules) {
				rt := m.modules[m.cursor]
				hr := checkModuleHealth(rt.Manifest, rt.BinPath)
				if m.tel != nil {
					_ = m.tel.RecordHealth(hr)
				}
				m.refresh()
				m.notice = fmt.Sprintf("Health %s: %s (%s)", rt.Manifest.Name, strings.ToUpper(hr.Status), hr.Message)
			}
		case "H":
			if m.tab == 1 && m.cursor < len(m.modules) {
				m.action = dashAction{OpenHelp: m.modules[m.cursor].Manifest.Name}
				return m, tea.Quit
			}
			m.action = dashAction{OpenHelp: ""}
			return m, tea.Quit
		case "enter":
			if m.tab == 1 && m.cursor < len(m.modules) {
				m.action = dashAction{RunModule: m.modules[m.cursor].Manifest.Name}
				return m, tea.Quit
			}
		}
	}
	return m, nil
}

func (m dashModel) View() string {
	s := m.styles
	w := max(72, m.width)
	h := max(22, m.height)

	active, off, pending, broken := 0, 0, 0, 0
	for _, rt := range m.modules {
		switch rt.Status {
		case "ACTIVE":
			active++
		case "OFF":
			off++
		case "PENDING":
			pending++
		case "BROKEN":
			broken++
		}
	}

	hdrLeft := s.Title.Render("◆ TheSecretJuice v4") + s.Muted.Render("  •  Native TUI Control Center (Zero Web)")
	hdrRight := s.Muted.Render(fmt.Sprintf("%s/%s  %d CPU  up %s", m.snap.OS, m.snap.Arch, m.snap.CPUs, formatUptime(m.snap.Uptime)))
	gap := max(1, w-lipgloss.Width(hdrLeft)-lipgloss.Width(hdrRight)-4)
	header := s.HeaderBar.Width(w).Render(hdrLeft + strings.Repeat(" ", gap) + hdrRight)

	var tabParts []string
	for i, name := range dashTabs {
		lbl := fmt.Sprintf("%d %s", i+1, name)
		if i == m.tab {
			tabParts = append(tabParts, s.TabActive.Render(lbl))
		} else {
			tabParts = append(tabParts, s.Tab.Render(lbl))
		}
	}
	tabs := strings.Join(tabParts, " ")

	bodyH := max(12, h-7)
	var content string
	if m.paletteOpen {
		content = m.viewPalette(w, bodyH)
	} else {
		switch m.tab {
		case 0:
			content = m.viewOverview(w, bodyH, active, off, pending, broken)
		case 1:
			content = m.viewModules(w, bodyH)
		case 2:
			content = m.viewTimings(w, bodyH)
		case 3:
			content = m.viewDoctor(w, bodyH)
		case 4:
			content = m.viewLogs(w, bodyH)
		}
	}

	notice := ""
	if m.notice != "" {
		notice = s.Subtitle.Render("  ✓ "+m.notice) + "\n"
	}
	hints := []string{"1-5/Tab", "tabs", "↑↓/jk", "move", "/", "palette", "R", "refresh"}
	if m.tab == 1 {
		hints = append(hints, "Enter", "run", "e/d", "on/off", "i", "build", "t", "check", "H", "help")
	}
	hints = append(hints, "q", "quit")
	footer := notice + s.FooterBar.Width(w).Render(s.RenderKeyHints(hints...))

	return header + "\n" + tabs + "\n" + content + "\n" + footer
}

func (m dashModel) viewOverview(w, h, active, off, pending, broken int) string {
	s := m.styles
	cardW := max(16, (w-6)/4)
	mkCard := func(label string, val int, col lipgloss.Color) string {
		num := lipgloss.NewStyle().Bold(true).Foreground(col).Render(fmt.Sprintf("%d", val))
		return s.Panel.Width(cardW).Render(s.Muted.Render(label) + "\n" + num)
	}
	cards := lipgloss.JoinHorizontal(lipgloss.Top,
		mkCard("ACTIVE", active, s.Palette.Success), " ",
		mkCard("DISABLED", off, s.Palette.Muted), " ",
		mkCard("PENDING", pending, s.Palette.Warning), " ",
		mkCard("BROKEN", broken, s.Palette.Danger),
	)

	halfW := max(32, (w-4)/2)
	// Left column: System meters + 14-day activity graph
	var sysLines []string
	sysLines = append(sysLines, s.SectionHdr.Render("Native Host Telemetry (<5ms, zero PowerShell)"))
	sysLines = append(sysLines, charts.Meter("RAM", m.snap.MemUsedPct, 6, max(10, halfW-22))+s.Muted.Render(fmt.Sprintf("  %.1f/%.1fG", m.snap.MemUsedGB, m.snap.MemTotalGB)))
	for _, d := range m.snap.Disks {
		sysLines = append(sysLines, charts.Meter(d.Path, d.UsedPct, 6, max(10, halfW-22))+s.Muted.Render(fmt.Sprintf("  %.0fG free", d.FreeGB)))
	}
	if len(m.snap.Interfaces) > 0 {
		sysLines = append(sysLines, s.Muted.Render(fmt.Sprintf("Net: %d active iface(s) • %s", len(m.snap.Interfaces), m.snap.Interfaces[0].Name)))
	}

	var dayLabels []string
	var dayVals []float64
	for _, b := range m.daily {
		dayLabels = append(dayLabels, b.Label)
		dayVals = append(dayVals, float64(b.Count))
	}
	actBox := s.Panel.Width(halfW).Render(
		strings.Join(sysLines, "\n") + "\n\n" +
			s.SectionHdr.Render("14-Day Command Activity") + "\n" +
			charts.VBarChart(dayLabels, dayVals, 5, s.Palette.Secondary),
	)

	// Right column: Boot sparkline + Recent runs
	var bootVals []float64
	for i := len(m.boots) - 1; i >= 0; i-- {
		bootVals = append(bootVals, m.boots[i].TotalMs)
	}
	bootSummary := "No boot samples yet (run 'jprofile bench')"
	if len(m.boots) > 0 {
		bootSummary = fmt.Sprintf("Latest boot: %s  (%s)", theme.HumanDuration(m.boots[0].TotalMs), m.boots[0].Shell)
	}
	var runLines []string
	runLines = append(runLines, s.SectionHdr.Render("Boot Timing Trend"))
	runLines = append(runLines, "  "+charts.Sparkline(bootVals, max(16, halfW-8), s.Palette.Primary))
	runLines = append(runLines, "  "+s.Muted.Render(bootSummary))
	runLines = append(runLines, "")
	runLines = append(runLines, s.SectionHdr.Render("Recent Executions"))
	limit := min(8, len(m.runs))
	if limit == 0 {
		runLines = append(runLines, s.Muted.Render("  (no runs recorded yet — try 'juice run mean <word>')"))
	}
	for i := 0; i < limit; i++ {
		r := m.runs[i]
		mark := s.Subtitle.Render("●")
		if r.ExitCode != 0 {
			mark = lipgloss.NewStyle().Foreground(s.Palette.Danger).Render("●")
		}
		runLines = append(runLines, fmt.Sprintf("  %s %s %s",
			mark,
			theme.PadRight(r.Command, max(12, halfW-18)),
			s.Muted.Render(theme.HumanDuration(r.DurationMs)),
		))
	}
	rightBox := s.Panel.Width(halfW).Height(max(12, h-6)).Render(strings.Join(runLines, "\n"))

	return cards + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, actBox, " ", rightBox)
}

func (m dashModel) viewModules(w, h int) string {
	s := m.styles
	var lines []string
	hdr := fmt.Sprintf("  %-13s %-9s %-13s %-8s %-7s %-8s %s", "MODULE", "STATE", "CATEGORY", "VER", "RUNS", "AVG", "DESCRIPTION")
	lines = append(lines, s.Muted.Render(hdr))
	lines = append(lines, s.Muted.Render("  "+strings.Repeat("─", max(40, w-8))))

	maxRows := max(6, h-6)
	start := 0
	if m.cursor >= maxRows {
		start = m.cursor - maxRows + 1
	}
	end := min(len(m.modules), start+maxRows)
	for i := start; i < end; i++ {
		rt := m.modules[i]
		avg := "-"
		if rt.Stat.Runs > 0 {
			avg = theme.HumanDuration(rt.Stat.AvgMs)
		}
		row := fmt.Sprintf("  %-13s %-9s %-13s %-8s %-7d %-8s %s",
			theme.PadRight(rt.Manifest.Name, 13),
			theme.PadRight(rt.Status, 9),
			theme.PadRight(rt.Manifest.Category, 13),
			theme.PadRight(rt.Manifest.Version, 8),
			rt.Stat.Runs,
			avg,
			theme.PadRight(rt.Manifest.Description, max(12, w-70)),
		)
		if i == m.cursor {
			lines = append(lines, s.Selected.Width(w-4).Render(row))
		} else {
			col := s.Text
			if rt.Status == "OFF" {
				col = s.Muted
			}
			lines = append(lines, col.Render(row))
		}
	}
	return s.PanelAct.Width(w - 2).Height(h).Render(strings.Join(lines, "\n"))
}

func (m dashModel) viewTimings(w, h int) string {
	s := m.styles
	halfW := max(32, (w-4)/2)
	var avgItems, cntItems []charts.BarItem
	for _, rt := range m.modules {
		st, ok := m.stats[rt.Manifest.Name]
		if !ok || st.Runs == 0 {
			continue
		}
		col := s.Palette.Secondary
		if st.AvgMs > 500 {
			col = s.Palette.Warning
		}
		if st.AvgMs > 2000 {
			col = s.Palette.Danger
		}
		avgItems = append(avgItems, charts.BarItem{
			Label: rt.Manifest.Name,
			Value: st.AvgMs,
			Text:  fmt.Sprintf("%s (p95 %s)", theme.HumanDuration(st.AvgMs), theme.HumanDuration(st.P95Ms)),
			Color: col,
		})
		cntItems = append(cntItems, charts.BarItem{
			Label: rt.Manifest.Name,
			Value: float64(st.Runs),
			Text:  fmt.Sprintf("%d runs (%d err)", st.Runs, st.Errors),
			Color: s.Palette.Accent,
		})
	}

	left := s.Panel.Width(halfW).Height(h).Render(
		s.SectionHdr.Render("Avg & P95 Latency by Module (30d)") + "\n" +
			charts.HBarChart(avgItems, 12, max(10, halfW-34)) + "\n\n" +
			s.SectionHdr.Render("Latency Distribution Histogram") + "\n" +
			charts.Histogram(m.allSamples, 6, max(10, halfW-28), "ms"),
	)
	right := s.Panel.Width(halfW).Height(h).Render(
		s.SectionHdr.Render("Invocations & Errors (30d)") + "\n" +
			charts.HBarChart(cntItems, 12, max(10, halfW-34)),
	)
	return lipgloss.JoinHorizontal(lipgloss.Top, left, " ", right)
}

func (m dashModel) viewDoctor(w, h int) string {
	s := m.styles
	var working, pending, broken, missingDeps []string
	for _, rt := range m.modules {
		switch rt.Status {
		case "ACTIVE":
			if len(rt.Missing) > 0 {
				missingDeps = append(missingDeps, fmt.Sprintf("%s (needs: %s)", rt.Manifest.Name, strings.Join(rt.Missing, ", ")))
			} else {
				working = append(working, rt.Manifest.Name)
			}
		case "PENDING":
			pending = append(pending, rt.Manifest.Name)
		case "BROKEN":
			broken = append(broken, fmt.Sprintf("%s: %s", rt.Manifest.Name, rt.Health.Message))
		}
	}

	var lines []string
	lines = append(lines, s.SectionHdr.Render("Working Properly")+"  "+s.StatusBadge("OK"))
	if len(working) == 0 {
		lines = append(lines, s.Muted.Render("  (none built yet — run 'juice add all')"))
	} else {
		lines = append(lines, s.Text.Render("  "+strings.Join(working, ", ")))
	}
	lines = append(lines, "")
	lines = append(lines, s.SectionHdr.Render("Pending Build / Setup")+"  "+s.StatusBadge("PENDING"))
	if len(pending) == 0 {
		lines = append(lines, s.Subtitle.Render("  None — all modules compiled!"))
	} else {
		lines = append(lines, s.Text.Render("  "+strings.Join(pending, ", ")))
		lines = append(lines, s.Muted.Render("  Fix: juice add "+strings.Join(pending, " ")))
	}
	lines = append(lines, "")
	lines = append(lines, s.SectionHdr.Render("Broken / Errors")+"  "+s.StatusBadge("BROKEN"))
	if len(broken) == 0 {
		lines = append(lines, s.Subtitle.Render("  None detected."))
	} else {
		for _, b := range broken {
			lines = append(lines, s.Text.Render("  • "+b))
		}
	}
	lines = append(lines, "")
	lines = append(lines, s.SectionHdr.Render("External CLI Dependencies"))
	var depBadges []string
	for _, dep := range []string{"git", "go", "eza", "fzf", "zoxide", "bat", "rg", "yt-dlp", "robocopy", "cipher"} {
		if m.deps[dep] {
			depBadges = append(depBadges, lipgloss.NewStyle().Foreground(s.Palette.Success).Render("✓ "+dep))
		} else {
			depBadges = append(depBadges, lipgloss.NewStyle().Foreground(s.Palette.Warning).Render("○ "+dep))
		}
	}
	lines = append(lines, "  "+strings.Join(depBadges, "   "))
	if len(missingDeps) > 0 {
		lines = append(lines, "")
		lines = append(lines, s.Muted.Render("  Modules waiting on optional external deps:"))
		for _, md := range missingDeps {
			lines = append(lines, s.Muted.Render("    - "+md))
		}
	}
	return s.Panel.Width(w - 2).Height(h).Render(strings.Join(lines, "\n"))
}

func (m dashModel) viewLogs(w, h int) string {
	s := m.styles
	var lines []string
	lines = append(lines, s.SectionHdr.Render("Recent Command Executions"))
	if len(m.runs) == 0 {
		lines = append(lines, s.Muted.Render("  (no execution logs recorded yet)"))
	} else {
		maxRuns := min(len(m.runs), max(4, (h-6)/2))
		for i := 0; i < maxRuns; i++ {
			r := m.runs[i]
			lines = append(lines, fmt.Sprintf("  %s  %-11s %-26s %8s  exit=%d  (%s)",
				s.Muted.Render(r.StartedAt.Format("01-02 15:04:05")),
				r.Module,
				theme.PadRight(r.Command, 26),
				theme.HumanDuration(r.DurationMs),
				r.ExitCode,
				r.InvokedVia,
			))
		}
	}
	lines = append(lines, "")
	lines = append(lines, s.SectionHdr.Render("Recent PDFy Malware Scans"))
	if len(m.scans) == 0 {
		lines = append(lines, s.Muted.Render("  (no scans yet — try 'juice scan <file>')"))
	} else {
		maxScans := min(len(m.scans), max(3, (h-6)/2))
		for i := 0; i < maxScans; i++ {
			sc := m.scans[i]
			lines = append(lines, fmt.Sprintf("  %s  %-12s %-24s %3d/100  %s  (%s)",
				s.Muted.Render(sc.ScannedAt.Format("01-02 15:04")),
				sc.FileType,
				theme.PadRight(sc.FileName, 24),
				sc.Score,
				s.StatusBadge(sc.Verdict),
				theme.HumanDuration(sc.DurationMs),
			))
		}
	}
	return s.Panel.Width(w - 2).Height(h).Render(strings.Join(lines, "\n"))
}

func (m dashModel) viewPalette(w, h int) string {
	s := m.styles
	matches := m.paletteMatches()
	var lines []string
	lines = append(lines, s.SectionHdr.Render("Command Palette — Jump to any module"))
	lines = append(lines, "  "+m.paletteInput.View())
	lines = append(lines, "")
	limit := min(len(matches), max(5, h-6))
	for i := 0; i < limit; i++ {
		rt := matches[i]
		row := fmt.Sprintf("  %-14s %-9s %s", rt.Manifest.Name, rt.Status, rt.Manifest.Description)
		if i == m.paletteCur {
			lines = append(lines, s.Selected.Width(w-8).Render(row))
		} else {
			lines = append(lines, s.Text.Render(row))
		}
	}
	return s.PanelAct.Width(w - 2).Height(h).Render(strings.Join(lines, "\n"))
}

func formatUptime(d time.Duration) string {
	if d <= 0 {
		return "-"
	}
	hrs := int(d.Hours())
	mins := int(d.Minutes()) % 60
	if hrs >= 24 {
		return fmt.Sprintf("%dd%dh", hrs/24, hrs%24)
	}
	return fmt.Sprintf("%dh%dm", hrs, mins)
}
