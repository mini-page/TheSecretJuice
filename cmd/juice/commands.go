package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/mini-page/TheSecretJuice/pkg/juicekit/helpui"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/manifest"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/state"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/telemetry"
)

func juiceCoreCommands() []manifest.CommandSpec {
	return []manifest.CommandSpec{
		{Name: "dashboard", Usage: "juice [dashboard | tui | bar]", Category: "Juice Core", Summary: "Open the native Bubble Tea Control Center (graphs, timings, status, launcher)", Examples: []string{"juice", "juice dashboard", "juice bar"}, RunnableCmd: "dashboard"},
		{Name: "shortcuts", Usage: "juice shortcuts | aliases", Category: "Juice Core", Summary: "List all shell shortcuts and aliases exported for enabled modules", Examples: []string{"juice shortcuts"}},
		{Name: "list", Usage: "juice list | status [--json]", Category: "Juice Core", Summary: "List every module with live status (ACTIVE, OFF, PENDING, BROKEN), binary & timing", Examples: []string{"juice list", "juice status --json"}},
		{Name: "enable", Usage: "juice enable|on <name...>", Category: "Juice Core", Summary: "Turn module(s) ON and refresh shell shims", Examples: []string{"juice enable mean pdfy", "juice on git"}},
		{Name: "disable", Usage: "juice disable|off <name...>", Category: "Juice Core", Summary: "Turn module(s) OFF (keeps source and user data intact)", Examples: []string{"juice disable ytdlp", "juice off typer"}},
		{Name: "add", Usage: "juice add|install <name|all|path>", Category: "Juice Core", Summary: "Build and install a monorepo module or register an external plugin folder", Examples: []string{"juice add pdfy", "juice add all", "juice add C:\\my-plugin"}},
		{Name: "remove", Usage: "juice remove|rm <name> [--purge]", Category: "Juice Core", Summary: "Uninstall a module binary & shim (--purge removes external plugin registration)", Risk: "warning", Examples: []string{"juice remove typer", "juice rm my-plugin --purge"}},
		{Name: "update", Usage: "juice update [name|all]", Category: "Juice Core", Summary: "Rebuild installed module binaries and run health checks", Examples: []string{"juice update all", "juice update mean"}},
		{Name: "run", Usage: "juice run <name> [args...]", Category: "Juice Core", Summary: "Execute any module and record execution time & exit code in SQLite telemetry", Examples: []string{"juice run mean serendipity", "juice run pdfy scan doc.pdf"}},
		{Name: "scan", Usage: "juice scan <file-or-dir> [flags]", Category: "Juice Core", Summary: "Shortcut to run PDFy multi-format malware & threat analyzer", Examples: []string{"juice scan invoice.pdf", "juice scan ./downloads --deep"}},
		{Name: "doctor", Usage: "juice doctor [--json]", Category: "Juice Core", Summary: "Audit working modules, pending builds, missing deps, and shadowed commands", Examples: []string{"juice doctor"}},
		{Name: "timings", Usage: "juice timings [--days 14]", Category: "Juice Core", Summary: "Show command latency stats (avg/p50/p95/max), boot trend & ASCII graphs", Examples: []string{"juice timings", "juice timings --days 30"}},
		{Name: "logs", Usage: "juice logs [--module <name>] [--limit 30]", Category: "Juice Core", Summary: "View recent module invocation logs and PDFy scan history", Examples: []string{"juice logs", "juice logs --module pdfy"}},
		{Name: "help", Usage: "juice help [name] | juice-help [name]", Category: "Juice Core", Summary: "Open Master TUI Help or deep tool-specific TUI help for any module", Examples: []string{"juice-help", "juice-help mean", "juice-help pdfy"}},
		{Name: "plugin create", Usage: "juice plugin create <name>", Category: "Juice Core", Summary: "Scaffold a new standalone module folder with go.mod, manifest, TUI help & tests", Examples: []string{"juice plugin create netcheck"}},
		{Name: "shell init", Usage: "juice shell init pwsh|bash|zsh", Category: "Juice Core", Summary: "Emit fast cached shell shim loader for enabled modules only", Examples: []string{"juice shell init pwsh"}},
		{Name: "theme", Usage: "juice theme <juice|nord|catppuccin>", Category: "Juice Core", Summary: "Set the active TUI color palette across TheSecretJuice", Examples: []string{"juice theme nord", "juice theme juice"}},
	}
}

type moduleRuntime struct {
	Manifest manifest.ModuleManifest
	Enabled  bool
	BinPath  string
	Status   string // ACTIVE | OFF | PENDING | BROKEN
	Missing  []string
	Health   telemetry.HealthRecord
	Stat     telemetry.ModuleStat
}

