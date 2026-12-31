package charts

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/theme"
)

var sparkBlocks = []rune("▁▂▃▄▅▆▇█")

// BarItem represents one row in a horizontal bar chart.
type BarItem struct {
	Label string
	Value float64
	Text  string
	Color lipgloss.Color
}

// Sparkline draws a compact Unicode sparkline for a series of numbers.
func Sparkline(values []float64, width int, color lipgloss.Color) string {
	if len(values) == 0 || width <= 0 {
		return lipgloss.NewStyle().Foreground(theme.Active.Subtle).Render(strings.Repeat("─", max(0, width)))
	}
	series := values
	if len(series) > width {
		series = series[len(series)-width:]
	}
	minV, maxV := series[0], series[0]
	for _, v := range series {
		if v < minV {
			minV = v
		}
		if v > maxV {
			maxV = v
		}
	}
	span := maxV - minV
	var sb strings.Builder
	for _, v := range series {
		idx := 0
		if span > 0 {
			norm := (v - minV) / span
			idx = int(math.Round(norm * float64(len(sparkBlocks)-1)))
		} else if v > 0 {
			idx = 3
		}
		if idx < 0 {
			idx = 0
		}
		if idx >= len(sparkBlocks) {
			idx = len(sparkBlocks) - 1
		}
		sb.WriteRune(sparkBlocks[idx])
	}
	return lipgloss.NewStyle().Foreground(color).Render(sb.String())
}

// ProgressBar renders a colored horizontal filled bar.
func ProgressBar(value, maxVal float64, width int, color lipgloss.Color) string {
	if width <= 0 {
		return ""
	}
	ratio := 0.0
	if maxVal > 0 {
		ratio = value / maxVal
	}
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	filled := int(math.Round(ratio * float64(width)))
	empty := width - filled
	f := lipgloss.NewStyle().Foreground(color).Render(strings.Repeat("█", filled))
	e := lipgloss.NewStyle().Foreground(theme.Active.Subtle).Render(strings.Repeat("░", empty))
	return f + e
}

// Meter renders a labeled percentage gauge with green/warning/danger coloring.
func Meter(label string, pct float64, labelW, barW int) string {
	p := theme.Active
	c := p.Success
	if pct >= 85 {
		c = p.Danger
	} else if pct >= 65 {
		c = p.Warning
	}
	lbl := lipgloss.NewStyle().Foreground(p.Muted).Render(theme.PadRight(label, labelW))
	bar := ProgressBar(pct, 100, barW, c)
	val := lipgloss.NewStyle().Bold(true).Foreground(c).Render(fmt.Sprintf("%5.1f%%", pct))
	return lbl + " " + bar + " " + val
}

// HBarChart renders a multi-row labeled horizontal bar chart.
func HBarChart(items []BarItem, labelW, barW int) string {
	if len(items) == 0 {
		return lipgloss.NewStyle().Foreground(theme.Active.Muted).Render("  (no data yet)")
	}
	maxV := 0.0
	for _, it := range items {
		if it.Value > maxV {
			maxV = it.Value
		}
	}
	if maxV == 0 {
		maxV = 1
	}
	p := theme.Active
	var lines []string
	for _, it := range items {
		col := it.Color
		if col == "" {
			col = p.Secondary
		}
		txt := it.Text
		if txt == "" {
			txt = fmt.Sprintf("%.0f", it.Value)
		}
		line := fmt.Sprintf("  %s %s %s",
			lipgloss.NewStyle().Foreground(p.Text).Render(theme.PadRight(it.Label, labelW)),
			ProgressBar(it.Value, maxV, barW, col),
			lipgloss.NewStyle().Foreground(p.Muted).Render(txt),
		)
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

// VBarChart renders a vertical column chart suitable for daily activity trends.
func VBarChart(labels []string, values []float64, height int, color lipgloss.Color) string {
	if len(values) == 0 || height <= 0 {
		return lipgloss.NewStyle().Foreground(theme.Active.Muted).Render("  (no activity recorded yet)")
	}
	maxV := 0.0
	for _, v := range values {
		if v > maxV {
			maxV = v
		}
	}
	if maxV == 0 {
		maxV = 1
	}
	barStyle := lipgloss.NewStyle().Foreground(color)
	mutedStyle := lipgloss.NewStyle().Foreground(theme.Active.Muted)
	dimStyle := lipgloss.NewStyle().Foreground(theme.Active.Subtle)

	var rows []string
	for r := height; r >= 1; r-- {
		thresh := (float64(r) / float64(height)) * maxV
		halfThresh := ((float64(r) - 0.5) / float64(height)) * maxV
		var sb strings.Builder
		sb.WriteString("  ")
		for i, v := range values {
			if i > 0 {
				sb.WriteString(" ")
			}
			switch {
			case v >= thresh && v > 0:
				sb.WriteString(barStyle.Render("██"))
			case v >= halfThresh && v > 0:
				sb.WriteString(barStyle.Render("▄▄"))
			case r == 1:
				sb.WriteString(dimStyle.Render("──"))
			default:
				sb.WriteString("  ")
			}
		}
		if r == height {
			sb.WriteString(mutedStyle.Render(fmt.Sprintf("  %.0f", maxV)))
		} else if r == 1 {
			sb.WriteString(mutedStyle.Render("  0"))
		}
		rows = append(rows, sb.String())
	}

	if len(labels) == len(values) {
		var lbl strings.Builder
		lbl.WriteString("  ")
		for i, l := range labels {
			if i > 0 {
				lbl.WriteString(" ")
			}
			lbl.WriteString(mutedStyle.Render(theme.PadRight(l, 2)))
		}
		rows = append(rows, lbl.String())
	}
	return strings.Join(rows, "\n")
}

// Histogram buckets values and renders a compact distribution chart.
func Histogram(values []float64, buckets, barW int, unit string) string {
	if len(values) == 0 || buckets <= 0 {
		return lipgloss.NewStyle().Foreground(theme.Active.Muted).Render("  (no timing samples yet)")
	}
	minV, maxV := values[0], values[0]
	for _, v := range values {
		if v < minV {
			minV = v
		}
		if v > maxV {
			maxV = v
		}
	}
	if maxV == minV {
		maxV = minV + 1
	}
	counts := make([]float64, buckets)
	span := maxV - minV
	for _, v := range values {
		idx := int(((v - minV) / span) * float64(buckets))
		if idx >= buckets {
			idx = buckets - 1
		}
		if idx < 0 {
			idx = 0
		}
		counts[idx]++
	}
	items := make([]BarItem, 0, buckets)
	for i := 0; i < buckets; i++ {
		lo := minV + (span*float64(i))/float64(buckets)
		hi := minV + (span*float64(i+1))/float64(buckets)
		items = append(items, BarItem{
			Label: fmt.Sprintf("%.0f-%.0f%s", lo, hi, unit),
			Value: counts[i],
			Text:  fmt.Sprintf("%.0f runs", counts[i]),
			Color: theme.Active.Primary,
		})
	}
	return HBarChart(items, 14, barW)
}
