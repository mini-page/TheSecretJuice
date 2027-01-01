# media-enhance.ps1

Safe **yt-dlp** presets and interactive menu preserving `~/.ytdlp-settings.json`. Native `yt-dlp.exe` is left completely unshadowed so your normal CLI commands and scripts continue working normally.

## Commands

| Command | Description |
| :--- | :--- |
| `yt [url]` | Interactive download menu & default settings editor |
| `yt-video <url> [dir]` | Best MP4 video (`bestvideo+bestaudio`) |
| `yt-audio <url> [dir]` | Best audio converted to MP3 |
| `yt-playlist <url> [dir]` | Playlist download with `download-archive.txt` tracking |
| `yt-subs <url> [lang]` | Video with auto subtitles (default `en`) |
| `yt-cookies <url> [browser]` | Download using `chrome`, `firefox`, `edge`, or `brave` cookies |
| `yt-formats <url>` | List available formats (`-F`) |
| `yt-defaults <url>` | Quick download using saved defaults |
| `yt-reset-settings` | Remove `~/.ytdlp-settings.json` |

> Tip: Install `ffmpeg` (`juice-add ffmpeg`) for MP4 merging and MP3 extraction.
