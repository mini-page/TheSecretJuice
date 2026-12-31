# 🔄 syncmaster — Robocopy File Sync TUI

**Folder:** `modules/syncmaster/` · **Binary:** `syncmaster` · **Aliases:** `sync`, `syncui` · **Category:** System · **Version:** `2.0.0` · **Risk:** `warning` · **Platforms:** Windows · **Default:** Enabled

Fast native Go multi-threaded wrapper around Windows `robocopy` with One-Way, Mirror, Two-Way & Restore modes, removable drive detection, dry-run diff preview, and log viewer.

> Existing `~/.syncmaster/profiles.json` profiles are preserved seamlessly.

---

## ⌨️ Commands & Flags

| Command | Usage | Summary |
| :--- | :--- | :--- |
| **TUI** | `syncmaster` | Browse saved profiles, drives, logs & launch sync jobs |
| **oneway** | `syncmaster oneway <src> <dst> [--dry-run] [--threads 8]` | One-way copy preserving destination extras |
| **mirror** | `syncmaster mirror <src> <dst> [--dry-run] [--force]` | Exact mirror *(deletes files in `dst` missing from `src`)* |
| **twoway** | `syncmaster twoway <dirA> <dirB> [--dry-run]` | Two-pass newest-wins bidirectional sync |
| **restore** | `syncmaster restore <backup> <dst> [--dry-run]` | Restore files from backup back to destination |
| **profiles** | `syncmaster profiles` \| `profile save <name> <src> <dst> <type>` \| `profile run <name>` | Manage reusable sync profiles |
| **drives** | `syncmaster drives` | List available drives & free space |

| Global Flag | Description |
| :--- | :--- |
| `-help`, `--help` | Open interactive TUI help |
| `--dry-run` | Preview Robocopy changes (`/L`) without copying |
| `--force` | Skip confirmation on destructive mirror |

---

## 🚀 Usage Examples

```powershell
syncmaster drives
syncmaster oneway "C:\Work" "D:\Backup\Work" --dry-run
syncmaster profile save work-bak "C:\Work" "D:\Backup\Work" oneway
syncmaster profile run work-bak
```

## 🛠️ Build Standalone

```powershell
cd modules/syncmaster
go build -buildvcs=false -o bin/syncmaster.exe ./cmd/syncmaster
./bin/syncmaster.exe -help
```

**Source:** [modules/syncmaster/](https://github.com/mini-page/TheSecretJuice/tree/main/modules/syncmaster) · **Legacy PS doc:** [robocopy-enhance.md](robocopy-enhance.md) · **With Juice:** `juice add syncmaster` · `juice-help syncmaster`
