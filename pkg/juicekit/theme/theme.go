package theme

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Palette defines the terminal color system for TheSecretJuice v4.
type Palette struct {
	Name      string
	Bg        lipgloss.Color
	Surface   lipgloss.Color
	Overlay   lipgloss.Color
	Border    lipgloss.Color
	BorderAct lipgloss.Color
	Text      lipgloss.Color
	Muted     lipgloss.Color
	Subtle    lipgloss.Color
	Primary   lipgloss.Color // Juice Magenta/Violet
	Secondary lipgloss.Color // Cyan
	Accent    lipgloss.Color // Lime/Mint
	Success   lipgloss.Color
	Warning   lipgloss.Color
	Danger    lipgloss.Color
	Info      lipgloss.Color
}

var Juice = Palette{
	Name:      "juice",
	Bg:        lipgloss.Color("#0D1117"),
	Surface:   lipgloss.Color("#161B22"),
	Overlay:   lipgloss.Color("#1F2630"),
	Border:    lipgloss.Color("#30363D"),
	BorderAct: lipgloss.Color("#C084FC"),
	Text:      lipgloss.Color("#E6EDF3"),
	Muted:     lipgloss.Color("#8B949E"),
	Subtle:    lipgloss.Color("#484F58"),
	Primary:   lipgloss.Color("#C084FC"),
	Secondary: lipgloss.Color("#22D3EE"),
	Accent:    lipgloss.Color("#4ADE80"),
	Success:   lipgloss.Color("#22C55E"),
	Warning:   lipgloss.Color("#F59E0B"),
	Danger:    lipgloss.Color("#F43F5E"),
	Info:      lipgloss.Color("#38BDF8"),
}

var Nord = Palette{
	Name:      "nord",
	Bg:        lipgloss.Color("#2E3440"),
	Surface:   lipgloss.Color("#3B4252"),
	Overlay:   lipgloss.Color("#434C5E"),
	Border:    lipgloss.Color("#4C566A"),
	BorderAct: lipgloss.Color("#88C0D0"),
	Text:      lipgloss.Color("#ECEFF4"),
	Muted:     lipgloss.Color("#9AA5B8"),
	Subtle:    lipgloss.Color("#616E88"),
	Primary:   lipgloss.Color("#88C0D0"),
	Secondary: lipgloss.Color("#81A1C1"),
	Accent:    lipgloss.Color("#A3BE8C"),
	Success:   lipgloss.Color("#A3BE8C"),
	Warning:   lipgloss.Color("#EBCB8B"),
	Danger:    lipgloss.Color("#BF616A"),
	Info:      lipgloss.Color("#5E81AC"),
}

var Catppuccin = Palette{
	Name:      "catppuccin",
	Bg:        lipgloss.Color("#1E1E2E"),
	Surface:   lipgloss.Color("#252538"),
	Overlay:   lipgloss.Color("#313244"),
	Border:    lipgloss.Color("#45475A"),
	BorderAct: lipgloss.Color("#CBA6F7"),
	Text:      lipgloss.Color("#CDD6F4"),
	Muted:     lipgloss.Color("#A6ADC8"),
	Subtle:    lipgloss.Color("#585B70"),
	Primary:   lipgloss.Color("#CBA6F7"),
	Secondary: lipgloss.Color("#89DCEB"),
	Accent:    lipgloss.Color("#A6E3A1"),
	Success:   lipgloss.Color("#A6E3A1"),
	Warning:   lipgloss.Color("#F9E2AF"),
	Danger:    lipgloss.Color("#F38BA8"),
	Info:      lipgloss.Color("#89B4FA"),
}

// Active holds the currently selected palette.
var Active = Juice

// Styles contains reusable Lip Gloss styles derived from a Palette.
type Styles struct {
	Palette    Palette
	Title      lipgloss.Style
	Subtitle   lipgloss.Style
	HeaderBar  lipgloss.Style
	FooterBar  lipgloss.Style
	Panel      lipgloss.Style
	PanelAct   lipgloss.Style
	Tab        lipgloss.Style
	TabActive  lipgloss.Style
	Key        lipgloss.Style
	KeyDesc    lipgloss.Style
	Muted      lipgloss.Style
	Text       lipgloss.Style
	Bold       lipgloss.Style
	Selected   lipgloss.Style
	BadgeOK    lipgloss.Style
	BadgeOff   lipgloss.Style
	BadgeWarn  lipgloss.Style
	BadgeErr   lipgloss.Style
	BadgeInfo  lipgloss.Style
	SectionHdr lipgloss.Style
}

// SetTheme selects the global active palette by name.
func SetTheme(name string) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "nord":
		Active = Nord
	case "catppuccin", "mocha":
		Active = Catppuccin
	default:
		Active = Juice
	}
}

