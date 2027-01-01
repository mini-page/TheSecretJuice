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
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/telemetry"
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
	exeExt := ""
	if strings.HasPrefix(strings.ToLower(shell), "pwsh") || strings.HasPrefix(strings.ToLower(shell), "powershell") {
		exeExt = ".exe"
	}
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
		sb.WriteString("# Generated by TheSecretJuice v4 — enabled module shims & native shortcuts\n")
		sb.WriteString(fmt.Sprintf("export PATH=\"%s:$PATH\"\n", filepath.ToSlash(binDir)))
		sb.WriteString("alias juice-help='juice help'\n")
		sb.WriteString("alias juice-tui='juice dashboard'\n")
		for _, rt := range rts {
			if !rt.Enabled {
				continue
			}
			m := rt.Manifest
			sb.WriteString(fmt.Sprintf("alias %s-help='juice help %s'\n", m.Name, m.Name))
			for _, a := range m.Aliases {
				if m.Name == "nav" && (a == "lbig" || a == "bm") {
					continue
				}
				sb.WriteString(fmt.Sprintf("alias %s='%s'\n", a, m.Binary))
			}
			switch m.Name {
			case "nav":
				sb.WriteString("# nav listings (eza with clean ls fallback)\n")
				sb.WriteString("if command -v eza >/dev/null 2>&1; then\n")
				sb.WriteString("  alias lb='eza --icons --group-directories-first --color=always'\n")
				sb.WriteString("  alias ll='eza --icons --group-directories-first --color=always -lh'\n")
				sb.WriteString("  alias la='eza --icons --group-directories-first --color=always -lha'\n")
				sb.WriteString("  alias lt='eza --icons --group-directories-first --color=always --tree --level=2'\n")
				sb.WriteString("  alias lt3='eza --icons --group-directories-first --color=always --tree --level=3'\n")
				sb.WriteString("  alias lta='eza --icons --group-directories-first --color=always --tree --level=2 --all'\n")
				sb.WriteString("  alias ltt='eza --icons --group-directories-first --color=always --tree --level=4'\n")
				sb.WriteString("  alias ld='eza --icons --group-directories-first --color=always -lha --git --extended --tree --level=3 --sort=ext --time-style=long-iso'\n")
				sb.WriteString("  alias lz='eza --icons --group-directories-first --color=always -lha --sort=size --reverse'\n")
				sb.WriteString("  alias lm='eza --icons --group-directories-first --color=always -lha --sort=modified --reverse'\n")
				sb.WriteString("  alias lc='eza --icons --group-directories-first --color=always -lha --sort=created --reverse'\n")
				sb.WriteString("  alias ldo='eza --icons --color=always -lhD'\n")
				sb.WriteString("  alias lf='eza --icons --color=always -lhf'\n")
				sb.WriteString("  alias lg='eza --icons --group-directories-first --color=always -lha --header --git --git-ignore'\n")
				sb.WriteString("  alias lperm='eza --icons --group-directories-first --color=always -lha --header --extended --octal-permissions'\n")
				sb.WriteString("  lr() { eza --icons --group-directories-first --color=always -lha --sort=modified --reverse \"$@\" | head -n 20; }\n")
				sb.WriteString("else\n")
				sb.WriteString("  alias lb='ls -F'\n")
				sb.WriteString("  alias ll='ls -lhF'\n")
				sb.WriteString("  alias la='ls -lhaF'\n")
				sb.WriteString("  alias lz='ls -lhSr'\n")
				sb.WriteString("  alias lm='ls -lht'\n")
				sb.WriteString("  alias ldo='ls -lhFd */'\n")
				sb.WriteString("fi\n")
				sb.WriteString("alias lbig='jnav lbig'\n")
				sb.WriteString("alias pj='jnav projects'\n")
				sb.WriteString("alias ..='cd .. && lb'\n")
				sb.WriteString("alias ...='cd ../.. && lb'\n")
				sb.WriteString("alias ....='cd ../../.. && lb'\n")
				sb.WriteString("alias z-='cd - && lb'\n")
				sb.WriteString("za() { command -v zoxide >/dev/null 2>&1 && zoxide add \"$PWD\"; }\n")
				sb.WriteString("zz() { if command -v zoxide >/dev/null 2>&1; then local t; t=$(zoxide query \"$@\") && cd \"$t\" && lb; else cd \"$@\" && lb; fi; }\n")
				sb.WriteString("zi() { if command -v zoxide >/dev/null 2>&1; then local t; t=$(zoxide query -i \"$@\") && cd \"$t\" && lb; fi; }\n")
				sb.WriteString("zlt() { if command -v zoxide >/dev/null 2>&1; then local t; t=$(zoxide query \"$@\") && cd \"$t\" && lt; fi; }\n")
				sb.WriteString("bm-add() { jnav bm add \"$@\"; }\n")
				sb.WriteString("bm-list() { jnav bm list; }\n")
				sb.WriteString("bm-rm() { jnav bm rm \"$@\"; }\n")
				sb.WriteString("bm-cd() { local t; t=$(jnav bm path \"$1\"); [ -n \"$t\" ] && cd \"$t\" && lb; }\n")
				sb.WriteString("bm() { case \"$1\" in '' ) jnav ;; list|add|rm|path ) jnav bm \"$@\" ;; * ) bm-cd \"$1\" ;; esac; }\n")
				sb.WriteString("cdg() { cd \"$1\" && git status -sb; }\n")
			case "git":
				sb.WriteString("alias g-status='jgit status'\n")
				sb.WriteString("alias g-log='jgit log'\n")
				sb.WriteString("alias g-branch='jgit branch'\n")
			case "fzf":
				sb.WriteString("alias fz-procs='jfzf procs'\n")
			case "winbatched":
				sb.WriteString("alias sys='winbatched sys'\n")
				sb.WriteString("alias jnet='winbatched net'\n")
				sb.WriteString("alias tools='winbatched tools'\n")
			}
		}
		_ = exeExt
		return sb.String()
	default: // pwsh / powershell (PS 5.1 & PS 7+ compatible)
		var sb strings.Builder
		sb.WriteString("# Generated by TheSecretJuice v4 — fast native shim loader & shortcuts (zero web, zero bloat)\n")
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
			for _, a := range m.Aliases {
				if a == m.Name || a == m.Binary {
					continue
				}
				// lbig & bm require subcommand-aware wrapper functions (not bare aliases to jnav).
				if m.Name == "nav" && (a == "lbig" || a == "bm") {
					continue
				}
				safeAlias := strings.ReplaceAll(a, "'", "''")
				safeBin := strings.ReplaceAll(m.Binary, "'", "''")
				sb.WriteString(fmt.Sprintf("Set-Alias -Name '%s' -Value '%s' -Scope Global -Force -ErrorAction SilentlyContinue\n", safeAlias, safeBin))
			}

			switch m.Name {
			case "nav":
				sb.WriteString("# Clear any legacy bare aliases so subcommand wrappers win.\n")
				sb.WriteString("Remove-Item -Path 'Alias:\\lbig','Alias:\\bm' -Force -ErrorAction SilentlyContinue\n")
				sb.WriteString("$__jnavExe = Join-Path $__juiceBinDir 'jnav.exe'\n")
				sb.WriteString("function global:__JuiceEza {\n")
				sb.WriteString("    param([string[]]$EzaArgs, [string[]]$Rest)\n")
				sb.WriteString("    if (Get-Command eza -CommandType Application -ErrorAction SilentlyContinue) {\n")
				sb.WriteString("        if ($Rest -and $Rest.Count -gt 0) { eza --icons --group-directories-first --color=always @EzaArgs @Rest } else { eza --icons --group-directories-first --color=always @EzaArgs }\n")
				sb.WriteString("    } else {\n")
				sb.WriteString("        if ($Rest -and $Rest.Count -gt 0) { Get-ChildItem @Rest } else { Get-ChildItem }\n")
				sb.WriteString("    }\n")
				sb.WriteString("}\n")
				sb.WriteString("function global:__JuiceEzaExt {\n")
				sb.WriteString("    param([string]$Pattern)\n")
				sb.WriteString("    $files = Get-ChildItem -File -ErrorAction SilentlyContinue | Where-Object { $_.Extension -match $Pattern }\n")
				sb.WriteString("    if (-not $files) { return }\n")
				sb.WriteString("    if (Get-Command eza -CommandType Application -ErrorAction SilentlyContinue) {\n")
				sb.WriteString("        $names = $files | Select-Object -ExpandProperty Name\n")
				sb.WriteString("        eza --icons --color=always -lh -- $names\n")
				sb.WriteString("    } else { $files }\n")
				sb.WriteString("}\n")
				// eza listings (with clean Get-ChildItem fallbacks)
				sb.WriteString("function global:lb     { __JuiceEza -EzaArgs @() -Rest $args }\n")
				sb.WriteString("function global:ll     { __JuiceEza -EzaArgs @('-lh') -Rest $args }\n")
				sb.WriteString("function global:la     { if (Get-Command eza -CommandType Application -ErrorAction SilentlyContinue) { __JuiceEza -EzaArgs @('-lha') -Rest $args } else { Get-ChildItem -Force @args } }\n")
				sb.WriteString("function global:lt     { __JuiceEza -EzaArgs @('--tree','--level=2') -Rest $args }\n")
				sb.WriteString("function global:lt3    { __JuiceEza -EzaArgs @('--tree','--level=3') -Rest $args }\n")
				sb.WriteString("function global:lta    { __JuiceEza -EzaArgs @('--tree','--level=2','--all') -Rest $args }\n")
				sb.WriteString("function global:ltt    { __JuiceEza -EzaArgs @('--tree','--level=4') -Rest $args }\n")
				sb.WriteString("function global:ld     { __JuiceEza -EzaArgs @('-lha','--git','--extended','--tree','--level=3','--sort=ext','--time-style=long-iso') -Rest $args }\n")
				sb.WriteString("function global:lz     { if (Get-Command eza -CommandType Application -ErrorAction SilentlyContinue) { __JuiceEza -EzaArgs @('-lha','--sort=size','--reverse') -Rest $args } else { Get-ChildItem -Force @args | Sort-Object Length -Descending } }\n")
				sb.WriteString("function global:lm     { if (Get-Command eza -CommandType Application -ErrorAction SilentlyContinue) { __JuiceEza -EzaArgs @('-lha','--sort=modified','--reverse') -Rest $args } else { Get-ChildItem -Force @args | Sort-Object LastWriteTime -Descending } }\n")
				sb.WriteString("function global:lc     { if (Get-Command eza -CommandType Application -ErrorAction SilentlyContinue) { __JuiceEza -EzaArgs @('-lha','--sort=created','--reverse') -Rest $args } else { Get-ChildItem -Force @args | Sort-Object CreationTime -Descending } }\n")
				sb.WriteString("function global:ldo    { if (Get-Command eza -CommandType Application -ErrorAction SilentlyContinue) { eza --icons --color=always -lhD @args } else { Get-ChildItem -Directory @args } }\n")
				sb.WriteString("function global:lf     { if (Get-Command eza -CommandType Application -ErrorAction SilentlyContinue) { eza --icons --color=always -lhf @args } else { Get-ChildItem -File @args } }\n")
				sb.WriteString("function global:lg     { __JuiceEza -EzaArgs @('-lha','--header','--git','--git-ignore') -Rest $args }\n")
				// lperm avoids shadowing PowerShell's built-in 'lp' alias for Out-Printer.
				sb.WriteString("function global:lperm  { __JuiceEza -EzaArgs @('-lha','--header','--extended','--octal-permissions') -Rest $args }\n")
				sb.WriteString("function global:lr     { if (Get-Command eza -CommandType Application -ErrorAction SilentlyContinue) { eza --icons --group-directories-first --color=always -lha --sort=modified --reverse @args | Select-Object -First 20 } else { Get-ChildItem -Force @args | Sort-Object LastWriteTime -Descending | Select-Object -First 20 } }\n")
				sb.WriteString("function global:lmedia { __JuiceEzaExt -Pattern '^\\.(jpg|jpeg|png|gif|bmp|webp|svg|mp4|mkv|avi|mov|mp3|wav|flac)$' }\n")
				sb.WriteString("function global:lcode  { __JuiceEzaExt -Pattern '^\\.(ps1|psm1|py|js|ts|jsx|tsx|java|kt|dart|c|cpp|cs|go|rs|rb|php|html|css|json|xml|yml|yaml|md)$' }\n")
				sb.WriteString("function global:ldoc   { __JuiceEzaExt -Pattern '^\\.(pdf|doc|docx|txt|md|xlsx|xls|ppt|pptx)$' }\n")
				sb.WriteString("function global:lst {\n")
				sb.WriteString("    $p = (Get-Location).Path\n")
				sb.WriteString("    $files = Get-ChildItem -File -Recurse -ErrorAction SilentlyContinue\n")
				sb.WriteString("    $dirs  = Get-ChildItem -Directory -Recurse -ErrorAction SilentlyContinue\n")
				sb.WriteString("    $bytes = ($files | Measure-Object -Property Length -Sum).Sum\n")
				sb.WriteString("    Write-Host \"`nDirectory Stats: $p\" -ForegroundColor Cyan\n")
				sb.WriteString("    Write-Host (\"  Files       : {0}\" -f $files.Count) -ForegroundColor Green\n")
				sb.WriteString("    Write-Host (\"  Directories : {0}\" -f $dirs.Count) -ForegroundColor Green\n")
				sb.WriteString("    Write-Host (\"  Total Size  : {0} MB`n\" -f [math]::Round($bytes / 1MB, 2)) -ForegroundColor Yellow\n")
				sb.WriteString("}\n")
				sb.WriteString("function global:lgrep {\n")
				sb.WriteString("    param([string]$Pattern)\n")
				sb.WriteString("    if (-not $Pattern) { Write-Host 'Usage: lgrep <pattern>' -ForegroundColor Yellow; return }\n")
				sb.WriteString("    if (-not (Get-Command rg -CommandType Application -ErrorAction SilentlyContinue)) { Write-Host 'ripgrep (rg) not found.' -ForegroundColor Red; return }\n")
				sb.WriteString("    $hits = rg --files-with-matches $Pattern\n")
				sb.WriteString("    if (-not $hits) { return }\n")
				sb.WriteString("    if (Get-Command eza -CommandType Application -ErrorAction SilentlyContinue) { eza --icons --color=always -lh -- $hits } else { $hits }\n")
				sb.WriteString("}\n")
				// jnav subcommand-aware wrappers
				sb.WriteString("function global:lbig    { & $__jnavExe lbig @args }\n")
				sb.WriteString("function global:bm-add  { & $__jnavExe bm add @args }\n")
				sb.WriteString("function global:bm-list { & $__jnavExe bm list }\n")
				sb.WriteString("function global:bm-rm   { & $__jnavExe bm rm @args }\n")
				sb.WriteString("function global:bm-cd   { param([string]$Name) $t = & $__jnavExe bm path $Name; if ($t -and (Test-Path -LiteralPath $t)) { Set-Location -LiteralPath $t; lb } elseif ($Name) { Write-Host \"Bookmark '$Name' not found.\" -ForegroundColor Red } }\n")
				sb.WriteString("function global:bm {\n")
				sb.WriteString("    if ($args.Count -eq 0) { & $__jnavExe; return }\n")
				sb.WriteString("    $sub = (\"$($args[0])\").ToLowerInvariant()\n")
				sb.WriteString("    if ($sub -in @('list','add','rm','path')) { & $__jnavExe bm @args } else { bm-cd $args[0] }\n")
				sb.WriteString("}\n")
				sb.WriteString("function global:pj {\n")
				sb.WriteString("    param([string]$Root = (Join-Path $HOME 'Documents'))\n")
				sb.WriteString("    $repos = & $__jnavExe projects $Root | ForEach-Object { $_.Trim() } | Where-Object { $_ }\n")
				sb.WriteString("    if (-not $repos) { Write-Host \"No Git repos found under $Root\" -ForegroundColor Gray; return }\n")
				sb.WriteString("    if (Get-Command fzf -CommandType Application -ErrorAction SilentlyContinue) {\n")
				sb.WriteString("        $pick = $repos | fzf --height 40% --reverse\n")
				sb.WriteString("        if ($pick -and (Test-Path -LiteralPath $pick)) { Set-Location -LiteralPath $pick; lb }\n")
				sb.WriteString("    } else { $repos }\n")
				sb.WriteString("}\n")
				// parent & zoxide navigation
				sb.WriteString("function global:..   { Set-Location ..; lb }\n")
				sb.WriteString("function global:...  { Set-Location ..\\..; lb }\n")
				sb.WriteString("function global:.... { Set-Location ..\\..\\..; lb }\n")
				sb.WriteString("function global:cdg  { param([string]$Path) if ($Path) { Set-Location -LiteralPath $Path }; git status -sb }\n")
				sb.WriteString("function global:zz {\n")
				sb.WriteString("    if (Get-Command zoxide -CommandType Application -ErrorAction SilentlyContinue) { $t = (zoxide query @args); if ($t) { Set-Location -LiteralPath $t; lb } } else { Set-Location @args; lb }\n")
				sb.WriteString("}\n")
				sb.WriteString("function global:zi {\n")
				sb.WriteString("    if (Get-Command zoxide -CommandType Application -ErrorAction SilentlyContinue) { $t = (zoxide query -i @args); if ($t) { Set-Location -LiteralPath $t; lb } }\n")
				sb.WriteString("}\n")
				sb.WriteString("function global:zlt {\n")
				sb.WriteString("    if (Get-Command zoxide -CommandType Application -ErrorAction SilentlyContinue) { $t = (zoxide query @args); if ($t) { Set-Location -LiteralPath $t; lt } }\n")
				sb.WriteString("}\n")
				sb.WriteString("function global:zc {\n")
				sb.WriteString("    if (Get-Command zoxide -CommandType Application -ErrorAction SilentlyContinue) { $t = (zoxide query @args); if ($t) { Set-Location -LiteralPath $t; code . } }\n")
				sb.WriteString("}\n")
				sb.WriteString("function global:ze {\n")
				sb.WriteString("    if (Get-Command zoxide -CommandType Application -ErrorAction SilentlyContinue) { $t = (zoxide query @args); if ($t) { Start-Process explorer.exe -ArgumentList $t } }\n")
				sb.WriteString("}\n")
				sb.WriteString("function global:z- { if ($PSVersionTable.PSVersion.Major -ge 6) { Set-Location -; lb } else { Pop-Location; lb } }\n")
				sb.WriteString("function global:za { if (Get-Command zoxide -CommandType Application -ErrorAction SilentlyContinue) { zoxide add (Get-Location).Path } }\n")
			case "git":
				sb.WriteString("function global:g-status { jgit status @args }\n")
				sb.WriteString("function global:g-log    { jgit log @args }\n")
				sb.WriteString("function global:g-branch { jgit branch @args }\n")
			case "fzf":
				sb.WriteString("function global:fz-procs { jfzf procs @args }\n")
				sb.WriteString("function global:fz-hist {\n")
				sb.WriteString("    if (-not (Get-Command fzf -CommandType Application -ErrorAction SilentlyContinue)) { Write-Host 'fzf not found.' -ForegroundColor Red; return }\n")
				sb.WriteString("    $hist = (Get-PSReadLineOption).HistorySavePath\n")
				sb.WriteString("    if (-not $hist -or -not (Test-Path -LiteralPath $hist)) { Write-Host 'No history file found.' -ForegroundColor Yellow; return }\n")
				sb.WriteString("    $pick = Get-Content -LiteralPath $hist -ErrorAction SilentlyContinue | Select-Object -Unique | fzf --tac\n")
				sb.WriteString("    if ($pick) { try { [Microsoft.PowerShell.PSConsoleReadLine]::Insert($pick) } catch { $pick | Set-Clipboard; Write-Host $pick } }\n")
				sb.WriteString("}\n")
			case "winbatched":
				// Use 'jnet' instead of 'net' to avoid shadowing C:\WINDOWS\system32\net.exe.
				sb.WriteString("function global:sys   { winbatched sys @args }\n")
				sb.WriteString("function global:jnet  { winbatched net @args }\n")
				sb.WriteString("function global:tools { winbatched tools @args }\n")
			}
		}
		sb.WriteString("$__juiceSw.Stop()\n")
		sb.WriteString("$global:JuiceBootMs = [math]::Round($__juiceSw.Elapsed.TotalMilliseconds, 2)\n")
		return sb.String()
	}
}

