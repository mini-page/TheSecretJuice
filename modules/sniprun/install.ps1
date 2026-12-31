# sniprun / snips Windows Installer
$ErrorActionPreference = 'Stop'

$InstallDir = Join-Path $env:LOCALAPPDATA 'sniprun\bin'
New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null

$ExePath  = Join-Path $InstallDir 'sniprun.exe'
$ShimPath = Join-Path $InstallDir 'snips.cmd'

Write-Host "Building sniprun..." -ForegroundColor Cyan
go build -o $ExePath .

"@echo off`r`n`"%~dp0sniprun.exe`" %*`r`n" | Set-Content -LiteralPath $ShimPath -Encoding ASCII

$userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
if ($userPath -notlike "*$InstallDir*") {
    [Environment]::SetEnvironmentVariable('Path', "$userPath;$InstallDir", 'User')
    $env:Path = "$env:Path;$InstallDir"
}

Write-Host "Installed sniprun + snips to $InstallDir" -ForegroundColor Green
