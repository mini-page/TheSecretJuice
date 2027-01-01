# git-enhance.ps1

Lightweight Git shortcuts that never get in the way of normal `git` usage.

## Commands

| Command | Description |
| :--- | :--- |
| `g` | Interactive menu when run with no arguments |
| `g <args...>` | Passes arguments directly through to `git` (e.g. `g status`, `g pull`) |
| `gs` | Short branch status (`git status -sb`) |
| `ga [files]` | Multi-select `fzf` staging with `delta`/diff preview (or direct `git add`) |
| `gd [args]` | `git diff` using `delta` pager when installed |
| `gb` | Fuzzy branch checkout with `fzf` |
| `gl` | Decorated graph log in `fzf` |
| `gc-wiz` | Guided Conventional Commit wizard (`feat`, `fix`, `docs`, `refactor`, ...) |
| `gsync` | Pull and push current branch on `origin` |
| `glg` | Launch `lazygit` TUI |
