# ============================================================================
# TheSecretJuice v5 — Fast Modular PowerShell Loader
# Dot-sourced from $PROFILE via a single guarded marker block.
# Minimal Mode: $env:PWSH_MINIMAL = '1'; pwsh
# Debug Mode:   $global:JUICE_DEBUG = $true; . $PROFILE
# ============================================================================

if ($env:PWSH_MINIMAL -eq '1') { return }

$__juiceSw = [System.Diagnostics.Stopwatch]::StartNew()
$__juiceRoot = if ($env:JUICE_HOME) { $env:JUICE_HOME } else { $PSScriptRoot }
$__juiceEnhanceDir = Join-Path $__juiceRoot 'enhance'
$__juiceCacheDir = Join-Path $__juiceRoot 'cache'
$__juiceConfigPath = Join-Path $__juiceRoot 'config.json'

$global:JuiceRoot = $__juiceRoot
$global:JuiceCacheDir = $__juiceCacheDir
$global:JuiceConfigPath = $__juiceConfigPath
$global:JuiceTimings = [ordered]@{}
$global:JuiceLoaded = New-Object 'System.Collections.Generic.List[string]'

if (-not [System.IO.Directory]::Exists($__juiceCacheDir)) {
    [void][System.IO.Directory]::CreateDirectory($__juiceCacheDir)
}

# Load user configuration once (PS 5.1 + 7+ safe)
$__defaultConfig = [ordered]@{
    version         = '5.0.0'
    enabledScripts  = @('profile', 'nav', 'search', 'git', 'media', 'sys')
    overrideLs      = $false
    overrideCat     = $false
    terminalIcons   = $false
    promptEngine    = 'none'
    promptThemeFile = ''
    nerdFont        = ''
    lazyModules     = @()
}

$__cfg = [ordered]@{}
foreach ($k in $__defaultConfig.Keys) { $__cfg[$k] = $__defaultConfig[$k] }

if ([System.IO.File]::Exists($__juiceConfigPath)) {
    try {
        $__rawJson = [System.IO.File]::ReadAllText($__juiceConfigPath, [System.Text.Encoding]::UTF8)
        $__parsed = $__rawJson | ConvertFrom-Json
        if ($null -ne $__parsed) {
            foreach ($prop in $__parsed.PSObject.Properties) {
                $__cfg[$prop.Name] = $prop.Value
            }
        }
    } catch {
        # Fallback cleanly to defaults if config.json is unreadable
    }
}
$global:JuiceConfig = $__cfg

# Build/load fast tool-path cache keyed by current PATH value to avoid repeated Get-Command calls
$__toolCacheFile = Join-Path $__juiceCacheDir 'tools-cache.ps1'
$__currentPathHash = 0
if ($env:Path) {
    $__sha = [System.Security.Cryptography.SHA256]::Create()
    try {
        $__bytes = [System.Text.Encoding]::UTF8.GetBytes($env:Path)
        $__hashBytes = $__sha.ComputeHash($__bytes)
        $__currentPathHash = ([System.BitConverter]::ToString($__hashBytes) -replace '-', '').Substring(0, 12)
    } finally {
        $__sha.Dispose()
    }
}

$__needToolCache = -not [System.IO.File]::Exists($__toolCacheFile)
if (-not $__needToolCache) {
    try {
        $__firstLine = [System.IO.File]::ReadLines($__toolCacheFile) | Select-Object -First 1
        if ($__firstLine -ne "# PATH_HASH=$__currentPathHash") { $__needToolCache = $true }
    } catch {
        $__needToolCache = $true
    }
}

