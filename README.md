<div align="center">

<h1>💉 TheSecretJuice <sup style="font-size:0.5em">v4.0.1</sup></h1>

<p><strong>Native Go + Bubble Tea TUI Monorepo &amp; Plugin OS — Zero Web, Zero Bloat.</strong></p>

<p>
  13 independent standalone CLI tools orchestrated by a fast <strong>5-tab Bubble Tea Control Center</strong>,<br>
  unified interactive TUI help, local SQLite telemetry, and one-line Oh My Posh themes.
</p>

<p>
  <a href="https://github.com/mini-page/TheSecretJuice/releases"><img src="https://img.shields.io/badge/release-v4.0.1-e91e63?style=for-the-badge&logo=github" alt="Release v4.0.1"></a>
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.26.4-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go 1.26.4"></a>
  <a href="https://github.com/charmbracelet/bubbletea"><img src="https://img.shields.io/badge/TUI-Bubble%20Tea-9C27B0?style=for-the-badge" alt="Bubble Tea TUI"></a>
  <a href="https://mini-page.github.io/TheSecretJuice/"><img src="https://img.shields.io/badge/Zero-Web%20Runtime-10B981?style=for-the-badge" alt="Zero Web Runtime"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-F59E0B?style=for-the-badge" alt="MIT License"></a>
</p>

<p>
  <img src="https://img.shields.io/badge/Modules-13%20Standalone-00bcd4?style=flat-square" alt="13 Standalone Modules">
  <img src="https://img.shields.io/badge/OS-Windows%20%7C%20Linux%20%7C%20macOS-3b82f6?style=flat-square" alt="Windows Linux macOS">
  <img src="https://img.shields.io/badge/Telemetry-SQLite%20Local-64748b?style=flat-square&logo=sqlite" alt="SQLite Telemetry">
  <img src="https://img.shields.io/badge/Checksums-SHA--256%20Verified-16a34a?style=flat-square" alt="SHA-256 Verified">
</p>

<p>
  <a href="https://mini-page.github.io/TheSecretJuice/"><strong>🌐 Official Web Docs</strong></a>
  &nbsp;•&nbsp;
  <a href="https://mini-page.github.io/TheSecretJuice/docbook.html"><strong>📘 Docbook</strong></a>
  &nbsp;•&nbsp;
  <a href="#-quick-start-simple-instructions"><strong>🚀 Quick Start</strong></a>
  &nbsp;•&nbsp;
  <a href="#-all-13-modules-the-muscle-rack"><strong>📦 Modules</strong></a>
  &nbsp;•&nbsp;
  <a href="#-presets-themes--terminal-configs"><strong>🎨 Presets &amp; Themes</strong></a>
  &nbsp;•&nbsp;
  <a href="#-plugins--extensibility"><strong>🧩 Plugins</strong></a>
  &nbsp;•&nbsp;
  <a href="#-repository-structure"><strong>🗂️ Structure</strong></a>
  &nbsp;•&nbsp;
  <a href="#-governance-licenses--project-memory"><strong>⚖️ Governance</strong></a>
</p>

</div>

---

## 🎯 What Is TheSecretJuice?

**TheSecretJuice v4** is a **clean, native terminal toolkit and plugin OS** built with **Go** and **Bubble Tea**. Every tool solves one practical daily job (dictionary, malware scanning, snippets, typing tests, NTFS locking, Robocopy sync, Windows diagnostics, Git TUI, navigation, fuzzy search, EFS encryption, media downloads, and profile benchmarking).

