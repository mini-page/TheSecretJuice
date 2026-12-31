# 🔒 acllock — Windows NTFS ACL Lock Manager

**Folder:** `modules/acllock/` · **Binary:** `acllock` · **Aliases:** `acl`, `lock` · **Category:** Security · **Version:** `2.0.0` · **Risk:** `warning` · **Platforms:** Windows · **Default:** Enabled

Native Go Windows NTFS ACL file/folder lock manager with automatic JSON permission snapshots (`.acllock/`), audit logs, dry-run previews, emergency recovery commands, and a Bubble Tea TUI.

> **Important:** NTFS ACL locking is **permission control**, not cryptographic encryption. For Windows EFS encryption, use [cipher](module.html?name=cipher&type=module).

---

## ⌨️ Commands & Flags

| Command | Usage | Summary |
| :--- | :--- | :--- |
| **TUI** | `acllock` | Open Bubble Tea dashboard of tracked items, audit log & recovery guide |
| **lock** | `acllock lock <path> [--dry-run] [--force] [--recursive] [--note <text>]` | Backup ACLs, disable inheritance, grant Administrators, deny Everyone |
| **unlock** | `acllock unlock <path> [--dry-run] [--force]` | Remove deny rule and restore inheritance |
| **status** | `acllock status <path> [--json]` | Inspect NTFS ACL rules and backup state |
| **backup** | `acllock backup <path>` | Save original ACL snapshot into `.acllock/` |
| **restore** | `acllock restore <path> [--force]` | Restore ACL snapshot from `.acllock/` |
| **recover** | `acllock recover` | Print emergency `takeown` / `icacls` recovery commands |

| Global Flag | Description |
| :--- | :--- |
| `-help`, `--help` | Open interactive TUI help |
| `--dry-run` | Preview exact commands without mutating ACLs |
| `--force` | Skip confirmation prompt |
| `--json` | Output JSON where supported |

---

## 🚀 Usage Examples

```powershell
acllock lock "D:\Private\Notes" --dry-run
acllock lock "D:\Private\Notes" --note "tax docs"
acllock status "D:\Private\Notes"
acllock unlock "D:\Private\Notes"
```

## 🛠️ Build Standalone

```powershell
cd modules/acllock
go build -buildvcs=false -o bin/acllock.exe ./cmd/acllock
./bin/acllock.exe -help
```

**Source:** [modules/acllock/](https://github.com/mini-page/TheSecretJuice/tree/main/modules/acllock) · **Legacy PS doc:** [acllock-enhance.md](acllock-enhance.md) · **With Juice:** `juice add acllock` · `juice-help acllock`