if ($__needToolCache) {
    $__trackedCmds = @(
        'eza', 'zoxide', 'fzf', 'bat', 'rg', 'fd', 'git', 'delta', 'lazygit', 'gh',
        'jq', 'yq', 'glow', 'tldr', 'dust', 'btop', 'fastfetch', 'yt-dlp', 'ffmpeg',
        'oh-my-posh', 'starship', 'winget', 'scoop', 'choco', 'code', 'robocopy', 'cipher'
    )
    $__sb = New-Object System.Text.StringBuilder
    [void]$__sb.AppendLine("# PATH_HASH=$__currentPathHash")
    [void]$__sb.AppendLine('$global:JuiceTools = @{')
    foreach ($__c in $__trackedCmds) {
        $__found = Get-Command $__c -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1
        if ($__found -and $__found.Source) {
            $__esc = $__found.Source.Replace("'", "''")
            [void]$__sb.AppendLine("    '$__c' = '$__esc'")
        }
    }
    [void]$__sb.AppendLine('}')
    try {
        $__utf8NoBom = New-Object System.Text.UTF8Encoding($false)
        [System.IO.File]::WriteAllText($__toolCacheFile, $__sb.ToString(), $__utf8NoBom)
    } catch { }
}

if ([System.IO.File]::Exists($__toolCacheFile)) {
    . $__toolCacheFile
} else {
    $global:JuiceTools = @{}
}

# Helper for instant tool lookup (0ms hashtable check with fallback)
function global:Get-JuiceToolPath {
    param([Parameter(Mandatory)][string]$CommandName)
    if ($global:JuiceTools -and $global:JuiceTools.ContainsKey($CommandName)) {
        $p = $global:JuiceTools[$CommandName]
        if ($p -and [System.IO.File]::Exists($p)) { return $p }
    }
    $found = Get-Command $CommandName -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($found -and $found.Source) {
        if ($null -eq $global:JuiceTools) { $global:JuiceTools = @{} }
        $global:JuiceTools[$CommandName] = $found.Source
        return $found.Source
    }
    return $null
}

# Helper: cache output of external CLI init scripts (oh-my-posh, zoxide, starship)
function global:Invoke-JuiceCachedInit {
    param(
        [Parameter(Mandatory)][string]$Name,
        [Parameter(Mandatory)][scriptblock]$Generator,
        [string]$WatchFile
    )
    $cacheFile = Join-Path $global:JuiceCacheDir "$Name.ps1"
    $stale = -not [System.IO.File]::Exists($cacheFile)
    if (-not $stale -and $WatchFile -and [System.IO.File]::Exists($WatchFile)) {
        $stale = [System.IO.File]::GetLastWriteTimeUtc($WatchFile) -gt [System.IO.File]::GetLastWriteTimeUtc($cacheFile)
    }
    if ($stale) {
        try {
            $out = & $Generator | Out-String
            if (-not [string]::IsNullOrWhiteSpace($out)) {
                $utf8NoBom = New-Object System.Text.UTF8Encoding($false)
                [System.IO.File]::WriteAllText($cacheFile, $out, $utf8NoBom)
            }
        } catch {
            return
        }
    }
    if ([System.IO.File]::Exists($cacheFile)) {
        . $cacheFile
    }
}

# Always ensure profile-enhance loads first (provides helpers & juice manager)
$__enabled = New-Object 'System.Collections.Generic.List[string]'
[void]$__enabled.Add('profile')
if ($__cfg.enabledScripts) {
    foreach ($__s in $__cfg.enabledScripts) {
        $__norm = [string]$__s
        if ($__norm -and -not $__enabled.Contains($__norm.ToLowerInvariant())) {
            [void]$__enabled.Add($__norm.ToLowerInvariant())
        }
    }
}

foreach ($__id in $__enabled) {
    $__scriptPath = Join-Path $__juiceEnhanceDir "$__id-enhance.ps1"
    if ([System.IO.File]::Exists($__scriptPath)) {
        $__ms0 = $__juiceSw.Elapsed.TotalMilliseconds
        try {
            . $__scriptPath
            [void]$global:JuiceLoaded.Add($__id)
        } catch {
            if ($global:JUICE_DEBUG) {
                Write-Warning "TheSecretJuice: failed to load $__id-enhance.ps1: $($_.Exception.Message)"
            }
        }
        $global:JuiceTimings[$__id] = [math]::Round($__juiceSw.Elapsed.TotalMilliseconds - $__ms0, 2)
    }
}

