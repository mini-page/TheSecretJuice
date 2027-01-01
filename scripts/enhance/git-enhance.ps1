# ============================================================================
# git-enhance.ps1 — Fast Git Shortcuts, fzf Branch/Log & Delta Diff
# Part of TheSecretJuice v5 (silent load, PS 5.1 & 7+ compatible)
# ============================================================================

function Test-JuiceGitRepo {
    $git = Get-JuiceToolPath 'git'
    if (-not $git) { Write-Host "git not installed -> juice-add git" -ForegroundColor Yellow; return $false }
    & $git rev-parse --is-inside-work-tree 2>$null | Out-Null
    if ($LASTEXITCODE -ne 0) {
        Write-Host "Not inside a git repository." -ForegroundColor Red
        return $false
    }
    return $true
}

function gs {
    $git = Get-JuiceToolPath 'git'
    if (-not $git) { Write-Host "git not installed -> juice-add git" -ForegroundColor Yellow; return }
    & $git status -sb @args
}

function gd {
    $git = Get-JuiceToolPath 'git'
    if (-not $git) { Write-Host "git not installed -> juice-add git" -ForegroundColor Yellow; return }
    $delta = Get-JuiceToolPath 'delta'
    if ($delta) {
        & $git -c core.pager=delta diff @args
    } else {
        & $git diff @args
    }
}

function ga {
    if (-not (Test-JuiceGitRepo)) { return }
    $git = Get-JuiceToolPath 'git'
    if ($args -and $args.Count -gt 0) {
        & $git add @args
        return
    }
    $fzf = Get-JuiceToolPath 'fzf'
    if (-not $fzf) {
        & $git status -sb
        Write-Host "Tip: Install fzf for interactive multi-select staging -> juice-add fzf" -ForegroundColor DarkGray
        return
    }
    $files = @(& $git status --porcelain | ForEach-Object { if ($_.Length -gt 3) { $_.Substring(3).Trim() } })
    if ($files.Count -eq 0) { Write-Host "Working tree is clean." -ForegroundColor Green; return }
    $preview = if (Get-JuiceToolPath 'delta') { 'git diff -- {} | delta --paging=never' } else { 'git diff --color=always -- {}' }
    $picked = @($files | & $fzf -m --height 60% --reverse --border --preview $preview --header 'Tab to multi-select | Enter to stage')
    if ($picked.Count -gt 0) {
        & $git add -- @picked
        Write-Host "Staged $($picked.Count) file(s)." -ForegroundColor Green
    }
}

function gb {
    if (-not (Test-JuiceGitRepo)) { return }
    $git = Get-JuiceToolPath 'git'
    $fzf = Get-JuiceToolPath 'fzf'
    if (-not $fzf) { & $git branch -a; return }
    $branch = & $git branch --all --color=always | & $fzf --ansi --height 45% --reverse --border --header 'Select branch to checkout'
    if (-not $branch) { return }
    $clean = [regex]::Replace($branch, '\x1b\[[0-9;]*m', '').Trim()
    $clean = $clean -replace '^\*\s*', ''
    $clean = $clean -replace '^remotes/[^/]+/', ''
    if ($clean -and $clean -notmatch '->') {
        & $git checkout $clean
    }
}

function gl {
    if (-not (Test-JuiceGitRepo)) { return }
    $git = Get-JuiceToolPath 'git'
    $fzf = Get-JuiceToolPath 'fzf'
    if (-not $fzf) {
        & $git log --graph --oneline --decorate -n 25
        return
    }
    $preview = if (Get-JuiceToolPath 'delta') { 'echo {} | grep -oE "[0-9a-f]{7,}" | head -n1 | xargs -r git show | delta --paging=never' } else { 'git log -1 --stat --color=always $(echo {} | grep -oE "[0-9a-f]{7,}" | head -n1)' }
    if ($env:OS -match 'Windows') {
        & $git log --graph --oneline --decorate --all --color=always | & $fzf --ansi --height 80% --reverse --border --header 'Git Log (Esc/q to exit)'
    } else {
        & $git log --graph --oneline --decorate --all --color=always | & $fzf --ansi --height 80% --reverse --border --preview $preview --header 'Git Log (Esc/q to exit)'
    }
}

