# Juice-Bar.ps1
# Interactive "Juice Bar" Muscle Installer & Upgrader for TheSecretJuice
# Zero bloat by default: users pick which standalone muscles to install on demand.

function Get-JuiceBarCatalog {
    $juiceRoot = Split-Path $PSScriptRoot -Parent
    $vendorDir = Join-Path $juiceRoot 'Vendor'

    $items = @(
        @{ Name = 'asllock';    Type = 'git'; Bin = 'acllock';   Repo = 'https://github.com/mini-page/asllock.git';    Vendor = 'asllock';    Desc = 'NTFS ACL file/folder lock + Credential Manager Vault' }
        @{ Name = 'winbatched'; Type = 'git'; Bin = 'winbatched';Repo = 'https://github.com/mini-page/WinBatched.git'; Vendor = 'WinBatched'; Desc = 'Grouped .bat/.ps1 Windows automation + RegyMonitor' }
        @{ Name = 'syncmaster'; Type = 'git'; Bin = 'sync';      Repo = 'https://github.com/mini-page/SyncMaster.git'; Vendor = 'SyncMaster'; Desc = 'Robocopy file sync TUI with profiles & dry-run' }
        @{ Name = 'pdfy';       Type = 'git'; Bin = 'pdfy';      Repo = 'https://github.com/mini-page/PDFy.git';       Vendor = 'PDFy';       Desc = 'PDF malware analysis API, Web UI & TUI' }
        @{ Name = 'sniprun';    Type = 'go';  Bin = 'sniprun';   Repo = 'github.com/mini-page/sniprun@latest';         Vendor = '';           Desc = 'Zoxide-style command snippet runner & frecency DB' }
        @{ Name = 'typer';      Type = 'go';  Bin = 'typer';     Repo = 'github.com/mini-page/typer@latest';           Vendor = '';           Desc = 'Terminal typing speed game & test TUI' }
        @{ Name = 'mean';       Type = 'go';  Bin = 'mean';      Repo = 'github.com/mini-page/mean-cli/cmd/mean@latest'; Vendor = '';         Desc = 'Terminal dictionary & Leitner active-recall TUI' }
    )

    foreach ($it in $items) {
        $installed = $false
        if ($it.Type -eq 'git') {
            $vp = Join-Path $vendorDir $it.Vendor
            $installed = Test-Path -LiteralPath $vp
        } else {
            $installed = [bool](Get-Command $it.Bin -CommandType Application -ErrorAction SilentlyContinue)
            if (-not $installed) {
                $goBin = Join-Path $env:USERPROFILE "go\bin\$($it.Bin).exe"
                $installed = Test-Path -LiteralPath $goBin
            }
        }
        [pscustomobject]@{
            Name      = $it.Name
            Type      = $it.Type
            Bin       = $it.Bin
            Repo      = $it.Repo
            Vendor    = $it.Vendor
            Installed = $installed
            Desc      = $it.Desc
        }
    }
}

function Install-JuiceMuscle {
    param([Parameter(ValueFromRemainingArguments = $true)][string[]]$Names)

    $catalog = Get-JuiceBarCatalog
    if (-not $Names -or $Names.Count -eq 0) {
        Show-JuiceBar
        return
    }

    $targets = @($catalog | Where-Object { $Names -contains $_.Name.ToLower() -or $Names -contains 'all' })
    if ($targets.Count -eq 0) {
        Write-Host "Unknown muscle(s): $($Names -join ', '). Available: $($catalog.Name -join ', ')" -ForegroundColor Red
        return
    }

    $juiceRoot = Split-Path $PSScriptRoot -Parent
    $vendorDir = Join-Path $juiceRoot 'Vendor'
    if (-not (Test-Path -LiteralPath $vendorDir)) {
        New-Item -ItemType Directory -Path $vendorDir -Force | Out-Null
    }

    $total = $targets.Count
    $i = 0
    foreach ($m in $targets) {
        $i++
        if (Get-Command Show-JuiceProgress -ErrorAction SilentlyContinue) {
            Show-JuiceProgress -Current $i -Total $total -Activity 'Adding Muscle' -Status $m.Name
            Write-Host ""
        }
        if ($m.Type -eq 'git') {
            if (-not (Get-Command git -ErrorAction SilentlyContinue)) {
                Write-Host "  Git is required to install $($m.Name)." -ForegroundColor Red
                continue
            }
            $dest = Join-Path $vendorDir $m.Vendor
            if (Test-Path -LiteralPath $dest) {
                git -C $dest pull --ff-only
            } else {
                git clone --depth 1 $m.Repo $dest
            }
        } else {
            if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
                Write-Host "  Go is required to install $($m.Name)." -ForegroundColor Red
                continue
            }
            go install $m.Repo
        }
    }
    Write-Host "`n  ✓ Juice Bar setup complete! Run 'juice flex' to inspect your gains.`n" -ForegroundColor Green
}

