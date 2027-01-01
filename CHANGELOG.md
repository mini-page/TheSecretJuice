# Changelog

## v5.0.0 — Fast PowerShell Terminal Enhancer Split

Major architectural simplification: **TheSecretJuice** now focuses exclusively on fast, modular PowerShell terminal enhancements. All standalone Go apps were separated back out for individual repositories.

> The previous v4.0.1 Go monorepo snapshot (plus local WIP) is preserved on branch `archive/v4-monorepo` and tag `v4.0.1-monorepo-archive`.

### Added
- Root one-line interactive installer (`install.ps1`) with keyboard multi-select menus (plus fallback numbered prompts) for:
  - 21 curated modern CLI tools (`eza`, `zoxide`, `fzf`, `bat`, `ripgrep`, `fd`, `git`, `delta`, `lazygit`, `gh`, `jq`, `yq`, `glow`, `tldr`, `dust`, `btop`, `fastfetch`, `yt-dlp`, `ffmpeg`, `oh-my-posh`, `starship`)
  - PowerShell visual modules (`Terminal-Icons`, `PSReadLine`, lazy `PSFzf`, lazy `posh-git`)
  - Nerd Fonts (`CaskaydiaCove`, `JetBrainsMono`, `MesloLGM`, `FiraCode`) with optional Windows Terminal font update + backup
  - Optional prompt theme (`highContext Dark`, `highContext Neon`, `Starship`, or none)
  - Modular enhancement scripts + opt-in smart `ls -> eza` and `cat -> bat` wrappers
- Ultra-fast `scripts/loader.ps1` with SHA-256 PATH-keyed tool caching, mtime-cached CLI init (`oh-my-posh`, `zoxide`, `starship`), silent startup, `$env:PWSH_MINIMAL='1'` escape hatch, and per-script millisecond timings.
- 6 clean PowerShell 5.1 & 7+ compatible scripts under `scripts/enhance/`:
  - `profile-enhance.ps1`, `nav-enhance.ps1`, `search-enhance.ps1`, `git-enhance.ps1`, `media-enhance.ps1`, `sys-enhance.ps1`
- Automated validation suite (`scripts/test-scripts.ps1`) and PowerShell CI workflow (`.github/workflows/ci.yml`).

### Changed
- Removed `cmd/`, `pkg/`, `modules/`, `legacy/`, `shell/`, `Reports/`, `conductor/`, duplicate `Terminal/`, `go.work`, `install.sh`, `DOCBOOK.md`, `THIRD_PARTY_LICENSES.md`, `memory.md`, and Go build/release scripts.
- Sanitized hardcoded personal `backgroundImage` path from `Presets/Terminal/settings.json`.
- Fixed legacy bugs: `ConvertFrom-Json -AsHashtable` PS 5.1 crash in bookmarks, premature fzf preview expansion in `bm`, external `git.exe` `-ErrorAction`, broken `robocopy` shadowing/flags, `cipher /S:<dir>` syntax, `Invoke-Expression` injection risks, and shadowing of native `yt-dlp`/`robocopy`/`cipher`.
- Slimmed `docs/` site and refreshed `docs/assets/data/catalog-bundle.js` for enhancer-only scope.

---

## v4.0.1 & v4.0.0 *(Archived on `archive/v4-monorepo`)*
- Native Go + Bubble Tea TUI monorepo containing 13 standalone modules.
- See tag `v4.0.1-monorepo-archive` for the full v4 history and source.

## v2.0 – v3.1 *(Historical)*
- Early PowerShell scripts, Juice Core, Juice Bar, and initial `highContext` Oh My Posh themes.
