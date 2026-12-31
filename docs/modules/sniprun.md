# ⚡ sniprun (snips) — Command Snippet Runner & TUI

**Folder:** `modules/sniprun/` · **Binary:** `sniprun` · **Aliases:** `snips` · **Category:** Productivity · **Version:** `2.0.0` · **Risk:** `warning` · **Platforms:** Windows, Linux, macOS · **Default:** Enabled

Turn long, unforgettable commands into short memorable aliases ranked by **frecency**, with an interactive Bubble Tea browser and **100% offline static safety analysis** (via `pkg/juicekit/safety` — no API key required).

> Existing `~/.sniprun/snips/` YAML files and `~/.sniprun/snips.db.json` are preserved seamlessly.

---

## ⌨️ Commands

| Command | Usage | Summary |
| :--- | :--- | :--- |
| **TUI** | `snips` \| `snips tui` \| `snips search` | Interactive snippet browser with live preview, safety badges & arg prompts |
| **Quick Save** | `snips <command...> "<Alias>"` | Zoxide-style one-line alias creation |
| **Save** | `snips save <alias> <command>` | Save a named snippet into `~/.sniprun/snips.db.json` |
| **Run** | `snips run <name> [args...] [--source] [--skip-check]` | Execute saved or YAML snippet after static safety validation |
| **List** | `snips list [--category <cat>]` | List saved snips sorted by frecency |
| **Explain** | `snips explain <name>` | Inspect command, arguments, category & local safety risk |
| **Remove** | `snips remove <name> [--force]` | Delete a saved snip |
| **Export / Import** | `snips export <file.json>` \| `snips import <file.json>` | Backup or merge snippet databases |

## 🎯 TUI Shortcuts

| Key | Action |
| :--- | :--- |
| `/` | Fuzzy filter snips |
| `Tab` / `←` `→` | Switch category tabs |
| `a` | Add new snip inline |
| `d` | Delete selected snip |
| `c` | Copy command |
| `Enter` | Execute selected snip (checks safety first) |

---

## 🚀 Usage Examples

```powershell
snips winget upgrade --all "Winget-All"
snips git status -sb "gs"
snips save "Git-Sync" "git pull --rebase && git push"
snips run port-kill 3000
snips explain Git-Sync
```

## 🛠️ Build Standalone

```powershell
cd modules/sniprun
go build -buildvcs=false -o bin/sniprun.exe .
./bin/sniprun.exe -help
```

**Source:** [modules/sniprun/](https://github.com/mini-page/TheSecretJuice/tree/main/modules/sniprun) · **With Juice:** `juice add sniprun` · `juice-help sniprun`
