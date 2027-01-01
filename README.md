<div align="center">

<h1>TheSecretJuice <sup>v5.0.0</sup></h1>

<p><strong>A fast, lightweight PowerShell terminal enhancer — nothing else.</strong></p>

<p>
  One copy-paste command installs your chosen modern CLI tools, Nerd Font, Terminal-Icons,<br>
  optional prompt theme, and modular enhancement scripts hooked cleanly into <code>$PROFILE</code>.
</p>

<p>
  <a href="https://mini-page.github.io/TheSecretJuice/"><img src="https://img.shields.io/badge/Docs-GitHub%20Pages-00bcd4?style=for-the-badge" alt="Docs"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-F59E0B?style=for-the-badge" alt="MIT License"></a>
  <img src="https://img.shields.io/badge/PowerShell-5.1%20%7C%207+-5391FE?style=for-the-badge&logo=powershell&logoColor=white" alt="PowerShell 5.1 and 7+">
</p>

</div>

---

## Quick Start (Copy & Paste in PowerShell)

```powershell
irm https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/install.ps1 | iex
```

That's it. The interactive installer lets you pick:

1. **Modern CLI tools** (advanced replacements for everyday commands) — detects what you already have and installs missing picks via `winget`, `scoop`, or `choco`.
2. **PowerShell visual modules** — `Terminal-Icons`, `PSReadLine`, and optional lazy-loaded `PSFzf` & `posh-git`.
3. **A Nerd Font** — `CaskaydiaCove`, `JetBrainsMono`, `MesloLGM`, or `FiraCode` (so icons render properly), plus optional Windows Terminal font setup with backup.
4. **An optional prompt theme** — `highContext Dark`, `highContext Neon`, `Starship`, or keep your existing prompt.
5. **Modular enhancement scripts** — pick which scripts to load, whether to upgrade `ls` -> `eza` (keeping PowerShell flags like `-Recurse`/`-Filter` working), and whether to upgrade `cat` -> `bat`.

It then deploys the scripts to `~/.thesecretjuice/`, adds **one guarded dot-source block** to `$PROFILE` (backing up your existing profile first), and reloads `$PROFILE`.

### Non-Interactive / Custom Options

```powershell
# Accept recommended defaults with no prompts
$env:JUICE_YES='1'; irm https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/install.ps1 | iex

# Install only specific enhancement scripts (profile is always included)
$env:JUICE_SCRIPTS='nav,search,git'; irm https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/install.ps1 | iex

# Skip CLI tools / fonts / themes (scripts only)
$env:JUICE_SKIP_TOOLS='1'; $env:JUICE_SKIP_FONTS='1'; $env:JUICE_SKIP_THEME='1'; irm https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/install.ps1 | iex
```

---

## What It Does (And Doesn't Do)

**TheSecretJuice v5 focuses strictly on fast terminal enhancements.**
All standalone apps (`mean-cli`, `typer`, `sniprun`, `PDFy`, `asllock`, `SyncMaster`, `WinBatched`) live in their own individual repositories instead of being bundled here.

> **Looking for the old v4 Go monorepo?** It is preserved in git history under branch `archive/v4-monorepo` and tag `v4.0.1-monorepo-archive`.

---

## Modular Enhancement Scripts (`scripts/enhance/`)

Every script loads silently in milliseconds using a cached tool-path map and file-mtime cached CLI init (`oh-my-posh`, `zoxide`, `starship`).

| Script | Key Commands | What It Enhances |
| :--- | :--- | :--- |
| **`profile-enhance.ps1`** | `juice`, `juice-help`, `juice-doctor`, `juice-stats`, `juice-add`, `juice-toggle`, `juice-update`, `profile` | Cached init, lazy module loader, PSReadLine defaults, boot timings, backup/compare/reload & tool manager |
| **`nav-enhance.ps1`** | `ll`, `la`, `lt`, `ltt`, `ld`, `lg`, `lbig`, `lr`, `lb`, `lz`, `lm`, `..`, `...`, `zz`, `zi`, `zc`, `ze`, `zx`, `pj`, `fn`, `bm`, `bm-add`, `lst`, `lgrep` | `eza` icon listings (+ optional smart `ls` wrapper with PS flag passthrough), `zoxide` jumps, project finder & bookmarks (`~/.nav_bookmarks.json`) |
| **`search-enhance.ps1`** | `fz`, `ff`, `fcd`, `fgrep`/`rgg`, `fh`, `fp`, `bcat`, `preview` | `fzf` + `bat` + `ripgrep` + `fd` workflows (+ optional smart `cat` wrapper) |
| **`git-enhance.ps1`** | `g`, `gs`, `ga`, `gd`, `gb`, `gl`, `gc-wiz`, `gsync`, `glg` | Interactive menu (`g` passes args directly to `git`), fuzzy staging/branches/logs, `delta` diff & `lazygit` shortcut |
| **`media-enhance.ps1`** | `yt`, `yt-video`, `yt-audio`, `yt-playlist`, `yt-subs`, `yt-cookies`, `yt-formats` | Safe `yt-dlp` presets (`~/.ytdlp-settings.json`, `ffmpeg` warning); leaves native `yt-dlp.exe` unshadowed |
| **`sys-enhance.ps1`** | `robo-sync`, `robo-backup`, `robo-mirror`, `robo-fast`, `robo-diff`, `robo-stats`, `cipher-encrypt`, `cipher-decrypt`, `cipher-status`, `cipher-wipe`, `sys-info`, `net-info`, `ports`, `clean-temp`, `update-apps`, `du-fast` | Dry-run-first `robocopy` (`DELETE` confirm on `/MIR`), safe EFS `cipher` helpers, system/network diagnostics & cleanup |

