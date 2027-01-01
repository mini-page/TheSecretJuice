# Support

## Quick Diagnostics

Run these inside PowerShell:

```powershell
juice-doctor     # Check installed CLI tools, PS modules, icons, prompt & toggles
juice-stats      # Show per-script load timings in milliseconds
profile List     # Inspect active $PROFILE paths
```

## Common Fixes

- **Icons show as boxes (`□`):** Install a Nerd Font (via `install.ps1` or [nerdfonts.com](https://www.nerdfonts.com/font-downloads)) and select it in Windows Terminal (`Settings -> Defaults -> Appearance -> Font face`).
- **Script execution blocked:** Run `Set-ExecutionPolicy RemoteSigned -Scope CurrentUser`.
- **New tool not found after installing:** Restart your terminal so User `PATH` refreshes, then run `profile ClearCache`.
- **Want a clean shell to troubleshoot:** `$env:PWSH_MINIMAL = '1'; pwsh`.
- **Remove cleanly:** `juice-uninstall -RemoveFiles`.

## Bugs & Feature Requests

Open an issue on [GitHub Issues](https://github.com/mini-page/TheSecretJuice/issues) with your PowerShell version (`$PSVersionTable.PSVersion`) and output of `juice-doctor`.
