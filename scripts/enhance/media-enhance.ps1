# ============================================================================
# media-enhance.ps1 — Safe yt-dlp Presets & Interactive Launcher
# Preserves ~/.ytdlp-settings.json and leaves native yt-dlp.exe unshadowed.
# Part of TheSecretJuice v5 (silent load, zero Invoke-Expression, PS 5.1 & 7+)
# ============================================================================

$script:JuiceYtSettingsFile = Join-Path $HOME '.ytdlp-settings.json'
$script:JuiceYtDefaultDir = Join-Path $HOME 'Downloads\youtube'

function Read-JuiceYtSettings {
    $cfg = @{
        downloadPath = $script:JuiceYtDefaultDir
        cookieBrowser = ''
        useArchive = $false
    }
    if ([System.IO.File]::Exists($script:JuiceYtSettingsFile)) {
        try {
            $raw = [System.IO.File]::ReadAllText($script:JuiceYtSettingsFile, [System.Text.Encoding]::UTF8)
            $obj = $raw | ConvertFrom-Json
            if ($obj.downloadPath) { $cfg.downloadPath = [string]$obj.downloadPath }
            if ($obj.cookieBrowser) { $cfg.cookieBrowser = [string]$obj.cookieBrowser }
            elseif ($obj.cookieChoice -eq '2') { $cfg.cookieBrowser = 'chrome' }
            elseif ($obj.cookieChoice -eq '3') { $cfg.cookieBrowser = 'firefox' }
            elseif ($obj.cookieChoice -eq '4') { $cfg.cookieBrowser = 'edge' }
            if ($obj.useArchive -eq $true -or $obj.archiveChoice -eq '2') { $cfg.useArchive = $true }
        } catch { }
    }
    return $cfg
}

function Save-JuiceYtSettings {
    param([Parameter(Mandatory)][hashtable]$Settings)
    $utf8NoBom = New-Object System.Text.UTF8Encoding($false)
    [System.IO.File]::WriteAllText($script:JuiceYtSettingsFile, ($Settings | ConvertTo-Json -Depth 3), $utf8NoBom)
    Write-Host "Saved yt-dlp settings -> $script:JuiceYtSettingsFile" -ForegroundColor Green
}

function Get-JuiceYtExe {
    $exe = Get-JuiceToolPath 'yt-dlp'
    if (-not $exe) {
        $dl = Join-Path $HOME 'Downloads\yt-dlp.exe'
        if ([System.IO.File]::Exists($dl)) { return $dl }
        Write-Host "yt-dlp not installed -> juice-add yt-dlp ffmpeg" -ForegroundColor Yellow
        return $null
    }
    return $exe
}

function Ensure-JuiceYtDir {
    param([string]$Dir)
    if (-not $Dir) { $Dir = $script:JuiceYtDefaultDir }
    if (-not [System.IO.Directory]::Exists($Dir)) {
        [void][System.IO.Directory]::CreateDirectory($Dir)
    }
    return $Dir
}

function Warn-IfNoFfmpeg {
    if (-not (Get-JuiceToolPath 'ffmpeg')) {
        Write-Host "Note: ffmpeg not found (needed for MP4 merging/MP3 extraction) -> juice-add ffmpeg" -ForegroundColor Yellow
    }
}

function yt-video {
    param([Parameter(Mandatory)][string]$Url, [string]$OutDir)
    $exe = Get-JuiceYtExe; if (-not $exe) { return }
    Warn-IfNoFfmpeg
    $s = Read-JuiceYtSettings
    $dir = Ensure-JuiceYtDir $(if ($OutDir) { $OutDir } else { $s.downloadPath })
    $cmdArgs = @('-o', "$dir\%(title)s.%(ext)s", '-f', 'bestvideo[ext=mp4]+bestaudio[ext=m4a]/best[ext=mp4]/best', '--merge-output-format', 'mp4')
    if ($s.cookieBrowser) { $cmdArgs += @('--cookies-from-browser', $s.cookieBrowser) }
    if ($s.useArchive) { $cmdArgs += @('--download-archive', (Join-Path $dir 'download-archive.txt')) }
    $cmdArgs += $Url
    & $exe @cmdArgs
}

function yt-audio {
    param([Parameter(Mandatory)][string]$Url, [string]$OutDir)
    $exe = Get-JuiceYtExe; if (-not $exe) { return }
    Warn-IfNoFfmpeg
    $s = Read-JuiceYtSettings
    $dir = Ensure-JuiceYtDir $(if ($OutDir) { $OutDir } else { $s.downloadPath })
    $cmdArgs = @('-o', "$dir\%(title)s.%(ext)s", '-f', 'bestaudio/best', '-x', '--audio-format', 'mp3', '--audio-quality', '0')
    if ($s.cookieBrowser) { $cmdArgs += @('--cookies-from-browser', $s.cookieBrowser) }
    $cmdArgs += $Url
    & $exe @cmdArgs
}

