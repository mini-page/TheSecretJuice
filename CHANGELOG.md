# 📜 Changelog

All notable changes to **TheSecretJuice** are documented here. This project loosely follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and [Semantic Versioning](https://semver.org/).

> Web view: [docs/changelog.html](docs/changelog.html) · [GitHub Pages](https://mini-page.github.io/TheSecretJuice/changelog.html)

---

## [4.0.1] — 2026-12-31

### Fixed
- **Self-contained `winbatched` (`v2.0.1`):** Embedded all 27 files from `modules/winbatched/scripts/` directly into `winbatched.exe` via `embed.FS` (auto-extracted to `~/.juice/winbatched-scripts/2.0.1/` when no repo or adjacent `scripts/` folder exists) and also bundled `scripts/` inside `TheSecretJuice-v4.0.1-windows-amd64.zip`. Standalone `winbatched list` and the TUI script launcher now work 100% with no cloned repository.
- **Standalone UX wording (`cmd/juice`):** `juice add` and dashboard `i`/`u` actions now print `Downloading` / `Downloaded` / `Download failed` when fetching from GitHub Releases (no local repo), and `Building` / `Built` / `Build failed` when compiling from source.
- **CI test coverage:** Added `modules/winbatched/cmd/winbatched` embedded-script extraction test to `.github/workflows/release.yml`.

---

## [4.0.0] — 2026-12-31

### Added
- **Native Go + Bubble Tea Control Center (`cmd/juice/`)** with 5 tabs: Overview, Modules, Timings & Graphs, Doctor & Pending, Logs & Scans, plus `/` command palette.
- **Shared SDK (`pkg/juicekit/`)**: `charts`, `helpui`, `manifest`, `safety`, `state`, `sysmetrics`, `telemetry`, and `theme`.
- **13 independent standalone Go modules** under `modules/` (each owning its own `go.mod` and `juice.module.json`):
  - Consolidated from previously separate repos: `mean`, `pdfy`, `sniprun`, `typer`, `acllock`, `syncmaster`, `winbatched`.
  - Built-in ecosystem tools: `git` (`jgit`), `nav` (`jnav`), `fzf` (`jfzf`), `cipher` (`jcipher`), `ytdlp` (`jytdlp`, off by default), `profile` (`jprofile`).
- **Unified interactive TUI help** (`<tool> -help` and `juice-help <tool>`) with automatic `--plain` / `--json` fallback.
- **SQLite telemetry** (`~/.juice/juice.db`) for latency stats (avg/p50/p95/max), error rates, boot timing trends, 14-day activity bar charts, and PDFy scan history.
- **Plugin workflow**: `juice plugin create <name>` scaffolding and `juice add <path>` external plugin registration.
- **Cross-platform release pipeline** (`.github/workflows/release.yml` + `scripts/release.ps1`) producing Windows/Linux/macOS binaries, Windows ZIP bundle, and SHA-256 `checksums.txt`.
- **highContext Oh My Posh themes** (Dark & Neon) with screenshots and one-line remote URLs under `Presets/`.
- **Thin cached PowerShell hook** (`shell/juice.ps1`) replacing heavy startup dot-sourcing.
- **Complete v4 documentation & governance suite**: `DOCBOOK.md`, `docs/docbook.html`, `docs/presets.html`, `docs/structure.html`, offline `catalog-bundle.js` for `file://` browsing, `THIRD_PARTY_LICENSES.md`, `SECURITY.md`, `CODE_OF_CONDUCT.md`, `SUPPORT.md`, `CHANGELOG.md`, GitHub issue/PR templates, and refreshed `memory.md` / `Reports/`.

### Changed
- **Zero Web Architecture**: removed legacy `Juice-Dashboard.ps1` local HTTP server and `mean serve` REST API.
- **Muscle Rack docs links** updated from old individual repositories to in-repo `modules/<name>/` folders + HTML docs viewer.
- Deduplicated Windows helper scripts into `modules/winbatched/scripts/` with instant native Go `sys`, `net`, and `tools` probes (`<5ms`).
- Fixed `docs/modules.html` / `docs/module.html` / `docs/404.html` search crash, ID routing bug, fallback guide filename mapping, and `file://` catalog loading.

---

## [3.1.0] — 2026

### Added
- Lazy-loaded PowerShell steroid loader (`Load-Juice.ps1`), Juice Bar installer (`Core/Juice-Bar.ps1`), and initial Muscle Rack documentation.
- Dynamic embedded Markdown viewer (`docs/module.html`).

---

## [3.0.0-alpha] — 2026-05-17

### Added
- Initial `juice` micro-core wrapper, background Runspace loader, and Windows Credential Manager vault (`Core/Juice-Vault.ps1`).
- *(Superseded in v4)* Local session-token web dashboard (`Juice-Dashboard.ps1`).

---

## [2.1.0] — 2025

### Added
- Grouped **Juice Packs** (`System-Pack`, `Dev-Pack`, `Network-Pack`, `Apps-Pack`, `Security-Pack`, `Core-Pack`).
- `acllock-enhance`, `Windows Terminal` preset backup, and hardened static docs site.

---

## [2.0.0] — 2025-01

### Added
- Initial interactive PowerShell wrappers: `yt-dlp-enhance`, `nav-enhance`, `robocopy-enhance`, `fzf-enhance`, `git-enhance`, `cipher-enhance`.
