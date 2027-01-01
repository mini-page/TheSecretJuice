# ============================================================================
# search-enhance.ps1 — fzf, bat, ripgrep & fd Workflows
# Part of TheSecretJuice v5 (silent load, zero Invoke-Expression, PS 5.1 & 7+)
# ============================================================================

# ---------- Optional Smart `cat` Wrapper (keeps PS Get-Content flags intact) ----------
if ($global:JuiceConfig -and $global:JuiceConfig.overrideCat -eq $true -and (Get-JuiceToolPath 'bat')) {
    if (Test-Path 'Alias:\cat') {
        Remove-Item 'Alias:\cat' -Force -ErrorAction SilentlyContinue
    }
    function global:cat {
        $psFlags = @('-Raw', '-Encoding', '-TotalCount', '-Head', '-Tail', '-Wait', '-ReadCount', '-LiteralPath', '-Filter', '-Stream', '-Delimiter', '-ErrorAction', '-ea')
        $useGc = $false
        foreach ($a in $args) {
            if ($a -is [string] -and $a.StartsWith('-')) {
                foreach ($pf in $psFlags) {
                    if ($a -ieq $pf -or $a -like "${pf}:*") { $useGc = $true; break }
                }
            }
            if ($useGc) { break }
        }
        if ($useGc -or -not $args -or $args.Count -eq 0) {
            Microsoft.PowerShell.Management\Get-Content @args
        } else {
            & (Get-JuiceToolPath 'bat') --paging=never @args
        }
    }
}

# ---------- Syntax-Highlighted Preview ----------
function bcat {
    $bat = Get-JuiceToolPath 'bat'
    if ($bat) {
        & $bat @args
    } else {
        Write-Host "Tip: Install bat for syntax highlighting -> juice-add bat" -ForegroundColor DarkGray
        Get-Content @args
    }
}

function preview {
    param([Parameter(Mandatory)][string]$Path)
    if (-not (Test-Path -LiteralPath $Path)) {
        Write-Host "Path not found: $Path" -ForegroundColor Red
        return
    }
    if ((Get-Item -LiteralPath $Path).PSIsContainer) {
        $eza = Get-JuiceToolPath 'eza'
        if ($eza) { & $eza --icons --tree --level=2 --color=auto $Path }
        else { Get-ChildItem -LiteralPath $Path }
        return
    }
    if ($Path -match '\.md$' -and (Get-JuiceToolPath 'glow')) {
        & (Get-JuiceToolPath 'glow') $Path
        return
    }
    if ($Path -match '\.json$' -and (Get-JuiceToolPath 'jq')) {
        & (Get-JuiceToolPath 'jq') '.' $Path
        return
    }
    bcat --paging=auto $Path
}

# ---------- Fuzzy File Finder (fd + fzf + bat) ----------
function ff {
    param([string]$Query = '')
    $fzf = Get-JuiceToolPath 'fzf'
    if (-not $fzf) { Write-Host "fzf not installed -> juice-add fzf" -ForegroundColor Yellow; return }
    $fd = Get-JuiceToolPath 'fd'
    $bat = Get-JuiceToolPath 'bat'

    $fzfArgs = @('--height', '75%', '--reverse', '--border', '--prompt', 'file> ', '--header', 'Enter to pick | Esc to cancel')
    if ($bat) {
        $fzfArgs += @('--preview', 'bat --style=numbers --color=always --line-range :300 {}')
    }
    if ($Query) {
        $fzfArgs += @('--query', $Query)
    }

    $selection = if ($fd) {
        & $fd --type f --hidden --exclude .git --exclude node_modules | & $fzf @fzfArgs
    } else {
        Get-ChildItem -File -Recurse -ErrorAction SilentlyContinue | Select-Object -ExpandProperty FullName | & $fzf @fzfArgs
    }

    if (-not $selection) { return }
    Write-Host "`nSelected: $selection" -ForegroundColor Cyan
    Write-Host "  1. Open in editor   2. Preview   3. Copy path   4. Notepad   q. Cancel" -ForegroundColor White
    $act = Read-Host "Action (Enter=1)"
    switch ($act) {
        '2' { preview $selection }
        '3' { Set-Clipboard -Value $selection; Write-Host "Copied path to clipboard." -ForegroundColor Green }
        '4' { Start-Process -FilePath 'notepad.exe' -ArgumentList $selection }
        'q' { return }
        default {
            $code = Get-JuiceToolPath 'code'
            if ($code) { & $code $selection }
            else { Start-Process -FilePath 'notepad.exe' -ArgumentList $selection }
        }
    }
}

