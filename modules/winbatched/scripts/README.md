# WinBatched — Windows Batch & Registry Automation Toolkit

A standalone, grouped collection of Windows `.bat` automation scripts + a unified PowerShell CLI/TUI launcher (`winbatched`) and integrated Windows Registry auditing (`RegyMonitor`).

## Categories

| Group | Folder | Included Scripts |
|---|---|---|
| **Apps** | `apps\` | `Get-AppsInfo.ps1` (`apps`), `Update-Apps.ps1` (`update`) |
| **Dev** | `dev\` | `Dev-ToolsInfo.ps1` (`tools`) |
| **Net** | `net\` | `Net-Works.ps1` (`net`) |
| **Sys** | `sys\` | `Sys-Info.ps1` (`sys`), `Sys-Maintanance.ps1` (`Optimize`), `Clean-OldFiles.ps1` (`Clean-Old`), `Restart-specs.ps1` (`Restart-Terminal`) |
| **Cleanup** | `cleanup\` | `autoFileArranger.bat`, `clear-temp.bat` |
| **Networking** | `networking\` | `manage-wifi-passwords.bat`, `networkTroubleshooter.bat`, `test-internet.bat` |
| **System** | `system\` | `show-specs.bat`, `sysinfo.bat` |
| **Users** | `user-management\` | `create-user.bat` |
| **Utils** | `utils\` | `elevate-to-admin.bat`, `userFilesBackup.bat` |
| **Registry** | `registry\` | `run-regymonitor.bat`, `regy-config.bat` (`monitor.py`, `query.py`) |

## Quick Start (Standalone or Monorepo)

These scripts are bundled inside [**TheSecretJuice v4**](../../README.md) under `modules/winbatched/scripts/` and launched by the native Go `winbatched` binary (`../README.md`).

```powershell
git clone https://github.com/mini-page/TheSecretJuice.git
cd TheSecretJuice
.\scripts\build-all.ps1 -Modules winbatched
```

### CLI & TUI Usage

```powershell
winbatched                 # Launch interactive Bubble Tea TUI
winbatched list            # List all runnable scripts by category
winbatched sys             # Instant native OS/CPU/RAM/disk snapshot
winbatched net             # Instant native network interfaces
winbatched tools           # Scan installed CLI/dev tools
winbatched clear-temp      # Run a specific script directly (with safety check)
```

## TheSecretJuice Integration

```powershell
juice add winbatched
winbatched net
```

## Testing

```powershell
# Verify via TheSecretJuice parity suite
..\..\scripts\verify-parity.ps1
```
