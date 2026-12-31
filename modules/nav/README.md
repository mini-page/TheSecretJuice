# jnav — Smart Navigation, Bookmarks & Size Explorer

Native Go directory bookmarks manager, Git repository finder, and size-filtered file explorer (`lbig`), paired with thin parent-shell `zoxide` jump hooks (`zz`, `zi`, `bm-cd`).

> Part of [**TheSecretJuice v4**](../../README.md) · **Platforms:** Windows, Linux, macOS · **Binary:** `jnav` · **Aliases:** `lbig`, `bm` · **Optional Deps:** `zoxide`, `eza`

## Commands

| Command | Description |
| :--- | :--- |
| `jnav` / `jnav tui` | Open the interactive navigation, bookmark & explorer TUI |
| `jnav lbig [+10MB\|-500KB] [dir]` | List files larger or smaller than a size threshold |
| `jnav bm list\|add <name> [dir]\|rm <name>\|path <name>` | Manage saved directory bookmarks (`~/.juice/bookmarks.json`) |
| `jnav projects [root]` | Discover Git repositories under a directory |
| `zz <query>` / `zi` / `bm-cd <name>` | Parent-shell `cd` hooks emitted by `shell/juice.ps1` |

Global flags: `-help` / `--help`, `--plain`, `--json`, `--version`, `--juice-health`.

## Standalone Build

```powershell
$env:GOWORK = 'off'
$env:CGO_ENABLED = '0'
go build -buildvcs=false -o bin/jnav.exe ./cmd/jnav
./bin/jnav.exe -help
```

## With TheSecretJuice

```powershell
juice add nav
juice-help nav
jnav lbig +10MB
```

Prebuilt releases: [TheSecretJuice Releases](https://github.com/mini-page/TheSecretJuice/releases) · Docs: [`docs/modules/nav.md`](../../docs/modules/nav.md)
