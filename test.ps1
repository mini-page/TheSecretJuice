# Test suite for TheSecretJuice
$ErrorActionPreference = 'Stop'
Write-Host "`n=== TheSecretJuice Test Suite ===" -ForegroundColor Cyan

$required = @(
    'Load-Juice.ps1', 'Run-Steroid.ps1', 'Install-Prereqs.ps1', 'README.md',
    'Core\Juice-Helpers.ps1', 'Core\Help-Summary.ps1', 'Core\Juice-Bar.ps1',
    'Plugins\nav-enhance.ps1', 'Plugins\git-enhance.ps1', 'Plugins\fzf-enhance.ps1',
    'Plugins\acllock-enhance.ps1', 'Plugins\winbatched-enhance.ps1',
    'Plugins\go-muscles-enhance.ps1', 'Plugins\syncmaster-enhance.ps1', 'Plugins\pdfy-enhance.ps1'
)
foreach ($r in $required) {
    $p = Join-Path $PSScriptRoot $r
    if (-not (Test-Path -LiteralPath $p)) { throw "Missing: $r" }
    Write-Host "  [OK] $r" -ForegroundColor Green
}

foreach ($r in ($required | Where-Object { $_ -like '*.ps1' })) {
    $t = $null; $e = $null
    [void][System.Management.Automation.Language.Parser]::ParseFile((Join-Path $PSScriptRoot $r), [ref]$t, [ref]$e)
    if ($e.Count -gt 0) { throw "Parse error in $r : $($e[0].Message)" }
    Write-Host "  [OK] Syntax: $r" -ForegroundColor Green
}

. (Join-Path $PSScriptRoot 'Load-Juice.ps1')
$cat = Get-JuiceBarCatalog
if ($cat.Count -lt 7) { throw "Expected >= 7 muscles in Juice Bar catalog" }
Write-Host "  [OK] Juice Bar catalog ($($cat.Count) muscles)" -ForegroundColor Green

juice flex | Out-Null
Write-Host "  [OK] juice flex executed cleanly" -ForegroundColor Green
Write-Host "`nAll TheSecretJuice tests passed!`n" -ForegroundColor Green
