# Help-Summary.ps1
# Part of TheSecretJuice - Core Pack
# Structured TUI Master Help & Interactive Launcher for TheSecretJuice

if (-not (Get-Command Get-JuiceRegistry -ErrorAction SilentlyContinue)) {
    $helperPath = Join-Path (Split-Path $PSScriptRoot -Parent) "Core\Juice-Helpers.ps1"
    if (-not (Test-Path $helperPath)) { $helperPath = Join-Path $PSScriptRoot "Juice-Helpers.ps1" }
    if (Test-Path $helperPath) { . $helperPath }
}

function juice-help {
    param(
        [Parameter(Position = 0)][string]$Tool,
        [switch]$Interactive
    )

    $registry = Get-JuiceRegistry

    # Direct module/tool help lookup
    if ($Tool) {
        $key = $Tool.ToLower()
        $match = $registry | Where-Object { $_.Name -eq $key -or $_.Commands -contains $key -or $_.Aliases.ContainsKey($key) } | Select-Object -First 1

        if ($match) {
            if ($match.HelpCmd -and (Get-Command $match.HelpCmd -ErrorAction SilentlyContinue)) {
                & $match.HelpCmd
                return
            }
            Write-JuiceBanner -Title "Module :: $($match.Name)"
            Write-Host "  Category : " -NoNewline -ForegroundColor Gray; Write-Host $match.Category -ForegroundColor Cyan
            Write-Host "  Summary  : " -NoNewline -ForegroundColor Gray; Write-Host $match.Desc -ForegroundColor White
            Write-Host "  Commands : " -NoNewline -ForegroundColor Gray; Write-Host ($match.Commands -join ', ') -ForegroundColor Green
            if ($match.Aliases.Count -gt 0) {
                Write-Host "  Aliases  : " -NoNewline -ForegroundColor Gray; Write-Host ($match.Aliases.Keys -join ', ') -ForegroundColor Yellow
            }
            Write-Host "  Load Cmd : " -NoNewline -ForegroundColor Gray; Write-Host "run steroid $($match.Name)" -ForegroundColor Magenta
            Write-Host ""
            return
        }

        $helpCmd = "$Tool-help"
        if (Get-Command $helpCmd -ErrorAction SilentlyContinue) {
            & $helpCmd
            return
        }
        Write-Host "No module or help found for '$Tool'. Run 'juice-help' to list all modules." -ForegroundColor Yellow
        return
    }

    # Interactive TUI mode (uses fzf if requested or available with -Interactive)
    if ($Interactive) {
        if (-not (Get-Command fzf -ErrorAction SilentlyContinue)) {
            Write-Host "Interactive TUI requires 'fzf'. Run Install-Prereqs.ps1 or use 'juice-help' without -Interactive." -ForegroundColor Yellow
        } else {
            $rows = $registry | ForEach-Object {
                $cmds = ($_.Commands | Select-Object -First 4) -join ', '
                "{0,-10} | {1,-7} | {2,-28} | {3}" -f $_.Name, $_.Category, $cmds, $_.Desc
            }
            $picked = $rows | fzf --height 55% --reverse --border --header "TheSecretJuice TUI — Enter to load & inspect module" --prompt "juice> "
            if ($picked) {
                $modName = ($picked -split '\|')[0].Trim()
                if (Get-Command run -ErrorAction SilentlyContinue) {
                    run steroid $modName
                }
                juice-help $modName
            }
            return
        }
    }

    # Structured TUI table output
    Write-JuiceBanner -Title "TheSecretJuice :: Command Hub"
    Write-Host "  Fast modular PowerShell steroid suite (lazy-loaded by default)" -ForegroundColor DarkCyan
    Write-Host ""

    $loadedSet = if ($script:JuiceLoaded) { $script:JuiceLoaded } else { @() }

    foreach ($group in ($registry | Group-Object Category)) {
        Write-Host "  ┌─ $($group.Name.ToUpper()) ────────────────────────────────────────────────────────" -ForegroundColor Magenta
        foreach ($m in $group.Group) {
            $isLoaded = $loadedSet -contains $m.Name
            $badge    = if ($isLoaded) { "[LIVE]" } else { "[LAZY]" }
            $badgeCol = if ($isLoaded) { "Green" } else { "DarkGray" }
            $primary  = $m.Commands[0]
            Write-Host "  │ " -NoNewline -ForegroundColor Magenta
            Write-Host ($m.Name.PadRight(10)) -NoNewline -ForegroundColor Cyan
            Write-Host $badge.PadRight(8) -NoNewline -ForegroundColor $badgeCol
            Write-Host ($primary.PadRight(22)) -NoNewline -ForegroundColor Yellow
            Write-Host $m.Desc -ForegroundColor Gray
        }
        Write-Host "  └───────────────────────────────────────────────────────────────────────" -ForegroundColor Magenta
    }

    Write-Host ""
    Write-Host "  Quick Actions:" -ForegroundColor Yellow
    Write-Host "    juice bar                " -NoNewline -ForegroundColor Green; Write-Host "Open interactive Muscle Rack to install standalone tools" -ForegroundColor Gray
    Write-Host "    juice add <muscle...>    " -NoNewline -ForegroundColor Green; Write-Host "Install muscle(s) on demand (e.g. 'juice add sniprun asllock')" -ForegroundColor Gray
    Write-Host "    juice upgrade / flex     " -NoNewline -ForegroundColor Green; Write-Host "Upgrade installed muscles or check gains" -ForegroundColor Gray
    Write-Host "    run steroid              " -NoNewline -ForegroundColor Green; Write-Host "Load ALL plugins & wrappers with progress bar" -ForegroundColor Gray
    Write-Host "    run steroid <module...>  " -NoNewline -ForegroundColor Green; Write-Host "Load specific module(s), e.g. 'run steroid nav winbatched'" -ForegroundColor Gray
    Write-Host "    juice-help <module>      " -NoNewline -ForegroundColor Green; Write-Host "Show detailed help for a module (e.g. 'juice-help nav')" -ForegroundColor Gray
    Write-Host "    juice-help -Interactive  " -NoNewline -ForegroundColor Green; Write-Host "Launch fzf TUI module picker" -ForegroundColor Gray
    Write-Host ""
}

Set-Alias -Name "juice-tui" -Value juice-help -Force -ErrorAction SilentlyContinue
