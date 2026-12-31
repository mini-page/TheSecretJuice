# 🎬 ytdlp (jytdlp) — Media Downloader Preset Wrapper

**Folder:** `modules/ytdlp/` · **Binary:** `jytdlp` · **Aliases:** `yt` · **Category:** Media · **Version:** `2.0.0` · **External Dep:** `yt-dlp` · **Platforms:** Windows, Linux, macOS · **Default:** Disabled *(enable with `juice enable ytdlp`)*

Fast native Go preset manager around `yt-dlp` for downloading videos, extracting MP3 audio, grabbing playlists with archive tracking, and reusing browser cookies. Preserves `~/.ytdlp-settings.json`.

---

## ⌨️ Commands

| Command | Usage | Summary |
| :--- | :--- | :--- |
| **video** | `jytdlp video <url> [--cookies chrome]` | Download best video + audio merged |
| **audio** | `jytdlp audio <url> [--cookies chrome]` | Extract MP3 audio |
| **playlist** | `jytdlp playlist <url>` | Download full playlist with archive tracking |
| **config** | `jytdlp config` | Show saved `~/.ytdlp-settings.json` |

---

## 🚀 Enable & Build

```powershell
juice enable ytdlp
juice add ytdlp
jytdlp -help
```

**Source:** [modules/ytdlp/](https://github.com/mini-page/TheSecretJuice/tree/main/modules/ytdlp) · **Legacy PS doc:** [yt-dlp-enhance.md](yt-dlp-enhance.md) · **With Juice:** `juice-help ytdlp`
