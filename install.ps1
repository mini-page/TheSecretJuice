<#
.SYNOPSIS
    One-line installer for TheSecretJuice v4 on Windows (zero clone, zero Go required).

.DESCRIPTION
    Downloads the latest (or pinned) TheSecretJuice release from GitHub Releases,
    verifies its SHA-256 checksum against checksums.txt, extracts to ~/.juice/bin,
    adds ~/.juice/bin to User PATH, generates ~/.juice/shell/juice.ps1, and wires
    a guarded single-block hook into your PowerShell $PROFILE.

.EXAMPLE
    irm https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/install.ps1 | iex

.EXAMPLE
    .\install.ps1 -Lite    # Installs juice.exe only; add tools later with: juice add mean pdfy
#>
param(
    [string]$Version = $env:JUICE_VERSION,
    [string]$JuiceHome = $env:JUICE_HOME,
    [switch]$Lite,
    [switch]$NoPath,
    [switch]$NoProfile
)

if (-not $Lite -and ($env:JUICE_LITE -eq '1' -or $env:JUICE_LITE -eq 'true')) { $Lite = $true }
if (-not $NoPath -and ($env:JUICE_NO_PATH -eq '1' -or $env:JUICE_NO_PATH -eq 'true')) { $NoPath = $true }
if (-not $NoProfile -and ($env:JUICE_NO_PROFILE -eq '1' -or $env:JUICE_NO_PROFILE -eq 'true')) { $NoProfile = $true }

