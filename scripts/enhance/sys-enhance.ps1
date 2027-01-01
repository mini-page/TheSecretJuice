# ============================================================================
# sys-enhance.ps1 — Safe Robocopy, EFS Cipher, System & Network Utilities
# Native robocopy.exe & cipher.exe are NOT shadowed.
# Part of TheSecretJuice v5 (silent load, zero Invoke-Expression, PS 5.1 & 7+)
# ============================================================================

# ---------- Safe Robocopy Presets ----------
function Invoke-JuiceRobo {
    param(
        [Parameter(Mandatory)][string]$Source,
        [Parameter(Mandatory)][string]$Destination,
        [Parameter(Mandatory)][string[]]$Flags,
        [switch]$DryRun,
        [switch]$Destructive
    )
    if (-not (Test-Path -LiteralPath $Source)) {
        Write-Host "Source path not found: $Source" -ForegroundColor Red
        return
    }
    $exe = Get-JuiceToolPath 'robocopy'
    if (-not $exe) { Write-Host "robocopy.exe not available on this OS." -ForegroundColor Red; return }

    if ($DryRun) {
        $dryArgs = @($Source, $Destination) + $Flags + @('/L', '/NP')
        & $exe @dryArgs
        return
    }

    if ($Destructive) {
        Write-Host "`n[DANGER] Destructive mode (/MIR) can DELETE extra files in:" -ForegroundColor Red
        Write-Host "  $Destination" -ForegroundColor Yellow
        Write-Host "Previewing changes first (/L)..." -ForegroundColor Cyan
        $dryArgs = @($Source, $Destination) + $Flags + @('/L', '/NP', '/NFL')
        & $exe @dryArgs
        $confirm = Read-Host "`nType 'DELETE' to proceed with mirror sync"
        if ($confirm -ne 'DELETE') {
            Write-Host "Aborted safely." -ForegroundColor Green
            return
        }
    }

    $cmdArgs = @($Source, $Destination) + $Flags
    & $exe @cmdArgs
    $code = $LASTEXITCODE
    if ($code -ge 8) {
        Write-Host "Robocopy reported errors (exit code $code)." -ForegroundColor Red
    } elseif ($code -eq 0) {
        Write-Host "Already in sync (no changes needed)." -ForegroundColor Green
    } else {
        Write-Host "Sync complete (exit code $code)." -ForegroundColor Green
    }
}

function robo-sync {
    param([Parameter(Mandatory)][string]$Source, [Parameter(Mandatory)][string]$Destination, [switch]$DryRun)
    Invoke-JuiceRobo -Source $Source -Destination $Destination -Flags @('/E', '/R:3', '/W:5', '/MT:8', '/V') -DryRun:$DryRun
}

function robo-backup {
    param([Parameter(Mandatory)][string]$Source, [Parameter(Mandatory)][string]$Destination, [switch]$DryRun)
    Invoke-JuiceRobo -Source $Source -Destination $Destination -Flags @('/E', '/DCOPY:DAT', '/COPY:DAT', '/R:3', '/W:5', '/MT:8', '/XO', '/V') -DryRun:$DryRun
}

function robo-mirror {
    param([Parameter(Mandatory)][string]$Source, [Parameter(Mandatory)][string]$Destination, [switch]$DryRun)
    Invoke-JuiceRobo -Source $Source -Destination $Destination -Flags @('/MIR', '/R:3', '/W:5', '/MT:8', '/V') -DryRun:$DryRun -Destructive
}

function robo-fast {
    param([Parameter(Mandatory)][string]$Source, [Parameter(Mandatory)][string]$Destination, [switch]$DryRun)
    Invoke-JuiceRobo -Source $Source -Destination $Destination -Flags @('/E', '/R:1', '/W:1', '/MT:16', '/NFL', '/NDL', '/NJH', '/NJS') -DryRun:$DryRun
}

function robo-diff {
    param([Parameter(Mandatory)][string]$Source, [Parameter(Mandatory)][string]$Destination)
    Invoke-JuiceRobo -Source $Source -Destination $Destination -Flags @('/E', '/NP', '/NDL', '/NJH', '/NJS') -DryRun
}

function robo-stats {
    param([string]$Path = '.')
    if (-not (Test-Path -LiteralPath $Path)) { Write-Host "Path not found: $Path" -ForegroundColor Red; return }
    $files = @(Get-ChildItem -LiteralPath $Path -Recurse -File -ErrorAction SilentlyContinue)
    $dirs = @(Get-ChildItem -LiteralPath $Path -Recurse -Directory -ErrorAction SilentlyContinue)
    $sum = ($files | Measure-Object -Property Length -Sum).Sum
    if (-not $sum) { $sum = 0 }
    Write-Host "`nFolder Stats: $Path" -ForegroundColor Cyan
    Write-Host ("  Files: {0}  |  Dirs: {1}  |  Total: {2:N2} MB" -f $files.Count, $dirs.Count, ($sum / 1MB)) -ForegroundColor White
    Write-Host "  Largest 5 files:" -ForegroundColor Cyan
    $files | Sort-Object Length -Descending | Select-Object -First 5 | ForEach-Object {
        Write-Host ("    {0,8:N2} MB  {1}" -f ($_.Length / 1MB), $_.FullName) -ForegroundColor Gray
    }
    Write-Host ""
}

