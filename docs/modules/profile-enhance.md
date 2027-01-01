# profile-enhance.ps1

Core enhancer loaded first by `scripts/loader.ps1`. Provides fast caching helpers, lazy module loading, smart `PSReadLine` defaults, `$PROFILE` maintenance, and the `juice*` management commands.

## Commands

| Command | Description |
| :--- | :--- |
| `juice` / `juice-help [module]` | Show loaded enhancement scripts and available help commands |
| `juice-doctor` | Audit all 21 catalog CLI tools, PowerShell modules, icons, prompt & active toggles |
| `juice-stats` | Display per-script and total boot timings in milliseconds |
| `juice-add <tool...>` | Install missing tools from `tools.json` (`recommended`, `all`, or specific IDs) |
| `juice-toggle <id> [on\|off]` | Enable/disable any script (`nav`/`search`/`git`/`media`/`sys`) or `ls`/`cat`/`icons` |
| `juice-update` | Pull the latest enhancer scripts & themes from GitHub without touching `config.json` |
| `juice-uninstall [-RemoveFiles]` | Remove the `$PROFILE` marker block (creates a backup first) |
| `profile <Action>` | `Reload`, `Edit`, `Backup`, `Compare`, `List`, `Stats`, or `ClearCache` |
| `Profile-Stats` | Return boot time, active toggles & cache size as a PowerShell object |
| `Clear-ProfileCache` | Delete cached tool paths and CLI init scripts so they regenerate |
| `Update-PwshModules` | Update installed PowerShell modules via PSResourceGet or PowerShellGet |

## Performance Design

- **PATH-hashed tool cache** (`~/.thesecretjuice/cache/tools-cache.ps1`) avoids repeated `Get-Command` calls on every terminal launch.
- **File-mtime init caching** (`oh-my-posh`, `zoxide`, `starship`) skips spawning subprocesses on warm boots.
- **Lazy module loading** defers optional `PSFzf` and `posh-git` imports until first command invocation.
- **Minimal mode:** Run `$env:PWSH_MINIMAL = '1'; pwsh` to bypass the enhancer completely.
