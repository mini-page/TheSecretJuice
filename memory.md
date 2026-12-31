# 🧠 TheSecretJuice — Repository Memory

> **Last updated:** 2026-12-31 · **Current version:** `v4.0.1` · **Branch:** `main`

This file records the stable architecture, decisions, constraints, and history of **TheSecretJuice** so contributors and AI assistants stay grounded in how the repo actually works today.

---

## 🎯 Purpose

**TheSecretJuice** is a **zero-web, native Go + Bubble Tea TUI monorepo & plugin OS** for Windows, Linux, and macOS. It bundles 13 independent standalone CLI/TUI tools under `modules/<name>/`, orchestrated by the `cmd/juice/` Control Center and powered by the shared `pkg/juicekit/` SDK.

---

## 🏗️ Current Architecture (v4.0.1)

| Layer | Path | Responsibility |
| :--- | :--- | :--- |
| **Control Center** | `cmd/juice/` | 5-tab Bubble Tea dashboard (`Overview`, `Modules`, `Timings & Graphs`, `Doctor & Pending`, `Logs & Scans`), CLI lifecycle (`enable/disable/add/remove/update/run/scan/doctor/timings/logs/plugin create/shell init/theme`), SHA-256 verified GitHub Release downloader |
| **Shared SDK** | `pkg/juicekit/` | `charts`, `helpui`, `manifest`, `safety`, `state`, `sysmetrics`, `telemetry` (SQLite), `theme` (`juice`, `nord`, `catppuccin`) |
| **Standalone Modules** | `modules/<name>/` | 13 independent Go modules — each owns `go.mod` and `juice.module.json`, compiles standalone with `GOWORK=off` and `CGO_ENABLED=0`, exposes `--juice-health` and unified `-help` TUI |
| **Shell Integration** | `shell/juice.ps1` | Thin cached PowerShell hook loading `~/.juice/shell/juice.ps1` (only enabled modules; parent-shell `zz`/`zi`/`bm-cd` hooks for `nav`) |
| **Build & Release** | `scripts/`, `.github/workflows/release.yml` | `build-all.ps1`, `install.ps1`, `release.ps1`, `verify-parity.ps1`, `build-docs-bundle.ps1` — static binaries, Windows bundle ZIP, SHA-256 `checksums.txt` |
| **Presets & Themes** | `Presets/`, `Terminal/` | `highContext-dark.omp.json`, `highContext-neon.omp.json`, `highContext.omp.json`, Windows Terminal `settings.json`, legacy Master Profile template |
| **Official Docs Site** | `docs/`, `DOCBOOK.md` | GitHub Pages HTML site (`index`, `modules`, `module`, `docbook`, `themes`, `presets`, `structure`, `installation`, `contribute`, `changelog`, `404`) + offline `assets/data/catalog-bundle.js` so `file://` works directly |
| **Governance & Memory** | Root & `Reports/` | `README.md`, `DOCBOOK.md`, `LICENSE`, `THIRD_PARTY_LICENSES.md`, `SECURITY.md`, `CODE_OF_CONDUCT.md`, `SUPPORT.md`, `CHANGELOG.md`, `CONTRIBUTING.md`, `memory.md`, `Reports/` |
| **Legacy Reference** | `legacy/` (`Core/`, `Plugins/`, `Steroids/`, `Load-Juice.ps1`, `install.ps1`, `Run-Steroid.ps1`, `Install-Prereqs.ps1`, `test.ps1`) | Archived v2/v3 PowerShell scripts retained for reference only; do not add new features here |

---

## 📦 Module Inventory (13)

- **Consolidated from former standalone repos (7):** `mean` (`mean-cli`), `pdfy` (`PDFy`), `sniprun` (`sniprun`), `typer` (`typer`), `acllock` (`asllock`), `syncmaster` (`SyncMaster`), `winbatched` (`WinBatched`)
- **Built-in tools (6):** `git` (`jgit`), `nav` (`jnav`), `fzf` (`jfzf`), `cipher` (`jcipher`), `ytdlp` (`jytdlp`, **disabled by default**), `profile` (`jprofile`)
- **Windows-only modules (5):** `acllock`, `syncmaster`, `winbatched`, `cipher`, `profile`
- **Cross-platform modules (8 + `juice`):** `juice`, `mean`, `typer`, `sniprun`, `pdfy`, `git`, `nav`, `fzf`, `ytdlp`

---

## 🔒 Non-Negotiable Design Rules

