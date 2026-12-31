# 💉 TheSecretJuice v4 — Native TUI Monorepo & Plugin OS

A fast, zero-web, native **Go + Bubble Tea** terminal ecosystem where every tool lives in its own independent module folder, works **100% standalone OR orchestrated via `juice`**, ships a **unified interactive TUI help system**, and feeds a **native terminal dashboard with graphs, health checks, and execution timings**.

## ✨ What's New in v4

- **Native Go Across the Ecosystem** — Single static binaries with fast startup and zero Python/Node/web runtime.
- **Zero Web** — Replaced the old HTTP dashboard and local REST APIs with a 6-tab **Bubble Tea Control Center** (`juice` / `juice dashboard`).
- **Unified TUI Help** — `<tool> -help` and `juice-help <tool>` render the exact same interactive Bubble Tea help menu (with automatic plain-text/JSON fallback for pipes).
- **Independent Standalone Modules** — Every folder under `modules/<name>/` has its own `go.mod` and `juice.module.json`, so each evolves, builds, and tests independently.
- **Full Lifecycle Control** — `juice enable/on`, `disable/off`, `add/install`, `remove/rm`, `update`, `run`, `doctor`, `timings`, `logs`, `plugin create`.
- **SQLite Telemetry (`~/.juice/juice.db`)** — Real execution timings (avg/p50/p95/max), error rates, boot trends, 14-day activity bar charts, and PDFy scan history.

## 📦 Modules

| Module | Binary / Aliases | Category | What It Does |
| :--- | :--- | :--- | :--- |
| `mean` | `mean`, `mean-cli` | Knowledge | Dictionary OS, A–Z Bubble Tea browser, multi-source free fallbacks (`dictionaryapi.dev` → Wiktionary → Datamuse → offline SQLite), Leitner SRM, games |
| `pdfy` | `pdfy`, `docscan` | Security | Native multi-format malware & threat analyzer (PDF, DOCX/XLSX/PPTX/ODF, OLE2/RTF, ZIP, scripts, SVG/HTML/EML, PE/LNK, polyglot images) + structured TUI/MD/JSON report |
| `sniprun` | `sniprun`, `snips` | Productivity | Zoxide-style snippet runner, Bubble Tea browser, frecency DB (`~/.sniprun`), offline static safety analyzer |
| `typer` | `typer` | Productivity | Modern Bubble Tea typing speed test, themes & trouble-key analytics |
| `acllock` | `acllock`, `acl`, `lock` | Security | Windows NTFS ACL lock/unlock/backup/restore/recover + audit log TUI |
| `syncmaster` | `syncmaster`, `sync`, `syncui` | System | Robocopy sync manager (One-Way, Mirror, Two-Way, Restore), profiles (`~/.syncmaster`) & dry-run preview |
| `winbatched` | `winbatched`, `wb`, `sys`, `net`, `tools` | System | Deduplicated Windows `.bat`/`.ps1` launcher with safety previews + instant native `sys`/`net`/`tools` probes |
| `git` | `jgit`, `g` | Dev | Bubble Tea Git status/stage/diff viewer, graph log, branch switcher & conventional commits |
| `nav` | `jnav`, `lbig`, `bm`, `zz`, `zi` | Productivity | Size-filtered explorer, bookmarks, project finder + thin parent-shell `zoxide` hook |
| `fzf` | `jfzf`, `fz` | Productivity | Zero-dep native fuzzy file finder & process list TUI |
| `cipher` | `jcipher`, `cipher` | Security | Preview-first Windows EFS `cipher.exe` wrapper |
| `ytdlp` | `jytdlp`, `yt` | Media | `yt-dlp` video/audio/playlist/cookie preset wrapper (disabled by default) |
| `profile` | `jprofile` | Core | PowerShell profile backup, viewer & boot benchmarker |

## 📥 Download Options (GitHub Releases)

