<#
.SYNOPSIS
    TheSecretJuice v5 — One-Line Interactive PowerShell Enhancer Installer.

.DESCRIPTION
    Installs your chosen modern CLI tools (eza, zoxide, fzf, bat, ripgrep, fd, yt-dlp, ...),
    Terminal-Icons & optional PS modules, Nerd Font, optional prompt theme (highContext Dark/Neon
    or Starship), and fast modular enhancement scripts (nav, search, git, media, sys, profile).
    Wires a single guarded dot-source block into $PROFILE and reloads it.

.EXAMPLE
    irm https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/install.ps1 | iex

.EXAMPLE
    $env:JUICE_YES='1'; irm https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/install.ps1 | iex

.EXAMPLE
    .\install.ps1 -NoProfile -SkipTools -SkipFonts -SkipModules -Yes
#>
param(
    [string]$JuiceHome = $env:JUICE_HOME,
    [string]$Branch = $env:JUICE_BRANCH,
    [string]$LocalSource = '',
    [string]$Scripts = $env:JUICE_SCRIPTS,
    [switch]$Yes,
    [switch]$SkipTools,
    [switch]$SkipFonts,
    [switch]$SkipModules,
    [switch]$SkipTheme,
    [switch]$NoProfile,
    [switch]$NoReload
)

if (-not $Yes -and ($env:JUICE_YES -eq '1' -or $env:JUICE_YES -eq 'true')) { $Yes = $true }
if (-not $SkipTools -and ($env:JUICE_SKIP_TOOLS -eq '1' -or $env:JUICE_SKIP_TOOLS -eq 'true')) { $SkipTools = $true }
if (-not $SkipFonts -and ($env:JUICE_SKIP_FONTS -eq '1' -or $env:JUICE_SKIP_FONTS -eq 'true')) { $SkipFonts = $true }
if (-not $SkipModules -and ($env:JUICE_SKIP_MODULES -eq '1' -or $env:JUICE_SKIP_MODULES -eq 'true')) { $SkipModules = $true }
if (-not $SkipTheme -and ($env:JUICE_SKIP_THEME -eq '1' -or $env:JUICE_SKIP_THEME -eq 'true')) { $SkipTheme = $true }
if (-not $NoProfile -and ($env:JUICE_NO_PROFILE -eq '1' -or $env:JUICE_NO_PROFILE -eq 'true')) { $NoProfile = $true }
if (-not $NoReload -and ($env:JUICE_NO_RELOAD -eq '1' -or $env:JUICE_NO_RELOAD -eq 'true')) { $NoReload = $true }

$__invokedDir = if ($PSScriptRoot) { $PSScriptRoot } else { '' }

