# 🧰 winbatched — Windows Toolkit & Native Diagnostics

**Folder:** `modules/winbatched/` · **Binary:** `winbatched` · **Aliases:** `wb` · **Commands:** `winbatched`, `sys`, `net`, `tools` · **Category:** System · **Version:** `2.0.0` · **Risk:** `warning` · **Platforms:** Windows · **Default:** Enabled

Deduplicated Windows `.bat`/`.ps1` automation script launcher with live code preview and risk badges — paired with **instant native Go `sys`, `net`, and `tools` diagnostics (`<5ms`)**.

---

## ⌨️ Commands

| Command | Usage | Summary |
| :--- | :--- | :--- |
| **TUI** | `winbatched` | Browse grouped `.bat`/`.ps1` scripts with live code preview & risk badge |
| **sys** | `winbatched sys` | Instant native OS, CPU, uptime, RAM & disk meters (`<5ms`) |
| **net** | `winbatched net` | Instant native active network interfaces & IPs |
| **tools** | `winbatched tools` | Scan installed CLI/dev tools (`git`, `go`, `rustc`, `python`, `node`, `fzf`, `eza`, `zoxide`, `bat`, `rg`) |
| **list** | `winbatched list` | List all grouped `.bat`/`.ps1` scripts |

## 📂 Included Script Groups (`modules/winbatched/scripts/`)

| Folder | Scripts |
| :--- | :--- |
| `apps/` | `Get-AppsInfo.ps1`, `Update-Apps.ps1` |
| `cleanup/` | `autoFileArranger.bat`, `clear-temp.bat` |
| `dev/` | `Dev-ToolsInfo.ps1` |
| `net/` | `Net-Works.ps1` |
| `networking/` | `manage-wifi-passwords.bat`, `networkTroubleshooter.bat`, `test-internet.bat` |
| `registry/` | `run-regymonitor.bat`, `regy-config.bat`, `monitor.py`, `query.py`, `config.json`, `patterns.json` |
| `sys/` | `Clean-OldFiles.ps1`, `Restart-specs.ps1`, `Sys-Info.ps1`, `Sys-Maintanance.ps1` |
| `system/` | `show-specs.bat`, `sysinfo.bat` |
| `user-management/` | `create-user.bat` |
| `utils/` | `elevate-to-admin.bat`, `userFilesBackup.bat` |

---

## 🛠️ Build Standalone

```powershell
cd modules/winbatched
go build -buildvcs=false -o bin/winbatched.exe ./cmd/winbatched
./bin/winbatched.exe sys
```

**Source:** [modules/winbatched/](https://github.com/mini-page/TheSecretJuice/tree/main/modules/winbatched) · **With Juice:** `juice add winbatched` · `juice-help winbatched`