# ---------- Fuzzy Directory Jump (fd + fzf + eza) ----------
function fcd {
    param([string]$StartPath = '.')
    $fzf = Get-JuiceToolPath 'fzf'
    if (-not $fzf) { Write-Host "fzf not installed -> juice-add fzf" -ForegroundColor Yellow; return }
    $fd = Get-JuiceToolPath 'fd'
    $eza = Get-JuiceToolPath 'eza'

    $fzfArgs = @('--height', '50%', '--reverse', '--border', '--prompt', 'cd> ')
    if ($eza) { $fzfArgs += @('--preview', 'eza --icons --color=always -lh {}') }

    $target = if ($fd) {
        & $fd --type d --hidden --exclude .git --exclude node_modules . $StartPath | & $fzf @fzfArgs
    } else {
        Get-ChildItem -LiteralPath $StartPath -Directory -Recurse -ErrorAction SilentlyContinue | Select-Object -ExpandProperty FullName | & $fzf @fzfArgs
    }
    if ($target) {
        Set-Location -LiteralPath $target
        if (Get-Command lb -ErrorAction SilentlyContinue) { lb }
    }
}

# ---------- Fuzzy Ripgrep Content Search ----------
function fgrep {
    param([Parameter(Position = 0)][string]$Pattern = '')
    $rg = Get-JuiceToolPath 'rg'
    $fzf = Get-JuiceToolPath 'fzf'
    if (-not $rg -or -not $fzf) {
        Write-Host "Requires ripgrep + fzf -> juice-add ripgrep fzf" -ForegroundColor Yellow
        return
    }
    if (-not $Pattern) {
        $Pattern = Read-Host "Search text"
        if (-not $Pattern) { return }
    }

    $fzfArgs = @('--ansi', '--delimiter', ':', '--height', '80%', '--reverse', '--border', '--prompt', 'match> ')
    if (Get-JuiceToolPath 'bat') {
        $fzfArgs += @('--preview', 'bat --style=numbers --color=always --highlight-line {2} {1}', '--preview-window', '+{2}/2')
    }

    $pick = & $rg --line-number --no-heading --color=always --smart-case -- $Pattern | & $fzf @fzfArgs
    if (-not $pick) { return }

    # Strip ANSI escape codes before splitting path:line:text
    $clean = [regex]::Replace($pick, '\x1b\[[0-9;]*m', '')
    if ($clean -match '^([a-zA-Z]:[^:]+|[^:]+):(\d+):') {
        $file = $Matches[1]
        $line = $Matches[2]
        $code = Get-JuiceToolPath 'code'
        if ($code) {
            & $code -g "${file}:${line}"
        } else {
            Write-Host "$file (line $line)" -ForegroundColor Cyan
        }
    }
}

Set-Alias -Name 'rgg' -Value fgrep -ErrorAction SilentlyContinue

