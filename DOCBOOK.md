# 📘 TheSecretJuice v4 — Official Docbook

**Version:** `v4.0.1` · **License:** MIT (`Copyright (c) 2025-2026 mini-page`) · **Web Docbook:** [`docs/docbook.html`](docs/docbook.html) · [GitHub Pages](https://mini-page.github.io/TheSecretJuice/docbook.html)

The single complete handbook for **TheSecretJuice v4** — covering concepts, installation, the Control Center, all 13 modules, presets, themes, plugins, repository layout, telemetry, security, troubleshooting, and governance.

---

## Table of Contents

1. [Overview & Philosophy](#1-overview--philosophy)
2. [Installation & Shell Setup](#2-installation--shell-setup)
3. [Control Center (`juice`) & Core Commands](#3-control-center-juice--core-commands)
4. [Unified TUI Help System](#4-unified-tui-help-system)
5. [Complete Module Reference (All 13)](#5-complete-module-reference-all-13)
6. [Presets, Themes & Terminal Configs](#6-presets-themes--terminal-configs)
7. [Plugins & Custom Modules](#7-plugins--custom-modules)
8. [Repository Structure & Shared SDK (`pkg/juicekit`)](#8-repository-structure--shared-sdk-pkgjuicekit)
9. [Local Data Paths & SQLite Telemetry](#9-local-data-paths--sqlite-telemetry)
10. [Security & Safety Boundaries](#10-security--safety-boundaries)
11. [Troubleshooting & FAQ](#11-troubleshooting--faq)
12. [Governance, Licenses & Project Memory](#12-governance-licenses--project-memory)

---

## 1. Overview & Philosophy

**TheSecretJuice v4** is a **zero-web, native Go + Bubble Tea monorepo & plugin OS**.

- **Standalone First:** Every tool under `modules/<name>/` owns its own `go.mod` and `juice.module.json`, compiles with `GOWORK=off` and `CGO_ENABLED=0`, and runs with or without `juice`.
- **Zero Web Runtime:** No HTTP servers, Node.js, or Python runtime needed. The legacy v3 web dashboard and `mean serve` REST API were removed in v4.
- **One Control Center:** `juice` ties discovery, enable/disable toggles, health checks, builds, release downloads, logs, and SQLite timing graphs into one 5-tab terminal UI.
- **Safety by Default:** High-impact operations expose `--dry-run` previews and confirmation prompts; `pdfy` performs strictly static analysis and never executes scanned files.

---

## 2. Installation & Shell Setup

### Option A — Full Windows Bundle *(Recommended for Windows)*
1. Download `TheSecretJuice-v4.0.1-windows-amd64.zip` from [GitHub Releases](https://github.com/mini-page/TheSecretJuice/releases).
2. Unzip to a permanent folder (e.g., `C:\Users\<you>\.juice\bin\`).
3. Run `.\juice.exe`.

### Option B — Control Center Only *(No Clone Needed)*
Download `juice-<os>-<arch>` from GitHub Releases and let `juice` fetch and SHA-256-verify individual tools:

```powershell
juice add pdfy mean typer
juice doctor
```

### Option C — Single Standalone Binary
Download only the tool you want (e.g., `pdfy-windows-amd64.exe`, `mean-linux-amd64`, `typer-darwin-arm64`) and run `<tool> -help`.

### Option D — Build & Install From Source *(Go 1.26.4+)*

```powershell
git clone https://github.com/mini-page/TheSecretJuice.git
cd TheSecretJuice
.\scripts\build-all.ps1
.\scripts\verify-parity.ps1
.\scripts\install.ps1
```

### Shell Hook Activation

```powershell
# PowerShell — add to $PROFILE
. "C:\path\to\TheSecretJuice\shell\juice.ps1"
```

```bash
# Bash / Zsh
eval "$(juice shell init bash)"   # or: zsh
```

> Legacy note: Archived v2/v3 PowerShell scripts live under [`legacy/`](legacy/README.md). Use `scripts\install.ps1` and `shell\juice.ps1` for v4.

---

## 3. Control Center (`juice`) & Core Commands

Running `juice` (or `juice dashboard` / `juice tui`) opens a 5-tab Bubble Tea dashboard:

| Tab | Key | What It Shows |
| :--- | :---: | :--- |
| Overview | `1` | Active/Disabled/Pending/Broken counts, native RAM/Disk/Network meters (`<5ms`), 14-day activity bar chart, boot trend sparkline, recent runs |
| Modules | `2` | Module list with `e`/`d` enable/disable, `i`/`u` rebuild, `t` health check, `H` help, `Enter` run |
| Timings & Graphs | `3` | 30-day avg/p95 latency bars, latency histogram, invocations & error bars |
| Doctor & Pending | `4` | Working modules, pending builds, errors, external dependency audit |
| Logs & Scans | `5` | Recent command invocations and PDFy malware scan records |

Press `/` or `Ctrl+K` anywhere inside the dashboard to open the command palette.

| CLI Command | Description |
| :--- | :--- |
| `juice list` / `status [--json]` | List modules, states, runs & avg latency |
| `juice enable\|on <name... \| all>` | Enable module(s) & refresh shell shims |
| `juice disable\|off <name... \| all>` | Disable module(s) without deleting source/data |
| `juice add\|install <name \| all \| path>` | Build module, download release asset, or register external plugin |
| `juice remove\|rm <name> [--purge] [--yes]` | Uninstall binary & shim (`--purge` unregisters external plugin) |
| `juice update [name \| all]` | Rebuild installed modules & run health checks |
| `juice run <name> [args...]` | Execute module with SQLite latency telemetry |
| `juice scan <file-or-dir> [flags]` | Shortcut to `pdfy scan` |
| `juice doctor [--json]` | Audit module health, pending builds & external tools |
| `juice timings [--days 30]` | Display latency bars & recent boot samples |
| `juice logs [--module <name>] [--limit 25]` | Show recent execution logs |
| `juice help [name]` / `juice-help [name]` | Interactive TUI help |
| `juice plugin create <name>` | Scaffold new standalone + Juice module |
| `juice shell init pwsh\|bash\|zsh` | Emit fast shim script for enabled modules only |
| `juice theme <juice\|nord\|catppuccin>` | Switch TUI palette |
| `juice version` | Print `TheSecretJuice v4.0.1` |

---

## 4. Unified TUI Help System

Powered by `pkg/juicekit/helpui`, `<tool> -help` and `juice-help <tool>` render the exact same interactive Bubble Tea help UI. Non-interactive flags work everywhere:

- `--plain` — plain-text output for terminals/pipes
- `--json` — structured JSON output for scripts and automation
- `--juice-health` — returns `ok v<version>` (used by `juice doctor` and `scripts/verify-parity.ps1`)

---

## 5. Complete Module Reference (All 13)

| Module | Binary / Aliases | Category | Platforms | Default | Summary & Key Commands |
| :--- | :--- | :--- | :--- | :---: | :--- |
| **`mean`** | `mean`, `mean-cli` | Knowledge | Win/Lin/Mac | ON | Dictionary OS, A–Z browser, fallback chain (SQLite → `dictionaryapi.dev` → Wiktionary → Datamuse → seed), Leitner SRM, games (`mean <word>`, `browse`, `compare`, `dict download`, `review`, `game`) |
| **`pdfy`** | `pdfy`, `docscan` | Security | Win/Lin/Mac | ON | Static multi-format malware & threat analyzer (`pdfy scan <path> --deep -r --export md\|json\|txt`, `history`) |
| **`sniprun`** | `sniprun`, `snips` | Productivity | Win/Lin/Mac | ON | Frecency snippet runner + offline static safety checks (`snips`, `snips <cmd> "<alias>"`, `save`, `run`, `list`, `explain`, `export/import`) |
| **`typer`** | `typer` | Productivity | Win/Lin/Mac | ON | Offline-first typing speed game & trouble-key analytics (`15s`/`30s`/`60s`/`120s`, quotes/code) |
| **`acllock`** | `acllock`, `acl`, `lock` | Security | Windows | ON | NTFS ACL lock/unlock/status/backup/restore/recover with `.acllock/` snapshots & `--dry-run` |
| **`syncmaster`** | `syncmaster`, `sync`, `syncui` | System | Windows | ON | Robocopy sync TUI: `oneway`, `mirror`, `twoway`, `restore`, `profiles`, `drives`, `--dry-run` |
| **`winbatched`** | `winbatched`, `wb`, `sys`, `net`, `tools` | System | Windows | ON | Grouped `.bat`/`.ps1` script launcher with risk previews + native `<5ms` `sys`/`net`/`tools` probes |
| **`git`** | `jgit`, `g` | Dev | Win/Lin/Mac | ON | Bubble Tea Git workspace (`status`, `log`, `commit <type> <msg>`, `branch`, diff viewer) |
| **`nav`** | `jnav`, `lbig`, `bm`, `zz`, `zi`, `bm-cd` | Productivity | Win/Lin/Mac | ON | Size explorer (`lbig +10MB/-500KB`), bookmarks, Git project finder + thin `zoxide` shell hooks |
| **`fzf`** | `jfzf`, `fz` | Productivity | Win/Lin/Mac | ON | Zero-dep fuzzy file finder (`files`) & safe process killer (`procs`) |
| **`cipher`** | `jcipher`, `cipher` | Security | Windows | ON | Preview-first Windows EFS `cipher.exe` wrapper (`status`, `encrypt`, `decrypt`, `wipe`) |
| **`ytdlp`** | `jytdlp`, `yt` | Media | Win/Lin/Mac | OFF | `yt-dlp` preset wrapper (`video`, `audio`, `playlist`, `config`); enable with `juice enable ytdlp` |
| **`profile`** | `jprofile` | Core | Windows | ON | PowerShell profile `path`, `backup`, `bench`, `show` (logs boot samples to SQLite) |

Detailed per-module docs live in [`docs/modules/`](docs/modules/).

---

## 6. Presets, Themes & Terminal Configs

### Oh My Posh (`Presets/`)
Requires a [Nerd Font](https://www.nerdfonts.com/) (e.g., *JetBrainsMono Nerd Font* or *MesloLGM Nerd Font*).

```powershell
# highContext Dark (default)
oh-my-posh init pwsh --config "https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/Presets/highContext-dark.omp.json" | Invoke-Expression

# highContext Neon
oh-my-posh init pwsh --config "https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/Presets/highContext-neon.omp.json" | Invoke-Expression
```

- **Windows Terminal:** `Presets/Terminal/settings.json` (mirrored at `Terminal/settings.json`)
- **PowerShell Config:** `powershell.config.json` (`RemoteSigned`)
- **Legacy Master Profile:** `Presets/Microsoft.PowerShell_profile.ps1`
- **Built-in Juice TUI palettes:** `juice theme juice | nord | catppuccin`

---

## 7. Plugins & Custom Modules

```powershell
# Scaffold a brand-new standalone + Juice module in modules/netcheck/
juice plugin create netcheck
juice add netcheck
juice-help netcheck
juice run netcheck

# Register an external folder containing juice.module.json
juice add C:\path\to\my-plugin
juice remove my-plugin --purge
```

Every `juice.module.json` declares `name`, `version`, `category`, `description`, `binary`, `commands`, `aliases`, `default_enabled`, `build_pkg`, `health_args`, and structured `help` metadata. See [`docs/guides/plugins.md`](docs/guides/plugins.md).

---

## 8. Repository Structure & Shared SDK (`pkg/juicekit`)

| Directory | Role |
| :--- | :--- |
| `cmd/juice/` | Bubble Tea Control Center, CLI, scaffold generator, shell shim emitter, release downloader |
| `pkg/juicekit/` | Shared SDK: `charts`, `helpui`, `manifest`, `safety`, `state`, `sysmetrics`, `telemetry`, `theme` |
| `modules/` | 13 independent Go modules |
| `shell/` | Thin cached PowerShell hook (`shell/juice.ps1`) |
| `scripts/` | `build-all.ps1`, `install.ps1`, `release.ps1`, `verify-parity.ps1`, `build-docs-bundle.ps1` |
| `Presets/`, `Terminal/` | Oh My Posh themes, Terminal settings, legacy profile template |
| `docs/` | GitHub Pages HTML site + offline `catalog-bundle.js` + Markdown docs |
| `Reports/`, `conductor/` | Migration report, project status, website notes & roadmaps |
| `legacy/` | Archived v2/v3 PowerShell scripts (`Core/`, `Plugins/`, `Steroids/`, `Load-Juice.ps1`, `install.ps1`, `Run-Steroid.ps1`, `Install-Prereqs.ps1`, `test.ps1`) |

---

## 9. Local Data Paths & SQLite Telemetry

| Path | Stored Data |
| :--- | :--- |
| `~/.juice/bin/` | Installed binaries |
| `~/.juice/shell/juice.ps1` | Cached shell shim loader |
| `~/.juice/juice.db` | SQLite DB (execution durations, boot timings, health records, PDFy scans) |
| `~/.juice/bookmarks.json` | Saved `jnav bm` bookmarks |
| `~/.juice/profile-backups/` | Timestamped `jprofile backup` copies |
| `~/.sniprun/` | `snips.db.json` and `snips/` YAML files |
| `~/.syncmaster/profiles.json` | Saved Robocopy sync profiles |
| `~/.ytdlp-settings.json` | Saved `yt-dlp` settings |

---

## 10. Security & Safety Boundaries

- **Zero web servers** — no listening ports opened by v4 binaries.
- **SHA-256 verification** — `checksums.txt` accompanies every release asset.
- **Static-only malware scanning** — `pdfy` never executes inspected files.
- **Permission vs. encryption** — `acllock` controls Windows NTFS ACL permissions (not encryption); `jcipher` wraps Windows EFS (`cipher.exe`).
- Full security policy & disclosure procedure: [`SECURITY.md`](SECURITY.md).

---

## 11. Troubleshooting & FAQ

- **Corrupted Go module cache during build?** Run `go clean -modcache` once, then re-run `.\scripts\build-all.ps1`.
- **Module shows `PENDING` in `juice doctor`?** Run `juice add <module>` (or `juice add all`).
- **Opening `docs/` straight from disk (`file://`)?** Works automatically via `docs/assets/data/catalog-bundle.js`! If you edit docs Markdown or `modules.json`, re-run `.\scripts\build-docs-bundle.ps1`.
- **Legacy v2/v3 docs?** Still preserved under `docs/modules/*-enhance.md` and `docs/packs/`, filterable via **Legacy PS Packs** on `docs/modules.html`.
- **Need to recover an ACL-locked folder?** Run `acllock recover` for exact `takeown` / `icacls` commands.

---

## 12. Governance, Licenses & Project Memory

| Document | Purpose |
| :--- | :--- |
| [`LICENSE`](LICENSE) | MIT License (`Copyright (c) 2025-2026 mini-page`) |
| [`THIRD_PARTY_LICENSES.md`](THIRD_PARTY_LICENSES.md) | Go dependencies, consolidated module licenses & external tools |
| [`SECURITY.md`](SECURITY.md) | Vulnerability reporting & security guarantees |
| [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md) | Community behavior standards |
| [`SUPPORT.md`](SUPPORT.md) | Getting help & filing issues |
| [`CONTRIBUTING.md`](CONTRIBUTING.md) | How to build modules, update docs & submit PRs |
| [`CHANGELOG.md`](CHANGELOG.md) | Version history (`v2.0` → `v4.0.1`) |
| [`memory.md`](memory.md) | Durable architecture memory & design rules |
| [`Reports/INDEX.md`](Reports/INDEX.md) | Reports, migration checklist & website overview |