| 💡 Core Principle | What It Means For You |
| :--- | :--- |
| **🚀 Native Go Binaries** | Single static executables (`CGO_ENABLED=0`) — no Python, Node.js, or runtime installs required. |
| **🖥️ Zero Web** | No local HTTP servers or browser tabs. Replaced with a crisp **5-tab Bubble Tea Control Center** (`juice`). |
| **📦 Independent Modules** | Every folder in `modules/<name>/` has its own `go.mod` and `juice.module.json` — build, test, or run **100% standalone** OR via `juice`. |
| **❓ Unified TUI Help** | `<tool> -help` and `juice-help <tool>` render the exact same interactive help menu (with automatic `--plain` / `--json` output for pipes). |
| **📊 Local SQLite Telemetry** | Real avg/p50/p95 latencies, error counts, boot trends, 14-day activity charts & PDFy scan history in `~/.juice/juice.db`. |
| **🔒 SHA-256 Verified** | Every GitHub Release includes `checksums.txt`, verified automatically when `juice add <name>` downloads a tool. |

> **✨ Big v4 Change:** Previously separate sibling repos (`asllock`, `WinBatched`, `sniprun`, `typer`, `mean-cli`, `SyncMaster`, `PDFy`) now live inside this monorepo under `modules/<name>/`.

---

## 🌐 Official HTML Docs (Web & Local)

Every guide and module has **both** a live GitHub Pages web page **and** an individual HTML/Markdown page inside [`docs/`](docs/).

