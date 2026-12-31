# TheSecretJuice — Portable PowerShell Steroid Plugin Suite

A fast, zero-bloat, portable plugin system for **PowerShell 7+** featuring structured TUI menus, progress-bar loading, lazy-loaded utilities, and enhanced CLI workflows around `zoxide`, `eza`, `fzf`, `bat`, `ripgrep`, and `git`.

## 🚀 The Secret Juice v3.0 (Alpha)

The next major evolution is here. We've moved from a collection of scripts to a **modular CLI Operating System**.

- **🧩 Micro-Core**: A new lightweight `juice` manager that handles everything.
- **🧠 Discovery Engine**: Intelligent suggestions for modern tools (e.g., `cat` ➜ `bat`, `grep` ➜ `ripgrep`).
- **⚡ Zero-Lag Boot**: Background Runspaces ensure your terminal opens instantly.
- **🛡️ OS Vault**: Native integration with Windows Credential Manager for biometric security.
- **🎨 Control Center**: Run `juice dashboard` to manage your ecosystem via a local web GUI.

---

## 1. Prerequisites

| Tool | Required | Purpose |
|---|---|---|
| **PowerShell 7+** (`pwsh`) | Yes | Core shell runtime |
| **Git** (`git`) | Yes | `git-enhance` & project finder (`pj`) |
| **eza** (`eza`) | Yes | Rich file listings (`lb`, `ll`, `lt`, `lbig`) |
| **zoxide** (`zoxide`) | Yes | Smart directory jumping (`zz`, `zi`, `zlt`) |
| **fzf** (`fzf`) | Yes | Fuzzy search & interactive TUI (`juice-help -Interactive`) |
| **bat** (`bat`) | Recommended | Syntax-highlighted file previews |
| **ripgrep** (`rg`) | Recommended | Fast content search (`lgrep`) |
| **Oh My Posh** (`oh-my-posh`) | Recommended | High-context prompt theme |

### Automatic Prerequisite Installer
Run the included installer to check and automatically install all missing tools (via `winget` or `scoop`):

```powershell
# Check what is installed vs missing
.\Install-Prereqs.ps1 -CheckOnly

# Auto-install all missing prerequisites
.\Install-Prereqs.ps1 -Yes
```

---

## 2. Initialization Setup

### Option A: Automatic on Shell Startup (Recommended, Zero-Bloat)
Drop `TheSecretJuice\` into `$HOME\Documents\PowerShell\Scripts\` and add one line to your `$PROFILE`:

```powershell
. "$HOME\Documents\PowerShell\Scripts\TheSecretJuice\Load-Juice.ps1"
```

By default, `Load-Juice.ps1` eagerly loads `nav`, `git`, and `fzf`, and **lazy-loads** all other plugins and utility packs on first call so shell startup stays fast.

To customize eager plugins:
```powershell
. "$HOME\Documents\PowerShell\Scripts\TheSecretJuice\Load-Juice.ps1" -Plugins @('nav', 'git', 'fzf')
```

### Option B: Manual / Portable Run (No `$PROFILE` Edit Required)
Run everything manually in any PowerShell session:

```powershell
# Load ALL steroid plugins & utilities with progress bar
. "$HOME\Documents\PowerShell\Scripts\TheSecretJuice\Run-Steroid.ps1"

# Or load only specific modules
. "$HOME\Documents\PowerShell\Scripts\TheSecretJuice\Run-Steroid.ps1" nav sys apps
```

---

## 3. Running Steroids & Exploring Commands

Once loaded, you can control everything from the terminal:

```powershell
# Load ALL plugins and utility packs with a progress bar
run steroid

# Load specific module(s) or categories
run steroid nav
run steroid sys apps net

# Show structured TUI help & module status
juice-help

# Show detailed help for a specific module
juice-help nav
juice-help apps

# Launch interactive fzf TUI picker
juice-help -Interactive
# (or: juice tui)

# Inspect live vs lazy modules and script categories
juice plugins
juice scripts
```

---

## 4. Size-Filtered Listing (`lbig`)

`lbig` supports both `+`/`-` (no quotes needed in PowerShell) and `>`/`<` (quoted in PowerShell because `>`/`<` are redirection operators), plus optional units (`B`, `KB`, `MB`, `GB`, `TB`):

```powershell
lbig            # Files >= 10 MB (default)
lbig 25         # Files >= 25 MB
lbig +10        # Files > 10 MB
lbig -10        # Files < 10 MB
lbig '>10'      # Files > 10 MB
lbig '<500KB'   # Files < 500 KB
lbig +1.5GB     # Files > 1.5 GB
```

---

## 5. Included Modules & Plugins

### Plugins (`Plugins\`)
- **`nav`** (`nav-enhance.ps1`) — `eza` views (`lb`, `ll`, `la`, `lt`, `ltt`, `lta`, `ld`, `lz`, `lm`, `lc`, `ldo`, `lf`, `lg`, `lp`, `lmedia`, `lcode`, `ldoc`, `lr`, `lbig`), `zoxide` jumps (`zz`, `zi`, `zc`, `ze`, `zn`, `z-`, `za`, `zlt`, `zx`, `pj`, `fn`, `cdg`, `lgrep`), bookmarks (`bm`, `bm-add`, `bm-list`, `bm-rm`).
- **`git`** (`git-enhance.ps1`) — Interactive git menu (`g`), status/staging (`g-status`), graph (`g-log`), conventional commits (`g-commit`), branch switcher (`g-branch`).
- **`fzf`** (`fzf-enhance.ps1`) — Fuzzy file search (`fz`), process killer, safe history recall.
- **`cipher`** (`cipher-enhance.ps1`) — EFS file/folder encryption and secure wipe (`cipher`, `cipher-help`).
- **`acllock`** (`acllock-enhance.ps1`) — Thin wrapper for [mini-page/asllock](https://github.com/mini-page/asllock.git) (`acllock`, `acllock auth enable`, `acl-help`, `Install-AclLock`).
- **`winbatched`** (`winbatched-enhance.ps1`) — Optional wrapper for [mini-page/WinBatched](https://github.com/mini-page/WinBatched.git) (`winbatched`, `winbatched apps|dev|net|sys|cleanup|registry`, `winbatched -Install`). Not loaded/cloned unless opted in.

### Core Utilities (`Core\`)
- **`man`** (`Core\Man-Pwsh.ps1`) — Formatted PowerShell help viewer.
- **`Profile`** (`Core\Profile-Management.ps1`) — Edit, reload, backup & compare `$PROFILE`.
- **`Start-JuiceDashboard`** (`Core\Juice-Dashboard.ps1`) — Token-secured local web Control Center.

> Note: Standalone Windows operational scripts (`apps`, `update`, `tools`, `net`, `sys`, `Optimize`, `Clean-Old`, `Restart-Terminal`, and `RegyMonitor`) now live in **WinBatched** and can be opted into anytime via `run steroid winbatched` or `winbatched -Install`.