func resolveModulesAndRuntime(repoRoot string, cfg *state.Config, tel *telemetry.Store) []moduleRuntime {
	mods, _ := manifest.Discover(repoRoot, cfg.ExternalPlugins...)
	var stats map[string]telemetry.ModuleStat
	var health map[string]telemetry.HealthRecord
	if tel != nil {
		stats, _, _ = tel.ModuleStats(30)
		health, _ = tel.LatestHealth()
	}

	out := make([]moduleRuntime, 0, len(mods))
	for _, m := range mods {
		en := cfg.IsEnabled(m)
		bin := manifest.FindBinary(m, repoRoot)
		var missing []string
		for _, dep := range m.ExternalDeps {
			if _, err := exec.LookPath(dep); err != nil {
				missing = append(missing, dep)
			}
		}
		hr := health[m.Name]
		status := "ACTIVE"
		switch {
		case !en:
			status = "OFF"
		case bin == "":
			status = "PENDING"
		case hr.Status == "broken":
			status = "BROKEN"
		}
		out = append(out, moduleRuntime{
			Manifest: m,
			Enabled:  en,
			BinPath:  bin,
			Status:   status,
			Missing:  missing,
			Health:   hr,
			Stat:     stats[m.Name],
		})
	}
	return out
}

func toHelpEntries(rts []moduleRuntime) []helpui.ModuleEntry {
	out := make([]helpui.ModuleEntry, 0, len(rts))
	for _, rt := range rts {
		st := rt.Status
		if st == "ACTIVE" && len(rt.Missing) > 0 {
			st = "EXT-DEP"
		}
		out = append(out, helpui.ModuleEntry{
			Manifest: rt.Manifest,
			Status:   st,
			BinPath:  rt.BinPath,
		})
	}
	return out
}

func buildModule(m manifest.ModuleManifest, repoRoot string, deployDir string) (string, time.Duration, error) {
	// If running juice.exe standalone (no cloned source dir), fetch verified binary from GitHub Releases.
	if m.Dir == "" {
		return downloadReleaseBinary(m, deployDir)
	}
	if err := os.MkdirAll(deployDir, 0o755); err != nil {
		return "", 0, err
	}
	outPath := filepath.Join(deployDir, m.BinaryFileName())
	targetPkg := m.BuildPkg
	if targetPkg == "" {
		targetPkg = "./cmd/" + m.Name
	}

	t0 := time.Now()
	// Verify standalone build works independently via GOWORK=off first; fallback to workspace if needed.
	cmd := exec.Command("go", "build", "-buildvcs=false", "-o", outPath, targetPkg)
	cmd.Dir = m.Dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	cmd.Stdout = &stderr
	err := cmd.Run()
	if err != nil {
		return "", time.Since(t0), fmt.Errorf("build %s failed: %w\n%s", m.Name, err, strings.TrimSpace(stderr.String()))
	}
	_ = repoRoot
	return outPath, time.Since(t0), nil
}

func checkModuleHealth(m manifest.ModuleManifest, binPath string) telemetry.HealthRecord {
	rec := telemetry.HealthRecord{Module: m.Name, CheckedAt: time.Now()}
	if binPath == "" {
		rec.Status = "pending"
		rec.Message = "binary not built yet (run: juice add " + m.Name + ")"
		return rec
	}
	args := m.HealthArgs
	if len(args) == 0 {
		args = []string{"--juice-health"}
	}
	cmd := exec.Command(binPath, args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		rec.Status = "broken"
		msg := strings.TrimSpace(out.String())
		if msg == "" {
			msg = err.Error()
		}
		rec.Message = msg
		return rec
	}
	msg := strings.TrimSpace(out.String())
	if msg == "" {
		msg = "ok"
	}
	if len(msg) > 120 {
		msg = msg[:117] + "..."
	}
	rec.Status = "healthy"
	rec.Message = msg
	return rec
}

func runModuleBinary(m manifest.ModuleManifest, repoRoot string, args []string, via string) int {
	bin := manifest.FindBinary(m, repoRoot)
	if bin == "" {
		fmt.Fprintf(os.Stderr, "Module '%s' is not built yet. Run: juice add %s\n", m.Name, m.Name)
		return 1
	}
	t0 := time.Now()
	cmd := exec.Command(bin, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err := cmd.Run()
	durMs := float64(time.Since(t0).Microseconds()) / 1000.0
	exitCode := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			exitCode = ee.ExitCode()
		} else {
			exitCode = 1
			fmt.Fprintf(os.Stderr, "Error running %s: %v\n", m.Name, err)
		}
	}
	cmdSummary := m.Name
	if len(args) > 0 {
		first := args[0]
		if len(first) > 32 {
			first = first[:32]
		}
		cmdSummary += " " + first
	}
	telemetry.RecordRunBestEffort(m.Name, cmdSummary, durMs, exitCode, via)
	return exitCode
}

func resolveDeployBinDir(repoRoot string) string {
	dir := manifest.ResolveBinDir()
	if err := os.MkdirAll(dir, 0o755); err == nil {
		return dir
	}
	if repoRoot != "" {
		fallback := filepath.Join(repoRoot, "bin")
		if err := os.MkdirAll(fallback, 0o755); err == nil {
			return fallback
		}
	}
	return dir
}
