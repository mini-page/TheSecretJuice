# Security Policy

## Reporting a Vulnerability

Please report security issues privately through GitHub Security Advisories or by opening a minimal issue without posting secrets or sensitive local paths.

## Security Principles in v5

- **Official package managers only:** CLI tools are installed via `winget`, `scoop`, or `choco`; PowerShell modules come from `PSGallery` (`-Scope CurrentUser`).
- **No silent destructive ops:** `robo-mirror` previews changes (`/L`) and requires typing `DELETE`; `cipher-wipe` requires typing `yes`; `fp` confirms before terminating processes; `clean-temp` confirms before deleting files.
- **No arbitrary command injection:** Enhancement wrappers invoke native binaries with argument arrays (`& $exe @cmdArgs`) instead of string-interpolated `Invoke-Expression`.
- **Backup before editing config:** Modifying `$PROFILE` or Windows Terminal `settings.json` saves a timestamped backup inside `~/.thesecretjuice/backups/`.
- **Review before running remote scripts:** You can always inspect [`install.ps1`](install.ps1) directly before piping it into `iex`, or clone the repo and run `.\install.ps1` locally.
- **No secrets or personal paths:** Never commit API keys, tokens, or personal user directories.