# ---------- Fuzzy Command History (safe: copy or confirm before running) ----------
function fh {
    $fzf = Get-JuiceToolPath 'fzf'
    if (-not $fzf) { Write-Host "fzf not installed -> juice-add fzf" -ForegroundColor Yellow; return }
    if (-not (Get-Command Get-PSReadLineOption -ErrorAction SilentlyContinue)) {
        Write-Host "PSReadLine not available." -ForegroundColor Yellow
        return
    }
    $histFile = (Get-PSReadLineOption).HistorySavePath
    if (-not $histFile -or -not (Test-Path -LiteralPath $histFile)) {
        Write-Host "No command history file found." -ForegroundColor Yellow
        return
    }
    $lines = @(Get-Content -LiteralPath $histFile -ErrorAction SilentlyContinue | Select-Object -Unique)
    if ($lines.Count -eq 0) { Write-Host "History is empty." -ForegroundColor Yellow; return }
    $selected = $lines | & $fzf --tac --height 50% --reverse --border --prompt 'history> ' --header 'Enter to select'
    if (-not $selected) { return }
    Write-Host "`nCommand: $selected" -ForegroundColor Cyan
    $ans = Read-Host "Copy to clipboard (c) or run now (r)? [c/r/n]"
    if ($ans -ieq 'c' -or [string]::IsNullOrWhiteSpace($ans)) {
        Set-Clipboard -Value $selected
        Write-Host "Copied to clipboard." -ForegroundColor Green
    } elseif ($ans -ieq 'r') {
        Invoke-Expression $selected
    }
}

# ---------- Safe Fuzzy Process Finder & Killer ----------
function fp {
    $fzf = Get-JuiceToolPath 'fzf'
    if (-not $fzf) { Write-Host "fzf not installed -> juice-add fzf" -ForegroundColor Yellow; return }
    $rows = Get-Process | Sort-Object WorkingSet64 -Descending | ForEach-Object {
        "{0,-7} {1,-26} {2,8:N1} MB" -f $_.Id, $_.ProcessName, ($_.WorkingSet64 / 1MB)
    }
    $pick = $rows | & $fzf --height 55% --reverse --border --prompt 'proc> ' --header 'Select process to inspect/kill (Esc to cancel)'
    if (-not $pick) { return }
    if ($pick -match '^\s*(\d+)\s+(\S+)') {
        $pidNum = [int]$Matches[1]
        $pname = $Matches[2]
        $confirm = Read-Host "Terminate '$pname' (PID $pidNum)? (y/N)"
        if ($confirm -ieq 'y') {
            Stop-Process -Id $pidNum -Force -ErrorAction Continue
            Write-Host "Terminated $pname ($pidNum)." -ForegroundColor Green
        }
    }
}

# ---------- Interactive Search Hub ----------
function fz {
    Write-Host "`nSearch & Fuzzy Hub (fzf)" -ForegroundColor Magenta
    Write-Host "  1. Find files (ff)          2. Search file text (fgrep)" -ForegroundColor White
    Write-Host "  3. Jump to directory (fcd)  4. Command history (fh)" -ForegroundColor White
    Write-Host "  5. Process killer (fp)      q. Cancel" -ForegroundColor White
    $c = Read-Host "`nChoice"
    switch ($c) {
        '1' { ff }
        '2' { fgrep }
        '3' { fcd }
        '4' { fh }
        '5' { fp }
        default { return }
    }
}

function search-help {
    Write-Host "`nsearch-enhance :: fzf, bat, ripgrep & fd" -ForegroundColor Magenta
    $catMode = if ($global:JuiceConfig -and $global:JuiceConfig.overrideCat -and (Get-JuiceToolPath 'bat')) { 'ON (bat with PS flag passthrough)' } else { 'OFF (run: juice-toggle cat on)' }
    Write-Host "  Smart cat override: $catMode`n" -ForegroundColor DarkGray
    Write-Host "  fz                 Interactive fuzzy launcher menu" -ForegroundColor Cyan
    Write-Host "  ff [query]         Find files (fd + fzf + bat preview)" -ForegroundColor Cyan
    Write-Host "  fcd [path]         Fuzzy cd into subdirectory (fd + fzf + eza)" -ForegroundColor Cyan
    Write-Host "  fgrep / rgg <text> Live ripgrep search + fzf + bat jump to line" -ForegroundColor Cyan
    Write-Host "  fh                 Fuzzy PowerShell history search (copy or run)" -ForegroundColor Cyan
    Write-Host "  fp                 Safe fuzzy process killer (confirms first)" -ForegroundColor Cyan
    Write-Host "  bcat <file>        Syntax-highlighted file viewer (bat)" -ForegroundColor Cyan
    Write-Host "  preview <path>     Smart preview (glow for .md, jq for .json, bat, eza)`n" -ForegroundColor Cyan
}
