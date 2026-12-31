# WinBatched v2 — Windows Toolkit & Native Diagnostics

Deduplicated Windows `.bat` / `.ps1` automation toolkit with a Bubble Tea launcher, live source & risk preview badges, and instant native Go `sys`, `net`, and `tools` diagnostics (`<5ms`).

> Part of [**TheSecretJuice v4**](../../README.md) · **Platform:** Windows only · **Binary:** `winbatched.exe` · **Alias:** `wb` · **Bundled Scripts:** [`scripts/`](scripts/) *(embedded inside `winbatched.exe` for standalone/no-clone use)*

## Commands

| Command | Description |
| :--- | :--- |
| `winbatched` / `winbatched tui` | Browse grouped `.bat`/`.ps1` scripts with live code preview & risk badges |
| `winbatched sys` | Instant native OS, CPU, uptime, RAM & disk meters (`<5ms`) |
| `winbatched net` | Instant native active network interfaces & IP addresses |
| `winbatched tools` | Scan installed CLI/dev tools (`git`, `go`, `rustc`, `python`, `node`, `fzf`, `eza`, `zoxide`, `bat`, `rg`, etc.) |
| `winbatched list` | List all runnable grouped `.bat`/`.ps1` scripts with risk level |
| `winbatched <script-name>` | Run a script directly (with safety check & confirmation for warning/dangerous scripts) |

Global flags: `-help` / `--help`, `--plain`, `--json`, `--version`, `--juice-health`.

## Standalone Build

```powershell
$env:GOWORK = 'off'
$env:CGO_ENABLED = '0'
go build -buildvcs=false -o bin/winbatched.exe ./cmd/winbatched
./bin/winbatched.exe -help
```

## With TheSecretJuice

```powershell
juice add winbatched
juice-help winbatched
winbatched sys
winbatched list
```

Prebuilt releases: [TheSecretJuice Releases](https://github.com/mini-page/TheSecretJuice/releases) · Docs: [`docs/modules/winbatched.md`](../../docs/modules/winbatched.md)