| 📄 Page | What You'll Find | 🌐 Open on Web | 📂 Local Repo File |
| :--- | :--- | :--- | :--- |
| **🏠 Home & Muscle Rack** | Overview, stats, core highlights & in-repo module cards | [Web Home](https://mini-page.github.io/TheSecretJuice/) | [`docs/index.html`](docs/index.html) |
| **📘 Official Docbook** | Single-page printable/searchable manual for the whole ecosystem | [Web Docbook](https://mini-page.github.io/TheSecretJuice/docbook.html) | [`docs/docbook.html`](docs/docbook.html) · [`DOCBOOK.md`](DOCBOOK.md) |
| **📦 Modules & Docs Explorer** | Searchable catalog of all 13 modules, guides & legacy packs | [Web Modules](https://mini-page.github.io/TheSecretJuice/modules.html) | [`docs/modules.html`](docs/modules.html) |
| **🚀 Installation Guide** | All 4 install paths, shell hooks & maintenance commands | [Web Install](https://mini-page.github.io/TheSecretJuice/installation.html) | [`docs/installation.html`](docs/installation.html) |
| **🎨 Oh My Posh Themes** | `highContext` Dark & Neon showcase + copyable one-liners | [Web Themes](https://mini-page.github.io/TheSecretJuice/themes.html) | [`docs/themes.html`](docs/themes.html) |
| **🎛️ Presets & Configs** | Terminal `settings.json`, TUI palettes & profile templates | [Web Presets](https://mini-page.github.io/TheSecretJuice/presets.html) | [`docs/presets.html`](docs/presets.html) |
| **🏗️ Repo Structure** | Monorepo tree, `pkg/juicekit` SDK, plugins & data paths | [Web Structure](https://mini-page.github.io/TheSecretJuice/structure.html) | [`docs/structure.html`](docs/structure.html) |
| **🤝 Contribute** | How to scaffold Go modules, update docs & submit PRs | [Web Contribute](https://mini-page.github.io/TheSecretJuice/contribute.html) | [`docs/contribute.html`](docs/contribute.html) |
| **📜 Changelog** | Release timeline from v2.0 → v3.1 → v4.0.1 | [Web Changelog](https://mini-page.github.io/TheSecretJuice/changelog.html) | [`docs/changelog.html`](docs/changelog.html) |

<details>
<summary><strong>💡 Opening the HTML docs locally (double-click <code>file://</code> OR local HTTP server)</strong></summary>

`docs/modules.html`, `docs/module.html`, `docs/docbook.html`, and `docs/404.html` now ship with an offline bundle ([`docs/assets/data/catalog-bundle.js`](docs/assets/data/catalog-bundle.js)), so you can **double-click them directly via `file://`** with zero `Failed to fetch` errors!

- After editing `docs/assets/data/modules.json` or any Markdown doc, run **`.\scripts\build-docs-bundle.ps1`** to refresh the offline bundle.
- Or preview live changes via HTTP: `cd docs && python -m http.server 8000` (open `http://localhost:8000`).

</details>

---

## 🚀 Quick Start (Simple Instructions)

Pick the option that fits you best — all binaries are published by [`.github/workflows/release.yml`](.github/workflows/release.yml) with SHA-256 `checksums.txt`.

### ⚡ One-Line Install *(Recommended — No Clone, No Go)*

**Windows (PowerShell 5.1 or 7+):**
```powershell
irm https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/install.ps1 | iex
```
*(Downloads the latest release ZIP, verifies SHA-256, extracts all 14 binaries + `winbatched` scripts to `~/.juice/bin`, adds it to your User PATH, generates `~/.juice/shell/juice.ps1`, hooks `$PROFILE`, and runs `juice doctor`.)*

Want only `juice.exe` first (pick tools on demand with `juice add mean pdfy`)?
```powershell
$env:JUICE_LITE='1'; irm https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/install.ps1 | iex
```

**Linux / macOS:**
```bash
curl -fsSL https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/install.sh | sh
```

### 1️⃣ Option A — Manual Windows ZIP Bundle
1. Download **`TheSecretJuice-v4.0.1-windows-amd64.zip`** from [GitHub Releases](https://github.com/mini-page/TheSecretJuice/releases).
2. Unzip it into `C:\Users\<you>\.juice\bin\`.
3. Run **`.\juice.exe`** to open the 5-tab Bubble Tea Control Center (or use the one-liner above to wire PATH & aliases automatically).

*(Contains `juice.exe` + all 13 standalone `.exe` tools + `juice.ps1` + `scripts/` + `README.md`.)*

### 2️⃣ Option B — Juice Control Center Only *(No Clone Needed)*
1. Download **`juice-<os>-<arch>`** from [GitHub Releases](https://github.com/mini-page/TheSecretJuice/releases).
2. Install only the tools you want — `juice` downloads & SHA-256-verifies each binary automatically:

```powershell
juice add pdfy mean typer
juice doctor
```

### 3️⃣ Option C — Just One Standalone Tool
Download a single binary (e.g. `pdfy-windows-amd64.exe`, `mean-linux-amd64`, `typer-darwin-arm64`) and run it directly:

```powershell
.\pdfy-windows-amd64.exe scan invoice.pdf --deep
.\pdfy-windows-amd64.exe -help
```

### 4️⃣ Option D — Build & Install From Source *(Go 1.26.4+)*

```powershell
git clone https://github.com/mini-page/TheSecretJuice.git
cd TheSecretJuice

# 1. Build all 14 standalone binaries into .\bin\
.\scripts\build-all.ps1

# 2. Verify every module standalone (--juice-health) + juice doctor
.\scripts\verify-parity.ps1

# 3. Deploy binaries to ~/.juice/bin and generate cached shell hook
.\scripts\install.ps1
```

**Activate the thin cached shell hook:**

```powershell
# PowerShell — add this single line to your $PROFILE (done automatically by install.ps1)
if (Test-Path "$HOME\.juice\shell\juice.ps1") { . "$HOME\.juice\shell\juice.ps1" }
```

```bash
# Bash / Zsh
eval "$(juice shell init bash)"   # or: zsh
```

> **Note:** Legacy v2/v3 PowerShell scripts are archived under [`legacy/`](legacy/README.md). Always use **`scripts\install.ps1`** and **`shell\juice.ps1`** for v4.

---

## 📦 All 13 Modules (The Muscle Rack)

Every module lives inside `modules/<name>/` with its own `go.mod`, `juice.module.json`, and `-help` TUI.

<table>
  <thead>
    <tr>
      <th>Module</th>
      <th>Binary / Aliases</th>
      <th>Category</th>
      <th>OS</th>
      <th>Default</th>
      <th>What It Does</th>
      <th>Docs &amp; Source</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td><strong>📖 mean</strong></td>
      <td><code>mean</code>, <code>mean-cli</code></td>
      <td>Knowledge</td>
      <td>Win · Lin · Mac</td>
      <td>✅ ON</td>
      <td>Dictionary OS, A–Z browser, free multi-source fallbacks, Leitner SRM &amp; games</td>
      <td><a href="https://mini-page.github.io/TheSecretJuice/module.html?name=mean&amp;type=module">Web</a> · <a href="docs/modules/mean.md">MD</a> · <a href="modules/mean/">Folder</a></td>
    </tr>
    <tr>
      <td><strong>☣️ pdfy</strong></td>
      <td><code>pdfy</code>, <code>docscan</code></td>
      <td>Security</td>
      <td>Win · Lin · Mac</td>
      <td>✅ ON</td>
      <td>Static malware &amp; threat analyzer (PDF, Office, ZIP, scripts, PE/LNK, images)</td>
      <td><a href="https://mini-page.github.io/TheSecretJuice/module.html?name=pdfy&amp;type=module">Web</a> · <a href="docs/modules/pdfy.md">MD</a> · <a href="modules/pdfy/">Folder</a></td>
    </tr>
    <tr>
      <td><strong>⚡ sniprun</strong></td>
      <td><code>sniprun</code>, <code>snips</code></td>
      <td>Productivity</td>
      <td>Win · Lin · Mac</td>
      <td>✅ ON</td>
      <td>Zoxide-style snippet runner, frecency DB (<code>~/.sniprun</code>) &amp; offline safety checks</td>
      <td><a href="https://mini-page.github.io/TheSecretJuice/module.html?name=sniprun&amp;type=module">Web</a> · <a href="docs/modules/sniprun.md">MD</a> · <a href="modules/sniprun/">Folder</a></td>
    </tr>
    <tr>
      <td><strong>⌨️ typer</strong></td>
      <td><code>typer</code></td>
      <td>Productivity</td>
      <td>Win · Lin · Mac</td>
      <td>✅ ON</td>
      <td>Modern offline-first typing speed test, themes &amp; trouble-key analytics</td>
      <td><a href="https://mini-page.github.io/TheSecretJuice/module.html?name=typer&amp;type=module">Web</a> · <a href="docs/modules/typer.md">MD</a> · <a href="modules/typer/">Folder</a></td>
    </tr>
    <tr>
      <td><strong>🔒 acllock</strong></td>
      <td><code>acllock</code>, <code>acl</code>, <code>lock</code></td>
      <td>Security</td>
      <td>Windows</td>
      <td>✅ ON</td>
      <td>NTFS ACL lock/unlock/backup/restore/recover + audit log TUI</td>
      <td><a href="https://mini-page.github.io/TheSecretJuice/module.html?name=acllock&amp;type=module">Web</a> · <a href="docs/modules/acllock.md">MD</a> · <a href="modules/acllock/">Folder</a></td>
    </tr>
    <tr>
      <td><strong>🔄 syncmaster</strong></td>
      <td><code>syncmaster</code>, <code>sync</code>, <code>syncui</code></td>
      <td>System</td>
      <td>Windows</td>
      <td>✅ ON</td>
      <td>Robocopy sync TUI (One-Way, Mirror, Two-Way, Restore), profiles &amp; dry-run</td>
      <td><a href="https://mini-page.github.io/TheSecretJuice/module.html?name=syncmaster&amp;type=module">Web</a> · <a href="docs/modules/syncmaster.md">MD</a> · <a href="modules/syncmaster/">Folder</a></td>
    </tr>
    <tr>
      <td><strong>🧰 winbatched</strong></td>
      <td><code>winbatched</code>, <code>wb</code>, <code>sys</code>, <code>net</code>, <code>tools</code></td>
      <td>System</td>
      <td>Windows</td>
      <td>✅ ON</td>
      <td>Grouped <code>.bat</code>/<code>.ps1</code> launcher + instant native <code>sys</code>/<code>net</code>/<code>tools</code> probes</td>
      <td><a href="https://mini-page.github.io/TheSecretJuice/module.html?name=winbatched&amp;type=module">Web</a> · <a href="docs/modules/winbatched.md">MD</a> · <a href="modules/winbatched/">Folder</a></td>
    </tr>
    <tr>
      <td><strong>🌿 git</strong></td>
      <td><code>jgit</code>, <code>g</code></td>
      <td>Dev</td>
      <td>Win · Lin · Mac</td>
      <td>✅ ON</td>
      <td>Git status/stage/diff viewer, graph log, branches &amp; conventional commits</td>
      <td><a href="https://mini-page.github.io/TheSecretJuice/module.html?name=git&amp;type=module">Web</a> · <a href="docs/modules/git.md">MD</a> · <a href="modules/git/">Folder</a></td>
    </tr>
    <tr>
      <td><strong>🧭 nav</strong></td>
      <td><code>jnav</code>, <code>lbig</code>, <code>bm</code>, <code>zz</code>, <code>zi</code></td>
      <td>Productivity</td>
      <td>Win · Lin · Mac</td>
      <td>✅ ON</td>
      <td>Size explorer, bookmarks, project finder + thin <code>zoxide</code> jump hooks</td>
      <td><a href="https://mini-page.github.io/TheSecretJuice/module.html?name=nav&amp;type=module">Web</a> · <a href="docs/modules/nav.md">MD</a> · <a href="modules/nav/">Folder</a></td>
    </tr>
    <tr>
      <td><strong>🔍 fzf</strong></td>
      <td><code>jfzf</code>, <code>fz</code></td>
      <td>Productivity</td>
      <td>Win · Lin · Mac</td>
      <td>✅ ON</td>
      <td>Zero-dependency fuzzy file finder &amp; safe process list/killer TUI</td>
      <td><a href="https://mini-page.github.io/TheSecretJuice/module.html?name=fzf&amp;type=module">Web</a> · <a href="docs/modules/fzf.md">MD</a> · <a href="modules/fzf/">Folder</a></td>
    </tr>
    <tr>
      <td><strong>🔐 cipher</strong></td>
      <td><code>jcipher</code>, <code>cipher</code></td>
      <td>Security</td>
      <td>Windows</td>
      <td>✅ ON</td>
      <td>Preview-first Windows EFS <code>cipher.exe</code> encrypt/decrypt/status/wipe wrapper</td>
      <td><a href="https://mini-page.github.io/TheSecretJuice/module.html?name=cipher&amp;type=module">Web</a> · <a href="docs/modules/cipher.md">MD</a> · <a href="modules/cipher/">Folder</a></td>
    </tr>
    <tr>
      <td><strong>🎬 ytdlp</strong></td>
      <td><code>jytdlp</code>, <code>yt</code></td>
      <td>Media</td>
      <td>Win · Lin · Mac</td>
      <td>⚪ OFF</td>
      <td><code>yt-dlp</code> video/audio/playlist/cookie preset wrapper</td>
      <td><a href="https://mini-page.github.io/TheSecretJuice/module.html?name=ytdlp&amp;type=module">Web</a> · <a href="docs/modules/ytdlp.md">MD</a> · <a href="modules/ytdlp/">Folder</a></td>
    </tr>
    <tr>
      <td><strong>🧾 profile</strong></td>
      <td><code>jprofile</code></td>
      <td>Core</td>
      <td>Windows</td>
      <td>✅ ON</td>
      <td>PowerShell profile backup, viewer &amp; boot-time benchmarker</td>
      <td><a href="https://mini-page.github.io/TheSecretJuice/module.html?name=profile&amp;type=module">Web</a> · <a href="docs/modules/profile.md">MD</a> · <a href="modules/profile/">Folder</a></td>
    </tr>
  </tbody>
</table>

---

## ⌨️ Core `juice` Commands

| Command | What It Does |
| :--- | :--- |
| `juice` / `juice dashboard` | 🖥️ Launch the **5-tab Bubble Tea Control Center** (press <kbd>/</kbd> or <kbd>Ctrl+K</kbd> for command palette) |
| `juice list` / `juice status [--json]` | 📋 Show all modules, live state (`ACTIVE`/`OFF`/`PENDING`/`BROKEN`), runs & avg latency |
| `juice enable\|on <name... \| all>` | ✅ Turn module(s) ON and refresh shell shims |
| `juice disable\|off <name... \| all>` | ⏸️ Turn module(s) OFF *(keeps source & user data safe)* |
| `juice add\|install <name \| all \| path>` | 📥 Build module, download verified release binary, or register an external plugin folder |
| `juice remove\|rm <name> [--purge]` | 🗑️ Uninstall binary & shim (`--purge` unregisters external plugin) |
| `juice update [name \| all]` | 🔄 Rebuild installed modules & re-run health checks |
| `juice run <name> [args...]` | ▶️ Run a module with SQLite execution telemetry |
| `juice scan <file-or-dir> [flags]` | ☣️ Shortcut to `pdfy scan` |
| `juice doctor [--json]` | 🩺 Full health, pending build & external CLI dependency audit |
| `juice timings [--days 30]` | 📈 Latency stats (avg/p95), shell boot trend & bar charts |
| `juice logs [--module <name>] [--limit 25]` | 📜 Recent invocation logs & PDFy scan history |
| `juice-help` / `juice-help <name>` | ❓ Interactive TUI help *(same as `<name> -help`)* |
| `juice plugin create <name>` | 🧩 Scaffold a brand-new standalone + Juice Go module |
| `juice shell init pwsh\|bash\|zsh` | ⚡ Emit cached shell shim script for enabled modules only |
| `juice theme <juice\|nord\|catppuccin>` | 🎨 Switch the active TUI color palette |

> 📖 Full command guide: [Web Doc](https://mini-page.github.io/TheSecretJuice/module.html?name=juice-core&type=module) · [`docs/modules/juice-core.md`](docs/modules/juice-core.md)

---

## 🎨 Presets, Themes & Terminal Configs

Browse interactively on **[themes.html](https://mini-page.github.io/TheSecretJuice/themes.html)** and **[presets.html](https://mini-page.github.io/TheSecretJuice/presets.html)** (local: [`docs/themes.html`](docs/themes.html) · [`docs/presets.html`](docs/presets.html) · [`Presets/README.md`](Presets/README.md)).

<table>
  <thead>
    <tr>
      <th>Variant</th>
      <th>Preview</th>
      <th>One-Line PowerShell Install (No Clone Needed)</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td><strong>highContext Dark</strong><br><em>(default)</em></td>
      <td><img src="docs/assets/images/theme-highcontext-dark.png" alt="highContext Dark" width="420"></td>
      <td><code>oh-my-posh init pwsh --config "https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/Presets/highContext-dark.omp.json" | Invoke-Expression</code></td>
    </tr>
    <tr>
      <td><strong>highContext Neon</strong><br><em>(vibrant)</em></td>
      <td><img src="docs/assets/images/theme-highcontext-neon.png" alt="highContext Neon" width="420"></td>
      <td><code>oh-my-posh init pwsh --config "https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/Presets/highContext-neon.omp.json" | Invoke-Expression</code></td>
    </tr>
  </tbody>
</table>

> Requires a [Nerd Font](https://www.nerdfonts.com/) (e.g. *JetBrainsMono Nerd Font* or *MesloLGM Nerd Font*). Bash/Zsh snippets are in [`Presets/README.md`](Presets/README.md) and [`docs/guides/presets.md`](docs/guides/presets.md).

**Other included presets:**
- 🖥️ [`Presets/Terminal/settings.json`](Presets/Terminal/settings.json) — Windows Terminal preset (mirrored at [`Terminal/settings.json`](Terminal/settings.json))
- ⚙️ [`powershell.config.json`](powershell.config.json) — PowerShell execution policy (`RemoteSigned`)
- 📜 [`Presets/Microsoft.PowerShell_profile.ps1`](Presets/Microsoft.PowerShell_profile.ps1) — Legacy v3.1 Master Profile template *(use [`shell/juice.ps1`](shell/juice.ps1) for v4)*
- 🎨 Built-in TUI palettes: `juice theme juice` · `juice theme nord` · `juice theme catppuccin`

---

## 🧩 Plugins & Extensibility

Every tool in TheSecretJuice v4 is a **plugin** described by a `juice.module.json` manifest.

```powershell
# Scaffold a brand-new standalone + Juice Go module in modules/netcheck/
juice plugin create netcheck
juice add netcheck
juice-help netcheck
juice run netcheck

# Or register any external folder containing juice.module.json
juice add C:\path\to\my-plugin
```

| Folder | Role |
| :--- | :--- |
| **`modules/<name>/`** | **v4 Native Go Plugins** — independent `go.mod`, `juice.module.json`, `cmd/<name>/`, built-in `-help` & `--juice-health`. |
| **`legacy/Plugins/`** | **Legacy v3.1 PowerShell Wrappers** — archived for reference (`acllock-enhance.ps1`, `pdfy-enhance.ps1`, `go-muscles-enhance.ps1`, etc.). |

> 📖 Full guide: [Web Plugin Guide](https://mini-page.github.io/TheSecretJuice/module.html?name=plugins-guide&type=guide) · [`docs/guides/plugins.md`](docs/guides/plugins.md)

---

## 🗂️ Repository Structure

```text
TheSecretJuice/
├── cmd/juice/                  # v4 Bubble Tea Control Center, CLI, dashboard & release downloader
├── pkg/juicekit/               # Shared Go SDK (charts, helpui, manifest, safety, state, sysmetrics, telemetry, theme)
├── modules/                    # 13 independent standalone Go modules (each with go.mod + juice.module.json)
│   ├── acllock/  cipher/  fzf/  git/  mean/  nav/  pdfy/
│   └── profile/  sniprun/  syncmaster/  typer/  winbatched/  ytdlp/
├── shell/juice.ps1             # Thin cached PowerShell hook (loads ~/.juice/shell/juice.ps1)
├── scripts/                    # build-all.ps1 · install.ps1 · release.ps1 · verify-parity.ps1 · build-docs-bundle.ps1
├── Presets/                    # highContext Oh My Posh themes, Terminal preset & PS profile template
├── Terminal/settings.json      # Windows Terminal config preset
├── docs/                       # Official GitHub Pages HTML site + offline bundle + module & guide docs
├── .github/                    # workflows/release.yml · ISSUE_TEMPLATE/ · PULL_REQUEST_TEMPLATE.md · FUNDING.yml
├── go.work                     # Go 1.26.4 multi-module workspace
├── DOCBOOK.md                  # Complete single-file Official Docbook
├── LICENSE                     # MIT License (2025-2026)
├── THIRD_PARTY_LICENSES.md     # Direct Go deps, embedded module licenses & external tools
├── SECURITY.md                 # Vulnerability reporting & v4 security guarantees
├── CODE_OF_CONDUCT.md          # Community standards
├── SUPPORT.md                  # Help, diagnostics & support channels
├── CHANGELOG.md                # Full release history (v2.0 → v4.0.1)
├── memory.md                   # Durable v4 repository memory & design rules
├── Reports/                    # INDEX.md · PROJECT_STATUS.md · V4_MIGRATION_REPORT.md · Website/
├── conductor/                  # Roadmaps & planning notes
└── legacy/                     # Archived v2/v3 PS scripts (Core, Plugins, Steroids, Load-Juice, install, Run-Steroid)
```

> 📖 Full blueprint & `pkg/juicekit` API table: [Web Structure Guide](https://mini-page.github.io/TheSecretJuice/structure.html) · [`docs/guides/structure.md`](docs/guides/structure.md)

---

## 🛠️ Standalone Usage & Troubleshooting

<details>
<summary><strong>🧪 Build & test any single module without <code>juice</code></strong></summary>

```powershell
cd modules\pdfy
go test ./...
go build -buildvcs=false -o bin\pdfy.exe .\cmd\pdfy
.\bin\pdfy.exe scan invoice.pdf --deep
.\bin\pdfy.exe -help
```

</details>

<details>
<summary><strong>💾 Where does TheSecretJuice store user data?</strong></summary>

| Path | Contents |
| :--- | :--- |
| `~/.juice/bin/` | Deployed standalone binaries |
| `~/.juice/shell/juice.ps1` | Cached fast PowerShell shim (enabled modules only) |
| `~/.juice/juice.db` | Local SQLite telemetry DB (timings, boots, health, PDFy scans) |
| `~/.juice/bookmarks.json` | `jnav bm` bookmarks |
| `~/.juice/profile-backups/` | `jprofile backup` timestamped snapshots |
| `~/.sniprun/` | Existing `snips.db.json` & YAML snippets |
| `~/.syncmaster/profiles.json` | Saved Robocopy sync profiles |
| `~/.ytdlp-settings.json` | Saved `yt-dlp` settings |

</details>

<details>
<summary><strong>🩹 Build error mentioning corrupted Go module cache?</strong></summary>

Run once before `.\scripts\build-all.ps1`:

```powershell
go clean -modcache
.\scripts\build-all.ps1
```

</details>

<details>
<summary><strong>📚 Looking for legacy v2/v3 PowerShell docs?</strong></summary>

They are still preserved inside [`docs/modules/*-enhance.md`](docs/modules/) and [`docs/packs/`](docs/packs/), and filterable under **Legacy PS Packs** on [modules.html](https://mini-page.github.io/TheSecretJuice/modules.html?type=pack).

</details>

---

## ⚖️ Governance, Licenses & Project Memory

| Document | What It Covers |
| :--- | :--- |
| **[`DOCBOOK.md`](DOCBOOK.md)** · [`docs/docbook.html`](docs/docbook.html) | Complete official handbook (printable & searchable) |
| **[`LICENSE`](LICENSE)** | MIT License (`Copyright (c) 2025-2026 mini-page`) |
| **[`THIRD_PARTY_LICENSES.md`](THIRD_PARTY_LICENSES.md)** | Direct Go dependencies, consolidated module licenses & external tools |
| **[`SECURITY.md`](SECURITY.md)** | Vulnerability disclosure, SHA-256 verification & safety guarantees |
| **[`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md)** | Community behavior expectations |
| **[`SUPPORT.md`](SUPPORT.md)** | Diagnostics, troubleshooting & where to ask for help |
| **[`CHANGELOG.md`](CHANGELOG.md)** | Complete changelog from v2.0 through v4.0.1 |
| **[`memory.md`](memory.md)** | Durable v4 architecture memory, design rules & history |
| **[`Reports/INDEX.md`](Reports/INDEX.md)** | Reports index, `PROJECT_STATUS.md`, `V4_MIGRATION_REPORT.md` & `Website/` notes |

---

## 🤝 Contributing & License

Contributions (new Go modules, bug fixes, docs, themes) are welcome! See **[CONTRIBUTING.md](CONTRIBUTING.md)** or the [Web Contribute Guide](https://mini-page.github.io/TheSecretJuice/contribute.html).

<div align="center">

<p>
  <a href="https://mini-page.github.io/TheSecretJuice/"><img src="https://img.shields.io/badge/Read-Official%20Docs-e91e63?style=for-the-badge" alt="Official Docs"></a>
  <a href="https://github.com/mini-page/TheSecretJuice/releases"><img src="https://img.shields.io/badge/Download-Latest%20Release-00bcd4?style=for-the-badge" alt="Latest Release"></a>
  <a href="https://github.com/mini-page/TheSecretJuice/issues"><img src="https://img.shields.io/badge/Report-Issue-f59e0b?style=for-the-badge" alt="Report Issue"></a>
</p>

<p>MIT License © 2025–2026 <a href="https://github.com/mini-page">mini-page</a> — Built with ❤️, Go, and Bubble Tea.</p>

</div>