function yt-playlist {
    param([Parameter(Mandatory)][string]$Url, [string]$OutDir)
    $exe = Get-JuiceYtExe; if (-not $exe) { return }
    Warn-IfNoFfmpeg
    $s = Read-JuiceYtSettings
    $dir = Ensure-JuiceYtDir $(if ($OutDir) { $OutDir } else { $s.downloadPath })
    $archive = Join-Path $dir 'download-archive.txt'
    $cmdArgs = @('-o', "$dir\%(playlist_title)s\%(playlist_index)02d - %(title)s.%(ext)s", '-f', 'bestvideo[ext=mp4]+bestaudio[ext=m4a]/best', '--merge-output-format', 'mp4', '--download-archive', $archive, '--yes-playlist')
    if ($s.cookieBrowser) { $cmdArgs += @('--cookies-from-browser', $s.cookieBrowser) }
    $cmdArgs += $Url
    & $exe @cmdArgs
}

function yt-subs {
    param([Parameter(Mandatory)][string]$Url, [string]$Lang = 'en', [string]$OutDir)
    $exe = Get-JuiceYtExe; if (-not $exe) { return }
    Warn-IfNoFfmpeg
    $s = Read-JuiceYtSettings
    $dir = Ensure-JuiceYtDir $(if ($OutDir) { $OutDir } else { $s.downloadPath })
    $cmdArgs = @('-o', "$dir\%(title)s.%(ext)s", '-f', 'bestvideo[ext=mp4]+bestaudio[ext=m4a]/best', '--write-auto-sub', '--sub-lang', $Lang, '--merge-output-format', 'mp4', $Url)
    & $exe @cmdArgs
}

function yt-cookies {
    param(
        [Parameter(Mandatory)][string]$Url,
        [ValidateSet('chrome', 'firefox', 'edge', 'brave')][string]$Browser = 'chrome'
    )
    $exe = Get-JuiceYtExe; if (-not $exe) { return }
    Warn-IfNoFfmpeg
    $s = Read-JuiceYtSettings
    $dir = Ensure-JuiceYtDir $s.downloadPath
    & $exe -o "$dir\%(title)s.%(ext)s" --cookies-from-browser $Browser -f 'bestvideo[ext=mp4]+bestaudio[ext=m4a]/best' --merge-output-format mp4 $Url
}

function yt-formats {
    param([Parameter(Mandatory)][string]$Url)
    $exe = Get-JuiceYtExe; if (-not $exe) { return }
    & $exe -F $Url
}

function yt-defaults {
    param([Parameter(Mandatory)][string]$Url)
    yt-video -Url $Url
}

function yt-reset-settings {
    if ([System.IO.File]::Exists($script:JuiceYtSettingsFile)) {
        Remove-Item -LiteralPath $script:JuiceYtSettingsFile -Force
        Write-Host "Reset yt-dlp settings." -ForegroundColor Green
    } else {
        Write-Host "No saved yt-dlp settings found." -ForegroundColor Yellow
    }
}

function yt {
    param([string]$Url)
    $exe = Get-JuiceYtExe; if (-not $exe) { return }
    if (-not $Url) {
        $Url = Read-Host "Enter media URL"
        if ([string]::IsNullOrWhiteSpace($Url)) { return }
    }
    $s = Read-JuiceYtSettings
    Write-Host "`nyt-dlp Launcher (Out: $($s.downloadPath))" -ForegroundColor Magenta
    Write-Host "  1. Best Video (MP4)    2. Audio Only (MP3)" -ForegroundColor White
    Write-Host "  3. Playlist (MP4)      4. Video + Subtitles" -ForegroundColor White
    Write-Host "  5. List Formats        6. Configure Defaults   q. Cancel" -ForegroundColor White
    $c = Read-Host "`nChoice (1-6)"
    switch ($c) {
        '1' { yt-video -Url $Url }
        '2' { yt-audio -Url $Url }
        '3' { yt-playlist -Url $Url }
        '4' { yt-subs -Url $Url }
        '5' { yt-formats -Url $Url }
        '6' {
            $newDir = Read-Host "Download dir (Enter keeps '$($s.downloadPath)')"
            if ($newDir) { $s.downloadPath = $newDir }
            $br = Read-Host "Default cookie browser [none/chrome/firefox/edge] (Enter keeps '$($s.cookieBrowser)')"
            if ($br -eq 'none') { $s.cookieBrowser = '' } elseif ($br) { $s.cookieBrowser = $br }
            $arch = Read-Host "Use download archive? (y/n)"
            if ($arch -match '^[yn]$') { $s.useArchive = ($arch -ieq 'y') }
            Save-JuiceYtSettings -Settings $s
        }
        default { return }
    }
}

function yt-help {
    Write-Host "`nmedia-enhance :: yt-dlp Presets (native yt-dlp remains untouched)" -ForegroundColor Magenta
    Write-Host "  yt [url]                  Interactive download menu & settings" -ForegroundColor Cyan
    Write-Host "  yt-video <url> [dir]      Best MP4 video" -ForegroundColor Cyan
    Write-Host "  yt-audio <url> [dir]      Best MP3 audio" -ForegroundColor Cyan
    Write-Host "  yt-playlist <url> [dir]   Playlist download with archive tracking" -ForegroundColor Cyan
    Write-Host "  yt-subs <url> [lang]      Best video with auto subtitles (default: en)" -ForegroundColor Cyan
    Write-Host "  yt-cookies <url> [brw]    Download using browser cookies" -ForegroundColor Cyan
    Write-Host "  yt-formats <url>          List available formats" -ForegroundColor Cyan
    Write-Host "  yt-reset-settings         Clear ~/.ytdlp-settings.json`n" -ForegroundColor Cyan
}