// New builds a complete Styles bundle from a palette.
func New(p Palette) Styles {
	return Styles{
		Palette: p,
		Title: lipgloss.NewStyle().
			Bold(true).
			Foreground(p.Primary),
		Subtitle: lipgloss.NewStyle().
			Foreground(p.Secondary),
		HeaderBar: lipgloss.NewStyle().
			Bold(true).
			Foreground(p.Text).
			Background(p.Surface).
			Padding(0, 1).
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(p.Border),
		FooterBar: lipgloss.NewStyle().
			Foreground(p.Muted).
			Background(p.Surface).
			Padding(0, 1),
		Panel: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(p.Border).
			Padding(0, 1),
		PanelAct: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(p.BorderAct).
			Padding(0, 1),
		Tab: lipgloss.NewStyle().
			Foreground(p.Muted).
			Padding(0, 2),
		TabActive: lipgloss.NewStyle().
			Bold(true).
			Foreground(p.Bg).
			Background(p.Primary).
			Padding(0, 2),
		Key: lipgloss.NewStyle().
			Bold(true).
			Foreground(p.Secondary),
		KeyDesc: lipgloss.NewStyle().
			Foreground(p.Muted),
		Muted: lipgloss.NewStyle().
			Foreground(p.Muted),
		Text: lipgloss.NewStyle().
			Foreground(p.Text),
		Bold: lipgloss.NewStyle().
			Bold(true).
			Foreground(p.Text),
		Selected: lipgloss.NewStyle().
			Bold(true).
			Foreground(p.Text).
			Background(p.Overlay),
		BadgeOK: lipgloss.NewStyle().
			Bold(true).
			Foreground(p.Bg).
			Background(p.Success).
			Padding(0, 1),
		BadgeOff: lipgloss.NewStyle().
			Foreground(p.Muted).
			Background(p.Overlay).
			Padding(0, 1),
		BadgeWarn: lipgloss.NewStyle().
			Bold(true).
			Foreground(p.Bg).
			Background(p.Warning).
			Padding(0, 1),
		BadgeErr: lipgloss.NewStyle().
			Bold(true).
			Foreground(p.Text).
			Background(p.Danger).
			Padding(0, 1),
		BadgeInfo: lipgloss.NewStyle().
			Bold(true).
			Foreground(p.Bg).
			Background(p.Info).
			Padding(0, 1),
		SectionHdr: lipgloss.NewStyle().
			Bold(true).
			Foreground(p.Primary).
			MarginBottom(0),
	}
}

// DefaultStyles returns Styles for the active palette.
func DefaultStyles() Styles {
	return New(Active)
}

// StatusBadge formats a module status label with color.
func (s Styles) StatusBadge(status string) string {
	up := strings.ToUpper(strings.TrimSpace(status))
	switch up {
	case "ACTIVE", "LIVE", "OK", "HEALTHY", "CLEAN", "SAFE":
		return s.BadgeOK.Render(up)
	case "OFF", "DISABLED", "INACTIVE":
		return s.BadgeOff.Render(up)
	case "PENDING", "WARN", "WARNING", "SUSPICIOUS", "LOW RISK", "EXT-DEP", "MISSING-DEP", "LOW":
		return s.BadgeWarn.Render(up)
	case "BROKEN", "ERROR", "HIGH RISK", "HIGH", "MALICIOUS", "CRITICAL", "DANGEROUS":
		return s.BadgeErr.Render(up)
	default:
		return s.BadgeInfo.Render(up)
	}
}

// RenderKeyHints formats compact keyboard shortcuts for footer bars.
func (s Styles) RenderKeyHints(pairs ...string) string {
	var parts []string
	for i := 0; i+1 < len(pairs); i += 2 {
		parts = append(parts, s.Key.Render(pairs[i])+" "+s.KeyDesc.Render(pairs[i+1]))
	}
	return strings.Join(parts, s.Muted.Render("  •  "))
}

// Banner prints a crisp terminal header box for non-alt-screen CLI output.
func Banner(title, subtitle string) string {
	s := DefaultStyles()
	w := len(title) + 6
	if len(subtitle)+6 > w {
		w = len(subtitle) + 6
	}
	if w < 46 {
		w = 46
	}
	if w > 78 {
		w = 78
	}
	content := s.Title.Render(title)
	if subtitle != "" {
		content += "\n" + s.Muted.Render(subtitle)
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(s.Palette.Primary).
		Padding(0, 2).
		Width(w).
		Render(content)
}

// PadRight truncates or pads a plain ASCII/UTF-8 string to visual width n.
func PadRight(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		if n <= 1 {
			return string(r[:n])
		}
		return string(r[:n-1]) + "…"
	}
	if len(r) < n {
		return s + strings.Repeat(" ", n-len(r))
	}
	return s
}

// HumanDuration renders milliseconds cleanly (e.g., 12ms, 1.4s, 2m3s).
func HumanDuration(ms float64) string {
	switch {
	case ms < 1:
		return fmt.Sprintf("%.2fms", ms)
	case ms < 1000:
		return fmt.Sprintf("%.0fms", ms)
	case ms < 60000:
		return fmt.Sprintf("%.2fs", ms/1000)
	default:
		sec := int(ms / 1000)
		return fmt.Sprintf("%dm%ds", sec/60, sec%60)
	}
}