Every release publishes **three ways to use TheSecretJuice v4** (all native TUI, zero web, SHA-256 verified in `checksums.txt`):

1. **Full Wrapper Bundle** (`TheSecretJuice-v4.0.0-windows-amd64.zip`) — Contains `juice.exe` + all 13 standalone `.exe` tools + `juice.ps1`. Unzip anywhere and run `juice.exe`.
2. **Juice Control Center Only** (`juice-windows-amd64.exe`) — Single standalone wrapper executable. Even without cloning this repo, `juice add <name>` downloads the verified standalone `.exe` from GitHub Releases (checked against `checksums.txt`).
3. **Individual Standalone Tools** (`<tool>-windows-amd64.exe`) — Download only the exact tool you want (`mean`, `pdfy`, `sniprun`, `typer`, `acllock`, `syncmaster`, `winbatched`, `jgit`, `jnav`, `jfzf`, `jcipher`, `jytdlp`, `jprofile`).

Tagging `v*` triggers [.github/workflows/release.yml](.github/workflows/release.yml) to build and publish Windows/Linux/macOS binaries automatically.

## 🚀 Build & Install From Source

```powershell
# Build all standalone binaries into .\bin\
.\scripts\build-all.ps1

# Verify every module standalone + via juice
.\scripts\verify-parity.ps1

# Deploy binaries to ~/.juice/bin and generate cached shell hook
.\scripts\install.ps1
```

Add the thin cached hook to your `$PROFILE`:

```powershell
. "C:\Users\umang\Documents\GitHub\TheSecretJuice\shell\juice.ps1"
```

## ⌨️ Core Commands

```powershell
juice                          # Launch native Bubble Tea Control Center Dashboard
juice list                     # Show all modules, states, runs & avg latency
juice enable mean pdfy         # Turn module(s) ON
juice disable ytdlp            # Turn module(s) OFF (keeps source & data)
juice add <name | all | path>  # Build & install module or external plugin folder
juice remove <name> [--purge]  # Uninstall binary & shim safely
juice update [name | all]      # Rebuild & health-check modules
juice run <name> [args...]     # Run module with SQLite timing telemetry
juice scan <file-or-dir>       # Shortcut to pdfy scan
juice doctor                   # Full health, pending build & dependency audit
juice timings [--days 30]      # Latency stats, p95 & ASCII bar chart
juice-help                     # Master interactive TUI help
juice-help <name>              # Tool-specific interactive TUI help (same as <name> -help)
juice plugin create <name>     # Scaffold a brand-new standalone + Juice module
```

## 🧪 Standalone Usage

Every module can be built and run without `juice`:

```powershell
cd modules\pdfy
go test ./...
go build -o bin\pdfy.exe .\cmd\pdfy
.\bin\pdfy.exe scan invoice.pdf --deep
.\bin\pdfy.exe -help
```

## 🎨 Oh My Posh Themes (`highContext`)

Two community-ready, one-line installable powerline prompts (hosted here since Oh My Posh no longer accepts new theme PRs in the main repo — browse interactively on [themes.html](docs/themes.html) or see [Presets/README.md](Presets/README.md)).

| Variant | Screenshot | One-Line Install (PowerShell) |
| :--- | :--- | :--- |
| **highContext Dark** *(default)* | ![highContext Dark](docs/assets/images/theme-highcontext-dark.png) | `oh-my-posh init pwsh --config "https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/Presets/highContext-dark.omp.json" \| Invoke-Expression` |
| **highContext Neon** | ![highContext Neon](docs/assets/images/theme-highcontext-neon.png) | `oh-my-posh init pwsh --config "https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/Presets/highContext-neon.omp.json" \| Invoke-Expression` |

> Requires a [Nerd Font](https://www.nerdfonts.com/) (e.g. *JetBrainsMono Nerd Font* or *MesloLGM Nerd Font*). Bash/Zsh snippets are in [Presets/README.md](Presets/README.md).

## License

MIT License.
