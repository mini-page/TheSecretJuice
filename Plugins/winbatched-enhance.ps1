# winbatched-enhance.ps1
# Optional standalone & grouped wrapper for mini-page/WinBatched
# Repo: https://github.com/mini-page/WinBatched.git
# Not loaded by default — opt in via: `run steroid winbatched` or `winbatched`

$script:JuiceRoot      = Split-Path $PSScriptRoot -Parent
$script:WinBatchedDir  = Join-Path $script:JuiceRoot 'Vendor\WinBatched'
$script:ProgramWb      = Join-Path $env:ProgramFiles 'WinBatched'
$script:WinBatchedRepo = 'https://github.com/mini-page/WinBatched.git'

function Resolve-WinBatchedEntry {
    foreach ($dir in @($script:WinBatchedDir, $script:ProgramWb)) {
        $entry = Join-Path $dir 'winbatched.ps1'
        if (Test-Path -LiteralPath $entry) { return $entry }
    }
    return $null
}

function Install-WinBatched {
    param([switch]$Force)
    if ((Test-Path -LiteralPath $script:WinBatchedDir) -and -not $Force) {
        Write-Host "WinBatched already installed at: $script:WinBatchedDir" -ForegroundColor Green
        return $true
    }
    if (-not (Get-Command git -ErrorAction SilentlyContinue)) {
        Write-Host "Git is required to fetch WinBatched. Run Install-Prereqs.ps1 first." -ForegroundColor Red
        return $false
    }
    New-Item -ItemType Directory -Path (Split-Path $script:WinBatchedDir -Parent) -Force | Out-Null
    if (Test-Path -LiteralPath $script:WinBatchedDir) {
        Remove-Item -LiteralPath $script:WinBatchedDir -Recurse -Force
    }
    Write-Host "Fetching WinBatched from $script:WinBatchedRepo ..." -ForegroundColor Cyan
    git clone --depth 1 $script:WinBatchedRepo $script:WinBatchedDir
    return ($LASTEXITCODE -eq 0)
}

function winbatched {
    param(
        [Parameter(Position = 0)][string]$Target = 'tui',
        [Parameter(Position = 1, ValueFromRemainingArguments = $true)]$PassArgs,
        [switch]$Install
    )

    if ($Install -or ($Target -eq 'install')) {
        Install-WinBatched -Force:$Install | Out-Null
        return
    }

    if ($Target -in @('help', '-h', '--help')) {
        winbatched-help
        return
    }

    $entry = Resolve-WinBatchedEntry
    if (-not $entry) {
        Write-Host "WinBatched pack is optional and not installed yet." -ForegroundColor Yellow
        $ans = Read-Host "Clone mini-page/WinBatched into Vendor\WinBatched now? (Y/N)"
        if ($ans -match '^(?i)y(es)?$') {
            if (-not (Install-WinBatched)) { return }
            $entry = Resolve-WinBatchedEntry
        } else {
            Write-Host "Skipped. Run 'winbatched -Install' anytime." -ForegroundColor Gray
            return
        }
    }

    if ($PassArgs) {
        & $entry $Target @PassArgs
    } else {
        & $entry $Target
    }
}

function winbatched-help {
    if (Get-Command Show-JuiceHelp -ErrorAction SilentlyContinue) {
        Show-JuiceHelp -Title "WinBatched (Optional Pack)" -Commands @(
            @{ Cmd = "winbatched"; Desc = "Interactive fzf picker for all .bat & .ps1 tools" },
            @{ Cmd = "winbatched <group>"; Desc = "Browse/run by group (apps, dev, net, sys, cleanup, registry, utils)" },
            @{ Cmd = "winbatched <name>"; Desc = "Run a tool directly (e.g. apps, sys, net, update, clear-temp)" },
            @{ Cmd = "winbatched list"; Desc = "List all available .bat & .ps1 tools" },
            @{ Cmd = "winbatched -Install"; Desc = "Install/update WinBatched from GitHub" }
        )
    }
}
