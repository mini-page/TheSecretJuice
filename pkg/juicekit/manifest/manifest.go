package manifest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// CommandSpec describes a single command or subcommand for TUI help.
type CommandSpec struct {
	Name        string     `json:"name"`
	Usage       string     `json:"usage"`
	Category    string     `json:"category,omitempty"`
	Summary     string     `json:"summary"`
	Details     string     `json:"details,omitempty"`
	Flags       []FlagSpec `json:"flags,omitempty"`
	Examples    []string   `json:"examples,omitempty"`
	Risk        string     `json:"risk,omitempty"` // safe | warning | dangerous
	RunnableCmd string     `json:"runnable_cmd,omitempty"`
}

// FlagSpec describes a CLI flag for a command.
type FlagSpec struct {
	Name        string `json:"name"`
	Type        string `json:"type,omitempty"`
	Default     string `json:"default,omitempty"`
	Description string `json:"description"`
}

// ShortcutSpec describes an interactive TUI keybinding.
type ShortcutSpec struct {
	Key    string `json:"key"`
	Action string `json:"action"`
}

// HelpSpec powers the shared interactive TUI help system for both
// standalone `<tool> -help` and `juice-help <tool>`.
type HelpSpec struct {
	Title       string         `json:"title"`
	Tagline     string         `json:"tagline"`
	Usage       string         `json:"usage"`
	Commands    []CommandSpec  `json:"commands"`
	GlobalFlags []FlagSpec     `json:"global_flags,omitempty"`
	Shortcuts   []ShortcutSpec `json:"shortcuts,omitempty"`
	Notes       []string       `json:"notes,omitempty"`
}

// ModuleManifest defines the metadata contract inside modules/<name>/juice.module.json.
type ModuleManifest struct {
	Name              string   `json:"name"`
	Version           string   `json:"version"`
	Category          string   `json:"category"` // Core | Knowledge | Security | Productivity | System | Dev | Media
	Description       string   `json:"description"`
	Binary            string   `json:"binary"`
	Commands          []string `json:"commands"`
	Aliases           []string `json:"aliases,omitempty"`
	RequiresShellHook bool     `json:"requires_shell_hook,omitempty"`
	ExternalDeps      []string `json:"external_deps,omitempty"`
	RiskLevel         string   `json:"risk_level,omitempty"` // safe | warning | dangerous
	DefaultEnabled    bool     `json:"default_enabled"`
	BuildPkg          string   `json:"build_pkg,omitempty"`
	HealthArgs        []string `json:"health_args,omitempty"`
	Help              HelpSpec `json:"help"`

	// Populated at load time (not serialized).
	Dir    string `json:"-"`
	Source string `json:"-"` // monorepo | external
}

// BinaryFileName returns the OS-appropriate executable filename.
func (m ModuleManifest) BinaryFileName() string {
	b := m.Binary
	if b == "" {
		b = m.Name
	}
	if runtime.GOOS == "windows" && !strings.HasSuffix(strings.ToLower(b), ".exe") {
		return b + ".exe"
	}
	return b
}

// ResolveDataDir returns the root directory for Juice state and telemetry (~/.juice).
func ResolveDataDir() string {
	if env := strings.TrimSpace(os.Getenv("JUICE_HOME")); env != "" {
		return env
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ".juice"
	}
	return filepath.Join(home, ".juice")
}

// ResolveBinDir returns where compiled Juice & module binaries are deployed.
func ResolveBinDir() string {
	if env := strings.TrimSpace(os.Getenv("JUICE_BIN")); env != "" {
		return env
	}
	return filepath.Join(ResolveDataDir(), "bin")
}

// ResolveRepoRoot locates TheSecretJuice monorepo root.
func ResolveRepoRoot() string {
	if env := strings.TrimSpace(os.Getenv("JUICE_ROOT")); env != "" {
		if dirHasModules(env) {
			return env
		}
	}
	// Try walking up from cwd.
	if cwd, err := os.Getwd(); err == nil {
		for d := cwd; ; d = filepath.Dir(d) {
			if dirHasModules(d) {
				return d
			}
			parent := filepath.Dir(d)
			if parent == d {
				break
			}
		}
	}
	// Try walking up from executable path.
	if exe, err := os.Executable(); err == nil {
		for d := filepath.Dir(exe); ; d = filepath.Dir(d) {
			if dirHasModules(d) {
				return d
			}
			parent := filepath.Dir(d)
			if parent == d {
				break
			}
		}
	}
	// Check common local clone location.
	if home, err := os.UserHomeDir(); err == nil {
		for _, cand := range []string{
			filepath.Join(home, "Documents", "GitHub", "TheSecretJuice"),
			filepath.Join(home, "TheSecretJuice"),
			filepath.Join(ResolveDataDir(), "repo"),
		} {
			if dirHasModules(cand) {
				return cand
			}
		}
	}
	return ""
}

