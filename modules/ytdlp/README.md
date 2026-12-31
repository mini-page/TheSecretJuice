# jytdlp (yt) — Media Downloader Wrapper

Fast native Go preset wrapper around `yt-dlp` for video, audio extraction, playlists, and browser cookies — preserving `~/.ytdlp-settings.json`. Disabled by default in TheSecretJuice so media tooling stays opt-in.

> Part of [**TheSecretJuice v4**](../../README.md) · **Platforms:** Windows, Linux, macOS · **Binary:** `jytdlp` · **Alias:** `yt` · **Default:** OFF · **External Dep:** `yt-dlp`

## Commands

| Command | Description |
| :--- | :--- |
| `jytdlp video <url> [--cookies chrome]` | Download best video + audio merged |
| `jytdlp audio <url> [--cookies chrome]` | Extract MP3 audio |
| `jytdlp playlist <url>` | Download a full playlist with archive tracking |
| `jytdlp config` | Show saved `~/.ytdlp-settings.json` |

Global flags: `-help` / `--help`, `--plain`, `--json`, `--version`, `--juice-health`.

## Standalone Build

```powershell
$env:GOWORK = 'off'
$env:CGO_ENABLED = '0'
go build -buildvcs=false -o bin/jytdlp.exe ./cmd/jytdlp
./bin/jytdlp.exe -help
```

## With TheSecretJuice

```powershell
juice enable ytdlp
juice add ytdlp
juice-help ytdlp
yt video "https://..."
```

Prebuilt releases: [TheSecretJuice Releases](https://github.com/mini-page/TheSecretJuice/releases) · Docs: [`docs/modules/ytdlp.md`](../../docs/modules/ytdlp.md)