# Optional prompt theme initialization (cached)
$__promptMs0 = $__juiceSw.Elapsed.TotalMilliseconds
if ($__cfg.promptEngine -eq 'oh-my-posh' -and (Get-JuiceToolPath 'oh-my-posh')) {
    $__ompPath = ''
    if ($__cfg.promptThemeFile) {
        if ([System.IO.Path]::IsPathRooted($__cfg.promptThemeFile)) {
            $__ompPath = $__cfg.promptThemeFile
        } else {
            $__ompPath = Join-Path $__juiceRoot $__cfg.promptThemeFile
        }
    }
    if ($__ompPath -and [System.IO.File]::Exists($__ompPath)) {
        $__ompExe = Get-JuiceToolPath 'oh-my-posh'
        Invoke-JuiceCachedInit -Name 'omp-init' -WatchFile $__ompPath -Generator {
            & $__ompExe init pwsh --config $__ompPath
        }
    }
} elseif ($__cfg.promptEngine -eq 'starship' -and (Get-JuiceToolPath 'starship')) {
    $__starExe = Get-JuiceToolPath 'starship'
    Invoke-JuiceCachedInit -Name 'starship-init' -Generator {
        & $__starExe init powershell
    }
}
$global:JuiceTimings['prompt'] = [math]::Round($__juiceSw.Elapsed.TotalMilliseconds - $__promptMs0, 2)

# Optional Terminal-Icons (user-selected during install)
if ($__cfg.terminalIcons -eq $true) {
    $__iconMs0 = $__juiceSw.Elapsed.TotalMilliseconds
    if (Get-Module -ListAvailable -Name 'Terminal-Icons') {
        Import-Module 'Terminal-Icons' -ErrorAction SilentlyContinue | Out-Null
    }
    $global:JuiceTimings['icons'] = [math]::Round($__juiceSw.Elapsed.TotalMilliseconds - $__iconMs0, 2)
}

# Optional lazy-loaded heavy PowerShell modules (zero startup cost)
if ($__cfg.lazyModules -and (Get-Command Enable-JuiceLazyModule -ErrorAction SilentlyContinue)) {
    foreach ($__mod in $__cfg.lazyModules) {
        switch ([string]$__mod) {
            'PSFzf'    { Enable-JuiceLazyModule -ModuleName 'PSFzf'    -Commands @('Invoke-Fzf', 'Invoke-FuzzyGitStatus', 'Invoke-FuzzyEdit', 'Set-PsFzfOption') }
            'posh-git' { Enable-JuiceLazyModule -ModuleName 'posh-git' -Commands @('Get-GitStatus', 'Write-VcsStatus', 'Add-PoshGitToPrompt') }
        }
    }
}

$__juiceSw.Stop()
$global:JuiceBootMs = [math]::Round($__juiceSw.Elapsed.TotalMilliseconds, 2)

if ($global:JUICE_DEBUG) {
    Write-Host "TheSecretJuice loaded ($($global:JuiceLoaded -join ', ')) in $($global:JuiceBootMs) ms" -ForegroundColor DarkGray
}

# Clean up loader temporaries from caller scope
Remove-Variable __juiceSw, __juiceRoot, __juiceEnhanceDir, __juiceCacheDir, __juiceConfigPath, __defaultConfig, __cfg, __rawJson, __parsed, __toolCacheFile, __currentPathHash, __sha, __bytes, __hashBytes, __needToolCache, __firstLine, __trackedCmds, __sb, __c, __found, __esc, __utf8NoBom, __enabled, __s, __norm, __id, __scriptPath, __ms0, __promptMs0, __ompPath, __ompExe, __starExe, __iconMs0, __mod -ErrorAction SilentlyContinue
