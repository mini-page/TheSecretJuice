# ============================================================================
# profile-enhance.ps1 — Core Enhancer, Cached Init, Profile & Juice Manager
# Part of TheSecretJuice v5 (fast, silent startup, PS 5.1 & 7+ compatible)
# ============================================================================

# ---------- Lazy Module Loader (zero startup cost) ----------
function Enable-JuiceLazyModule {
    param(
        [Parameter(Mandatory)][string]$ModuleName,
        [Parameter(Mandatory)][string[]]$Commands
    )
    foreach ($cmd in $Commands) {
        if (-not (Test-Path "Function:\global:$cmd")) {
            $safeMod = $ModuleName.Replace("'", "''")
            $safeCmd = $cmd.Replace("'", "''")
            $sb = [scriptblock]::Create(@"
Remove-Item -Path 'Function:\global:$safeCmd' -ErrorAction SilentlyContinue
Import-Module '$safeMod' -ErrorAction SilentlyContinue | Out-Null
if (`$args.Count -gt 0) { & '$safeCmd' @args } else { & '$safeCmd' }
"@)
            Set-Item -Path "Function:\global:$cmd" -Value $sb -Force
        }
    }
}

# ---------- Smart PSReadLine Defaults (interactive only) ----------
if (-not [Console]::IsOutputRedirected -and (Get-Command Set-PSReadLineOption -ErrorAction SilentlyContinue)) {
    try {
        if ($PSVersionTable.PSVersion.Major -ge 7) {
            Set-PSReadLineOption -PredictionSource HistoryAndPlugin -ErrorAction Stop
            Set-PSReadLineOption -PredictionViewStyle ListView -ErrorAction Stop
            Set-PSReadLineOption -Colors @{ InlinePrediction = "$([char]27)[90m" } -ErrorAction SilentlyContinue
        }
    } catch { }
    try {
        Set-PSReadLineOption -HistorySearchCursorMovesToEnd -EditMode Windows -MaximumHistoryCount 4000 -ErrorAction SilentlyContinue
        Set-PSReadLineKeyHandler -Key Tab -Function MenuComplete -ErrorAction SilentlyContinue
        Set-PSReadLineKeyHandler -Key Ctrl+r -Function ReverseSearchHistory -ErrorAction SilentlyContinue
        Set-PSReadLineKeyHandler -Key Ctrl+w -Function BackwardDeleteWord -ErrorAction SilentlyContinue
    } catch { }
}

# ---------- Internal Config Helper ----------
function Save-JuiceConfig {
    param([Parameter(Mandatory)]$Config)
    $path = $global:JuiceConfigPath
    if (-not $path) { $path = Join-Path $global:JuiceRoot 'config.json' }
    $dir = Split-Path -Parent $path
    if ($dir -and -not [System.IO.Directory]::Exists($dir)) {
        [void][System.IO.Directory]::CreateDirectory($dir)
    }
    $utf8NoBom = New-Object System.Text.UTF8Encoding($false)
    $json = $Config | ConvertTo-Json -Depth 6
    [System.IO.File]::WriteAllText($path, $json, $utf8NoBom)
    $global:JuiceConfig = $Config
}

function Get-JuiceToolsCatalog {
    $catalogPath = Join-Path $global:JuiceRoot 'tools.json'
    if (-not [System.IO.File]::Exists($catalogPath)) {
        $alt = Join-Path $global:JuiceRoot 'scripts\tools.json'
        if ([System.IO.File]::Exists($alt)) { $catalogPath = $alt } else { return $null }
    }
    try {
        $raw = [System.IO.File]::ReadAllText($catalogPath, [System.Text.Encoding]::UTF8)
        return $raw | ConvertFrom-Json
    } catch {
        return $null
    }
}

# ---------- Profile & Cache Management ----------
function Clear-ProfileCache {
    if ($global:JuiceCacheDir -and [System.IO.Directory]::Exists($global:JuiceCacheDir)) {
        Get-ChildItem -LiteralPath $global:JuiceCacheDir -Filter '*.ps1' -File -ErrorAction SilentlyContinue | Remove-Item -Force
        Write-Host "Cache cleared. Reload profile (profile Reload) or open a new shell to regenerate." -ForegroundColor Green
    } else {
        Write-Host "No cache directory found." -ForegroundColor Yellow
    }
}

function Profile-Stats {
    $cacheSizeKb = 0
    if ($global:JuiceCacheDir -and [System.IO.Directory]::Exists($global:JuiceCacheDir)) {
        $sum = (Get-ChildItem -LiteralPath $global:JuiceCacheDir -Filter '*.ps1' -File -ErrorAction SilentlyContinue | Measure-Object -Property Length -Sum).Sum
        if ($sum) { $cacheSizeKb = [math]::Round($sum / 1KB, 2) }
    }
    [pscustomobject]@{
        PowerShellVersion = $PSVersionTable.PSVersion.ToString()
        TotalBootMs       = $global:JuiceBootMs
        LoadedScripts     = if ($global:JuiceLoaded) { $global:JuiceLoaded -join ', ' } else { 'none' }
        OverrideLs        = if ($global:JuiceConfig) { [bool]$global:JuiceConfig.overrideLs } else { $false }
        PromptEngine      = if ($global:JuiceConfig) { $global:JuiceConfig.promptEngine } else { 'none' }
        TerminalIcons     = if ($global:JuiceConfig) { [bool]$global:JuiceConfig.terminalIcons } else { $false }
        CacheDir          = $global:JuiceCacheDir
        CacheSizeKB       = $cacheSizeKb
    }
}

function juice-stats {
    Write-Host "`nTheSecretJuice :: Boot Timings" -ForegroundColor Magenta
    Write-Host ("  PowerShell : v{0}" -f $PSVersionTable.PSVersion) -ForegroundColor Cyan
    Write-Host ("  Total Boot : {0} ms" -f $global:JuiceBootMs) -ForegroundColor Green
    if ($global:JuiceTimings -and $global:JuiceTimings.Count -gt 0) {
        Write-Host ""
        foreach ($k in $global:JuiceTimings.Keys) {
            $ms = $global:JuiceTimings[$k]
            $barLen = [math]::Min(30, [int][math]::Round($ms / 2))
            if ($barLen -lt 1 -and $ms -gt 0) { $barLen = 1 }
            $bar = ('#' * $barLen)
            $col = if ($ms -lt 25) { 'Green' } elseif ($ms -lt 100) { 'Yellow' } else { 'Red' }
            Write-Host ("  {0,-12} {1,7} ms  {2}" -f $k, $ms, $bar) -ForegroundColor $col
        }
    }
    Write-Host ""
}

function profile {
    param(
        [Parameter(Position = 0)]
        [ValidateSet('Reload', 'Edit', 'Backup', 'Compare', 'List', 'Stats', 'ClearCache')]
        [string]$Action = 'Reload',

        [ValidateSet('code', 'code-insiders', 'notepad', 'nano', 'vim', 'auto')]
        [string]$Editor = 'auto',

        [switch]$AutoBackup
    )

    switch ($Action) {
        'Reload' {
            if (-not $PROFILE -or -not (Test-Path -LiteralPath $PROFILE)) {
                Write-Host "No profile found at: $PROFILE" -ForegroundColor Red
                return
            }
            try {
                . $PROFILE
                Write-Host "Profile reloaded ($($global:JuiceBootMs) ms)." -ForegroundColor Green
            } catch {
                Write-Host "Error reloading profile: $($_.Exception.Message)" -ForegroundColor Red
            }
        }
        'Stats' {
            Profile-Stats | Format-List
            juice-stats
        }
        'ClearCache' {
            Clear-ProfileCache
        }
        'Backup' {
            if (-not $PROFILE -or -not (Test-Path -LiteralPath $PROFILE)) {
                Write-Host "No profile found to backup." -ForegroundColor Red
                return
            }
            $backupDir = Join-Path $global:JuiceRoot 'backups'
            if (-not [System.IO.Directory]::Exists($backupDir)) {
                [void][System.IO.Directory]::CreateDirectory($backupDir)
            }
            $stamp = Get-Date -Format 'yyyyMMdd_HHmmss'
            $dest = Join-Path $backupDir "profile_$stamp.ps1"
            Copy-Item -LiteralPath $PROFILE -Destination $dest -Force
            Write-Host "Backed up profile -> $dest" -ForegroundColor Green
        }
        'Edit' {
            if ($AutoBackup -and (Test-Path -LiteralPath $PROFILE)) { profile Backup }
            if (-not (Test-Path -LiteralPath $PROFILE)) {
                $parent = Split-Path -Parent $PROFILE
                if ($parent -and -not (Test-Path -LiteralPath $parent)) {
                    New-Item -ItemType Directory -Path $parent -Force | Out-Null
                }
                New-Item -ItemType File -Path $PROFILE -Force | Out-Null
            }
            $targetEditor = $Editor
            if ($targetEditor -eq 'auto') {
                if (Get-JuiceToolPath 'code') { $targetEditor = 'code' }
                elseif (Get-Command code-insiders -ErrorAction SilentlyContinue) { $targetEditor = 'code-insiders' }
                elseif (Get-Command vim -ErrorAction SilentlyContinue) { $targetEditor = 'vim' }
                else { $targetEditor = 'notepad' }
            }
            & $targetEditor $PROFILE
        }
        'Compare' {
            $backupDir = Join-Path $global:JuiceRoot 'backups'
            if (-not [System.IO.Directory]::Exists($backupDir)) {
                Write-Host "No backups found." -ForegroundColor Yellow
                return
            }
            $latest = Get-ChildItem -LiteralPath $backupDir -Filter 'profile_*.ps1' -File | Sort-Object LastWriteTime -Descending | Select-Object -First 1
            if (-not $latest) {
                Write-Host "No backup files found." -ForegroundColor Yellow
                return
            }
            $diff = Compare-Object (Get-Content -LiteralPath $PROFILE) (Get-Content -LiteralPath $latest.FullName)
            if (-not $diff) {
                Write-Host "Profile matches latest backup ($($latest.Name))." -ForegroundColor Green
                return
            }
            Write-Host "Diff vs $($latest.Name):" -ForegroundColor Cyan
            foreach ($d in $diff) {
                $sym = if ($d.SideIndicator -eq '<=') { '+' } else { '-' }
                $col = if ($d.SideIndicator -eq '<=') { 'Green' } else { 'Red' }
                Write-Host "  $sym $($d.InputObject)" -ForegroundColor $col
            }
        }
        'List' {
            $entries = @(
                @{ Name = 'CurrentUserCurrentHost'; Path = $PROFILE.CurrentUserCurrentHost },
                @{ Name = 'CurrentUserAllHosts';    Path = $PROFILE.CurrentUserAllHosts },
                @{ Name = 'AllUsersCurrentHost';    Path = $PROFILE.AllUsersCurrentHost },
                @{ Name = 'AllUsersAllHosts';       Path = $PROFILE.AllUsersAllHosts }
            )
            foreach ($e in $entries) {
                $exists = if ($e.Path) { Test-Path -LiteralPath $e.Path } else { $false }
                $active = ($e.Path -eq $PROFILE)
                $tag = if ($exists) { '[EXISTS]' } else { '[MISSING]' }
                $mark = if ($active) { ' <- ACTIVE' } else { '' }
                Write-Host ("  {0,-24} {1,-10} {2}{3}" -f $e.Name, $tag, $e.Path, $mark) -ForegroundColor $(if ($exists) { 'Green' } else { 'DarkGray' })
            }
        }
    }
}

function Update-PwshModules {
    if (Get-Module -ListAvailable -Name 'Microsoft.PowerShell.PSResourceGet') {
        Import-Module 'Microsoft.PowerShell.PSResourceGet' -ErrorAction SilentlyContinue
        if (Get-Command Update-PSResource -ErrorAction SilentlyContinue) {
            Update-PSResource -TrustRepository -ErrorAction Continue
            Write-Host "Modules updated via PSResourceGet." -ForegroundColor Green
            return
        }
    }
    if (Get-Command Update-Module -ErrorAction SilentlyContinue) {
        Update-Module -Force
        Write-Host "Modules updated via PowerShellGet." -ForegroundColor Green
    } else {
        Write-Host "Neither PSResourceGet nor PowerShellGet Update-Module is available." -ForegroundColor Yellow
    }
}

# ---------- Juice Management Commands ----------
function juice-doctor {
    $catalog = Get-JuiceToolsCatalog
    Write-Host "`nTheSecretJuice :: Doctor" -ForegroundColor Magenta
    Write-Host "  Root   : $global:JuiceRoot" -ForegroundColor Gray
    Write-Host "  Boot   : $($global:JuiceBootMs) ms" -ForegroundColor Gray
    Write-Host "  Scripts: $($global:JuiceLoaded -join ', ')" -ForegroundColor Gray
    Write-Host "  ls->eza: $($global:JuiceConfig.overrideLs)   cat->bat: $($global:JuiceConfig.overrideCat)   Icons: $($global:JuiceConfig.terminalIcons)   Prompt: $($global:JuiceConfig.promptEngine)" -ForegroundColor Gray

    if ($catalog -and $catalog.cliTools) {
        Write-Host "`nCLI Tools:" -ForegroundColor Cyan
        $installed = 0
        foreach ($t in $catalog.cliTools) {
            $path = Get-JuiceToolPath $t.cmd
            if ($path) {
                $installed++
                Write-Host ("  [OK]       {0,-16} ({1})" -f $t.name, $t.replaces) -ForegroundColor Green
            } else {
                $tag = if ($t.recommended) { '[MISSING]' } else { '[OPTIONAL]' }
                $col = if ($t.recommended) { 'Red' } else { 'DarkGray' }
                Write-Host ("  {0,-10} {1,-16} replaces {2} -> juice-add {3}" -f $tag, $t.name, $t.replaces, $t.id) -ForegroundColor $col
            }
        }
        Write-Host "`n  Installed: $installed / $($catalog.cliTools.Count) catalog tools" -ForegroundColor Cyan
    }

    if ($catalog -and $catalog.psModules) {
        Write-Host "`nPowerShell Modules:" -ForegroundColor Cyan
        foreach ($m in $catalog.psModules) {
            $avail = [bool](Get-Module -ListAvailable -Name $m.id)
            $badge = if ($avail) { '[OK]' } else { '[MISSING]' }
            $col = if ($avail) { 'Green' } else { 'DarkGray' }
            Write-Host ("  {0,-10} {1,-16} {2}" -f $badge, $m.name, $m.desc) -ForegroundColor $col
        }
    }

    Write-Host ""
}

function juice-add {
    param([Parameter(ValueFromRemainingArguments = $true)][string[]]$Tools)
    $catalog = Get-JuiceToolsCatalog
    if (-not $catalog -or -not $catalog.cliTools) {
        Write-Host "Catalog tools.json not found under $global:JuiceRoot." -ForegroundColor Red
        return
    }
    if (-not $Tools -or $Tools.Count -eq 0) {
        Write-Host "Usage: juice-add <tool1> [tool2 ...] | recommended | all" -ForegroundColor Yellow
        Write-Host "Available: $(($catalog.cliTools | ForEach-Object { $_.id }) -join ', ')" -ForegroundColor Gray
        return
    }

    $hasWinget = [bool](Get-JuiceToolPath 'winget')
    $hasScoop  = [bool](Get-JuiceToolPath 'scoop')
    $hasChoco  = [bool](Get-JuiceToolPath 'choco')
    if (-not $hasWinget -and -not $hasScoop -and -not $hasChoco) {
        Write-Host "No package manager found (winget, scoop, or choco)." -ForegroundColor Red
        return
    }

    $targets = @()
    if ($Tools -contains 'all') {
        $targets = @($catalog.cliTools)
    } elseif ($Tools -contains 'recommended') {
        $targets = @($catalog.cliTools | Where-Object { $_.recommended })
    } else {
        foreach ($req in $Tools) {
            $match = $catalog.cliTools | Where-Object { $_.id -ieq $req -or $_.cmd -ieq $req } | Select-Object -First 1
            if ($match) { $targets += $match }
            else { Write-Host "Unknown tool: $req" -ForegroundColor Yellow }
        }
    }

    foreach ($t in $targets) {
        if (Get-JuiceToolPath $t.cmd) {
            Write-Host "  [SKIP] $($t.name) already installed." -ForegroundColor DarkGray
            continue
        }
        Write-Host "  Installing $($t.name)..." -ForegroundColor Cyan
        if ($hasWinget -and $t.wingetId) {
            & winget install --id $t.wingetId --exact --accept-package-agreements --accept-source-agreements --silent
        } elseif ($hasScoop -and $t.scoopPkg) {
            & scoop install $t.scoopPkg
        } elseif ($hasChoco -and $t.chocoPkg) {
            & choco install $t.chocoPkg -y
        }
    }

    Clear-ProfileCache
    Write-Host "Done! Restart your terminal so PATH updates take effect." -ForegroundColor Green
}

function juice-toggle {
    param(
        [Parameter(Mandatory, Position = 0)][string]$Target,
        [Parameter(Position = 1)][ValidateSet('on', 'off', 'toggle')][string]$State = 'toggle'
    )
    $cfg = $global:JuiceConfig
    if (-not $cfg) { Write-Host "Config not loaded." -ForegroundColor Red; return }

    $key = $Target.ToLowerInvariant()
    switch ($key) {
        'ls' {
            $next = if ($State -eq 'toggle') { -not [bool]$cfg.overrideLs } else { $State -eq 'on' }
            $cfg.overrideLs = $next
            Save-JuiceConfig -Config $cfg
            Write-Host "Smart ls->eza override set to: $next (reload profile to apply)" -ForegroundColor Green
            return
        }
        'cat' {
            $next = if ($State -eq 'toggle') { -not [bool]$cfg.overrideCat } else { $State -eq 'on' }
            $cfg.overrideCat = $next
            Save-JuiceConfig -Config $cfg
            Write-Host "Smart cat->bat override set to: $next (reload profile to apply)" -ForegroundColor Green
            return
        }
        'icons' {
            $next = if ($State -eq 'toggle') { -not [bool]$cfg.terminalIcons } else { $State -eq 'on' }
            $cfg.terminalIcons = $next
            Save-JuiceConfig -Config $cfg
            Write-Host "Terminal-Icons loading set to: $next (reload profile to apply)" -ForegroundColor Green
            return
        }
    }

    $validScripts = @('nav', 'search', 'git', 'media', 'sys')
    if ($validScripts -notcontains $key) {
        Write-Host "Unknown toggle target '$Target'. Use: nav, search, git, media, sys, ls, cat, icons" -ForegroundColor Yellow
        return
    }

    $list = New-Object 'System.Collections.Generic.List[string]'
    if ($cfg.enabledScripts) {
        foreach ($s in $cfg.enabledScripts) {
            $n = ([string]$s).ToLowerInvariant()
            if ($n -and -not $list.Contains($n)) { [void]$list.Add($n) }
        }
    }
    if (-not $list.Contains('profile')) { [void]$list.Add('profile') }

    $currentlyOn = $list.Contains($key)
    $turnOn = if ($State -eq 'toggle') { -not $currentlyOn } else { $State -eq 'on' }
    if ($turnOn -and -not $currentlyOn) { [void]$list.Add($key) }
    elseif (-not $turnOn -and $currentlyOn) { [void]$list.Remove($key) }

    $cfg.enabledScripts = $list.ToArray()
    Save-JuiceConfig -Config $cfg
    Write-Host "Script '$key' is now $(if ($turnOn) { 'ON' } else { 'OFF' }). Run 'profile Reload' to apply." -ForegroundColor Green
}

function juice-update {
    $rawBase = 'https://raw.githubusercontent.com/mini-page/TheSecretJuice/main'
    Write-Host "`nUpdating TheSecretJuice enhancer scripts from GitHub..." -ForegroundColor Cyan
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

    $files = @(
        @{ Remote = 'scripts/loader.ps1';                    Local = 'loader.ps1' },
        @{ Remote = 'scripts/tools.json';                    Local = 'tools.json' },
        @{ Remote = 'scripts/enhance/profile-enhance.ps1';   Local = 'enhance\profile-enhance.ps1' },
        @{ Remote = 'scripts/enhance/nav-enhance.ps1';       Local = 'enhance\nav-enhance.ps1' },
        @{ Remote = 'scripts/enhance/search-enhance.ps1';    Local = 'enhance\search-enhance.ps1' },
        @{ Remote = 'scripts/enhance/git-enhance.ps1';       Local = 'enhance\git-enhance.ps1' },
        @{ Remote = 'scripts/enhance/media-enhance.ps1';     Local = 'enhance\media-enhance.ps1' },
        @{ Remote = 'scripts/enhance/sys-enhance.ps1';       Local = 'enhance\sys-enhance.ps1' },
        @{ Remote = 'Presets/highContext-dark.omp.json';     Local = 'presets\highContext-dark.omp.json' },
        @{ Remote = 'Presets/highContext-neon.omp.json';     Local = 'presets\highContext-neon.omp.json' }
    )

    foreach ($f in $files) {
        $dest = Join-Path $global:JuiceRoot $f.Local
        $dir = Split-Path -Parent $dest
        if ($dir -and -not [System.IO.Directory]::Exists($dir)) {
            [void][System.IO.Directory]::CreateDirectory($dir)
        }
        try {
            Invoke-WebRequest -Uri "$rawBase/$($f.Remote)" -OutFile $dest -UseBasicParsing -ErrorAction Stop
            Write-Host "  [OK] $($f.Local)" -ForegroundColor Green
        } catch {
            Write-Host "  [FAIL] $($f.Local): $($_.Exception.Message)" -ForegroundColor Red
        }
    }

    Clear-ProfileCache
    Write-Host "Update complete! Your config.json was preserved. Run 'profile Reload' to apply.`n" -ForegroundColor Green
}

function juice-uninstall {
    param([switch]$RemoveFiles)
    if ($PROFILE -and (Test-Path -LiteralPath $PROFILE)) {
        $content = [System.IO.File]::ReadAllText($PROFILE)
        $pattern = '(?s)\r?\n?# >>> TheSecretJuice >>>.*?# <<< TheSecretJuice <<<\r?\n?'
        if ($content -match $pattern) {
            profile Backup
            $updated = [regex]::Replace($content, $pattern, "`r`n")
            $utf8NoBom = New-Object System.Text.UTF8Encoding($false)
            [System.IO.File]::WriteAllText($PROFILE, $updated, $utf8NoBom)
            Write-Host "Removed TheSecretJuice hook from $PROFILE" -ForegroundColor Green
        } else {
            Write-Host "No TheSecretJuice marker block found in $PROFILE" -ForegroundColor Yellow
        }
    }
    if ($RemoveFiles -and $global:JuiceRoot -and (Test-Path -LiteralPath $global:JuiceRoot)) {
        $confirm = Read-Host "Delete '$global:JuiceRoot'? (yes/no)"
        if ($confirm -eq 'yes') {
            Remove-Item -LiteralPath $global:JuiceRoot -Recurse -Force
            Write-Host "Deleted $global:JuiceRoot" -ForegroundColor Green
        }
    }
}

function juice-help {
    param([Parameter(Position = 0)][string]$Module)
    if ($Module) {
        $cmdName = "$($Module.ToLowerInvariant())-help"
        if (Get-Command $cmdName -ErrorAction SilentlyContinue) {
            & $cmdName
            return
        }
        Write-Host "No help found for '$Module'. Loaded modules: $($global:JuiceLoaded -join ', ')" -ForegroundColor Yellow
        return
    }

    Write-Host "`nTheSecretJuice v5 — Fast PowerShell Terminal Enhancer" -ForegroundColor Magenta
    Write-Host "Booted in $($global:JuiceBootMs) ms | Loaded: $($global:JuiceLoaded -join ', ')`n" -ForegroundColor DarkGray

    Write-Host "Enhancement Scripts:" -ForegroundColor Cyan
    $entries = @(
        @{ Id = 'nav';    Cmd = 'nav-help';    Desc = 'eza listings (ll/la/lt), smart ls, zoxide (zz/zi), bookmarks' },
        @{ Id = 'search'; Cmd = 'search-help'; Desc = 'fzf, bat, ripgrep & fd helpers (fz/ff/fcd/fgrep/fh/fp/bcat)' },
        @{ Id = 'git';    Cmd = 'git-help';    Desc = 'Interactive git menu, fuzzy branches/logs & delta diff' },
        @{ Id = 'media';  Cmd = 'yt-help';     Desc = 'yt-dlp presets (yt/yt-video/yt-audio/yt-playlist/yt-cookies)' },
        @{ Id = 'sys';    Cmd = 'sys-help';    Desc = 'Safe robocopy, EFS cipher, sys-info, net-info, ports & cleanup' }
    )
    foreach ($e in $entries) {
        $state = if ($global:JuiceLoaded -contains $e.Id) { '[ON]' } else { '[OFF]' }
        $col = if ($global:JuiceLoaded -contains $e.Id) { 'Green' } else { 'DarkGray' }
        Write-Host ("  {0,-6} {1,-13} {2}" -f $state, $e.Cmd, $e.Desc) -ForegroundColor $col
    }

    Write-Host "`nCore Commands:" -ForegroundColor Cyan
    Write-Host "  juice-doctor             Audit installed CLI tools, modules & config" -ForegroundColor White
    Write-Host "  juice-stats              Show per-script boot timings in milliseconds" -ForegroundColor White
    Write-Host "  juice-add <tool...>      Install missing CLI tools (or 'recommended' / 'all')" -ForegroundColor White
    Write-Host "  juice-toggle <id> on|off Toggle script (nav/search/git/media/sys) or ls/cat/icons" -ForegroundColor White
    Write-Host "  juice-update             Pull latest enhancer scripts (keeps config.json)" -ForegroundColor White
    Write-Host "  profile <Action>         Reload | Edit | Backup | Compare | List | Stats | ClearCache" -ForegroundColor White
    Write-Host "  juice-uninstall          Remove `$PROFILE hook (add -RemoveFiles to clean up)" -ForegroundColor White
    Write-Host "`nTip: Set `$env:PWSH_MINIMAL='1' for clean zero-profile shell startup.`n" -ForegroundColor DarkGray
}

function juice {
    param([Parameter(ValueFromRemainingArguments = $true)][string[]]$ArgsRest)
    if (-not $ArgsRest -or $ArgsRest.Count -eq 0) { juice-help; return }
    switch ($ArgsRest[0].ToLowerInvariant()) {
        'help'      { juice-help ($ArgsRest[1]) }
        'doctor'    { juice-doctor }
        'stats'     { juice-stats }
        'timings'   { juice-stats }
        'add'       { $rest = if ($ArgsRest.Count -gt 1) { $ArgsRest[1..($ArgsRest.Count - 1)] } else { @() }; juice-add @rest }
        'toggle'    { if ($ArgsRest.Count -ge 2) { juice-toggle $ArgsRest[1] $(if ($ArgsRest.Count -ge 3) { $ArgsRest[2] } else { 'toggle' }) } else { Write-Host "Usage: juice toggle <id> [on|off]" -ForegroundColor Yellow } }
        'update'    { juice-update }
        'reload'    { profile Reload }
        'cache'     { Clear-ProfileCache }
        'uninstall' { juice-uninstall }
        default     { juice-help $ArgsRest[0] }
    }
}
