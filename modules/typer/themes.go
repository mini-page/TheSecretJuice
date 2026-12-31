package main

import "github.com/charmbracelet/lipgloss"

type Theme struct {
	Name    string
	Bg      lipgloss.Color
	Fg      lipgloss.Color
	Primary lipgloss.Color
	Accent  lipgloss.Color
	Success lipgloss.Color
	Danger  lipgloss.Color
	Muted   lipgloss.Color
}

var Themes = map[string]Theme{
	"Catppuccin": {
		Name:    "Catppuccin",
		Bg:      lipgloss.Color("#1e1e2e"),
		Fg:      lipgloss.Color("#cdd6f4"),
		Primary: lipgloss.Color("#cba6f7"), // Mauve
		Accent:  lipgloss.Color("#89b4fa"), // Blue
		Success: lipgloss.Color("#a6e3a1"), // Green
		Danger:  lipgloss.Color("#f38ba8"), // Red
		Muted:   lipgloss.Color("#9399b2"), // Lighter grey for better contrast
	},
	"Nord": {
		Name:    "Nord",
		Bg:      lipgloss.Color("#2e3440"),
		Fg:      lipgloss.Color("#d8dee9"),
		Primary: lipgloss.Color("#88c0d0"), // Frost Cyan
		Accent:  lipgloss.Color("#81a1c1"), // Glacial Blue
		Success: lipgloss.Color("#a3be8c"), // Nordic Green
		Danger:  lipgloss.Color("#bf616a"), // Nordic Red
		Muted:   lipgloss.Color("#8897ab"), // Lighter grey for better contrast
	},
	"Dracula": {
		Name:    "Dracula",
		Bg:      lipgloss.Color("#282a36"),
		Fg:      lipgloss.Color("#f8f8f2"),
		Primary: lipgloss.Color("#bd93f9"), // Purple
		Accent:  lipgloss.Color("#8be9fd"), // Cyan
		Success: lipgloss.Color("#50fa7b"), // Green
		Danger:  lipgloss.Color("#ff5555"), // Red
		Muted:   lipgloss.Color("#8c9ecf"), // Lighter grey for better contrast
	},
	"Matrix": {
		Name:    "Matrix",
		Bg:      lipgloss.Color("#000000"),
		Fg:      lipgloss.Color("#00dd00"),
		Primary: lipgloss.Color("#00ff00"), // Bright Green
		Accent:  lipgloss.Color("#00aa00"), // Forest Green
		Success: lipgloss.Color("#ffffff"), // White text for typing success
		Danger:  lipgloss.Color("#ff0000"), // Red
		Muted:   lipgloss.Color("#00aa00"), // Forest green for better contrast
	},
	"Light": {
		Name:    "Light",
		Bg:      lipgloss.Color("#f9fafb"),
		Fg:      lipgloss.Color("#111827"),
		Primary: lipgloss.Color("#4f46e5"), // Indigo
		Accent:  lipgloss.Color("#0ea5e9"), // Sky Blue
		Success: lipgloss.Color("#059669"), // Emerald Green
		Danger:  lipgloss.Color("#dc2626"), // Red
		Muted:   lipgloss.Color("#9ca3af"), // Gray
	},
}

func GetTheme(name string) Theme {
	if t, ok := Themes[name]; ok {
		return t
	}
	return Themes["Catppuccin"]
}
