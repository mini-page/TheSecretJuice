# nav-enhance.ps1

Upgrades everyday navigation with **eza** (rich icons, colors, git status & trees), **zoxide** (smart frecency jumps), **fzf** previews, project discovery, and PowerShell 5.1/7+-compatible bookmarks (`~/.nav_bookmarks.json`).

## Smart `ls` Override (Optional)

When enabled during install (or via `juice-toggle ls on`):
- `ls` and `ls <path>` run `eza --icons --group-directories-first --color=auto`.
- Passing PowerShell flags like `-Recurse`, `-Filter`, `-File`, `-Directory`, `-Force`, or `-Name` automatically delegates back to native `Get-ChildItem`.

## eza Listing Commands

| Command | Action |
| :--- | :--- |
| `lb` | Basic icon listing, directories first |
| `ll` | Long listing with human sizes |
| `la` | Long listing including hidden files |
| `lt` / `ltt` | Tree view (2 levels / 4 levels) |
| `ld` | Detailed 3-level tree sorted by extension with git info |
| `lg` | Hidden + git status, respecting `.gitignore` |
| `lz` / `lm` / `lc` | Sort by size / modified time / created time (newest/largest first) |
| `ldo` / `lf` / `lp` | Directories only / files only / octal permissions |
| `lr` / `lbig` | Top 20 most recent / largest items |
| `lmedia` / `lcode` / `ldoc` | Filter listings by media, source code, or document extensions |

## zoxide, Projects & Bookmarks

| Command | Action |
| :--- | :--- |
| `..` / `...` / `....` | Jump up 1, 2, or 3 directories and list with `lb` |
| `cdg <path>` | Change directory and run `git status -sb` |
| `zz <query>` | Jump via `zoxide` and list |
| `zi` / `zx` | Fuzzy `zoxide` picker (with `eza` preview) / action menu |
| `zc` / `ze` | Jump and open in VS Code / File Explorer |
| `zn` / `za` / `z-` | Numbered top-10 jump / add cwd / jump back |
| `pj [path]` | Fuzzy git project finder (`fd` accelerated when installed) |
| `fn <pattern>` | Fuzzy directory name search |
| `lgrep <pattern>` | List files matching text (`rg`) via `eza` |
| `lst` | Recursive file count, folder count & total size |
| `bm-add [name]` / `bm [name]` / `bm-list` / `bm-rm <name>` | Persistent bookmarks stored in `~/.nav_bookmarks.json` |
