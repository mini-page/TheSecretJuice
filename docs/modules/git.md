# 🌿 git (jgit) — Interactive Git TUI

**Folder:** `modules/git/` · **Binary:** `jgit` · **Aliases:** `g` · **Category:** Dev · **Version:** `2.0.0` · **External Dep:** `git` · **Platforms:** Windows, Linux, macOS · **Default:** Enabled

Fast native Go Bubble Tea Git workspace for viewing status, staging/unstaging, previewing diffs, crafting conventional commits, switching branches, and browsing decorated graph logs.

---

## ⌨️ Commands

| Command | Usage | Summary |
| :--- | :--- | :--- |
| **TUI** | `g` \| `jgit` | Full Bubble Tea Git workspace (status, graph, branches) |
| **status** | `jgit status` | Compact colored git status |
| **log** | `jgit log` | Compact decorated graph log |
| **commit** | `jgit commit <type> <message>` | Conventional commit shortcut (`feat`, `fix`, `chore`, `docs`, `refactor`, `test`) |
| **branch** | `jgit branch` | List local branches |

---

## 🛠️ Build Standalone

```powershell
cd modules/git
go build -buildvcs=false -o bin/jgit.exe ./cmd/jgit
./bin/jgit.exe status
```

**Source:** [modules/git/](https://github.com/mini-page/TheSecretJuice/tree/main/modules/git) · **Legacy PS doc:** [git-enhance.md](git-enhance.md) · **With Juice:** `juice add git` · `juice-help git`
