# jfzf (fz) — Native Fuzzy Finder & Process Killer

Zero-dependency native Go fuzzy file finder and safe process manager TUI with confirmation gates before terminating any process.

> Part of [**TheSecretJuice v4**](../../README.md) · **Platforms:** Windows, Linux, macOS · **Binary:** `jfzf` · **Alias:** `fz`

## Commands

| Command | Description |
| :--- | :--- |
| `fz` / `jfzf files [dir]` | Fuzzy-find files under `[dir]` and copy the selected path |
| `jfzf procs` | Browse running processes and safely kill with confirmation prompt |

Global flags: `-help` / `--help`, `--plain`, `--json`, `--version`, `--juice-health`.

## Standalone Build

```powershell
$env:GOWORK = 'off'
$env:CGO_ENABLED = '0'
go build -buildvcs=false -o bin/jfzf.exe ./cmd/jfzf
./bin/jfzf.exe -help
```

## With TheSecretJuice

```powershell
juice add fzf
juice-help fzf
fz
```

Prebuilt releases: [TheSecretJuice Releases](https://github.com/mini-page/TheSecretJuice/releases) · Docs: [`docs/modules/fzf.md`](../../docs/modules/fzf.md)
