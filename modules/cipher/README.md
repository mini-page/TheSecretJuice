# jcipher — Windows EFS Encryption & Wipe Wrapper

Preview-first native Go wrapper around Windows `cipher.exe` for NTFS Encrypting File System (EFS) encryption, decryption, status inspection, and free-space sanitization with `--dry-run` and confirmation gates.

> Part of [**TheSecretJuice v4**](../../README.md) · **Platform:** Windows only · **Binary:** `jcipher.exe` · **External Dep:** `cipher` (built into Windows)

## Commands

| Command | Description |
| :--- | :--- |
| `jcipher status <path>` | Show EFS encryption state |
| `jcipher encrypt <path> [-r] [--dry-run] [--force]` | Encrypt file or folder using Windows EFS |
| `jcipher decrypt <path> [-r] [--dry-run] [--force]` | Decrypt EFS-protected file or folder |
| `jcipher wipe <drive-dir> [--dry-run] [--force]` | Overwrite deleted free disk space (`cipher /w`) — destructive confirmation required |

Global flags: `-help` / `--help`, `--plain`, `--json`, `--version`, `--juice-health`.

## Standalone Build

```powershell
$env:GOWORK = 'off'
$env:CGO_ENABLED = '0'
go build -buildvcs=false -o bin/jcipher.exe ./cmd/jcipher
./bin/jcipher.exe -help
```

## With TheSecretJuice

```powershell
juice add cipher
juice-help cipher
jcipher status C:\path\to\secret.txt
```

Prebuilt releases: [TheSecretJuice Releases](https://github.com/mini-page/TheSecretJuice/releases) · Docs: [`docs/modules/cipher.md`](../../docs/modules/cipher.md)
