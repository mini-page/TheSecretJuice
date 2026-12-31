# syncmaster-enhance.ps1
# Optional wrapper for mini-page/SyncMaster (https://github.com/mini-page/SyncMaster.git)

$script:JuiceRoot   = Split-Path $PSScriptRoot -Parent
$script:VendorSync  = Join-Path $script:JuiceRoot 'Vendor\SyncMaster\SyncMaster.psd1'
$script:SyncRepo    = 'https://github.com/mini-page/SyncMaster.git'

function Resolve-SyncMasterModule {
    if (Test-Path -LiteralPath $script:VendorSync) { return $script:VendorSync }
    $installed = Get-Module -ListAvailable SyncMaster | Select-Object -First 1
    if ($installed) { return $installed.Path }
    return $null
}

function Install-SyncMaster {
    param([switch]$Force)
    $targetDir = Split-Path $script:VendorSync -Parent
    if ((Test-Path -LiteralPath $targetDir) -and -not $Force) {
        Write-Host "SyncMaster already installed at: $targetDir" -ForegroundColor Green
        return $true
    }
    if (-not (Get-Command git -ErrorAction SilentlyContinue)) {
        Write-Host "Git is required to fetch SyncMaster." -ForegroundColor Red
        return $false
    }
    New-Item -ItemType Directory -Path (Split-Path $targetDir -Parent) -Force | Out-Null
    if (Test-Path -LiteralPath $targetDir) { Remove-Item -LiteralPath $targetDir -Recurse -Force }
    git clone --depth 1 $script:SyncRepo $targetDir
    return ($LASTEXITCODE -eq 0)
}

function syncmaster {
    $mod = Resolve-SyncMasterModule
    if (-not $mod) {
        Write-Host "SyncMaster is optional and not installed yet." -ForegroundColor Yellow
        $ans = Read-Host "Clone mini-page/SyncMaster into Vendor\SyncMaster now? (Y/N)"
        if ($ans -match '^(?i)y(es)?$') {
            if (-not (Install-SyncMaster)) { return }
            $mod = Resolve-SyncMasterModule
        } else {
            return
        }
    }
    Import-Module $mod -Force -Global
    Start-SyncMasterUI
}

Set-Alias -Name 'sync'   -Value 'syncmaster' -Scope Global -Force -ErrorAction SilentlyContinue
Set-Alias -Name 'syncui' -Value 'syncmaster' -Scope Global -Force -ErrorAction SilentlyContinue
