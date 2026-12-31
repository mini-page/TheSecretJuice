# jprofile — Shell Profile Manager & Boot Benchmarker

Native Go utility to locate, inspect, timestamp-backup, and benchmark your PowerShell profile startup latency — logging boot samples directly to `~/.juice/juice.db`.

> Part of [**TheSecretJuice v4**](../../README.md) · **Platform:** Windows only · **Binary:** `jprofile.exe`

## Commands

| Command | Description |
| :--- | :--- |
| `jprofile path` | Print the detected PowerShell profile path |
| `jprofile backup` | Save a timestamped snapshot into `~/.juice/profile-backups/` |
| `jprofile bench` | Measure shell startup latency and record into `~/.juice/juice.db` |
| `jprofile show` | Display the current profile contents |

Global flags: `-help` / `--help`, `--plain`, `--json`, `--version`, `--juice-health`.

## Standalone Build

```powershell
$env:GOWORK = 'off'
$env:CGO_ENABLED = '0'
go build -buildvcs=false -o bin/jprofile.exe ./cmd/jprofile
./bin/jprofile.exe -help
```

## With TheSecretJuice

```powershell
juice add profile
juice-help profile
jprofile bench
juice timings
```

Prebuilt releases: [TheSecretJuice Releases](https://github.com/mini-page/TheSecretJuice/releases) · Docs: [`docs/modules/profile.md`](../../docs/modules/profile.md)
