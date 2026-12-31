package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/mini-page/TheSecretJuice/pkg/juicekit/manifest"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/state"
)

var validModuleName = regexp.MustCompile(`^[a-z][a-z0-9_-]{1,31}$`)

// scaffoldModule creates a complete standalone + Juice-integrated module folder.
func scaffoldModule(repoRoot, name string) (string, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	if !validModuleName.MatchString(name) {
		return "", fmt.Errorf("invalid module name %q (use lowercase letters, digits, - or _, starting with a letter)", name)
	}
	if repoRoot == "" {
		return "", fmt.Errorf("could not locate TheSecretJuice monorepo root (set JUICE_ROOT)")
	}
	modDir := filepath.Join(repoRoot, "modules", name)
	if _, err := os.Stat(modDir); err == nil {
		return "", fmt.Errorf("module directory already exists: %s", modDir)
	}
	cmdDir := filepath.Join(modDir, "cmd", name)
	if err := os.MkdirAll(cmdDir, 0o755); err != nil {
		return "", err
	}

	m := manifest.ModuleManifest{
		Name:           name,
		Version:        "0.1.0",
		Category:       "Productivity",
		Description:    "Custom standalone & Secret Juice module: " + name,
		Binary:         name,
		Commands:       []string{name},
		DefaultEnabled: true,
		BuildPkg:       "./cmd/" + name,
		HealthArgs:     []string{"--juice-health"},
		Help: manifest.HelpSpec{
			Title:   name,
			Tagline: "Standalone & Secret Juice plugin module",
			Usage:   name + " [command] [flags]",
			Commands: []manifest.CommandSpec{
				{Name: "run", Usage: name, Category: "Core", Summary: "Run " + name + " default workflow", Examples: []string{name}},
				{Name: "help", Usage: name + " -help", Category: "Core", Summary: "Open interactive TUI help for " + name, Examples: []string{name + " -help", "juice-help " + name}},
			},
			GlobalFlags: []manifest.FlagSpec{
				{Name: "-help, --help", Description: "Show interactive TUI help"},
				{Name: "--plain", Description: "Force plain-text non-interactive output"},
				{Name: "--json", Description: "Output structured JSON"},
				{Name: "--version", Description: "Print module version"},
			},
		},
	}
	mBytes, _ := json.MarshalIndent(m, "", "  ")
	if err := os.WriteFile(filepath.Join(modDir, "juice.module.json"), mBytes, 0o644); err != nil {
		return "", err
	}

	goMod := fmt.Sprintf(`module github.com/mini-page/TheSecretJuice/modules/%s

go 1.26.4

require github.com/mini-page/TheSecretJuice/pkg/juicekit v0.0.0

replace github.com/mini-page/TheSecretJuice/pkg/juicekit => ../../pkg/juicekit
`, name)
	if err := os.WriteFile(filepath.Join(modDir, "go.mod"), []byte(goMod), 0o644); err != nil {
		return "", err
	}

	mainGo := fmt.Sprintf(`package main

import (
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/mini-page/TheSecretJuice/pkg/juicekit/helpui"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/manifest"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/telemetry"
)

const version = "0.1.0"

func buildHelp() manifest.HelpSpec {
	return manifest.HelpSpec{
		Title:   "%s",
		Tagline: "Standalone & Secret Juice plugin module",
		Usage:   "%s [flags]",
		Commands: []manifest.CommandSpec{
			{Name: "run", Usage: "%s", Category: "Core", Summary: "Run %s", Examples: []string{"%s"}},
		},
		GlobalFlags: []manifest.FlagSpec{
			{Name: "-help, --help", Description: "Show interactive TUI help"},
			{Name: "--plain", Description: "Non-interactive output"},
			{Name: "--json", Description: "JSON output"},
			{Name: "--version", Description: "Print version"},
		},
	}
}

func main() {
	start := time.Now()
	args := os.Args[1:]
	if slices.Contains(args, "--juice-health") {
		fmt.Println("ok v" + version)
		return
	}
	if slices.Contains(args, "--version") {
		fmt.Println("%s v" + version)
		return
	}
	if len(args) > 0 && (args[0] == "-help" || args[0] == "--help" || args[0] == "-h" || args[0] == "help") {
		_, _ = helpui.ShowToolHelp(buildHelp(), helpui.Options{
			Plain: slices.Contains(args, "--plain"),
			JSON:  slices.Contains(args, "--json"),
		})
		return
	}
	fmt.Printf("%%s v%%s ready! Edit modules/%%s/cmd/%%s/main.go to implement features.\n", "%s", version, "%s", "%s")
	telemetry.RecordRunBestEffort("%s", "%s", float64(time.Since(start).Microseconds())/1000.0, 0, "standalone")
}
`, name, name, name, name, name, name, name, name, name, name, name)
	if err := os.WriteFile(filepath.Join(cmdDir, "main.go"), []byte(mainGo), 0o644); err != nil {
		return "", err
	}

	readme := fmt.Sprintf("# %s\n\nStandalone and Secret Juice module.\n\n## Standalone Build\n\n```powershell\ngo build -o bin/%s.exe ./cmd/%s\n./bin/%s.exe -help\n```\n\n## With TheSecretJuice\n\n```powershell\njuice add %s\njuice-help %s\njuice run %s\n```\n", name, name, name, name, name, name, name)
	if err := os.WriteFile(filepath.Join(modDir, "README.md"), []byte(readme), 0o644); err != nil {
		return "", err
	}
	return modDir, nil
}

