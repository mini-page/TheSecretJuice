# Release builder for TheSecretJuice v4
# Produces:
#   - Individual standalone release binaries (e.g. pdfy-windows-amd64.exe, mean-windows-amd64.exe, ...)
#   - Full wrapper bundle ZIP (TheSecretJuice-v<ver>-windows-amd64.zip) with juice.exe + all tools
#   - SHA-256 checksums.txt for every release asset
param(
    [string]$Version = '4.0.1',
    [string]$OutDir  = '',
    [switch]$CrossPlatform
)
$ErrorActionPreference = 'Stop'
$root = Split-Path $PSScriptRoot -Parent
if (-not $OutDir) { $OutDir = Join-Path $root 'dist' }
if (Test-Path -LiteralPath $OutDir) { Remove-Item -LiteralPath $OutDir -Recurse -Force }
New-Item -ItemType Directory -Path $OutDir -Force | Out-Null

$env:GOWORK = 'off'
$env:CGO_ENABLED = '0'

$targets = @(
    @{ Name = 'juice';      Dir = 'cmd\juice';          Pkg = '.';                WinOnly = $false },
    @{ Name = 'mean';       Dir = 'modules\mean';       Pkg = './cmd/mean';       WinOnly = $false },
    @{ Name = 'typer';      Dir = 'modules\typer';      Pkg = '.';                WinOnly = $false },
    @{ Name = 'sniprun';    Dir = 'modules\sniprun';    Pkg = '.';                WinOnly = $false },
    @{ Name = 'pdfy';       Dir = 'modules\pdfy';       Pkg = './cmd/pdfy';       WinOnly = $false },
    @{ Name = 'acllock';    Dir = 'modules\acllock';    Pkg = './cmd/acllock';    WinOnly = $true  },
    @{ Name = 'syncmaster'; Dir = 'modules\syncmaster'; Pkg = './cmd/syncmaster'; WinOnly = $true  },
    @{ Name = 'winbatched'; Dir = 'modules\winbatched'; Pkg = './cmd/winbatched'; WinOnly = $true  },
    @{ Name = 'jgit';       Dir = 'modules\git';        Pkg = './cmd/jgit';       WinOnly = $false },
    @{ Name = 'jnav';       Dir = 'modules\nav';        Pkg = './cmd/jnav';       WinOnly = $false },
    @{ Name = 'jfzf';       Dir = 'modules\fzf';        Pkg = './cmd/jfzf';       WinOnly = $false },
    @{ Name = 'jcipher';    Dir = 'modules\cipher';     Pkg = './cmd/jcipher';    WinOnly = $true  },
    @{ Name = 'jytdlp';     Dir = 'modules\ytdlp';      Pkg = './cmd/jytdlp';     WinOnly = $false },
    @{ Name = 'jprofile';   Dir = 'modules\profile';    Pkg = './cmd/jprofile';   WinOnly = $true  }
)

$platforms = @(
    @{ GOOS = 'windows'; GOARCH = 'amd64'; Ext = '.exe' }
)
if ($CrossPlatform) {
    $platforms += @(
        @{ GOOS = 'linux';  GOARCH = 'amd64'; Ext = '' },
        @{ GOOS = 'linux';  GOARCH = 'arm64'; Ext = '' },
        @{ GOOS = 'darwin'; GOARCH = 'amd64'; Ext = '' },
        @{ GOOS = 'darwin'; GOARCH = 'arm64'; Ext = '' }
    )
}

$winBundleDir = Join-Path $OutDir "bundle-windows-amd64"
New-Item -ItemType Directory -Path $winBundleDir -Force | Out-Null

foreach ($plat in $platforms) {
    $env:GOOS   = $plat.GOOS
    $env:GOARCH = $plat.GOARCH
    Write-Host "`n=== Building $($plat.GOOS)/$($plat.GOARCH) ===" -ForegroundColor Magenta

    foreach ($t in $targets) {
        if ($t.WinOnly -and $plat.GOOS -ne 'windows') { continue }
        $asset = "$($t.Name)-$($plat.GOOS)-$($plat.GOARCH)$($plat.Ext)"
        $outPath = Join-Path $OutDir $asset
        Write-Host "  -> $asset" -ForegroundColor Cyan
        Push-Location (Join-Path $root $t.Dir)
        try {
            go build -buildvcs=false -trimpath -ldflags "-s -w" -o $outPath $t.Pkg
            if ($LASTEXITCODE -ne 0) { throw "Build failed for $asset" }
        } finally {
            Pop-Location
        }
        if ($plat.GOOS -eq 'windows' -and $plat.GOARCH -eq 'amd64') {
            Copy-Item -LiteralPath $outPath -Destination (Join-Path $winBundleDir "$($t.Name).exe") -Force
        }
    }
}

# Add shell hook, winbatched scripts & README into the full all-in-one wrapper bundle ZIP
# Place hook under shell\ so juice.ps1 never shadows juice.exe in PowerShell when unzipped onto PATH
$bundleShellDir = Join-Path $winBundleDir 'shell'
New-Item -ItemType Directory -Path $bundleShellDir -Force | Out-Null
Copy-Item -LiteralPath (Join-Path $root 'shell\juice.ps1') -Destination (Join-Path $bundleShellDir 'juice.ps1') -Force
Copy-Item -LiteralPath (Join-Path $root 'README.md') -Destination (Join-Path $winBundleDir 'README.md') -Force
Copy-Item -LiteralPath (Join-Path $root 'modules\winbatched\scripts') -Destination (Join-Path $winBundleDir 'scripts') -Recurse -Force
$bundleZip = Join-Path $OutDir "TheSecretJuice-v$Version-windows-amd64.zip"
Compress-Archive -Path "$winBundleDir\*" -DestinationPath $bundleZip -Force
Remove-Item -LiteralPath $winBundleDir -Recurse -Force

# Generate SHA-256 checksums for every release asset (PS 5.1 + PS 7 compatible)
$sha = [System.Security.Cryptography.SHA256]::Create()
$checksumLines = Get-ChildItem -LiteralPath $OutDir -File | Where-Object { $_.Name -ne 'checksums.txt' } | Sort-Object Name | ForEach-Object {
    $fs = [System.IO.File]::OpenRead($_.FullName)
    try {
        $bytes = $sha.ComputeHash($fs)
        $hash = ([System.BitConverter]::ToString($bytes) -replace '-', '').ToLower()
        "$hash  $($_.Name)"
    } finally {
        $fs.Dispose()
    }
}
$sha.Dispose()
$utf8NoBom = New-Object System.Text.UTF8Encoding($false)
[System.IO.File]::WriteAllText((Join-Path $OutDir 'checksums.txt'), (($checksumLines -join "`n") + "`n"), $utf8NoBom)

Write-Host "`nRelease artifacts ready in: $OutDir" -ForegroundColor Green
Get-ChildItem -LiteralPath $OutDir -File | Select-Object Name, @{N='SizeMB';E={[math]::Round($_.Length/1MB,2)}} | Format-Table -AutoSize
