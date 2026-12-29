# go-muscles-enhance.ps1
# Optional zero-bloat wrappers for mini-page Go CLI/TUI muscles:
#   - sniprun / snips (https://github.com/mini-page/sniprun.git)
#   - typer           (https://github.com/mini-page/typer.git)
#   - mean (mean-cli) (https://github.com/mini-page/mean-cli.git)

function Invoke-GoMuscle {
    param(
        [Parameter(Mandatory)][string]$BinName,
        [Parameter(Mandatory)][string]$RepoName,
        [string]$GoInstallTarget,
        [string[]]$LocalCandidates = @(),
        $PassArgs
    )

    $cmd = Get-Command $BinName -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1
    $exe = if ($cmd) { $cmd.Source } else {
        $LocalCandidates | Where-Object { Test-Path -LiteralPath $_ } | Select-Object -First 1
    }

    if (-not $exe) {
        Write-Host "'$BinName' ($RepoName) is not installed yet." -ForegroundColor Yellow
        $ans = Read-Host "Install $RepoName now via 'go install'? (Y/N)"
        if ($ans -match '^(?i)y(es)?$') {
            if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
                Write-Host "Go is not installed. Run Install-Prereqs.ps1 or install from https://go.dev/dl/" -ForegroundColor Red
                return
            }
            Write-Host "Installing $GoInstallTarget ..." -ForegroundColor Cyan
            go install $GoInstallTarget
            if ($LASTEXITCODE -ne 0) { return }
            $cmd = Get-Command $BinName -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1
            if ($cmd) { $exe = $cmd.Source }
        } else {
            return
        }
    }

    if ($exe) {
        if ($PassArgs) { & $exe @PassArgs } else { & $exe }
    }
}

function sniprun {
    param([Parameter(ValueFromRemainingArguments = $true)]$Args)
    Invoke-GoMuscle -BinName 'sniprun' -RepoName 'mini-page/sniprun' `
        -GoInstallTarget 'github.com/mini-page/sniprun@latest' `
        -LocalCandidates @("$env:LOCALAPPDATA\sniprun\bin\sniprun.exe", "$env:USERPROFILE\go\bin\sniprun.exe") `
        -PassArgs $Args
}

function typer {
    param([Parameter(ValueFromRemainingArguments = $true)]$Args)
    Invoke-GoMuscle -BinName 'typer' -RepoName 'mini-page/typer' `
        -GoInstallTarget 'github.com/mini-page/typer@latest' `
        -LocalCandidates @("$env:LOCALAPPDATA\Programs\typer\typer.exe", "$env:USERPROFILE\go\bin\typer.exe") `
        -PassArgs $Args
}

function mean {
    param([Parameter(ValueFromRemainingArguments = $true)]$Args)
    Invoke-GoMuscle -BinName 'mean' -RepoName 'mini-page/mean-cli' `
        -GoInstallTarget 'github.com/mini-page/mean-cli/cmd/mean@latest' `
        -LocalCandidates @("$env:LOCALAPPDATA\Programs\mean\mean.exe", "$env:USERPROFILE\go\bin\mean.exe") `
        -PassArgs $Args
}

Set-Alias -Name 'snips' -Value 'sniprun' -Scope Global -Force -ErrorAction SilentlyContinue
Set-Alias -Name 'mean-cli' -Value 'mean' -Scope Global -Force -ErrorAction SilentlyContinue