& {
    param(
        [string]$JuiceHome,
        [string]$Branch,
        [string]$LocalSource,
        [string]$Scripts,
        [string]$InvokedDir,
        [bool]$Yes,
        [bool]$SkipTools,
        [bool]$SkipFonts,
        [bool]$SkipModules,
        [bool]$SkipTheme,
        [bool]$NoProfile,
        [bool]$NoReload
    )

    $ErrorActionPreference = 'Stop'
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

    $repo = 'mini-page/TheSecretJuice'
    if (-not $Branch) { $Branch = 'main' }
    if (-not $JuiceHome) { $JuiceHome = Join-Path $HOME '.thesecretjuice' }
    $rawBase = "https://raw.githubusercontent.com/$repo/$Branch"

    # Auto-detect local repo checkout when running .\install.ps1 directly
    if (-not $LocalSource -and $InvokedDir) {
        $candidate = Join-Path $InvokedDir 'scripts\tools.json'
        if ([System.IO.File]::Exists($candidate)) {
            $LocalSource = $InvokedDir
        }
    }

    $utf8NoBom = New-Object System.Text.UTF8Encoding($false)

    function Write-Step {
        param([string]$Text)
        Write-Host "`n==> $Text" -ForegroundColor Cyan
    }

    function Get-JuiceAsset {
        param([Parameter(Mandatory)][string]$RepoRelativePath, [Parameter(Mandatory)][string]$DestPath)
        $destDir = Split-Path -Parent $DestPath
        if ($destDir -and -not [System.IO.Directory]::Exists($destDir)) {
            [void][System.IO.Directory]::CreateDirectory($destDir)
        }
        if ($LocalSource) {
            $src = Join-Path $LocalSource ($RepoRelativePath -replace '/', '\')
            if (-not [System.IO.File]::Exists($src)) {
                throw "Local source file missing: $src"
            }
            Copy-Item -LiteralPath $src -Destination $DestPath -Force
        } else {
            Invoke-WebRequest -Uri "$rawBase/$RepoRelativePath" -OutFile $DestPath -UseBasicParsing -ErrorAction Stop
        }
    }

    function Get-JuiceAssetText {
        param([Parameter(Mandatory)][string]$RepoRelativePath)
        if ($LocalSource) {
            $src = Join-Path $LocalSource ($RepoRelativePath -replace '/', '\')
            return [System.IO.File]::ReadAllText($src, [System.Text.Encoding]::UTF8)
        }
        $resp = Invoke-WebRequest -Uri "$rawBase/$RepoRelativePath" -UseBasicParsing -ErrorAction Stop
        return $resp.Content
    }

    function Read-YesNo {
        param([string]$Prompt, [bool]$DefaultYes = $true)
        if ($Yes) { return $DefaultYes }
        $hint = if ($DefaultYes) { '[Y/n]' } else { '[y/N]' }
        $ans = Read-Host "  $Prompt $hint"
        if ([string]::IsNullOrWhiteSpace($ans)) { return $DefaultYes }
        return ($ans -match '^(?i)y(es)?$')
    }

    function Select-MultiItems {
        param(
            [Parameter(Mandatory)][string]$Title,
            [Parameter(Mandatory)][array]$Items
        )
        # Each item: @{ Label; Detail; Status; Selected; Locked }
        if ($Items.Count -eq 0) { return @() }
        if ($Yes) {
            return @($Items | Where-Object { $_.Selected -or $_.Locked })
        }

        $interactive = $false
        try {
            $interactive = (-not [Console]::IsInputRedirected) -and (-not [Console]::IsOutputRedirected) -and ($Host.Name -eq 'ConsoleHost')
        } catch {
            $interactive = $false
        }

        if ($interactive) {
            $states = New-Object 'bool[]' $Items.Count
            for ($i = 0; $i -lt $Items.Count; $i++) {
                $states[$i] = [bool]($Items[$i].Selected -or $Items[$i].Locked)
            }
            $cursor = 0
            $height = [Console]::WindowHeight
            $drawCount = $Items.Count + 2
            $startTop = [Console]::CursorTop
            if ($startTop + $drawCount -ge $height) {
                Write-Host ("`n" * ([math]::Min($drawCount, $height - 1)))
                $startTop = [math]::Max(0, [Console]::CursorTop - $drawCount)
            }
            $origVis = [Console]::CursorVisible
            try {
                [Console]::CursorVisible = $false
                while ($true) {
                    [Console]::SetCursorPosition(0, $startTop)
                    Write-Host ("  {0}  (Up/Down, Space=toggle, A=all, N=none, Enter=ok, Q=skip)" -f $Title).PadRight([Console]::WindowWidth - 1) -ForegroundColor Yellow
                    for ($i = 0; $i -lt $Items.Count; $i++) {
                        $it = $Items[$i]
                        $ptr = if ($i -eq $cursor) { '>' } else { ' ' }
                        $chk = if ($it.Locked) { '[*]' } elseif ($states[$i]) { '[x]' } else { '[ ]' }
                        $statusTxt = if ($it.Status) { " [$($it.Status)]" } else { '' }
                        $line = "  $ptr $chk $($it.Label)$statusTxt - $($it.Detail)"
                        if ($line.Length -ge [Console]::WindowWidth) {
                            $line = $line.Substring(0, [Console]::WindowWidth - 2)
                        }
                        $col = if ($i -eq $cursor) { 'Cyan' } elseif ($states[$i]) { 'Green' } else { 'Gray' }
                        Write-Host $line.PadRight([Console]::WindowWidth - 1) -ForegroundColor $col
                    }
                    Write-Host ("  Selected: {0} / {1}" -f (@($states | Where-Object { $_ }).Count), $Items.Count).PadRight([Console]::WindowWidth - 1) -ForegroundColor DarkGray

                    $key = [Console]::ReadKey($true)
                    switch ($key.Key) {
                        'UpArrow'   { if ($cursor -gt 0) { $cursor-- } else { $cursor = $Items.Count - 1 } }
                        'DownArrow' { if ($cursor -lt $Items.Count - 1) { $cursor++ } else { $cursor = 0 } }
                        'Spacebar'  { if (-not $Items[$cursor].Locked) { $states[$cursor] = -not $states[$cursor] } }
                        'A'         { for ($j = 0; $j -lt $Items.Count; $j++) { $states[$j] = $true } }
                        'N'         { for ($j = 0; $j -lt $Items.Count; $j++) { if (-not $Items[$j].Locked) { $states[$j] = $false } } }
                        'Enter'     {
                            $picked = @()
                            for ($j = 0; $j -lt $Items.Count; $j++) {
                                if ($states[$j] -or $Items[$j].Locked) { $picked += $Items[$j] }
                            }
                            return $picked
                        }
                        'Escape'    { return @($Items | Where-Object { $_.Locked }) }
                        'Q'         { return @($Items | Where-Object { $_.Locked }) }
                    }
                }
            } finally {
                [Console]::CursorVisible = $origVis
                Write-Host ""
            }
        }

        # Fallback: numbered comma-separated selection
        Write-Host "  $Title" -ForegroundColor Yellow
        for ($i = 0; $i -lt $Items.Count; $i++) {
            $it = $Items[$i]
            $mark = if ($it.Locked) { '*' } elseif ($it.Selected) { 'x' } else { ' ' }
            $statusTxt = if ($it.Status) { " [$($it.Status)]" } else { '' }
            Write-Host ("    [{0,2}] ({1}) {2}{3} - {4}" -f ($i + 1), $mark, $it.Label, $statusTxt, $it.Detail) -ForegroundColor $(if ($it.Selected -or $it.Locked) { 'Green' } else { 'Gray' })
        }
        $ans = Read-Host "  Enter numbers (e.g. 1,2,4), 'a'=all, 'n'=skip, Enter=defaults"
        if ([string]::IsNullOrWhiteSpace($ans)) {
            return @($Items | Where-Object { $_.Selected -or $_.Locked })
        }
        if ($ans -match '^(?i)a(ll)?$') { return @($Items) }
        if ($ans -match '^(?i)n(one)?$|^(?i)q$') { return @($Items | Where-Object { $_.Locked }) }
        $out = @()
        $seen = @{}
        foreach ($tok in ($ans -split ',')) {
            $idx = 0
            if ([int]::TryParse($tok.Trim(), [ref]$idx) -and $idx -ge 1 -and $idx -le $Items.Count) {
                $seen[$idx - 1] = $true
            }
        }
        for ($i = 0; $i -lt $Items.Count; $i++) {
            if ($seen.ContainsKey($i) -or $Items[$i].Locked) { $out += $Items[$i] }
        }
        return $out
    }

    function Select-SingleItem {
        param(
            [Parameter(Mandatory)][string]$Title,
            [Parameter(Mandatory)][array]$Items,
            [int]$DefaultIndex = 0
        )
        if ($Yes) { return $Items[$DefaultIndex] }
        Write-Host "  $Title" -ForegroundColor Yellow
        for ($i = 0; $i -lt $Items.Count; $i++) {
            $tag = if ($i -eq $DefaultIndex) { ' (default)' } else { '' }
            Write-Host ("    [{0}] {1}{2} - {3}" -f ($i + 1), $Items[$i].Label, $tag, $Items[$i].Detail) -ForegroundColor $(if ($i -eq $DefaultIndex) { 'Green' } else { 'Gray' })
        }
        $ans = Read-Host "  Choice (Enter=$($DefaultIndex + 1))"
        $idx = 0
        if ([int]::TryParse($ans, [ref]$idx) -and $idx -ge 1 -and $idx -le $Items.Count) {
            return $Items[$idx - 1]
        }
        return $Items[$DefaultIndex]
    }

    function Install-CliPackage {
        param($Tool, [bool]$HasWinget, [bool]$HasScoop, [bool]$HasChoco)
        Write-Host "    Installing $($Tool.name)..." -ForegroundColor Cyan
        if ($HasWinget -and $Tool.wingetId) {
            & winget install --id $Tool.wingetId --exact --accept-package-agreements --accept-source-agreements --silent
            if ($LASTEXITCODE -eq 0) { return $true }
        }
        if ($HasScoop -and $Tool.scoopPkg) {
            & scoop install $Tool.scoopPkg
            if ($LASTEXITCODE -eq 0) { return $true }
        }
        if ($HasChoco -and $Tool.chocoPkg) {
            & choco install $Tool.chocoPkg -y
            if ($LASTEXITCODE -eq 0) { return $true }
        }
        Write-Host "    Could not install $($Tool.name) automatically." -ForegroundColor Yellow
        return $false
    }

    function Refresh-SessionPath {
        $machine = [Environment]::GetEnvironmentVariable('Path', 'Machine')
        $user = [Environment]::GetEnvironmentVariable('Path', 'User')
        $parts = @()
        if ($machine) { $parts += $machine }
        if ($user) { $parts += $user }
        if ($parts.Count -gt 0) { $env:Path = ($parts -join ';') }
    }

    function Update-WindowsTerminalFont {
        param([string]$FontFace)
        $wtPaths = @(
            (Join-Path $env:LOCALAPPDATA 'Packages\Microsoft.WindowsTerminal_8wekyb3d8bbwe\LocalState\settings.json'),
            (Join-Path $env:LOCALAPPDATA 'Packages\Microsoft.WindowsTerminalPreview_8wekyb3d8bbwe\LocalState\settings.json')
        )
        foreach ($wtPath in $wtPaths) {
            if (-not [System.IO.File]::Exists($wtPath)) { continue }
            $backupDir = Join-Path $JuiceHome 'backups'
            if (-not [System.IO.Directory]::Exists($backupDir)) { [void][System.IO.Directory]::CreateDirectory($backupDir) }
            $stamp = Get-Date -Format 'yyyyMMdd_HHmmss'
            Copy-Item -LiteralPath $wtPath -Destination (Join-Path $backupDir "wt-settings_$stamp.json") -Force
            try {
                $wt = [System.IO.File]::ReadAllText($wtPath, [System.Text.Encoding]::UTF8) | ConvertFrom-Json
                if (-not $wt.profiles) { continue }
                if (-not $wt.profiles.defaults) {
                    $wt.profiles | Add-Member -NotePropertyName defaults -NotePropertyValue ([pscustomobject]@{})
                }
                if (-not $wt.profiles.defaults.font) {
                    $wt.profiles.defaults | Add-Member -NotePropertyName font -NotePropertyValue ([pscustomobject]@{ face = $FontFace })
                } else {
                    if ($wt.profiles.defaults.font.PSObject.Properties['face']) {
                        $wt.profiles.defaults.font.face = $FontFace
                    } else {
                        $wt.profiles.defaults.font | Add-Member -NotePropertyName face -NotePropertyValue $FontFace
                    }
                }
                [System.IO.File]::WriteAllText($wtPath, ($wt | ConvertTo-Json -Depth 20), $utf8NoBom)
                Write-Host "    Updated Windows Terminal font -> $FontFace (backup saved)" -ForegroundColor Green
            } catch {
                Write-Host "    Skipped WT settings update: $($_.Exception.Message)" -ForegroundColor Yellow
            }
        }
    }

    # =========================================================================
    # Start Setup
    # =========================================================================
    Write-Host ""
    Write-Host "  ======================================================" -ForegroundColor Magenta
    Write-Host "   TheSecretJuice v5 :: Fast PowerShell Terminal Enhancer" -ForegroundColor Magenta
    Write-Host "  ======================================================" -ForegroundColor Magenta
    Write-Host "  Source : $(if ($LocalSource) { "local ($LocalSource)" } else { "github ($repo@$Branch)" })" -ForegroundColor DarkGray
    Write-Host "  Target : $JuiceHome" -ForegroundColor DarkGray

    $catalogText = Get-JuiceAssetText -RepoRelativePath 'scripts/tools.json'
    $catalog = $catalogText | ConvertFrom-Json

    $hasWinget = [bool](Get-Command winget -CommandType Application -ErrorAction SilentlyContinue)
    $hasScoop  = [bool](Get-Command scoop -ErrorAction SilentlyContinue)
    $hasChoco  = [bool](Get-Command choco -CommandType Application -ErrorAction SilentlyContinue)
    $mgrs = @()
    if ($hasWinget) { $mgrs += 'winget' }
    if ($hasScoop)  { $mgrs += 'scoop' }
    if ($hasChoco)  { $mgrs += 'choco' }
    Write-Host "  PkgMgr : $(if ($mgrs.Count -gt 0) { $mgrs -join ', ' } else { 'none detected' })" -ForegroundColor DarkGray

    # ---------- 1. Modern CLI Tools ----------
    if (-not $SkipTools -and $catalog.cliTools) {
        Write-Step "Step 1/5 :: Choose Modern CLI Tools (advanced replacements)"
        $toolChoices = @()
        foreach ($t in $catalog.cliTools) {
            $installed = [bool](Get-Command $t.cmd -CommandType Application -ErrorAction SilentlyContinue)
            $toolChoices += @{
                Label    = "{0,-16} (replaces {1})" -f $t.name, $t.replaces
                Detail   = $t.desc
                Status   = if ($installed) { 'INSTALLED' } else { '' }
                Selected = (-not $installed) -and [bool]$t.recommended
                Locked   = $false
                Data     = $t
                Already  = $installed
            }
        }
        $pickedTools = @(Select-MultiItems -Title 'Select CLI tools to install' -Items $toolChoices)
        $toInstall = @($pickedTools | Where-Object { -not $_.Already })
        if ($toInstall.Count -gt 0) {
            if ($mgrs.Count -eq 0) {
                Write-Host "  No package manager found (install winget or scoop first). Skipping tool downloads." -ForegroundColor Yellow
            } else {
                foreach ($pt in $toInstall) {
                    [void](Install-CliPackage -Tool $pt.Data -HasWinget $hasWinget -HasScoop $hasScoop -HasChoco $hasChoco)
                }
                Refresh-SessionPath
            }
        } else {
            Write-Host "  No new CLI tools selected." -ForegroundColor DarkGray
        }
    }

    # ---------- 2. PowerShell Visual & QoL Modules ----------
    $enableTerminalIcons = $false
    $lazyModules = New-Object 'System.Collections.Generic.List[string]'
    if (-not $SkipModules -and $catalog.psModules) {
        Write-Step "Step 2/5 :: Choose PowerShell Visual Modules (Icons & Helpers)"
        $modChoices = @()
        foreach ($m in $catalog.psModules) {
            $installed = [bool](Get-Module -ListAvailable -Name $m.id)
            $modChoices += @{
                Label    = $m.name
                Detail   = $m.desc
                Status   = if ($installed) { 'INSTALLED' } else { '' }
                Selected = [bool]$m.recommended
                Locked   = $false
                Data     = $m
                Already  = $installed
            }
        }
        $pickedMods = @(Select-MultiItems -Title 'Select PowerShell modules' -Items $modChoices)
        foreach ($pm in $pickedMods) {
            $m = $pm.Data
            if (-not $pm.Already) {
                Write-Host "    Installing module $($m.name) (CurrentUser)..." -ForegroundColor Cyan
                try {
                    if (Get-Command Install-PSResource -ErrorAction SilentlyContinue) {
                        Install-PSResource -Name $m.id -Scope CurrentUser -TrustRepository -Quiet -ErrorAction Stop
                    } else {
                        Install-Module -Name $m.id -Scope CurrentUser -Force -AllowClobber -SkipPublisherCheck -ErrorAction Stop
                    }
                } catch {
                    Write-Host "    Could not install $($m.name): $($_.Exception.Message)" -ForegroundColor Yellow
                }
            }
            if ($m.id -eq 'Terminal-Icons') { $enableTerminalIcons = $true }
            elseif ($m.lazy) { [void]$lazyModules.Add($m.id) }
        }
    } elseif (Get-Module -ListAvailable -Name 'Terminal-Icons') {
        $enableTerminalIcons = $false
    }

    # ---------- 3. Nerd Font ----------
    $chosenFont = ''
    if (-not $SkipFonts -and $catalog.fonts) {
        Write-Step "Step 3/5 :: Install a Nerd Font (renders terminal & eza icons)"
        $fontItems = @()
        foreach ($f in $catalog.fonts) {
            $fontItems += @{ Label = $f.displayName; Detail = $f.desc; Data = $f }
        }
        $fontItems += @{ Label = 'Skip font install'; Detail = 'I already have a Nerd Font configured'; Data = $null }
        $pickedFont = Select-SingleItem -Title 'Pick a Nerd Font' -Items $fontItems -DefaultIndex $(if ($Yes) { $fontItems.Count - 1 } else { 0 })
        if ($pickedFont.Data) {
            $fd = $pickedFont.Data
            $chosenFont = $fd.familyFace
            $ompExe = Get-Command oh-my-posh -CommandType Application -ErrorAction SilentlyContinue
            if ($ompExe) {
                Write-Host "    Installing $($fd.displayName) via oh-my-posh..." -ForegroundColor Cyan
                & $ompExe.Source font install $fd.ompName
            } elseif ($hasScoop) {
                Write-Host "    Installing $($fd.displayName) via scoop nerd-fonts..." -ForegroundColor Cyan
                & scoop bucket add nerd-fonts 2>$null | Out-Null
                & scoop install $fd.scoopPkg
            } else {
                Write-Host "    Tip: Install oh-my-posh or download from https://www.nerdfonts.com/font-downloads" -ForegroundColor Yellow
            }
            if (Read-YesNo -Prompt "Set '$($fd.familyFace)' as default font in Windows Terminal (with backup)?" -DefaultYes $false) {
                Update-WindowsTerminalFont -FontFace $fd.familyFace
            }
        }
    }

    # ---------- 4. Optional Prompt Theme ----------
    $promptEngine = 'none'
    $promptThemeFile = ''
    if (-not $SkipTheme -and $catalog.themes) {
        Write-Step "Step 4/5 :: Choose an Optional Prompt Theme"
        $themeItems = @()
        foreach ($th in $catalog.themes) {
            $themeItems += @{ Label = $th.name; Detail = $th.desc; Data = $th }
        }
        $pickedTheme = Select-SingleItem -Title 'Pick a prompt theme' -Items $themeItems -DefaultIndex 0
        $td = $pickedTheme.Data
        $promptEngine = $td.engine
        $promptThemeFile = $td.file

        if ($promptEngine -eq 'oh-my-posh' -and -not (Get-Command oh-my-posh -CommandType Application -ErrorAction SilentlyContinue) -and -not $SkipTools) {
            $ompTool = $catalog.cliTools | Where-Object { $_.id -eq 'oh-my-posh' } | Select-Object -First 1
            if ($ompTool -and $mgrs.Count -gt 0) {
                [void](Install-CliPackage -Tool $ompTool -HasWinget $hasWinget -HasScoop $hasScoop -HasChoco $hasChoco)
                Refresh-SessionPath
            }
        } elseif ($promptEngine -eq 'starship' -and -not (Get-Command starship -CommandType Application -ErrorAction SilentlyContinue) -and -not $SkipTools) {
            $stTool = $catalog.cliTools | Where-Object { $_.id -eq 'starship' } | Select-Object -First 1
            if ($stTool -and $mgrs.Count -gt 0) {
                [void](Install-CliPackage -Tool $stTool -HasWinget $hasWinget -HasScoop $hasScoop -HasChoco $hasChoco)
                Refresh-SessionPath
            }
        }
    }

    # ---------- 5. Enhancement Scripts & Smart Overrides ----------
    Write-Step "Step 5/5 :: Choose Modular Enhancement Scripts"
    $enabledScripts = New-Object 'System.Collections.Generic.List[string]'
    if ($Scripts) {
        [void]$enabledScripts.Add('profile')
        foreach ($tok in ($Scripts -split ',')) {
            $s = $tok.Trim().ToLowerInvariant()
            if ($s -and -not $enabledScripts.Contains($s)) { [void]$enabledScripts.Add($s) }
        }
    } else {
        $scriptChoices = @()
        foreach ($sc in $catalog.scripts) {
            $scriptChoices += @{
                Label    = $sc.file
                Detail   = $sc.desc
                Status   = if ($sc.required) { 'CORE' } else { '' }
                Selected = [bool]$sc.defaultEnabled
                Locked   = [bool]$sc.required
                Data     = $sc
            }
        }
        $pickedScripts = @(Select-MultiItems -Title 'Select enhancement scripts to enable' -Items $scriptChoices)
        foreach ($ps in $pickedScripts) {
            if (-not $enabledScripts.Contains($ps.Data.id)) {
                [void]$enabledScripts.Add($ps.Data.id)
            }
        }
    }

    $overrideLs = $false
    if ($enabledScripts.Contains('nav')) {
        $overrideLs = Read-YesNo -Prompt "Enhance 'ls' with eza icons (keeps PowerShell -Recurse/-Filter flags working)?" -DefaultYes $true
    }
    $overrideCat = $false
    if ($enabledScripts.Contains('search')) {
        $overrideCat = Read-YesNo -Prompt "Enhance 'cat' with bat syntax highlighting (keeps PowerShell flags working)?" -DefaultYes $false
    }

    # ---------- Deploy Files ----------
    Write-Step "Deploying enhancer scripts -> $JuiceHome"
    $assets = @(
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

    foreach ($a in $assets) {
        $dest = Join-Path $JuiceHome $a.Local
        Get-JuiceAsset -RepoRelativePath $a.Remote -DestPath $dest
    }
    Write-Host "  Installed $($assets.Count) files." -ForegroundColor Green

    # Save config.json (preserving clean JSON)
    $config = [ordered]@{
        version         = $catalog.version
        enabledScripts  = $enabledScripts.ToArray()
        overrideLs      = $overrideLs
        overrideCat     = $overrideCat
        terminalIcons   = $enableTerminalIcons
        promptEngine    = $promptEngine
        promptThemeFile = $promptThemeFile
        nerdFont        = $chosenFont
        lazyModules     = $lazyModules.ToArray()
    }
    $configPath = Join-Path $JuiceHome 'config.json'
    [System.IO.File]::WriteAllText($configPath, ($config | ConvertTo-Json -Depth 6), $utf8NoBom)

    # Clear old cache so fresh tool paths / theme init are generated
    $cacheDir = Join-Path $JuiceHome 'cache'
    if ([System.IO.Directory]::Exists($cacheDir)) {
        Get-ChildItem -LiteralPath $cacheDir -Filter '*.ps1' -File -ErrorAction SilentlyContinue | Remove-Item -Force
    }

    # ---------- Wire $PROFILE ----------
    $loaderPath = Join-Path $JuiceHome 'loader.ps1'
    $profileStatus = 'skipped (-NoProfile)'
    if (-not $NoProfile -and $PROFILE) {
        $profileDir = Split-Path -Parent $PROFILE
        if ($profileDir -and -not [System.IO.Directory]::Exists($profileDir)) {
            [void][System.IO.Directory]::CreateDirectory($profileDir)
        }
        $existing = ''
        if ([System.IO.File]::Exists($PROFILE)) {
            $existing = [System.IO.File]::ReadAllText($PROFILE, [System.Text.Encoding]::UTF8)
            $backupDir = Join-Path $JuiceHome 'backups'
            if (-not [System.IO.Directory]::Exists($backupDir)) { [void][System.IO.Directory]::CreateDirectory($backupDir) }
            $stamp = Get-Date -Format 'yyyyMMdd_HHmmss'
            Copy-Item -LiteralPath $PROFILE -Destination (Join-Path $backupDir "profile-pre-install_$stamp.ps1") -Force
        }

        $escapedLoader = $loaderPath.Replace("'", "''")
        $block = @"
# >>> TheSecretJuice >>>
if (Test-Path -LiteralPath '$escapedLoader') { . '$escapedLoader' }
# <<< TheSecretJuice <<<
"@
        $pattern = '(?s)# >>> TheSecretJuice >>>.*?# <<< TheSecretJuice <<<'
        if ($existing -match $pattern) {
            $updated = [regex]::Replace($existing, $pattern, $block)
            $profileStatus = "updated ($PROFILE)"
        } else {
            $sep = if ($existing -and -not $existing.EndsWith("`n")) { "`r`n`r`n" } elseif ($existing) { "`r`n" } else { '' }
            $updated = $existing + $sep + $block + "`r`n"
            $profileStatus = "added hook ($PROFILE)"
        }
        [System.IO.File]::WriteAllText($PROFILE, $updated, $utf8NoBom)
    }

    # ---------- Reload ----------
    if (-not $NoReload) {
        if (-not $NoProfile -and $PROFILE -and [System.IO.File]::Exists($PROFILE)) {
            . $PROFILE
        } elseif ([System.IO.File]::Exists($loaderPath)) {
            . $loaderPath
        }
    }

    # Execution policy tip
    try {
        $pol = Get-ExecutionPolicy -ErrorAction Stop
        if ($pol -eq 'Restricted' -or $pol -eq 'AllSigned') {
            Write-Host "`n  Tip: ExecutionPolicy is '$pol'. Run once so `$PROFILE loads on startup:" -ForegroundColor Yellow
            Write-Host "    Set-ExecutionPolicy RemoteSigned -Scope CurrentUser" -ForegroundColor White
        }
    } catch { }

    Write-Host "`n  Ready! TheSecretJuice v$($catalog.version) is installed." -ForegroundColor Green
    Write-Host "  Home     : $JuiceHome" -ForegroundColor Gray
    Write-Host "  Profile  : $profileStatus" -ForegroundColor Gray
    Write-Host "  Scripts  : $($enabledScripts -join ', ')" -ForegroundColor Gray
    Write-Host "  Smart ls : $overrideLs | Smart cat: $overrideCat | Icons: $enableTerminalIcons | Prompt: $promptEngine" -ForegroundColor Gray
    if ($null -ne $global:JuiceBootMs) {
        Write-Host "  Boot     : $($global:JuiceBootMs) ms" -ForegroundColor Gray
    }
    Write-Host "`n  Try: juice-help | nav-help | juice-doctor | juice-stats`n" -ForegroundColor Cyan
} $JuiceHome $Branch $LocalSource $Scripts $__invokedDir ([bool]$Yes) ([bool]$SkipTools) ([bool]$SkipFonts) ([bool]$SkipModules) ([bool]$SkipTheme) ([bool]$NoProfile) ([bool]$NoReload)
