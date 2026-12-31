# 🧾 profile (jprofile) — Profile Manager & Boot Benchmarker

**Folder:** `modules/profile/` · **Binary:** `jprofile` · **Category:** Core · **Version:** `2.0.0` · **Platforms:** Windows · **Default:** Enabled

Inspect, back up, view, and benchmark your PowerShell `$PROFILE` startup speed — logging boot timing samples directly into `~/.juice/juice.db` for the Control Center sparkline chart.

---

## ⌨️ Commands

| Command | Usage | Summary |
| :--- | :--- | :--- |
| **path** | `jprofile path` | Print detected PowerShell profile path |
| **backup** | `jprofile backup` | Save timestamped backup into `~/.juice/profile-backups/` |
| **bench** | `jprofile bench` | Measure shell startup latency and log into `~/.juice/juice.db` |
| **show** | `jprofile show` | Display current profile contents |

---

## 🛠️ Build Standalone

```powershell
cd modules/profile
go build -buildvcs=false -o bin/jprofile.exe ./cmd/jprofile
./bin/jprofile.exe bench
```

**Source:** [modules/profile/](https://github.com/mini-page/TheSecretJuice/tree/main/modules/profile) · **Legacy PS doc:** [master-profile.md](master-profile.md) · **With Juice:** `juice add profile` · `juice-help profile`
