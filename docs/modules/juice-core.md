# ⚡ Juice Core — Native TUI Control Center

**Path:** `cmd/juice/` · **Shared SDK:** `pkg/juicekit/` · **Binary:** `juice` (`juice-tui`, `juice-help`) · **Version:** `v4.0.0`

The central orchestrator for **TheSecretJuice v4** — a zero-web, pure Go + Bubble Tea terminal dashboard that manages modules, external plugins, shell shims, health checks, and SQLite execution telemetry.

---

## ✨ What It Gives You

- **5-Tab Bubble Tea Control Center** (`juice` / `juice dashboard`):
  1. **Overview** — Active/Disabled/Pending/Broken counts, native RAM/Disk/Network meters (`<5ms`, zero PowerShell), 14-day activity bar chart, boot timing sparkline, and recent runs.
  2. **Modules** — Browse all discovered modules, toggle ON/OFF (`e`/`d`), rebuild (`i`/`u`), health-check (`t`), open help (`H`), or launch (`Enter`).
  3. **Timings & Graphs** — Avg/p95 latency horizontal bar charts, invocation/error counts, and latency distribution histogram.
  4. **Doctor & Pending** — Audits working binaries, pending builds, broken modules, and external CLI dependencies (`git`, `go`, `eza`, `fzf`, `zoxide`, `bat`, `rg`, `yt-dlp`, `robocopy`, `cipher`).
  5. **Logs & Scans** — Recent command executions and PDFy malware scan records.
- **Command Palette** — Press `/` or `Ctrl+K` inside the dashboard to fuzzy-jump to any module.
- **Zero-Web Native Architecture** — No HTTP server, no Node.js, no Python runtime.
- **Verified Standalone Downloads** — Even without cloning the repo, `juice add <name>` fetches `<tool>-<os>-<arch>` from GitHub Releases and verifies its SHA-256 hash against `checksums.txt`.
- **SQLite Telemetry** — Stored locally at `~/.juice/juice.db`.
- **Themes** — Switch palettes with `juice theme juice | nord | catppuccin`.

---

## 🚀 Quick Commands

| Command | Description |
| :--- | :--- |
| `juice` / `juice dashboard` | Launch the interactive 5-tab Bubble Tea Control Center |
| `juice list` / `juice status [--json]` | Show all modules with live status, runs & average latency |
| `juice enable\|on <name... \| all>` | Enable module(s) and refresh cached shell shims |
| `juice disable\|off <name... \| all>` | Disable module(s) (keeps source & user data intact) |
| `juice add\|install <name \| all \| path>` | Build a module, download a release binary, or register an external plugin folder |
| `juice remove\|rm <name> [--purge] [--yes]` | Uninstall binary & shim (`--purge` unregisters external plugins) |
| `juice update [name \| all]` | Rebuild installed module binaries and run health checks |
| `juice run <name> [args...]` | Run a module with SQLite latency & exit-code telemetry |
| `juice scan <file-or-dir> [flags]` | Shortcut to `pdfy scan` |
| `juice doctor [--json]` | Audit module health, pending builds & external dependencies |
| `juice timings [--days 30]` | Display latency bar charts & recent shell boot timings |
| `juice logs [--module <name>] [--limit 25]` | Print recent execution logs from SQLite |
| `juice help [name]` / `juice-help [name]` | Open Master or tool-specific interactive TUI help |
| `juice plugin create <name>` | Scaffold a new standalone + Juice module under `modules/<name>/` |
| `juice shell init pwsh\|bash\|zsh` | Generate a fast shim loader for enabled modules only |
| `juice theme <juice\|nord\|catppuccin>` | Change active TUI color theme |
| `juice version` | Print `TheSecretJuice v4.0.0` |

> Tip: You can also run any module with the shorthand `juice <module> [args...]`.

---

## 🛠️ Build Standalone

```powershell
cd cmd/juice
go build -buildvcs=false -o ..\..\bin\juice.exe .
..\..\bin\juice.exe doctor
```

---

**Source:** [cmd/juice/](https://github.com/mini-page/TheSecretJuice/tree/main/cmd/juice) · **Shared Kit:** [pkg/juicekit/](https://github.com/mini-page/TheSecretJuice/tree/main/pkg/juicekit) · **Official Web Hub:** [index.html](../index.html)