// generateShellScript creates a fast shim script containing ONLY enabled modules.
func generateShellScript(shell string, rts []moduleRuntime, binDir string, repoRoot string) string {
	juiceBin := filepath.Join(binDir, "juice.exe")
	if _, err := os.Stat(juiceBin); err != nil && repoRoot != "" {
		cand := filepath.Join(repoRoot, "bin", "juice.exe")
		if _, err2 := os.Stat(cand); err2 == nil {
			juiceBin = cand
		}
	}

	switch strings.ToLower(shell) {
	case "bash", "zsh":
		var sb strings.Builder
		sb.WriteString("# Generated by TheSecretJuice v4 — enabled module shims only\n")
		sb.WriteString(fmt.Sprintf("export PATH=\"%s:$PATH\"\n", filepath.ToSlash(binDir)))
		sb.WriteString("alias juice-help='juice help'\n")
		for _, rt := range rts {
			if !rt.Enabled {
				continue
			}
			m := rt.Manifest
			sb.WriteString(fmt.Sprintf("alias %s-help='juice help %s'\n", m.Name, m.Name))
			for _, a := range m.Aliases {
				sb.WriteString(fmt.Sprintf("alias %s='%s'\n", a, m.Binary))
			}
		}
		return sb.String()
	default: // pwsh / powershell
		var sb strings.Builder
		sb.WriteString("# Generated by TheSecretJuice v4 — fast native shim loader (zero web, zero bloat)\n")
		sb.WriteString("$__juiceSw = [System.Diagnostics.Stopwatch]::StartNew()\n")
		sb.WriteString(fmt.Sprintf("$__juiceBinDir = '%s'\n", strings.ReplaceAll(binDir, "'", "''")))
		sb.WriteString(fmt.Sprintf("$__juiceExe    = '%s'\n", strings.ReplaceAll(juiceBin, "'", "''")))
		sb.WriteString("if ((Test-Path -LiteralPath $__juiceBinDir) -and ($env:Path -notlike \"*$__juiceBinDir*\")) {\n")
		sb.WriteString("    $env:Path = \"$__juiceBinDir;$env:Path\"\n")
		sb.WriteString("}\n")
		sb.WriteString("function global:juice-help { & $__juiceExe help @args }\n")
		sb.WriteString("function global:juice-tui  { & $__juiceExe dashboard @args }\n")

		for _, rt := range rts {
			if !rt.Enabled {
				continue
			}
			m := rt.Manifest
			sb.WriteString(fmt.Sprintf("function global:%s-help { & $__juiceExe help '%s' @args }\n", m.Name, m.Name))
			if m.Name == "nav" && m.RequiresShellHook {
				// Shell-native directory changing functions (required because child processes cannot cd parent shell).
				sb.WriteString("function global:zz {\n")
				sb.WriteString("    if (Get-Command zoxide -ErrorAction SilentlyContinue) { $t = (zoxide query @args); if ($t) { Set-Location -LiteralPath $t } } else { Set-Location @args }\n")
				sb.WriteString("}\n")
				sb.WriteString("function global:zi {\n")
				sb.WriteString("    if (Get-Command zoxide -ErrorAction SilentlyContinue) { $t = (zoxide query -i @args); if ($t) { Set-Location -LiteralPath $t } }\n")
				sb.WriteString("}\n")
				sb.WriteString("function global:bm-cd { param([string]$Name) $t = & $__juiceExe run nav bm path $Name; if ($t -and (Test-Path -LiteralPath $t)) { Set-Location -LiteralPath $t } }\n")
			}
			for _, a := range m.Aliases {
				if a == m.Name || a == m.Binary {
					continue
				}
				safeAlias := strings.ReplaceAll(a, "'", "''")
				safeBin := strings.ReplaceAll(m.Binary, "'", "''")
				sb.WriteString(fmt.Sprintf("Set-Alias -Name '%s' -Value '%s' -Scope Global -Force -ErrorAction SilentlyContinue\n", safeAlias, safeBin))
			}
		}
		sb.WriteString("$__juiceSw.Stop()\n")
		sb.WriteString("$global:JuiceBootMs = [math]::Round($__juiceSw.Elapsed.TotalMilliseconds, 2)\n")
		return sb.String()
	}
}

// writeShellCache writes the active PowerShell shim file so shell startup never spawns Go.
func writeShellCache(repoRoot string, cfg *state.Config, rts []moduleRuntime) (string, error) {
	binDir := resolveDeployBinDir(repoRoot)
	content := generateShellScript("pwsh", rts, binDir, repoRoot)
	cacheDir := filepath.Join(manifest.ResolveDataDir(), "shell")
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return "", err
	}
	out := filepath.Join(cacheDir, "juice.ps1")
	_ = cfg
	return out, os.WriteFile(out, []byte(content), 0o644)
}
