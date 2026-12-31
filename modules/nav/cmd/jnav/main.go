package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/helpui"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/manifest"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/telemetry"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/theme"
)

const version = "2.0.0"

var sizeRe = regexp.MustCompile(`(?i)^([+\-><]=?)?(\d+(?:\.\d+)?)\s*(B|KB|MB|GB|TB)?$`)

func bmFile() string {
	return filepath.Join(manifest.ResolveDataDir(), "bookmarks.json")
}
func loadBM() map[string]string {
	raw, err := os.ReadFile(bmFile())
	if err != nil {
		return map[string]string{}
	}
	m := map[string]string{}
	_ = json.Unmarshal(raw, &m)
	return m
}
func saveBM(m map[string]string) error {
	p := bmFile()
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	d, _ := json.MarshalIndent(m, "", "  ")
	return os.WriteFile(p, d, 0o644)
}

func parseSizeFilter(s string) (op string, bytes int64) {
	m := sizeRe.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return ">=", 10 * 1024 * 1024
	}
	op = m[1]
	if op == "" || op == "+" {
		op = ">="
	}
	if op == "-" {
		op = "<="
	}
	val, _ := strconv.ParseFloat(m[2], 64)
	unit := strings.ToUpper(m[3])
	if unit == "" {
		unit = "MB"
	}
	mult := float64(1)
	switch unit {
	case "KB":
		mult = 1024
	case "MB":
		mult = 1024 * 1024
	case "GB":
		mult = 1024 * 1024 * 1024
	case "TB":
		mult = 1024 * 1024 * 1024 * 1024
	}
	return op, int64(val * mult)
}

type fileHit struct {
	Path string
	Size int64
}

func cmdLbig(args []string) {
	filter := "10MB"
	dir := "."
	if len(args) > 0 {
		filter = args[0]
	}
	if len(args) > 1 {
		dir = args[1]
	}
	op, thresh := parseSizeFilter(filter)
	var hits []fileHit
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		sz := info.Size()
		ok := (op == ">=" && sz >= thresh) || (op == ">" && sz > thresh) || (op == "<=" && sz <= thresh) || (op == "<" && sz < thresh)
		if ok {
			hits = append(hits, fileHit{Path: p, Size: sz})
		}
		return nil
	})
	sort.Slice(hits, func(i, j int) bool { return hits[i].Size > hits[j].Size })
	for i, h := range hits {
		if i >= 50 {
			fmt.Printf("  ... (%d more)\n", len(hits)-i)
			break
		}
		fmt.Printf("  %9.2f MB   %s\n", float64(h.Size)/(1024*1024), h.Path)
	}
	if len(hits) == 0 {
		fmt.Printf("No files matched %s %d bytes in %s\n", op, thresh, dir)
	}
}

func cmdProjects(root string) {
	if root == "" {
		root, _ = os.Getwd()
	}
	var repos []string
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		if d.Name() == "node_modules" || d.Name() == ".cache" || d.Name() == "dist" {
			return filepath.SkipDir
		}
		if d.Name() == ".git" {
			repos = append(repos, filepath.Dir(p))
			return filepath.SkipDir
		}
		return nil
	})
	sort.Strings(repos)
	for _, r := range repos {
		fmt.Println("  " + r)
	}
}

type navModel struct {
	styles theme.Styles
	bms    map[string]string
	keys   []string
	cursor int
	width  int
	height int
}

