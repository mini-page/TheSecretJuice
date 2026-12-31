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

## Quick Start (Standalone)

```powershell
git clone https://github.com/mini-page/WinBatched.git
cd WinBatched

# Optional global install (Run as Administrator)
.\install.ps1
```

### CLI & TUI Usage

```powershell
winbatched                 # Launch interactive TUI / fzf picker
winbatched list            # List all scripts by category
winbatched cleanup         # Browse & run cleanup scripts
winbatched registry        # Launch RegyMonitor / registry scripts
winbatched clear-temp      # Run a specific script directly
```

## TheSecretJuice Integration

`WinBatched` works completely standalone, and can also be opted into inside [TheSecretJuice](https://github.com/mini-page/TheSecretJuice.git):

```powershell
run steroid winbatched
winbatched net
```

## Testing

```powershell
.\test.ps1
```