# ---------- Safe Windows EFS Cipher Helpers ----------
function cipher-encrypt {
    param([Parameter(Mandatory)][string]$Path, [switch]$Recursive)
    if (-not (Test-Path -LiteralPath $Path)) { Write-Host "Path not found: $Path" -ForegroundColor Red; return }
    $exe = Get-JuiceToolPath 'cipher'; if (-not $exe) { Write-Host "cipher.exe not available." -ForegroundColor Red; return }
    $cmdArgs = @('/E')
    if ($Recursive) { $cmdArgs += "/S:$Path" } else { $cmdArgs += $Path }
    & $exe @cmdArgs
}

function cipher-decrypt {
    param([Parameter(Mandatory)][string]$Path, [switch]$Recursive)
    if (-not (Test-Path -LiteralPath $Path)) { Write-Host "Path not found: $Path" -ForegroundColor Red; return }
    $exe = Get-JuiceToolPath 'cipher'; if (-not $exe) { Write-Host "cipher.exe not available." -ForegroundColor Red; return }
    $cmdArgs = @('/D')
    if ($Recursive) { $cmdArgs += "/S:$Path" } else { $cmdArgs += $Path }
    & $exe @cmdArgs
}

function cipher-status {
    param([Parameter(Mandatory)][string]$Path)
    if (-not (Test-Path -LiteralPath $Path)) { Write-Host "Path not found: $Path" -ForegroundColor Red; return }
    $exe = Get-JuiceToolPath 'cipher'; if (-not $exe) { Write-Host "cipher.exe not available." -ForegroundColor Red; return }
    & $exe $Path
}

function cipher-list-encrypted {
    param([string]$Path = '.')
    Get-ChildItem -LiteralPath $Path -Recurse -File -ErrorAction SilentlyContinue |
        Where-Object { $_.Attributes -band [System.IO.FileAttributes]::Encrypted } |
        Select-Object -ExpandProperty FullName
}

function cipher-wipe {
    param([Parameter(Mandatory)][string]$Directory)
    if (-not (Test-Path -LiteralPath $Directory)) { Write-Host "Path not found: $Directory" -ForegroundColor Red; return }
    $exe = Get-JuiceToolPath 'cipher'; if (-not $exe) { Write-Host "cipher.exe not available." -ForegroundColor Red; return }
    Write-Host "[WARNING] Wiping free space on '$Directory' permanently overwrites deleted data and can take a long time." -ForegroundColor Yellow
    $ans = Read-Host "Continue? (yes/no)"
    if ($ans -eq 'yes') {
        & $exe "/W:$Directory"
    } else {
        Write-Host "Cancelled." -ForegroundColor Green
    }
}

# ---------- Quick System, Network & Cleanup Utilities ----------
function sys-info {
    $ff = Get-JuiceToolPath 'fastfetch'
    if ($ff) { & $ff; return }
    $os = Get-CimInstance -ClassName Win32_OperatingSystem -ErrorAction SilentlyContinue
    $cpu = Get-CimInstance -ClassName Win32_Processor -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($os) {
        $totalRam = [math]::Round($os.TotalVisibleMemorySize / 1MB, 1)
        $freeRam = [math]::Round($os.FreePhysicalMemory / 1MB, 1)
        $uptime = (Get-Date) - $os.LastBootUpTime
        Write-Host "`nSystem Summary" -ForegroundColor Magenta
        Write-Host "  OS     : $($os.Caption) ($($os.Version))" -ForegroundColor White
        if ($cpu) { Write-Host "  CPU    : $($cpu.Name)" -ForegroundColor White }
        Write-Host ("  Memory : {0} GB free / {1} GB total" -f $freeRam, $totalRam) -ForegroundColor Cyan
        Write-Host ("  Uptime : {0}d {1}h {2}m" -f $uptime.Days, $uptime.Hours, $uptime.Minutes) -ForegroundColor Green
    }
    Get-PSDrive -PSProvider FileSystem | Where-Object { $_.Used -gt 0 -or $_.Free -gt 0 } | ForEach-Object {
        $usedGb = [math]::Round($_.Used / 1GB, 1)
        $freeGb = [math]::Round($_.Free / 1GB, 1)
        Write-Host ("  Drive {0}: {1} GB used | {2} GB free" -f $_.Name, $usedGb, $freeGb) -ForegroundColor Gray
    }
    Write-Host "  (Install fastfetch for full visual info: juice-add fastfetch)`n" -ForegroundColor DarkGray
}