function gc-wiz {
    if (-not (Test-JuiceGitRepo)) { return }
    $git = Get-JuiceToolPath 'git'
    $staged = & $git diff --cached --name-only
    if (-not $staged) {
        Write-Host "No staged changes. Run 'ga' first." -ForegroundColor Yellow
        return
    }
    Write-Host "`nConventional Commit Type:" -ForegroundColor Cyan
    Write-Host "  1. feat  2. fix  3. docs  4. style  5. refactor  6. perf  7. test  8. chore" -ForegroundColor White
    $tc = Read-Host "Choice (1-8, default=8)"
    $type = switch ($tc) {
        '1' { 'feat' }
        '2' { 'fix' }
        '3' { 'docs' }
        '4' { 'style' }
        '5' { 'refactor' }
        '6' { 'perf' }
        '7' { 'test' }
        default { 'chore' }
    }
    $scope = Read-Host "Scope (optional)"
    $msg = Read-Host "Message (required)"
    if ([string]::IsNullOrWhiteSpace($msg)) { Write-Host "Aborted: message required." -ForegroundColor Red; return }
    $full = if ($scope) { "${type}(${scope}): $msg" } else { "${type}: $msg" }
    Write-Host "Commit: $full" -ForegroundColor Yellow
    $ok = Read-Host "Commit now? (Y/n)"
    if ($ok -ine 'n') {
        & $git commit -m $full
    }
}

function gsync {
    if (-not (Test-JuiceGitRepo)) { return }
    $git = Get-JuiceToolPath 'git'
    $branch = (& $git branch --show-current).Trim()
    if (-not $branch) { Write-Host "Detached HEAD; aborting sync." -ForegroundColor Red; return }
    Write-Host "Syncing origin/$branch..." -ForegroundColor Cyan
    & $git pull origin $branch
    if ($LASTEXITCODE -eq 0) {
        & $git push origin $branch
    }
}

function glg {
    $lg = Get-JuiceToolPath 'lazygit'
    if ($lg) { & $lg @args }
    else { Write-Host "lazygit not installed -> juice-add lazygit" -ForegroundColor Yellow }
}

# Interactive launcher when called with no args; clean git passthrough when args are given!
function g {
    $git = Get-JuiceToolPath 'git'
    if (-not $git) { Write-Host "git not installed -> juice-add git" -ForegroundColor Yellow; return }
    if ($args -and $args.Count -gt 0) {
        & $git @args
        return
    }
    if (-not (Test-JuiceGitRepo)) { return }
    Write-Host "`ngit-enhance :: Interactive" -ForegroundColor Magenta
    Write-Host "  1. Status (gs)           2. Interactive stage (ga)" -ForegroundColor White
    Write-Host "  3. Guided commit (gc-wiz) 4. Branch switcher (gb)" -ForegroundColor White
    Write-Host "  5. Log graph (gl)        6. Diff (gd)" -ForegroundColor White
    Write-Host "  7. Sync pull/push (gsync) 8. lazygit (glg)" -ForegroundColor White
    $c = Read-Host "`nChoice (q=quit)"
    switch ($c) {
        '1' { gs }
        '2' { ga }
        '3' { gc-wiz }
        '4' { gb }
        '5' { gl }
        '6' { gd }
        '7' { gsync }
        '8' { glg }
        default { return }
    }
}

function git-help {
    Write-Host "`ngit-enhance :: Lightweight Git Helpers" -ForegroundColor Magenta
    Write-Host "  g [args...]   Interactive menu (no args) OR direct git passthrough" -ForegroundColor Cyan
    Write-Host "  gs            Short branch status (git status -sb)" -ForegroundColor Cyan
    Write-Host "  ga [files]    Interactive fzf multi-file staging (with delta preview)" -ForegroundColor Cyan
    Write-Host "  gd [args]     git diff (uses delta if installed)" -ForegroundColor Cyan
    Write-Host "  gb            Fuzzy branch switcher (fzf)" -ForegroundColor Cyan
    Write-Host "  gl            Decorated graph log in fzf" -ForegroundColor Cyan
    Write-Host "  gc-wiz        Guided Conventional Commit wizard" -ForegroundColor Cyan
    Write-Host "  gsync         Pull & push current branch on origin" -ForegroundColor Cyan
    Write-Host "  glg           Launch lazygit TUI`n" -ForegroundColor Cyan
}
