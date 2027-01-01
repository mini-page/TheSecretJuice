# Contributing to TheSecretJuice

Thank you for helping keep **TheSecretJuice** fast, clean, and focused strictly on PowerShell terminal enhancements.

## Scope

This repository intentionally contains only:
- `install.ps1` — the one-line interactive installer
- `scripts/loader.ps1` & `scripts/tools.json` — fast cached loader and tool catalog
- `scripts/enhance/*.ps1` — modular enhancement scripts
- `Presets/` — Oh My Posh themes & sanitized Windows Terminal config
- `docs/` — lightweight GitHub Pages documentation

Please do **not** add standalone applications, web servers, or compiled monorepo projects here.

## Development Rules

1. **PowerShell 5.1 & 7+ compatible** — avoid PS 7-only syntax (`??`, `?.`, ternary, `-AsHashtable`).
2. **Silent startup** — no `Write-Host` banners when dot-sourced; log only when `$global:JUICE_DEBUG -eq $true`.
3. **Zero `Invoke-Expression` on untrusted input** — pass arguments via arrays and splatting (`& $exe @args`).
4. **Preserve native CLI behavior** — don't shadow native executables like `yt-dlp`, `robocopy`, or `cipher`; opt-in wrappers like `ls`/`cat` must pass PowerShell flags through unchanged.
5. **Test before PR** — run `.\scripts\test-scripts.ps1`.
6. **Refresh offline docs** — if editing `docs/assets/data/modules.json` or `docs/modules/*.md`, run `.\scripts\build-docs-bundle.ps1`.

## Submitting Changes

1. Fork and create a topic branch.
2. Make focused changes and verify with `.\scripts\test-scripts.ps1`.
3. Open a pull request describing what was improved and its boot-time impact.