& {
    param(
        [string]$Version,
        [string]$JuiceHome,
        [bool]$Lite,
        [bool]$NoPath,
        [bool]$NoProfile
    )

    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

    $repo = 'mini-page/TheSecretJuice'
    if (-not $JuiceHome) { $JuiceHome = Join-Path $HOME '.juice' }
    $binDir = Join-Path $JuiceHome 'bin'
    $shellDir = Join-Path $JuiceHome 'shell'
    $shimFile = Join-Path $shellDir 'juice.ps1'

    # Detect Windows architecture (OSArchitecture works on PS 5.1 (.NET 4.7.1+) and PS 7+).
    $arch = 'amd64'
    try {
        $osArch = [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString().ToLowerInvariant()
        if ($osArch -eq 'arm64') { $arch = 'arm64' }
        elseif ($osArch -eq 'x86') { $arch = '386' }
    } catch {
        if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { $arch = 'arm64' }
    }
    if ($arch -ne 'amd64') {
        throw "Prebuilt Windows binaries currently target amd64 (detected: $arch). Build from source with Go 1.26.4+ instead."
    }

    $baseUrl = if ($Version) {
        $cleanVer = $Version.TrimStart('v')
        "https://github.com/$repo/releases/download/v$cleanVer"
    } else {
        "https://github.com/$repo/releases/latest/download"
    }

    $curlCmd = Get-Command curl.exe -CommandType Application -ErrorAction SilentlyContinue
    function Get-RemoteFile {
        param([string]$Url, [string]$OutFile)
        if ($curlCmd) {
            & $curlCmd.Source -sSfL --retry 3 $Url -o $OutFile
            if ($LASTEXITCODE -ne 0) {
                throw "Download failed ($LASTEXITCODE): $Url"
            }
        } else {
            Invoke-WebRequest -Uri $Url -OutFile $OutFile -UseBasicParsing
        }
    }

    function Get-Sha256Hex {
        param([string]$FilePath)
        $sha = [System.Security.Cryptography.SHA256]::Create()
        $fs = [System.IO.File]::OpenRead($FilePath)
        try {
            $bytes = $sha.ComputeHash($fs)
            return ([System.BitConverter]::ToString($bytes) -replace '-', '').ToLowerInvariant()
        } finally {
            $fs.Dispose()
            $sha.Dispose()
        }
    }

    function Add-UserPathEntry {
        param([string]$Dir)
        $normalizedTarget = $Dir.TrimEnd('\')
        $current = [Environment]::GetEnvironmentVariable('Path', 'User')
        $entries = @()
        if ($current) {
            $entries = $current -split ';' | Where-Object { $_ -and $_.Trim() -ne '' }
        }
        $already = $false
        foreach ($e in $entries) {
            if ($e.Trim().TrimEnd('\') -ieq $normalizedTarget) {
                $already = $true
                break
            }
        }
        if (-not $already) {
            $newPath = if ($entries.Count -gt 0) { ($entries -join ';') + ";$normalizedTarget" } else { $normalizedTarget }
            [Environment]::SetEnvironmentVariable('Path', $newPath, 'User')
            return $true
        }
        return $false
    }

    function Ensure-SessionPath {
        param([string]$Dir)
        $normalizedTarget = $Dir.TrimEnd('\')
        $sessionEntries = ($env:Path -split ';') | Where-Object { $_ -and $_.Trim() -ne '' }
        $exists = $false
        foreach ($e in $sessionEntries) {
            if ($e.Trim().TrimEnd('\') -ieq $normalizedTarget) {
                $exists = $true
                break
            }
        }
        if (-not $exists) {
            $env:Path = "$normalizedTarget;$env:Path"
        }
    }

    $tmpDir = Join-Path ([System.IO.Path]::GetTempPath()) ("juice-install-" + [Guid]::NewGuid().ToString('N').Substring(0, 8))
    New-Item -ItemType Directory -Path $tmpDir -Force | Out-Null

    try {
        Write-Host "`n  Installing TheSecretJuice v4" -ForegroundColor Magenta
        Write-Host "  Fetching release manifest & SHA-256 checksums..." -ForegroundColor Cyan

        $checksumsPath = Join-Path $tmpDir 'checksums.txt'
        Get-RemoteFile -Url "$baseUrl/checksums.txt" -OutFile $checksumsPath
        $checksumText = [System.IO.File]::ReadAllText($checksumsPath).TrimStart([char]0xFEFF)

        $assetPattern = if ($Lite) {
            "^juice-windows-$arch\.exe$"
        } elseif ($Version) {
            $cleanVer = [regex]::Escape($Version.TrimStart('v'))
            "^TheSecretJuice-v$cleanVer-windows-$arch\.zip$"
        } else {
            "^TheSecretJuice-v.+-windows-$arch\.zip$"
        }

        $assetName = $null
        $expectedHash = $null
        foreach ($line in ($checksumText -split "`r?`n")) {
            if ($line -match '^([0-9a-fA-F]{64})\s+(.+)$') {
                $hash = $Matches[1].ToLowerInvariant()
                $name = $Matches[2].Trim()
                if ($name -match $assetPattern) {
                    $assetName = $name
                    $expectedHash = $hash
                    break
                }
            }
        }
        if (-not $assetName) {
            throw "Could not find matching release asset ($assetPattern) in checksums.txt from $baseUrl"
        }

        $downloadPath = Join-Path $tmpDir $assetName
        Write-Host "  Downloading $assetName..." -ForegroundColor Cyan
        Get-RemoteFile -Url "$baseUrl/$assetName" -OutFile $downloadPath

        $actualHash = Get-Sha256Hex -FilePath $downloadPath
        if ($actualHash -ne $expectedHash) {
            throw "SHA-256 verification FAILED for $assetName (expected $expectedHash, got $actualHash)"
        }
        Write-Host "  SHA-256 verified." -ForegroundColor Green

        New-Item -ItemType Directory -Path $binDir -Force | Out-Null
        if ($Lite) {
            Copy-Item -LiteralPath $downloadPath -Destination (Join-Path $binDir 'juice.exe') -Force
        } else {
            Write-Host "  Extracting to $binDir..." -ForegroundColor Cyan
            Expand-Archive -LiteralPath $downloadPath -DestinationPath $binDir -Force
            # Remove bundled juice.ps1 from bin/ so PowerShell resolves `juice` to juice.exe (not juice.ps1).
            $shadowHook = Join-Path $binDir 'juice.ps1'
            if (Test-Path -LiteralPath $shadowHook) {
                Remove-Item -LiteralPath $shadowHook -Force
            }
        }

        $juiceExe = Join-Path $binDir 'juice.exe'
        if (-not (Test-Path -LiteralPath $juiceExe)) {
            throw "Install finished extracting, but $juiceExe was not found."
        }

        # Always generate the cached PowerShell shim so aliases & juice-help load in milliseconds.
        New-Item -ItemType Directory -Path $shellDir -Force | Out-Null
        $initScript = & $juiceExe shell init pwsh | Out-String
        if ($initScript) {
            $utf8NoBom = New-Object System.Text.UTF8Encoding($false)
            [System.IO.File]::WriteAllText($shimFile, $initScript, $utf8NoBom)
        }

        $pathMsg = 'skipped (-NoPath)'
        if (-not $NoPath) {
            $added = Add-UserPathEntry -Dir $binDir
            $pathMsg = if ($added) { "added $binDir to User PATH" } else { "$binDir already on User PATH" }
        }
        Ensure-SessionPath -Dir $binDir

        $profileMsg = 'skipped (-NoProfile)'
        if (-not $NoProfile -and $PROFILE) {
            $profilePath = $PROFILE
            $profileDir = Split-Path -Parent $profilePath
            $existing = ''
            if (Test-Path -LiteralPath $profilePath) {
                $existing = [System.IO.File]::ReadAllText($profilePath)
            }
            if ($existing -match '(?i)juice\.ps1') {
                $profileMsg = "already configured ($profilePath)"
            } else {
                if ($profileDir -and -not (Test-Path -LiteralPath $profileDir)) {
                    New-Item -ItemType Directory -Path $profileDir -Force | Out-Null
                }
                $block = @"

# >>> TheSecretJuice >>>
`$__juiceHome = if (`$env:JUICE_HOME) { `$env:JUICE_HOME } else { Join-Path `$HOME '.juice' }
`$__juiceShim = Join-Path `$__juiceHome 'shell\juice.ps1'
if (Test-Path -LiteralPath `$__juiceShim) { . `$__juiceShim }
# <<< TheSecretJuice <<<
"@
                $sep = if ($existing -and -not $existing.EndsWith("`n")) { "`r`n" } else { '' }
                Add-Content -LiteralPath $profilePath -Value ($sep + $block) -Encoding UTF8
                $profileMsg = "hook added ($profilePath)"
            }
        }

        # Activate aliases/functions right away in the current terminal session.
        if (Test-Path -LiteralPath $shimFile) {
            . $shimFile
        }

        $installedVer = (& $juiceExe version | Out-String).Trim()
        Write-Host "`n  Installed : $installedVer" -ForegroundColor Green
        Write-Host "  Binaries  : $binDir" -ForegroundColor Gray
        Write-Host "  PATH      : $pathMsg" -ForegroundColor Gray
        Write-Host "  Profile   : $profileMsg" -ForegroundColor Gray
        Write-Host "  Shim cache: $shimFile" -ForegroundColor Gray

        $effPolicy = $null
        try {
            $effPolicy = Get-ExecutionPolicy -ErrorAction Stop
        } catch {
            $effPolicy = $null
        }
        if ($effPolicy -eq 'Restricted' -or $effPolicy -eq 'AllSigned') {
            Write-Host "`n  Tip: PowerShell execution policy is '$effPolicy'. To load aliases on startup, run:" -ForegroundColor Yellow
            Write-Host "    Set-ExecutionPolicy RemoteSigned -Scope CurrentUser" -ForegroundColor White
        }

        Write-Host "`n  Running health check..." -ForegroundColor Cyan
        & $juiceExe doctor

        Write-Host "  Ready! Quick commands:" -ForegroundColor Green
        Write-Host "    juice          Open the 5-tab Control Center" -ForegroundColor White
        Write-Host "    juice-help     Interactive help for every tool" -ForegroundColor White
        if ($Lite) {
            Write-Host "    juice add mean pdfy typer   Download specific tools" -ForegroundColor White
        } else {
            Write-Host "    winbatched sys Instant native system probe" -ForegroundColor White
        }
        Write-Host "  (Restart your terminal once so other apps pick up the updated User PATH.)`n" -ForegroundColor Gray
    } finally {
        if (Test-Path -LiteralPath $tmpDir) {
            Remove-Item -LiteralPath $tmpDir -Recurse -Force -ErrorAction SilentlyContinue
        }
    }
} $Version $JuiceHome ([bool]$Lite) ([bool]$NoPath) ([bool]$NoProfile)
