# TheSecretJuice v4 — Migration & Release Verification Report

**Branch**: `feat/v4-monorepo` (branched from `v3-alpha-overhaul` at `e280268`)
**Backup**: `C:\Users\umang\Documents\Backup\TheSecretJuice-pre-v4-20261230` (includes `PowerShell-TheSecretJuice` and `Microsoft.PowerShell_profile.ps1`)
**Date**: 2026-12-30

## 1. Consolidation Summary

All tools now live as **independent standalone Go modules** under `modules/<name>/` (each with its own `go.mod`, `juice.module.json`, `cmd/<name>/`, and `-help` TUI), orchestrated by the zero-web native Bubble Tea control center `cmd/juice/` via shared `pkg/juicekit/`.

- **Legacy HTTP dashboard removed**: `Steroids/Core/Juice-Dashboard.ps1` deleted on `feat/v4-monorepo`.
- **Legacy HTTP server removed**: `mean serve` removed from `modules/mean` (strict zero-web).
- **Duplicate scripts removed**: `PowerShell/Scripts/TheSecretJuice/{Sys,Net,App,Dev}` deduplicated into `modules/winbatched/scripts/` (plus instant native Go `sys`/`net`/`tools` probes).
- **Existing user data preserved**: `~/.sniprun/`, `~/.syncmaster/`, `~/.ytdlp-settings.json`, `mean` SQLite DB, and `typer` history remain compatible.
- **Unrelated repos untouched**: `SejdaCrack`, `Cleanify`, `Expensio`, `FinX`, `FokusLauncher`, `Olauncher`, `quick-search`, and launcher forks were not modified.

## 2. Release Artifacts Built (`dist/`)

| Asset | Size (MB) | Standalone `--juice-health` |
| :--- | ---: | :--- |
| `TheSecretJuice-v4.0.0-windows-amd64.zip` | 52.63 | Full bundle (`juice.exe` + all 13 `.exe`s + `juice.ps1` + `README.md`) |
| `juice-windows-amd64.exe` | 11.99 | Control Center + TUI Dashboard + Master Help + Release downloader |
| `mean-windows-amd64.exe` | 13.10 | `ok v2.0.0` |
| `sniprun-windows-amd64.exe` | 12.51 | `ok v2.0.0` |
| `pdfy-windows-amd64.exe` | 8.54 | `ok v2.0.0` |
| `winbatched-windows-amd64.exe` | 8.19 | `ok v2.0.0` |
| `typer-windows-amd64.exe` | 8.15 | `ok v1.3.0` |
| `syncmaster-windows-amd64.exe` | 8.14 | `ok v2.0.0` |
| `jfzf-windows-amd64.exe` | 8.09 | `ok v2.0.0` |
| `acllock-windows-amd64.exe` | 8.07 | `ok v2.0.0` |
| `jgit-windows-amd64.exe` | 8.06 | `ok v2.0.0` |
| `jcipher-windows-amd64.exe` | 8.03 | `ok v2.0.0` |
| `jytdlp-windows-amd64.exe` | 8.02 | `ok v2.0.0` |
| `jprofile-windows-amd64.exe` | 8.02 | `ok v2.0.0` |
| `jnav-windows-amd64.exe` | 7.98 | `ok v2.0.0` |
| `checksums.txt` | — | SHA-256 hashes for every release asset |

## 3. Automated Test Results

- `pkg/juicekit`: **PASS** (`TestSafetyCheck`, `TestChartsRender`, `TestTelemetryRoundTrip`)
- `modules/pdfy/internal/scanner`: **PASS 6/6** (clean text, synthetic PDF actions + IOCs, spoofed `.pdf` containing `MZ`, `.docx` with macro + DDE + external rel, ZIP-Slip, PNG trailing payload)
- `modules/mean/internal/api`: **PASS** (`TestStripHTMLAndDatamusePOS`)
- `scripts/verify-parity.ps1`: **13 passed, 0 failed**
- PowerShell loader boot time: **3122.7 ms** (v3 `Load-Juice.ps1`) → **1605.8 ms** total / **438.25 ms** inner (v4 thin `shell/juice.ps1`)
- `juice enable ytdlp` / `juice disable ytdlp`: **PASS** (state + cached shim refresh)
- `juice help pdfy --plain`: **PASS**

## 4. Next Steps to Publish & Retire Individual GitHub Repos

1. **Review & commit** `feat/v4-monorepo` in `C:\Users\umang\Documents\GitHub\TheSecretJuice` (note: resolve git safe.directory ownership if committing directly from your user shell).
2. **Deploy locally** by running `.\scripts\install.ps1` and replacing the old `Load-Juice.ps1` line in `$PROFILE` with `. "C:\Users\umang\Documents\GitHub\TheSecretJuice\shell\juice.ps1"`.
3. **Publish v4.0.0 Release**: push branch, merge to `main`, and push tag `v4.0.0` (`.github/workflows/release.yml` automatically uploads all standalone EXEs, cross-platform binaries, `TheSecretJuice-v4.0.0-windows-amd64.zip`, and `checksums.txt`). Or upload the already-built `dist/*` files directly to a GitHub Release.
4. **Archive/Delete Individual GitHub Repos (only after confirming v4.0.0 Release works for you)**:
   - [ ] `mini-page/mean-cli` (migrated to `modules/mean/`)
   - [ ] `mini-page/typer` (migrated to `modules/typer/`)
   - [ ] `mini-page/sniprun` (migrated to `modules/sniprun/`)
   - [ ] `mini-page/PDFy` (rewritten natively in `modules/pdfy/`)
   - [ ] `mini-page/asllock` (ported natively to `modules/acllock/`)
   - [ ] `mini-page/SyncMaster` (ported natively to `modules/syncmaster/`)
   - [ ] `mini-page/WinBatched` (consolidated into `modules/winbatched/`)
   - *(Tip: archive each repo first on GitHub for 2–4 weeks before permanent deletion.)*

## 5. Known Notes

- Local `C:\Users\umang\go\pkg\mod` had missing/corrupted files for `golang.org/x/sys@v0.44.0`, `golang.org/x/text@v0.3.8`, and `github.com/google/uuid@v1.6.0`; builds used a clean isolated `GOMODCACHE`. If building from your normal shell hits the same error, run `go clean -modcache` once before `.\scripts\build-all.ps1`.
- First run of `mean serendipity` without network falls back seamlessly to the built-in offline seed dictionary; run `mean dict download` to populate the full public-domain Webster's 1913 SQLite dictionary for offline A–Z browsing.
