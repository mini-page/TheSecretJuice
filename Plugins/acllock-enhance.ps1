# acllock-enhance.ps1
# Thin wrapper around mini-page/asllock (https://github.com/mini-page/asllock.git)
# Keeps TheSecretJuice lightweight while using the full standalone ASLLock engine.

$script:JuiceRoot   = Split-Path $PSScriptRoot -Parent
$script:VendorAsl   = Join-Path $script:JuiceRoot 'Vendor\asllock\acllock.ps1'
$script:ProgramAsl  = Join-Path $env:ProgramFiles 'acllock\acllock.ps1'
$script:AslRepoUrl  = 'https://github.com/mini-page/asllock.git'

function Resolve-AclLockScript {
    foreach ($candidate in @($script:VendorAsl, $script:ProgramAsl)) {
        if ($candidate -and (Test-Path -LiteralPath $candidate)) {
            return $candidate
        }
    }
    return $null
}

function Install-AclLock {
    param([switch]$Force)
    $targetDir = Split-Path $script:VendorAsl -Parent
    if ((Test-Path -LiteralPath $targetDir) -and -not $Force) {
        Write-Host "ASLLock already installed at: $targetDir" -ForegroundColor Green
        return $true
    }
    if (-not (Get-Command git -ErrorAction SilentlyContinue)) {
        Write-Host "Git is required to fetch ASLLock. Run Install-Prereqs.ps1 first." -ForegroundColor Red
        return $false
    }
    New-Item -ItemType Directory -Path (Split-Path $targetDir -Parent) -Force | Out-Null
    if (Test-Path -LiteralPath $targetDir) {
        Remove-Item -LiteralPath $targetDir -Recurse -Force
    }
    Write-Host "Fetching ASLLock from $script:AslRepoUrl ..." -ForegroundColor Cyan
    git clone --depth 1 $script:AslRepoUrl $targetDir
    return ($LASTEXITCODE -eq 0)
}

function acllock {
    param([Parameter(ValueFromRemainingArguments = $true)]$PassThruArgs)

    $entry = Resolve-AclLockScript
    if (-not $entry) {
        Write-Host "ASLLock is not installed locally yet." -ForegroundColor Yellow
        $ans = Read-Host "Clone mini-page/asllock into Vendor\asllock now? (Y/N)"
        if ($ans -match '^(?i)y(es)?$') {
            if (-not (Install-AclLock)) { return }
            $entry = Resolve-AclLockScript
        } else {
            Write-Host "Cancelled. Run 'Install-AclLock' anytime." -ForegroundColor Gray
            return
        }
    }

    if (-not $PassThruArgs -or $PassThruArgs.Count -eq 0) {
        & $entry tui
    } else {
        & $entry @PassThruArgs
    }
}

function acl-help {
    if (Get-Command Show-JuiceHelp -ErrorAction SilentlyContinue) {
        Show-JuiceHelp -Title "ASLLock Wrapper (mini-page/asllock)" -Commands @(
            @{ Cmd = "acllock"; Desc = "Launch ASLLock interactive TUI" },
            @{ Cmd = "acllock lock <path>"; Desc = "Lock file/folder (-DryRun, -Recursive, -Note, -Force)" },
            @{ Cmd = "acllock unlock <path>"; Desc = "Unlock file/folder (-Force, -DryRun)" },
            @{ Cmd = "acllock status <path>"; Desc = "Check lock status (-Json)" },
            @{ Cmd = "acllock auth enable"; Desc = "Enable Windows Credential Manager password gate" },
            @{ Cmd = "acllock backup/restore"; Desc = "Backup or restore NTFS ACLs" },
            @{ Cmd = "Install-AclLock"; Desc = "Install/update ASLLock from GitHub" }
        )
    } else {
        & (Resolve-AclLockScript) help
    }
}

Set-Alias -Name "acl" -Value "acllock" -Force -ErrorAction SilentlyContinue
Set-Alias -Name "lock" -Value "acllock" -Force -ErrorAction SilentlyContinue