function Update-JuiceBar {
    $installed = @(Get-JuiceBarCatalog | Where-Object { $_.Installed })
    if ($installed.Count -eq 0) {
        Write-Host "No standalone muscles installed yet. Run 'juice bar' to add some!" -ForegroundColor Yellow
        return
    }
    Install-JuiceMuscle @($installed.Name)
}

function Show-JuiceFlex {
    $catalog = Get-JuiceBarCatalog
    $installedCount = @($catalog | Where-Object { $_.Installed }).Count
    $liveCount = if ($script:JuiceLoaded) { $script:JuiceLoaded.Count } else { 0 }

    Write-JuiceBanner -Title "TheSecretJuice :: Gains Check"
    Write-Host "  PowerShell : $($PSVersionTable.PSVersion)" -ForegroundColor Cyan
    Write-Host "  Steroids   : $liveCount live module(s)" -ForegroundColor Green
    Write-Host "  Muscle Bar : $installedCount / $($catalog.Count) standalone muscles installed`n" -ForegroundColor Magenta

    foreach ($m in $catalog) {
        $badge = if ($m.Installed) { '[INSTALLED]' } else { '[AVAILABLE]' }
        $col   = if ($m.Installed) { 'Green' } else { 'DarkGray' }
        Write-Host ("  {0,-12} {1,-12} ({2,-3}) {3}" -f $m.Name, $badge, $m.Type, $m.Desc) -ForegroundColor $col
    }
    Write-Host ""
}

function Show-JuiceBar {
    $catalog = Get-JuiceBarCatalog

    if (Get-Command fzf -ErrorAction SilentlyContinue) {
        $rows = $catalog | ForEach-Object {
            $state = if ($_.Installed) { 'INSTALLED' } else { 'AVAILABLE' }
            "{0,-12} | {1,-9} | {2,-3} | {3}" -f $_.Name, $state, $_.Type, $_.Desc
        }
        $picked = $rows | fzf -m --height 50% --reverse --border --header "The Juice Bar — Tab to multi-select, Enter to install/update" --prompt "muscle> "
        if ($picked) {
            $names = @($picked | ForEach-Object { ($_ -split '\|')[0].Trim() })
            Install-JuiceMuscle @names
        }
        return
    }

    Write-JuiceBanner -Title "The Juice Bar :: Want More Juices?"
    for ($i = 0; $i -lt $catalog.Count; $i++) {
        $m = $catalog[$i]
        $badge = if ($m.Installed) { '[INSTALLED]' } else { '[AVAILABLE]' }
        $col   = if ($m.Installed) { 'Green' } else { 'Cyan' }
        Write-Host ("  [{0}] {1,-12} {2,-12} - {3}" -f ($i + 1), $m.Name, $badge, $m.Desc) -ForegroundColor $col
    }
    Write-Host "  [A] Install All   [Q] Quit`n" -ForegroundColor Yellow
    $ans = Read-Host "  Select number(s) comma-separated (e.g. 1,5)"
    if ($ans -match '^(?i)q$' -or [string]::IsNullOrWhiteSpace($ans)) { return }
    if ($ans -match '^(?i)a$') { Install-JuiceMuscle 'all'; return }

    $chosen = @()
    foreach ($tok in ($ans -split ',')) {
        $idx = 0
        if ([int]::TryParse($tok.Trim(), [ref]$idx) -and $idx -ge 1 -and $idx -le $catalog.Count) {
            $chosen += $catalog[$idx - 1].Name
        }
    }
    if ($chosen.Count -gt 0) { Install-JuiceMuscle @chosen }
}