func dirHasModules(dir string) bool {
	if dir == "" {
		return false
	}
	info, err := os.Stat(filepath.Join(dir, "modules"))
	return err == nil && info.IsDir()
}

// LoadFile reads and validates a juice.module.json file.
func LoadFile(path, source string) (ModuleManifest, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ModuleManifest{}, err
	}
	var m ModuleManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return ModuleManifest{}, fmt.Errorf("parse %s: %w", path, err)
	}
	if strings.TrimSpace(m.Name) == "" {
		return ModuleManifest{}, fmt.Errorf("%s: missing required field 'name'", path)
	}
	if m.Binary == "" {
		m.Binary = m.Name
	}
	if m.BuildPkg == "" {
		m.BuildPkg = "./cmd/" + m.Name
	}
	if len(m.HealthArgs) == 0 {
		m.HealthArgs = []string{"--juice-health"}
	}
	if m.RiskLevel == "" {
		m.RiskLevel = "safe"
	}
	if m.Help.Title == "" {
		m.Help.Title = m.Name
	}
	if m.Help.Tagline == "" {
		m.Help.Tagline = m.Description
	}
	m.Dir = filepath.Dir(path)
	m.Source = source
	return m, nil
}

// Discover loads all module manifests from built-in catalog, monorepo, and external plugin directories.
func Discover(repoRoot string, extraDirs ...string) ([]ModuleManifest, error) {
	seen := map[string]ModuleManifest{}
	for _, b := range BuiltinCatalog() {
		b.Source = "builtin"
		seen[strings.ToLower(b.Name)] = b
	}
	scanDir := func(parent, source string) {
		if parent == "" {
			return
		}
		entries, err := os.ReadDir(parent)
		if err != nil {
			return
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			p := filepath.Join(parent, e.Name(), "juice.module.json")
			if m, err := LoadFile(p, source); err == nil {
				seen[strings.ToLower(m.Name)] = m
			}
		}
	}

	if repoRoot != "" {
		scanDir(filepath.Join(repoRoot, "modules"), "monorepo")
	}
	scanDir(filepath.Join(ResolveDataDir(), "plugins"), "external")
	for _, d := range extraDirs {
		if p := filepath.Join(d, "juice.module.json"); fileExists(p) {
			if m, err := LoadFile(p, "external"); err == nil {
				seen[strings.ToLower(m.Name)] = m
			}
		} else {
			scanDir(d, "external")
		}
	}

	out := make([]ModuleManifest, 0, len(seen))
	for _, m := range seen {
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Category != out[j].Category {
			return out[i].Category < out[j].Category
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// Find locates a module by name, command, or alias (case-insensitive).
func Find(modules []ModuleManifest, query string) (ModuleManifest, bool) {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return ModuleManifest{}, false
	}
	for _, m := range modules {
		if strings.ToLower(m.Name) == q || strings.ToLower(m.Binary) == q {
			return m, true
		}
	}
	for _, m := range modules {
		for _, c := range m.Commands {
			if strings.ToLower(c) == q {
				return m, true
			}
		}
		for _, a := range m.Aliases {
			if strings.ToLower(a) == q {
				return m, true
			}
		}
	}
	return ModuleManifest{}, false
}

// FindBinary locates the compiled binary for a module across executable-dir, binDir, repo/bin, and PATH.
func FindBinary(m ModuleManifest, repoRoot string) string {
	fname := m.BinaryFileName()
	var candidates []string
	// 1. Sibling of running juice.exe (portable full-bundle ZIP mode!)
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), fname))
	}
	// 2. Deployed ~/.juice/bin
	candidates = append(candidates, filepath.Join(ResolveBinDir(), fname))
	// 3. Monorepo bin/
	if repoRoot != "" {
		candidates = append(candidates, filepath.Join(repoRoot, "bin", fname))
	}
	// 4. Module-local build dir
	if m.Dir != "" {
		candidates = append(candidates, filepath.Join(m.Dir, "bin", fname), filepath.Join(m.Dir, fname))
	}
	for _, c := range candidates {
		if fileExists(c) {
			return c
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		goBin := filepath.Join(home, "go", "bin", fname)
		if fileExists(goBin) {
			return goBin
		}
	}
	return ""
}

func fileExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}
