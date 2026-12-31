# SyncMaster v2 — Robocopy Sync TUI

Native Go Windows Robocopy file sync manager with saved profiles (`~/.syncmaster/profiles.json`), `--dry-run` diff preview (`/L`), removable drive detection, confirmation gates for destructive mirror mode, and a Bubble Tea TUI.

> Part of [**TheSecretJuice v4**](../../README.md) · **Platform:** Windows only · **Binary:** `syncmaster.exe` · **Aliases:** `sync`, `syncui` · **External Dep:** `robocopy` (built into Windows)

## Commands

| Command | Description |
| :--- | :--- |
| `syncmaster` / `syncmaster tui` | Browse saved profiles, drives, logs & launch sync jobs |
| `syncmaster oneway <src> <dst> [--dry-run] [--threads 8]` | One-way copy preserving destination extras |
| `syncmaster mirror <src> <dst> [--dry-run] [--force]` | Exact mirror (**deletes** files in `dst` missing from `src`) |
| `syncmaster twoway <dirA> <dirB> [--dry-run]` | Two-pass newest-wins bidirectional sync |
| `syncmaster restore <backup> <dst> [--dry-run]` | Restore files from backup back to destination |
| `syncmaster profiles` / `profile save\|run ...` | Manage reusable sync profiles |
| `syncmaster drives` | List available drives and free space |

Global flags: `-help` / `--help`, `--dry-run`, `--force`, `--version`, `--juice-health`.

## Standalone Build

```powershell
$env:GOWORK = 'off'
$env:CGO_ENABLED = '0'
go build -buildvcs=false -o bin/syncmaster.exe ./cmd/syncmaster
./bin/syncmaster.exe -help
```

## With TheSecretJuice

```powershell
juice add syncmaster
juice-help syncmaster
syncmaster drives
```

Prebuilt releases: [TheSecretJuice Releases](https://github.com/mini-page/TheSecretJuice/releases) · Docs: [`docs/modules/syncmaster.md`](../../docs/modules/syncmaster.md)