### Day-to-Day Navigation Without Relearning

Enable smart `ls` during install (or anytime with `juice-toggle ls on`):

- `ls` -> runs `eza --icons --group-directories-first`
- `ls -Recurse -Filter *.md` -> automatically detects PowerShell flags and runs native `Get-ChildItem`
- `ll` / `la` / `lt` / `ltt` -> rich long list, hidden files, 2-level tree, 4-level tree
- `zz project` / `zi` -> smart `zoxide` jump with `fzf` + `eza` preview

---

## Curated Modern CLI Tools (`scripts/tools.json`)

| Tool | Replaces | Purpose |
| :--- | :--- | :--- |
| **`eza`** *(rec)* | `ls` / `dir` | Icons, colors, git status & tree views |
| **`zoxide`** *(rec)* | `cd` | Frecency-based smart directory jumping |
| **`fzf`** *(rec)* | manual filtering | Fuzzy finder for files, history, git & processes |
| **`bat`** *(rec)* | `cat` / `type` | Syntax-highlighted file viewer |
| **`ripgrep`** *(rec)* | `grep` / `Select-String` | Ultra-fast `.gitignore`-aware text search |
| **`fd`** *(rec)* | `find` | Fast, friendly file & folder finder |
| **`git`** *(rec)* | — | Version control & project finder |
| **`oh-my-posh`** *(rec)* | plain prompt | Prompt engine for `highContext Dark` & `Neon` |
| `delta` | `git diff` | Syntax-highlighted git diff pager |
| `lazygit` | verbose git CLI | Interactive terminal UI for git |
| `gh` | browser hops | Official GitHub CLI |
| `jq` / `yq` / `glow` | raw JSON/YAML/MD | Terminal viewers & processors |
| `tldr` (`tealdeer`) | long man pages | Concise example-first CLI help |
| `dust` / `btop` / `fastfetch` | `du` / `top` / `systeminfo` | Modern system inspection tools |
| `yt-dlp` / `ffmpeg` | manual downloaders | Video/audio download & muxing |
| `starship` | plain prompt | Fast cross-shell prompt alternative |

---

## Optional Prompt Themes (`Presets/`)

| Variant | Preview | One-Line Remote Try |
| :--- | :--- | :--- |
| **highContext Dark** | <img src="docs/assets/images/theme-highcontext-dark.png" alt="highContext Dark" width="420"> | `oh-my-posh init pwsh --config "https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/Presets/highContext-dark.omp.json" \| Invoke-Expression` |
| **highContext Neon** | <img src="docs/assets/images/theme-highcontext-neon.png" alt="highContext Neon" width="420"> | `oh-my-posh init pwsh --config "https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/Presets/highContext-neon.omp.json" \| Invoke-Expression` |

Also included: [`Presets/Terminal/settings.json`](Presets/Terminal/settings.json) and [`powershell.config.json`](powershell.config.json).

---

## Performance & Maintenance Commands

```powershell
juice-doctor                  # Audit installed CLI tools, PS modules & active toggles
juice-stats                   # Per-script boot timing breakdown in ms
juice-add delta lazygit       # Install extra tools from tools.json later
juice-toggle media off        # Turn any script off (nav/search/git/media/sys)
juice-toggle ls on            # Enable/disable smart ls -> eza wrapper
juice-update                  # Pull latest enhancer scripts (preserves config.json)
profile ClearCache            # Rebuild cached tool paths & prompt init scripts
profile Backup                # Save a timestamped backup of $PROFILE
juice-uninstall -RemoveFiles  # Cleanly remove $PROFILE hook (with backup)
```

Need a completely vanilla shell for debugging?
```powershell
$env:PWSH_MINIMAL = '1'; pwsh
```

---

## Repository Structure

```text
TheSecretJuice/
├── install.ps1                  # One-line interactive installer
├── Presets/                     # highContext Oh My Posh themes & Windows Terminal preset
├── scripts/
│   ├── loader.ps1               # Ultra-fast cached dot-source entrypoint
│   ├── tools.json               # Catalog of CLI tools, fonts, PS modules & themes
│   ├── enhance/
│   │   ├── profile-enhance.ps1  # Core manager, cached init, lazy loader & PSReadLine
│   │   ├── nav-enhance.ps1      # eza, zoxide, bookmarks & parent navigation
│   │   ├── search-enhance.ps1   # fzf, bat, ripgrep & fd workflows
│   │   ├── git-enhance.ps1      # Lightweight git helpers & delta/lazygit integration
│   │   ├── media-enhance.ps1    # Safe yt-dlp presets
│   │   └── sys-enhance.ps1      # Safe robocopy, EFS cipher & sys/net utilities
│   ├── test-scripts.ps1         # AST syntax, JSON, sandbox install & boot checks
│   └── build-docs-bundle.ps1    # Offline bundle generator for docs/
├── docs/                        # GitHub Pages site (file:// compatible)
├── powershell.config.json       # Execution policy reference (RemoteSigned)
└── .github/workflows/ci.yml     # PowerShell syntax & smoke-test CI
```

## Local Testing

```powershell
.\scripts\test-scripts.ps1
```

## License

MIT License © 2025–2026 [mini-page](https://github.com/mini-page).