1. **Zero Web:** Do not reintroduce embedded HTTP dashboards or local REST APIs (legacy `Juice-Dashboard.ps1` and `mean serve` were intentionally removed).
2. **Standalone First:** Every module must keep building cleanly with `GOWORK=off` and `CGO_ENABLED=0` and expose `--juice-health`.
3. **Preserve User Data:** Keep compatibility with `~/.sniprun/`, `~/.syncmaster/profiles.json`, `~/.ytdlp-settings.json`, `mean` SQLite DB, `typer` history, and `~/.juice/juice.db`.
4. **Safety Gates on High-Impact Ops:** Keep `--dry-run` and confirmation prompts on `acllock lock/unlock/restore`, `syncmaster mirror`, `jcipher encrypt/decrypt/wipe`, `jfzf procs` kill, and `sniprun` execution.
5. **Static-Only Scanning:** `pdfy` must never execute scanned files.
6. **Offline-Friendly Docs:** Whenever `docs/assets/data/modules.json` or any `docs/{modules,guides,packs}/*.md` changes, re-run `.\scripts\build-docs-bundle.ps1` so `docs/assets/data/catalog-bundle.js` stays in sync for `file://` browsing.
7. **In-Repo Links Over Retired Repos:** Documentation links target `modules/<name>/` and `docs/`, not the old standalone GitHub repositories.
8. **No Secrets in Repo:** Never commit personal API keys, local auth tokens, or hardcoded machine environment overrides.

---

## 💾 Local Runtime & Data Paths

| Path | Purpose |
| :--- | :--- |
| `~/.juice/bin/` | Deployed binaries |
| `~/.juice/shell/juice.ps1` | Cached PowerShell shim loader (enabled modules only) |
| `~/.juice/juice.db` | SQLite telemetry database (timings, boots, health, PDFy scans) |
| `~/.juice/bookmarks.json` | `jnav bm` bookmarks |
| `~/.juice/profile-backups/` | `jprofile backup` snapshots |
| `~/.sniprun/` | `snips.db.json` & `snips/` YAML snippets |
| `~/.syncmaster/profiles.json` | Robocopy sync profiles |
| `~/.ytdlp-settings.json` | `yt-dlp` settings |

---

## 🕰️ Evolution History (Concise)

- **v2.0 – v2.1 (2025):** Interactive PowerShell wrappers (`Steroids/*-enhance.ps1`) and grouped Juice Packs (`System`, `Dev`, `Network`, `Apps`, `Security`, `Core`), plus static GitHub Pages docs.
- **v3.0 Alpha – v3.1 (2026-05):** Added `juice` micro-core, background Runspace loader (`Load-Juice.ps1`), Credential Manager vault (`Juice-Vault.ps1`), Juice Bar installer (`Core/Juice-Bar.ps1`), and initial dynamic Markdown viewer (`docs/module.html`). *(The temporary v3 local web dashboard was later removed in v4.)*
- **v4.0.1 (2026-12):** Embedded `modules/winbatched/scripts/` into `winbatched.exe` (`embed.FS`) + bundled `scripts/` in the release ZIP for full standalone parity, and updated `juice add` / dashboard wording to show `Downloading`/`Downloaded` when fetching release assets.
- **v4.0.0 (2026-12):** Full migration to native Go + Bubble Tea monorepo; consolidated 7 sibling repos + 6 built-in tools into `modules/`; introduced `pkg/juicekit/`, SQLite telemetry, unified `-help` TUI, `release.yml`, `highContext` Oh My Posh themes, complete v4 docs site with offline `catalog-bundle.js`, `DOCBOOK.md`, and full repo governance files.

---

## 📌 Known Notes & Backlog

- **Local Go modcache note:** If building locally fails on corrupted module cache entries (`golang.org/x/sys`, `golang.org/x/text`, `github.com/google/uuid`), run `go clean -modcache` once before `.\scripts\build-all.ps1`.
- **Legacy PowerShell scripts:** Archived under `legacy/` with `legacy/README.md`.
- **Module READMEs & paths:** All 13 modules now have `README.md` and unified `github.com/mini-page/TheSecretJuice/modules/<name>` Go module paths.
- **Old GitHub repos archival checklist:** Tracked in [`Reports/V4_MIGRATION_REPORT.md`](Reports/V4_MIGRATION_REPORT.md) — archive (for 2–4 weeks) before deleting, and only after merging to `main` and verifying the `v4.0.0` release.
- **Workspace hygiene:** `conductor/website-docs-viewer.md` holds the earlier viewer design note; `dist/` holds generated release binaries (ignored/reproducible via `scripts/release.ps1`).