func (m navModel) Init() tea.Cmd { return nil }
func (m navModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.keys)-1 {
				m.cursor++
			}
		}
	}
	return m, nil
}
func (m navModel) View() string {
	s := m.styles
	w, h := max(68, m.width), max(18, m.height)
	hdr := s.HeaderBar.Width(w).Render(s.Title.Render("◆ jnav — Bookmarks & Explorer"))
	var lines []string
	if len(m.keys) == 0 {
		lines = append(lines, s.Muted.Render("  No bookmarks yet. Add one via: jnav bm add proj C:\\Projects"))
	} else {
		for i, k := range m.keys {
			row := fmt.Sprintf("  %-18s %s", k, m.bms[k])
			if i == m.cursor {
				lines = append(lines, s.Selected.Width(w-6).Render(row))
			} else {
				lines = append(lines, s.Text.Render(row))
			}
		}
	}
	return hdr + "\n" + s.PanelAct.Width(w-2).Height(max(10, h-5)).Render(strings.Join(lines, "\n")) + "\n" + s.FooterBar.Width(w).Render(s.RenderKeyHints("↑↓/jk", "select", "q", "quit"))
}

func main() {
	t0 := time.Now()
	args := os.Args[1:]
	if slices.Contains(args, "--juice-health") {
		fmt.Println("ok v" + version)
		return
	}
	if slices.Contains(args, "--version") {
		fmt.Println("jnav v" + version)
		return
	}
	if len(args) > 0 && (args[0] == "-help" || args[0] == "--help" || args[0] == "-h" || args[0] == "help") {
		_, _ = helpui.ShowToolHelp(manifest.HelpSpec{
			Title:   "jnav — Smart Navigation, Bookmarks & Size Explorer",
			Tagline: "Bookmarks, Git project finder, lbig size filters & thin zoxide cd hook",
			Usage:   "jnav [tui | lbig <size> [dir] | bm list|add|rm|path | projects [dir]]",
			Commands: []manifest.CommandSpec{
				{Name: "lbig", Usage: "jnav lbig +10MB [dir]", Category: "Files", Summary: "Find files above/below size threshold"},
				{Name: "bm", Usage: "jnav bm list | add <name> [dir] | rm <name> | path <name>", Category: "Bookmarks", Summary: "Manage bookmarks"},
				{Name: "projects", Usage: "jnav projects [dir]", Category: "Projects", Summary: "List Git repositories"},
			},
		}, helpui.Options{Plain: slices.Contains(args, "--plain"), JSON: slices.Contains(args, "--json")})
		return
	}
	if len(args) == 0 || strings.EqualFold(args[0], "tui") {
		bms := loadBM()
		var keys []string
		for k := range bms {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		_, _ = tea.NewProgram(navModel{styles: theme.DefaultStyles(), bms: bms, keys: keys, width: 92, height: 24}, tea.WithAltScreen()).Run()
		return
	}
	switch strings.ToLower(args[0]) {
	case "lbig":
		cmdLbig(args[1:])
	case "projects", "pj":
		root := ""
		if len(args) > 1 {
			root = args[1]
		}
		cmdProjects(root)
	case "bm":
		bms := loadBM()
		sub := "list"
		if len(args) > 1 {
			sub = strings.ToLower(args[1])
		}
		switch sub {
		case "list":
			var keys []string
			for k := range bms {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				fmt.Printf("  %-18s %s\n", k, bms[k])
			}
		case "add":
			if len(args) >= 3 {
				dir, _ := os.Getwd()
				if len(args) >= 4 {
					dir, _ = filepath.Abs(args[3])
				}
				bms[args[2]] = dir
				_ = saveBM(bms)
				fmt.Printf("Bookmarked %s -> %s\n", args[2], dir)
			}
		case "rm":
			if len(args) >= 3 {
				delete(bms, args[2])
				_ = saveBM(bms)
				fmt.Println("Removed bookmark:", args[2])
			}
		case "path":
			if len(args) >= 3 {
				if p, ok := bms[args[2]]; ok {
					fmt.Print(p)
				}
			}
		}
	default:
		fmt.Fprintf(os.Stderr, "Unknown command '%s'. Run 'jnav -help'.\n", args[0])
		os.Exit(1)
	}
	telemetry.RecordRunBestEffort("nav", "jnav "+args[0], float64(time.Since(t0).Microseconds())/1000.0, 0, "standalone")
}
