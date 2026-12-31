# acllock — Windows NTFS ACL Lock Manager

Native Go Windows NTFS ACL file/folder lock manager with automatic `.acllock/` JSON backups, audit logs, `--dry-run` previews, emergency recovery commands, and a Bubble Tea TUI.

> Part of [**TheSecretJuice v4**](../../README.md) · **Platform:** Windows only · **Binary:** `acllock.exe` · **Aliases:** `acl`, `lock`

> **Note:** NTFS ACL locking is permission control, not cryptographic encryption. Use [`jcipher`](../cipher/) for Windows EFS encryption.

## Commands

| Command | Description |
| :--- | :--- |
| `acllock` / `acllock tui` | Open the Bubble Tea dashboard of tracked items, audit log & recovery guide |
| `acllock lock <path> [--dry-run] [--force] [--recursive] [--note <text>]` | Back up ACLs, disable inheritance, grant Administrators, deny Everyone |
| `acllock unlock <path> [--dry-run] [--force]` | Remove deny rule and restore inheritance |
| `acllock status <path> [--json]` | Inspect NTFS ACL rules and backup state |
| `acllock backup <path>` | Save original ACL snapshot into `.acllock/` |
| `acllock restore <path> [--force]` | Restore ACL snapshot from `.acllock/` |
| `acllock recover` | Print emergency `takeown` / `icacls` recovery commands |

Global flags: `-help` / `--help`, `--dry-run`, `--force`, `--json`, `--version`, `--juice-health`.

## Standalone Build

```powershell
$env:GOWORK = 'off'
$env:CGO_ENABLED = '0'
go build -buildvcs=false -o bin/acllock.exe ./cmd/acllock
./bin/acllock.exe -help
```

## With TheSecretJuice

```powershell
juice add acllock
juice-help acllock
acllock status C:\path\to\folder
```

Prebuilt releases: [TheSecretJuice Releases](https://github.com/mini-page/TheSecretJuice/releases) · Docs: [`docs/modules/acllock.md`](../../docs/modules/acllock.md)
