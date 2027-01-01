# ============================================================================
# test-scripts.ps1 — AST Parse, Silent-Boot & Smoke Tests for TheSecretJuice v5
# ============================================================================
$ErrorActionPreference = 'Stop'
$root = Split-Path $PSScriptRoot -Parent
$failed = 0

function Assert-True {
    param([bool]$Condition, [string]$Message)
    if ($Condition) {
        Write-Host "  [PASS] $Message" -ForegroundColor Green
    } else {
        Write-Host "  [FAIL] $Message" -ForegroundColor Red
        $script:failed++
    }
}

Write-Host "`n1. PowerShell AST Syntax Check" -ForegroundColor Cyan
$psFiles = @(
    (Join-Path $root 'install.ps1'),
    (Join-Path $root 'scripts\loader.ps1'),
    (Join-Path $root 'scripts\build-docs-bundle.ps1'),
    (Join-Path $root 'scripts\test-scripts.ps1')
) + @(Get-ChildItem -LiteralPath (Join-Path $root 'scripts\enhance') -Filter '*.ps1' -File | Select-Object -ExpandProperty FullName)

foreach ($f in $psFiles) {
    $tokens = $null
    $errors = $null
    [void][System.Management.Automation.Language.Parser]::ParseFile($f, [ref]$tokens, [ref]$errors)
    $rel = $f.Replace($root + '\', '')
    Assert-True ($errors.Count -eq 0) "$rel parses cleanly ($($errors.Count) errors)"
    if ($errors.Count -gt 0) {
        $errors | ForEach-Object { Write-Host "         $($_.Message) (line $($_.Extent.StartLineNumber))" -ForegroundColor Red }
    }
}

Write-Host "`n2. JSON Catalog & Preset Validation" -ForegroundColor Cyan
$jsonFiles = @(
    (Join-Path $root 'scripts\tools.json'),
    (Join-Path $root 'powershell.config.json'),
    (Join-Path $root 'Presets\highContext-dark.omp.json'),
    (Join-Path $root 'Presets\highContext-neon.omp.json'),
    (Join-Path $root 'Presets\highContext.omp.json'),
    (Join-Path $root 'Presets\Terminal\settings.json'),
    (Join-Path $root 'docs\assets\data\modules.json')
)
foreach ($jf in $jsonFiles) {
    if (-not [System.IO.File]::Exists($jf)) {
        Assert-True $false "Missing JSON: $($jf.Replace($root + '\', ''))"
        continue
    }
    try {
        [void]([System.IO.File]::ReadAllText($jf, [System.Text.Encoding]::UTF8) | ConvertFrom-Json)
        Assert-True $true "$($jf.Replace($root + '\', '')) is valid JSON"
    } catch {
        Assert-True $false "$($jf.Replace($root + '\', '')) invalid JSON: $($_.Exception.Message)"
    }
}

Write-Host "`n3. Ensure No Hardcoded Personal Paths in Presets" -ForegroundColor Cyan
$wtText = [System.IO.File]::ReadAllText((Join-Path $root 'Presets\Terminal\settings.json'), [System.Text.Encoding]::UTF8)
Assert-True ($wtText -notmatch 'C:\\\\Users\\\\umang') "Presets/Terminal/settings.json has no personal user path"

Write-Host "`n4. Sandbox Install + Silent Load + Cold/Warm Boot Benchmark" -ForegroundColor Cyan
$sandbox = Join-Path ([System.IO.Path]::GetTempPath()) ("juice-test-" + [Guid]::NewGuid().ToString('N').Substring(0, 8))
try {
    $env:JUICE_HOME = $sandbox
    $installOut = & (Join-Path $root 'install.ps1') -JuiceHome $sandbox -LocalSource $root -Yes -SkipTools -SkipFonts -SkipModules -SkipTheme -NoProfile -NoReload | Out-String
    Assert-True (Test-Path -LiteralPath (Join-Path $sandbox 'loader.ps1')) "install.ps1 deployed loader.ps1"
    Assert-True (Test-Path -LiteralPath (Join-Path $sandbox 'config.json')) "install.ps1 generated config.json"
    Assert-True (Test-Path -LiteralPath (Join-Path $sandbox 'enhance\nav-enhance.ps1')) "install.ps1 deployed nav-enhance.ps1"

    # Test in current PowerShell host first (works in both pwsh and Windows PowerShell 5.1)
    $selfExe = (Get-Process -Id $PID).Path
    $cold = & $selfExe -NoProfile -ExecutionPolicy Bypass -Command "`$env:JUICE_HOME='$sandbox'; . '$sandbox\loader.ps1'; Write-Output ('BOOT=' + `$global:JuiceBootMs + '|LOADED=' + (`$global:JuiceLoaded -join ','))"
    $coldOut = ($cold | Out-String).Trim()
    Assert-True ($coldOut -match 'BOOT=[\d.]+\|LOADED=profile,nav,search,git,media,sys') "Cold load silent & loaded all 6 scripts ($coldOut)"

    $warm = & $selfExe -NoProfile -ExecutionPolicy Bypass -Command "`$env:JUICE_HOME='$sandbox'; . '$sandbox\loader.ps1'; Write-Output ('BOOT=' + `$global:JuiceBootMs + '|CMDS=' + ([bool](Get-Command ll -ErrorAction SilentlyContinue)) + ',' + ([bool](Get-Command zz -ErrorAction SilentlyContinue)) + ',' + ([bool](Get-Command fgrep -ErrorAction SilentlyContinue)) + ',' + ([bool](Get-Command yt-video -ErrorAction SilentlyContinue)) + ',' + ([bool](Get-Command robo-sync -ErrorAction SilentlyContinue)) + ',' + ([bool](Get-Command juice-doctor -ErrorAction SilentlyContinue)))"
    $warmOut = ($warm | Out-String).Trim()
    Assert-True ($warmOut -match 'CMDS=True,True,True,True,True,True') "Warm load exposed expected commands ($warmOut)"

    # Verify smart ls fallback keeps Get-ChildItem -Name working
    $lsTest = & $selfExe -NoProfile -ExecutionPolicy Bypass -Command "`$env:JUICE_HOME='$sandbox'; . '$sandbox\loader.ps1'; `$n = @(ls -Name '$root'); Write-Output ('COUNT=' + `$n.Count)"
    Assert-True (($lsTest | Out-String).Trim() -match 'COUNT=[1-9]\d*') "Smart ls passes PowerShell flags cleanly to Get-ChildItem ($(($lsTest | Out-String).Trim()))"

    # Verify PWSH_MINIMAL=1 skips loader
    $minTest = & $selfExe -NoProfile -ExecutionPolicy Bypass -Command "`$env:PWSH_MINIMAL='1'; `$env:JUICE_HOME='$sandbox'; . '$sandbox\loader.ps1'; Write-Output ('LOADED=' + (`$null -ne `$global:JuiceLoaded))"
    Assert-True (($minTest | Out-String).Trim() -eq 'LOADED=False') "PWSH_MINIMAL=1 skips enhancer completely"

    # Verify Windows PowerShell 5.1 if running inside pwsh
    if ($PSVersionTable.PSVersion.Major -ge 7 -and (Get-Command powershell.exe -CommandType Application -ErrorAction SilentlyContinue)) {
        $ps5 = & powershell.exe -NoProfile -ExecutionPolicy Bypass -Command "`$env:JUICE_HOME='$sandbox'; . '$sandbox\loader.ps1'; Write-Output ('PS5=' + `$global:JuiceBootMs + '|LEN=' + `$global:JuiceLoaded.Count)"
        Assert-True (($ps5 | Out-String).Trim() -match 'PS5=[\d.]+\|LEN=6') "Windows PowerShell 5.1 loads all 6 scripts ($(($ps5 | Out-String).Trim()))"
    }
} finally {
    Remove-Item Env:JUICE_HOME -ErrorAction SilentlyContinue
    if (Test-Path -LiteralPath $sandbox) {
        Remove-Item -LiteralPath $sandbox -Recurse -Force -ErrorAction SilentlyContinue
    }
}

Write-Host ""
if ($failed -gt 0) {
    Write-Host "FAILED: $failed check(s) failed." -ForegroundColor Red
    exit 1
}
Write-Host "ALL CHECKS PASSED." -ForegroundColor Green
exit 0