function net-info {
    Write-Host "`nNetwork Interfaces" -ForegroundColor Magenta
    Get-NetIPAddress -AddressFamily IPv4 -ErrorAction SilentlyContinue |
        Where-Object { $_.IPAddress -ne '127.0.0.1' -and $_.PrefixOrigin -ne 'WellKnown' } |
        Select-Object InterfaceAlias, IPAddress, PrefixLength |
        Format-Table -AutoSize
    $dns = Get-DnsClientServerAddress -AddressFamily IPv4 -ErrorAction SilentlyContinue |
        Where-Object { $_.ServerAddresses.Count -gt 0 } |
        Select-Object InterfaceAlias, @{ Name = 'DNS'; Expression = { $_.ServerAddresses -join ', ' } }
    if ($dns) { $dns | Format-Table -AutoSize }
}

function ports {
    param([int]$Port)
    $conns = Get-NetTCPConnection -State Listen -ErrorAction SilentlyContinue
    if ($Port) { $conns = $conns | Where-Object { $_.LocalPort -eq $Port } }
    $conns | Sort-Object LocalPort | ForEach-Object {
        $proc = Get-Process -Id $_.OwningProcess -ErrorAction SilentlyContinue
        [pscustomobject]@{
            Port    = $_.LocalPort
            Address = $_.LocalAddress
            PID     = $_.OwningProcess
            Process = if ($proc) { $proc.ProcessName } else { 'unknown' }
        }
    } | Format-Table -AutoSize
}

function clean-temp {
    param([switch]$DryRun)
    $targets = @($env:TEMP)
    $items = @()
    foreach ($t in $targets) {
        if ($t -and (Test-Path -LiteralPath $t)) {
            $items += @(Get-ChildItem -LiteralPath $t -Force -ErrorAction SilentlyContinue)
        }
    }
    $bytes = ($items | Where-Object { -not $_.PSIsContainer } | Measure-Object -Property Length -Sum).Sum
    if (-not $bytes) { $bytes = 0 }
    Write-Host ("Found {0} top-level item(s) in TEMP (~{1:N2} MB)." -f $items.Count, ($bytes / 1MB)) -ForegroundColor Cyan
    if ($DryRun -or $items.Count -eq 0) { return }
    $ans = Read-Host "Remove removable temp items? (y/N)"
    if ($ans -ieq 'y') {
        $removed = 0
        foreach ($it in $items) {
            try {
                Remove-Item -LiteralPath $it.FullName -Recurse -Force -ErrorAction Stop
                $removed++
            } catch { }
        }
        Write-Host "Removed $removed item(s) (in-use files skipped)." -ForegroundColor Green
    }
}

function update-apps {
    if (Get-JuiceToolPath 'winget') {
        Write-Host "`nUpdating winget packages..." -ForegroundColor Cyan
        & winget upgrade --all --accept-source-agreements --accept-package-agreements
    }
    if (Get-JuiceToolPath 'scoop') {
        Write-Host "`nUpdating scoop packages..." -ForegroundColor Cyan
        & scoop update; & scoop update *
    }
    if (Get-JuiceToolPath 'choco') {
        Write-Host "`nChecking choco upgrades..." -ForegroundColor Cyan
        & choco outdated
    }
}

function du-fast {
    $dust = Get-JuiceToolPath 'dust'
    if ($dust) { & $dust @args }
    else {
        Write-Host "dust not installed -> juice-add dust" -ForegroundColor DarkGray
        robo-stats $(if ($args.Count -gt 0) { $args[0] } else { '.' })
    }
}

function sys-help {
    Write-Host "`nsys-enhance :: Safe Files, Cipher, System & Network" -ForegroundColor Magenta
    Write-Host "  robo-sync <src> <dst> [-DryRun]     Non-destructive sync (/E)" -ForegroundColor Cyan
    Write-Host "  robo-backup <src> <dst> [-DryRun]   Preserve attrs, skip older (/XO)" -ForegroundColor Cyan
    Write-Host "  robo-mirror <src> <dst> [-DryRun]   Mirror (/MIR) — previews & requires 'DELETE'" -ForegroundColor Cyan
    Write-Host "  robo-fast <src> <dst> [-DryRun]     High-thread minimal-log copy" -ForegroundColor Cyan
    Write-Host "  robo-diff <src> <dst>               List differences only (/L)" -ForegroundColor Cyan
    Write-Host "  robo-stats [path]                   Count files, size & top 5 largest" -ForegroundColor Cyan
    Write-Host "  cipher-encrypt|decrypt <p> [-Recursive] | cipher-status <p>" -ForegroundColor Cyan
    Write-Host "  cipher-list-encrypted [p] | cipher-wipe <dir> (confirms first)" -ForegroundColor Cyan
    Write-Host "  sys-info | net-info | ports [port] | clean-temp [-DryRun] | update-apps | du-fast`n" -ForegroundColor Cyan
}