func cmdShortcuts(repoRoot string, cfg *state.Config, tel *telemetry.Store) int {
	rts := resolveModulesAndRuntime(repoRoot, cfg, tel)
	enabled := map[string]bool{}
	for _, rt := range rts {
		enabled[rt.Manifest.Name] = rt.Enabled
	}
	fmt.Println("\nTheSecretJuice v" + juiceVersion + " :: Native Shell Shortcuts")
	fmt.Println("  Core      : juice (bar/shop), juice-help, juice-tui, juice shortcuts, <mod>-help")
	if enabled["nav"] {
		fmt.Println("  Listings  : lb, ll, la, lt, lt3, lta, ltt, ld, lz, lm, lc, ldo, lf, lg, lperm, lr")
		fmt.Println("  Filters   : lmedia, lcode, ldoc, lst, lgrep <pat>, lbig [+|-]N [dir]")
		fmt.Println("  Navigate  : .., ..., ...., cdg <dir>, pj [root]")
		fmt.Println("  Zoxide    : zz <q>, zi, zlt <q>, zc <q>, ze <q>, z-, za")
		fmt.Println("  Bookmarks : bm, bm <name>, bm-add <name>, bm-list, bm-rm <name>, bm-cd <name>")
	}
	if enabled["git"] {
		fmt.Println("  Git       : g (jgit), g-status, g-log, g-branch")
	}
	if enabled["fzf"] {
		fmt.Println("  Fuzzy     : fz (jfzf), fz-procs, fz-hist")
	}
	if enabled["winbatched"] {
		fmt.Println("  System    : wb (winbatched), sys, jnet (avoids Windows net.exe), tools")
	}
	fmt.Println("  Tools     : mean-cli, docscan (pdfy), snips, acl, lock, sync, syncui")
	if enabled["ytdlp"] {
		fmt.Println("  Media     : yt (jytdlp)")
	} else {
		fmt.Println("  Media     : yt disabled (run: juice enable ytdlp)")
	}
	fmt.Println("\n  Note: 'lperm' replaces 'lp' to avoid PowerShell's built-in Out-Printer alias.")
	fmt.Println()
	return 0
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
