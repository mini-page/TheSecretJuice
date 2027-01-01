# sys-enhance.ps1

Safe file-sync presets, Windows EFS encryption helpers, and lightweight system/network utilities. Native `robocopy.exe` and `cipher.exe` remain unshadowed.

## Robocopy Sync Presets

| Command | Safety | Description |
| :--- | :--- | :--- |
| `robo-sync <src> <dst> [-DryRun]` | Non-destructive | Copy subdirectories (`/E /MT:8`) with no deletions |
| `robo-backup <src> <dst> [-DryRun]` | Non-destructive | Preserve attributes and skip older files (`/XO`) |
| `robo-mirror <src> <dst> [-DryRun]` | Previews & confirms `DELETE` | Mirror sync (`/MIR`) — shows `/L` preview first |
| `robo-fast <src> <dst> [-DryRun]` | Non-destructive | High-thread minimal-log copy (`/MT:16`) |
| `robo-diff <src> <dst>` | Read-only | Dry-run directory comparison (`/L`) |
| `robo-stats [path]` | Read-only | File count, total size & top 5 largest files |

## Windows EFS Cipher Helpers

- `cipher-encrypt <path> [-Recursive]` / `cipher-decrypt <path> [-Recursive]`
- `cipher-status <path>` / `cipher-list-encrypted [path]`
- `cipher-wipe <dir>` *(requires typing `yes` before running `cipher /W:<dir>`)*

## System, Network & Cleanup

- `sys-info` — uses `fastfetch` if installed, otherwise compact OS/CPU/RAM/disk/uptime summary
- `net-info` — active IPv4 interfaces & DNS servers
- `ports [port]` — listening TCP ports mapped to process names
- `clean-temp [-DryRun]` — previews `%TEMP%` size and confirms before deleting
- `update-apps` — upgrades `winget` / `scoop` / checks `choco`
- `du-fast [path]` — runs `dust` if installed (falls back to `robo-stats`)
