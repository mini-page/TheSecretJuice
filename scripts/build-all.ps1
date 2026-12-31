# Build all TheSecretJuice v4 standalone binaries (zero web, pure native Go)
param(
    [string]$OutDir = '',
    [string[]]$Modules = @()
)
$ErrorActionPreference = 'Stop'
$root = Split-Path $PSScriptRoot -Parent
if (-not $OutDir) { $OutDir = Join-Path $root 'bin' }
New-Item -ItemType Directory -Path $OutDir -Force | Out-Null

$env:GOWORK = 'off'
$env:CGO_ENABLED = '0'

Write-Host "`nBuilding juice control center..." -ForegroundColor Magenta
Push-Location (Join-Path $root 'cmd\juice')
try { go build -buildvcs=false -o (Join-Path $OutDir 'juice.exe') . } finally { Pop-Location }

$targets = @(
    @{ Name = 'mean';       Dir = 'modules\mean';       Pkg = './cmd/mean';       Out = 'mean.exe' },
    @{ Name = 'typer';      Dir = 'modules\typer';      Pkg = '.';                Out = 'typer.exe' },
    @{ Name = 'sniprun';    Dir = 'modules\sniprun';    Pkg = '.';                Out = 'sniprun.exe' },
    @{ Name = 'pdfy';       Dir = 'modules\pdfy';       Pkg = './cmd/pdfy';       Out = 'pdfy.exe' },
    @{ Name = 'acllock';    Dir = 'modules\acllock';    Pkg = './cmd/acllock';    Out = 'acllock.exe' },
    @{ Name = 'syncmaster'; Dir = 'modules\syncmaster'; Pkg = './cmd/syncmaster'; Out = 'syncmaster.exe' },
    @{ Name = 'winbatched'; Dir = 'modules\winbatched'; Pkg = './cmd/winbatched'; Out = 'winbatched.exe' },
    @{ Name = 'git';        Dir = 'modules\git';        Pkg = './cmd/jgit';       Out = 'jgit.exe' },
    @{ Name = 'nav';        Dir = 'modules\nav';        Pkg = './cmd/jnav';       Out = 'jnav.exe' },
    @{ Name = 'fzf';        Dir = 'modules\fzf';        Pkg = './cmd/jfzf';       Out = 'jfzf.exe' },
    @{ Name = 'cipher';     Dir = 'modules\cipher';     Pkg = './cmd/jcipher';    Out = 'jcipher.exe' },
    @{ Name = 'ytdlp';      Dir = 'modules\ytdlp';      Pkg = './cmd/jytdlp';     Out = 'jytdlp.exe' },
    @{ Name = 'profile';    Dir = 'modules\profile';    Pkg = './cmd/jprofile';   Out = 'jprofile.exe' }
)

if ($Modules.Count -gt 0) {
    $targets = $targets | Where-Object { $Modules -contains $_.Name }
}

$failed = @()
foreach ($t in $targets) {
    Write-Host ("  Building {0,-12} -> {1}" -f $t.Name, $t.Out) -ForegroundColor Cyan
    Push-Location (Join-Path $root $t.Dir)
    try {
        go build -buildvcs=false -o (Join-Path $OutDir $t.Out) $t.Pkg
        if ($LASTEXITCODE -ne 0) { $failed += $t.Name }
    } finally {
        Pop-Location
    }
}

if ($failed.Count -gt 0) {
    Write-Host "`nFAILED: $($failed -join ', ')" -ForegroundColor Red
    exit 1
}
Write-Host "`nAll $($targets.Count + 1) binaries built into: $OutDir" -ForegroundColor Green
