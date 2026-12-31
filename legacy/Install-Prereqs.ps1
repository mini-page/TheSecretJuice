# Install-Prereqs.ps1
# Checks and automatically installs required & recommended CLI tools for TheSecretJuice.
# Usage:
#   .\Install-Prereqs.ps1              # Interactive install of missing tools
#   .\Install-Prereqs.ps1 -CheckOnly   # Only show status table
#   .\Install-Prereqs.ps1 -Yes         # Auto-install all missing tools without prompting

param(
    [switch]$CheckOnly,
    [switch]$Yes
)

$helpers = Join-Path $PSScriptRoot 'Core\Juice-Helpers.ps1'
if (Test-Path -LiteralPath $helpers) { . $helpers }

$prereqs = @(
    [pscustomobject]@{ Cmd = 'pwsh';        Name = 'PowerShell 7+'; WingetId = 'Microsoft.PowerShell';         ScoopPkg = 'pwsh';        Required = $true;  Note = 'Core runtime' }
    [pscustomobject]@{ Cmd = 'git';         Name = 'Git';           WingetId = 'Git.Git';                      ScoopPkg = 'git';         Required = $true;  Note = 'git-enhance & pj' }
    [pscustomobject]@{ Cmd = 'eza';         Name = 'eza';           WingetId = 'eza-community.eza';            ScoopPkg = 'eza';         Required = $true;  Note = 'Modern ls/ll/lt/lbig' }
    [pscustomobject]@{ Cmd = 'zoxide';      Name = 'zoxide';        WingetId = 'ajeetdsouza.zoxide';           ScoopPkg = 'zoxide';      Required = $true;  Note = 'Smart cd (zz/zi/zlt)' }
    [pscustomobject]@{ Cmd = 'fzf';         Name = 'fzf';           WingetId = 'junegunn.fzf';                 ScoopPkg = 'fzf';         Required = $true;  Note = 'Fuzzy finder & TUI' }
    [pscustomobject]@{ Cmd = 'bat';         Name = 'bat';           WingetId = 'sharkdp.bat';                  ScoopPkg = 'bat';         Required = $false; Note = 'Syntax-highlighted preview' }
    [pscustomobject]@{ Cmd = 'rg';          Name = 'ripgrep';       WingetId = 'BurntSushi.ripgrep.MSVC';      ScoopPkg = 'ripgrep';     Required = $false; Note = 'Fast lgrep search' }
    [pscustomobject]@{ Cmd = 'oh-my-posh';  Name = 'Oh My Posh';    WingetId = 'JanDeDobbeleer.OhMyPosh';      ScoopPkg = 'oh-my-posh';  Required = $false; Note = 'Prompt theme engine' }
)

if (Get-Command Write-JuiceBanner -ErrorAction SilentlyContinue) {
    Write-JuiceBanner -Title "TheSecretJuice :: Prerequisites"
} else {
    Write-Host "`n=== TheSecretJuice :: Prerequisites ===`n" -ForegroundColor Magenta
}

$missing = [System.Collections.Generic.List[object]]::new()

foreach ($p in $prereqs) {
    $found = [bool](Get-Command $p.Cmd -ErrorAction SilentlyContinue)
    $status = if ($found) { '[OK]' } elseif ($p.Required) { '[MISSING]' } else { '[OPTIONAL]' }
    $color  = if ($found) { 'Green' } elseif ($p.Required) { 'Red' } else { 'Yellow' }

    Write-Host ("  {0,-11} {1,-16} - {2}" -f $status, $p.Name, $p.Note) -ForegroundColor $color
    if (-not $found) { $missing.Add($p) }
}
Write-Host ""

if ($missing.Count -eq 0) {
    Write-Host "  ✓ All prerequisites are installed!" -ForegroundColor Green
    return
}

if ($CheckOnly) {
    Write-Host "  Run '.\Install-Prereqs.ps1' to install missing tools." -ForegroundColor Cyan
    return
}

$hasWinget = [bool](Get-Command winget -ErrorAction SilentlyContinue)
$hasScoop  = [bool](Get-Command scoop  -ErrorAction SilentlyContinue)

if (-not $hasWinget -and -not $hasScoop) {
    Write-Host "  Neither 'winget' nor 'scoop' was found. Install App Installer (winget) from Microsoft Store first." -ForegroundColor Red
    return
}

if (-not $Yes) {
    $ans = Read-Host "Install $($missing.Count) missing tool(s) now? (Y/N)"
    if ($ans -notmatch '^(?i)y(es)?$') {
        Write-Host "Skipped installation." -ForegroundColor Gray
        return
    }
}

$total = $missing.Count
$idx = 0
foreach ($m in $missing) {
    $idx++
    if (Get-Command Show-JuiceProgress -ErrorAction SilentlyContinue) {
        Show-JuiceProgress -Current $idx -Total $total -Activity 'Installing Prereqs' -Status $m.Name
        Write-Host ""
    } else {
        Write-Host "[$idx/$total] Installing $($m.Name)..." -ForegroundColor Cyan
    }

    if ($hasWinget) {
        winget install --id $m.WingetId --exact --accept-package-agreements --accept-source-agreements --silent
    } elseif ($hasScoop) {
        scoop install $m.ScoopPkg
    }
}

Write-Host "`n  ✓ Prerequisite setup complete. Restart your terminal to refresh PATH." -ForegroundColor Green
