$ErrorActionPreference = "Stop"

# Detect architecture
$arch = "amd64" # Standard windows x64

$binaryName = "typer-windows-$arch.exe"
$downloadUrl = "https://github.com/mini-page/TheSecretJuice/releases/latest/download/$binaryName"

$installDir = "$HOME\AppData\Local\Programs\typer"
If (!(Test-Path $installDir)) {
    New-Item -ItemType Directory -Path $installDir | Out-Null
}

$targetPath = "$installDir\typer.exe"

Write-Host "Installing typer TUI..." -ForegroundColor Cyan
Write-Host "Downloading from: $downloadUrl" -ForegroundColor Gray

# Download binary
try {
    Invoke-RestMethod -Uri $downloadUrl -OutFile $targetPath
} catch {
    Write-Error "Failed to download typer. Please check your internet connection or repository releases."
    Exit 1
}

# Check if path is in environment
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($userPath -split ';' -notcontains $installDir) {
    Write-Host "Adding $installDir to User Path..." -ForegroundColor Gray
    [Environment]::SetEnvironmentVariable("Path", $userPath + ";$installDir", "User")
    $env:Path += ";$installDir"
}

Write-Host ""
Write-Host "✓ typer successfully installed at: $targetPath" -ForegroundColor Green
Write-Host "  Please restart your terminal and run 'typer' to start playing!" -ForegroundColor Yellow
Write-Host ""
