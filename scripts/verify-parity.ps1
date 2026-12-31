# Verify every TheSecretJuice v4 module standalone AND via juice
param([string]$BinDir = '')
$ErrorActionPreference = 'Continue'
$root = Split-Path $PSScriptRoot -Parent
if (-not $BinDir) { $BinDir = Join-Path $root 'bin' }
$juice = Join-Path $BinDir 'juice.exe'

$bins = @('mean','typer','sniprun','pdfy','acllock','syncmaster','winbatched','jgit','jnav','jfzf','jcipher','jytdlp','jprofile')
$pass = 0; $fail = 0
foreach ($b in $bins) {
    $exe = Join-Path $BinDir "$b.exe"
    if (-not (Test-Path $exe)) { Write-Host "  [MISSING] $b.exe" -ForegroundColor Red; $fail++; continue }
    $h = & $exe --juice-health 2>&1
    if ($LASTEXITCODE -eq 0) {
        Write-Host ("  [OK]      {0,-12} {1}" -f $b, $h) -ForegroundColor Green
        $pass++
    } else {
        Write-Host ("  [FAIL]    {0,-12} {1}" -f $b, $h) -ForegroundColor Red
        $fail++
    }
}
Write-Host "`nChecking juice doctor..." -ForegroundColor Cyan
& $juice doctor
Write-Host "Checking juice help --plain..." -ForegroundColor Cyan
& $juice help --plain | Select-Object -First 10
Write-Host "`nParity result: $pass passed, $fail failed." -ForegroundColor $(if ($fail -eq 0) { 'Green' } else { 'Red' })
exit $fail
