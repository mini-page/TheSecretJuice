# search-enhance.ps1

Interactive fuzzy workflows powered by **fzf**, **bat**, **ripgrep**, and **fd**, with graceful fallbacks when any tool isn't installed yet.

## Commands

| Command | Description |
| :--- | :--- |
| `fz` | Interactive fuzzy launcher hub |
| `ff [query]` | Fuzzy file finder (`fd` + `fzf` + `bat` preview) with open/preview/copy menu |
| `fcd [path]` | Fuzzy directory jump (`fd` + `fzf` + `eza` preview) |
| `fgrep` / `rgg [text]` | Live `ripgrep` content search with `bat` highlighted line preview & VS Code jump |
| `fh` | Fuzzy PowerShell command history search (copy to clipboard or confirm to run) |
| `fp` | Safe process finder & killer (requires explicit `y` confirmation) |
| `bcat <file>` | Syntax-highlighted file viewer via `bat` (falls back to `Get-Content`) |
| `preview <path>` | Smart viewer: `glow` for `.md`, `jq` for `.json`, `eza` tree for folders, `bat` otherwise |

## Smart `cat` Override (Optional)

Run `juice-toggle cat on` to route plain `cat <file>` calls to `bat --paging=never` while passing PowerShell flags (`-Raw`, `-Encoding`, `-Tail`, `-Wait`, etc.) straight through to `Get-Content`.
