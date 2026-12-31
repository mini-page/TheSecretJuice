# 🔍 fzf (jfzf) — Native Fuzzy Finder & Process Killer

**Folder:** `modules/fzf/` · **Binary:** `jfzf` · **Aliases:** `fz` · **Category:** Productivity · **Version:** `2.0.0` · **Risk:** `warning` · **Platforms:** Windows, Linux, macOS · **Default:** Enabled

Zero-dependency native Go fuzzy file finder and safe running-process browser/killer TUI — no external `fzf` binary required.

---

## ⌨️ Commands

| Command | Usage | Summary |
| :--- | :--- | :--- |
| **files** | `fz` \| `jfzf files [dir]` | Fuzzy-find files and copy path to clipboard |
| **procs** | `jfzf procs` | List running processes with confirmation gate before killing |

---

## 🛠️ Build Standalone

```powershell
cd modules/fzf
go build -buildvcs=false -o bin/jfzf.exe ./cmd/jfzf
./bin/jfzf.exe -help
```

**Source:** [modules/fzf/](https://github.com/mini-page/TheSecretJuice/tree/main/modules/fzf) · **Legacy PS doc:** [fzf-enhance.md](fzf-enhance.md) · **With Juice:** `juice add fzf` · `juice-help fzf`
