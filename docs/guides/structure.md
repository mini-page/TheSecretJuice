# 🏗️ Architecture & Repository Structure

TheSecretJuice v4 is a **zero-web, native Go + Bubble Tea monorepo**. Every module owns its own `go.mod` and `juice.module.json`, so it compiles standalone (`GOWORK=off`, `CGO_ENABLED=0`) **and** integrates cleanly with `juice`.

---

## 📁 Top-Level Directory Map

```text
TheSecretJuice/
├── cmd/juice/                  # v4 Bubble Tea Control Center, CLI, dashboard, release downloader
├── pkg/juicekit/               # Shared Go SDK (charts, helpui, manifest, safety, state, sysmetrics, telemetry, theme)
├── modules/                    # 13 independent standalone Go modules (each with go.mod + juice.module.json)
│   ├── acllock/                #   Windows NTFS ACL lock/unlock/backup/restore TUI
│   ├── cipher/                 #   Preview-first Windows EFS cipher.exe wrapper
│   ├── fzf/                    #   Zero-dep native fuzzy file finder & process killer
│   ├── git/                    #   Bubble Tea Git status/diff/commit/branch/graph TUI (jgit)
│   ├── mean/                   #   Terminal Dictionary OS, A-Z browser, Leitner SRM & games
│   ├── nav/                    #   Size explorer (lbig), bookmarks & Git project finder (jnav)
│   ├── pdfy/                   #   Multi-format static malware & threat analyzer
│   ├── profile/                #   PowerShell profile backup, viewer & boot benchmarker (jprofile)
│   ├── sniprun/                #   Frecency command snippet runner & offline safety checker
│   ├── syncmaster/             #   Robocopy sync manager TUI (One-Way/Mirror/Two-Way/Restore)
│   ├── typer/                  #   Modern offline-first Bubble Tea typing speed test
│   ├── winbatched/             #   Grouped .bat/.ps1 launcher + native sys/net/tools probes
│   └── ytdlp/                  #   yt-dlp video/audio/playlist preset wrapper (off by default)
├── shell/juice.ps1             # Thin cached PowerShell hook (loads ~/.juice/shell/juice.ps1)
├── scripts/                    # build-all.ps1, install.ps1, release.ps1, verify-parity.ps1
├── Presets/                    # Oh My Posh themes (Dark & Neon), Terminal preset, PS profile template
├── Terminal/settings.json      # Windows Terminal configuration backup/preset
├── docs/                       # Official GitHub Pages HTML documentation site & markdown docs
├── .github/workflows/          # release.yml — builds Windows/Linux/macOS binaries & SHA-256 checksums
├── go.work                     # Go 1.26.4 multi-module workspace linking cmd/juice, pkg/juicekit & modules/*
├── Reports/                    # Migration report, website overview & project status docs
├── conductor/                  # Roadmaps & planning notes
├── Core/                       # Legacy v2/v3 PowerShell core scripts (kept for reference)
├── Plugins/                    # Legacy v3.1 PowerShell wrapper plugins (kept for reference)
├── Steroids/                   # Legacy v2/v3 PowerShell steroid scripts (kept for reference)
├── Load-Juice.ps1              # Legacy v3 loader (replaced by shell/juice.ps1)
├── install.ps1                 # Legacy v3 interactive PS installer (use scripts/install.ps1 for v4)
└── Run-Steroid.ps1             # Legacy v3 helper script
```

---

## 🧠 Shared `pkg/juicekit` Packages

| Package | Responsibility |
| :--- | :--- |
| `charts` | Native ASCII/ANSI meters, sparklines, vertical/horizontal bar charts & histograms |
| `helpui` | Unified Bubble Tea interactive help menu (auto plain-text/JSON fallback for pipes) |
| `manifest` | Discovers `juice.module.json` manifests in `modules/` and registered external plugins |
| `safety` | Local offline static command risk analyzer & confirmation prompts |
| `state` | Persistent module enable/disable state, registered binaries, themes & external plugins |
| `sysmetrics` | Instant native host telemetry (OS, CPU, uptime, RAM, disks, active network interfaces) |
| `telemetry` | Local SQLite store (`~/.juice/juice.db`) for run durations, boot timings, health & scans |
| `theme` | Shared Lip Gloss palettes (`juice`, `nord`, `catppuccin`), banners & formatting helpers |

## 💾 Local User Data Locations

| Path | Stored Data |
| :--- | :--- |
| `~/.juice/bin/` | Installed standalone binaries deployed by `scripts/install.ps1` or `juice add` |
| `~/.juice/shell/juice.ps1` | Cached fast PowerShell shim loader (only enabled modules) |
| `~/.juice/juice.db` | SQLite telemetry database (timings, boot samples, health checks, PDFy scans) |
| `~/.juice/bookmarks.json` | Saved directory bookmarks from `jnav bm` |
| `~/.juice/profile-backups/` | Timestamped PowerShell profile backups from `jprofile backup` |
| `~/.sniprun/` | Existing `snips.db.json` and `snips/` YAML snippet files |
| `~/.syncmaster/profiles.json` | Saved Robocopy sync profiles |
| `~/.ytdlp-settings.json` | Saved `yt-dlp` preferences |

## ⚙️ Release & Build Architecture

- Tagging `v*` triggers `.github/workflows/release.yml` → `scripts/release.ps1 -CrossPlatform`.
- Builds static binaries (`CGO_ENABLED=0`, `GOWORK=off`, `-trimpath -ldflags "-s -w"`).
- **Cross-platform** (`windows/amd64`, `linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`): `juice`, `mean`, `typer`, `sniprun`, `pdfy`, `jgit`, `jnav`, `jfzf`, `jytdlp`.
- **Windows-only**: `acllock`, `syncmaster`, `winbatched`, `jcipher`, `jprofile`.
- Publishes **full Windows ZIP bundle** (`TheSecretJuice-v<ver>-windows-amd64.zip`), **individual binaries**, and **`checksums.txt`**.

---

**Interactive diagram page:** [structure.html](../structure.html) · **Migration details:** [V4_MIGRATION_REPORT.md](https://github.com/mini-page/TheSecretJuice/blob/main/Reports/V4_MIGRATION_REPORT.md)
