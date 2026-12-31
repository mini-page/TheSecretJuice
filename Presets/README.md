# highContext — Oh My Posh Themes

Two high-context, powerline-styled Oh My Posh prompts hosted directly in **TheSecretJuice** for one-line community installation (no clone required).

> Note: Oh My Posh no longer accepts new theme PRs in the main repository, so these themes are hosted here and ready to share in [GitHub Discussions (Themes)](https://github.com/JanDeDobbeleer/oh-my-posh/discussions?discussions_q=category%3AThemes) and Discord `#themes`.

## Variants & Screenshots

| Variant | File | Palette | Screenshot |
| :--- | :--- | :--- | :--- |
| **highContext Dark** *(default)* | `highContext-dark.omp.json` | Deep teal, slate blue, warm sand, copper, plum | ![highContext Dark Preview](../docs/assets/images/theme-highcontext-dark.png) |
| **highContext Neon** | `highContext-neon.omp.json` | Magenta, sky blue, cream, bright cyan, peach, violet | ![highContext Neon Preview](../docs/assets/images/theme-highcontext-neon.png) |

## Requirement: Nerd Font

Install any [Nerd Font](https://www.nerdfonts.com/) (recommended: **JetBrainsMono Nerd Font** or **MesloLGM Nerd Font**) and select it in your terminal settings.

## One-Line Remote Install (No Clone Needed)

### PowerShell (`$PROFILE`)
```powershell
# highContext Dark (default)
oh-my-posh init pwsh --config "https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/Presets/highContext-dark.omp.json" | Invoke-Expression

# highContext Neon
oh-my-posh init pwsh --config "https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/Presets/highContext-neon.omp.json" | Invoke-Expression
```

### Bash (`~/.bashrc`)
```bash
eval "$(oh-my-posh init bash --config 'https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/Presets/highContext-dark.omp.json')"
```

### Zsh (`~/.zshrc`)
```zsh
eval "$(oh-my-posh init zsh --config 'https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/Presets/highContext-dark.omp.json')"
```

## Load Locally to Capture Screenshots

```powershell
# Load Dark in the current session only (does not edit $PROFILE)
oh-my-posh init pwsh --config "C:\Users\umang\Documents\GitHub\TheSecretJuice\Presets\highContext-dark.omp.json" | Invoke-Expression

# Switch to Neon in the current session only
oh-my-posh init pwsh --config "C:\Users\umang\Documents\GitHub\TheSecretJuice\Presets\highContext-neon.omp.json" | Invoke-Expression
```

## Ready-to-Post Template (Oh My Posh GitHub Discussions / Discord)

```markdown
### highContext (Dark & Neon) — Two-Line Powerline Context Prompt

**Repo / Raw URLs:**
- Dark: `https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/Presets/highContext-dark.omp.json`
- Neon: `https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/Presets/highContext-neon.omp.json`
- Showcase page: https://mini-page.github.io/TheSecretJuice/themes.html

**Segments:** OS/Host · Shell · Full Path · Git (branch, upstream, stash) · Node/Pkg manager · Date/Time · Battery · Execution time · Status · Bold prompt line.

**Font:** Requires a Nerd Font (tested with JetBrainsMono Nerd Font / MesloLGM Nerd Font).

**Quick Try (PowerShell):**
`oh-my-posh init pwsh --config "https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/Presets/highContext-dark.omp.json" | Invoke-Expression`

*(Attach both screenshots here!)*
```
