# jgit (g) — Interactive Git TUI

Native Go Bubble Tea Git workspace with status, stage/unstage, diff preview, conventional commit wizard, branch switcher, and decorated graph log.

> Part of [**TheSecretJuice v4**](../../README.md) · **Platforms:** Windows, Linux, macOS · **Binary:** `jgit` · **Alias:** `g` · **External Dep:** `git`

## Commands

| Command | Description |
| :--- | :--- |
| `g` / `jgit` / `jgit tui` | Open the full Bubble Tea Git workspace (status, diff, graph, branches) |
| `jgit status` | Compact colored `git status` |
| `jgit log` | Compact decorated graph log |
| `jgit commit <type> <message>` | Conventional commit shortcut (`feat`, `fix`, `chore`, `docs`, `refactor`, `test`) |
| `jgit branch` | List local branches |

Global flags: `-help` / `--help`, `--plain`, `--json`, `--version`, `--juice-health`.

## Standalone Build

```powershell
$env:GOWORK = 'off'
$env:CGO_ENABLED = '0'
go build -buildvcs=false -o bin/jgit.exe ./cmd/jgit
./bin/jgit.exe -help
```

## With TheSecretJuice

```powershell
juice add git
juice-help git
g
```

Prebuilt releases: [TheSecretJuice Releases](https://github.com/mini-page/TheSecretJuice/releases) · Docs: [`docs/modules/git.md`](../../docs/modules/git.md)
