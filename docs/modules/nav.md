# 🧭 nav (jnav) — Smart Navigation, Bookmarks & Size Explorer

**Folder:** `modules/nav/` · **Binary:** `jnav` · **Aliases:** `lbig`, `bm` · **Shell Hooks:** `zz`, `zi`, `bm-cd` · **Category:** Productivity · **Version:** `2.0.0` · **External Deps:** `zoxide`, `eza` *(optional)* · **Platforms:** Windows, Linux, macOS · **Default:** Enabled

Native Go directory bookmark manager, Git project discoverer, and size-filtered file explorer (`lbig`) paired with thin parent-shell `zoxide` hooks (`zz`, `zi`, `bm-cd`).

> Why a thin shell hook for `zz`/`zi`/`bm-cd`? Child processes cannot change the parent shell's working directory directly, so `shell/juice.ps1` defines lightweight functions that invoke `zoxide` / `jnav`.

---

## ⌨️ Commands

| Command | Usage | Summary |
| :--- | :--- | :--- |
| **lbig** | `jnav lbig [+10MB\|-500KB] [dir]` | List files larger (`+10MB`) or smaller (`-500KB`) than threshold |
| **bm** | `jnav bm list \| add <name> [dir] \| rm <name> \| path <name>` | Manage saved bookmarks in `~/.juice/bookmarks.json` |
| **projects** | `jnav projects [root]` | Discover Git repositories under a directory |
| **zz / zi** | `zz <query>` \| `zi` | `zoxide` jump & interactive jump *(via shell hook)* |
| **bm-cd** | `bm-cd <name>` | Jump directly to a saved bookmark *(via shell hook)* |

---

## 🛠️ Build Standalone

```powershell
cd modules/nav
go build -buildvcs=false -o bin/jnav.exe ./cmd/jnav
./bin/jnav.exe lbig +10MB .
```

**Source:** [modules/nav/](https://github.com/mini-page/TheSecretJuice/tree/main/modules/nav) · **Legacy PS doc:** [nav-enhance.md](nav-enhance.md) · **With Juice:** `juice add nav` · `juice-help nav`
