# Deploy TheSecretJuice v4 binaries to ~/.juice/bin and refresh cached shell hook
param(
    [string]$BinDir = ''
)
$ErrorActionPreference = 'Stop'
$root = Split-Path $PSScriptRoot -Parent
$juiceHome = if ($env:JUICE_HOME) { $env:JUICE_HOME } else { Join-Path $HOME '.juice' }
if (-not $BinDir) { $BinDir = Join-Path $juiceHome 'bin' }

& (Join-Path $PSScriptRoot 'build-all.ps1') -OutDir $BinDir

$shellCacheDir = Join-Path $juiceHome 'shell'
New-Item -ItemType Directory -Path $shellCacheDir -Force | Out-Null
$juiceExe = Join-Path $BinDir 'juice.exe'
$initScript = & $juiceExe shell init pwsh | Out-String
Set-Content -LiteralPath (Join-Path $shellCacheDir 'juice.ps1') -Value $initScript -Encoding UTF8

Write-Host "`nDeployed TheSecretJuice v4!" -ForegroundColor Green
Write-Host "  Binaries   : $BinDir" -ForegroundColor Cyan
Write-Host "  Shell cache: $(Join-Path $shellCacheDir 'juice.ps1')" -ForegroundColor Cyan
Write-Host "`nAdd this line to your `$PROFILE to activate:" -ForegroundColor Yellow
Write-Host "  if (Test-Path `"$shellCacheDir\juice.ps1`") { . `"$shellCacheDir\juice.ps1`" }`n" -ForegroundColor White
