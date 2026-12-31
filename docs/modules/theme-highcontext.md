# 🎨 highContext Themes (Oh My Posh)

Two powerline-styled Oh My Posh prompts built for maximum situational awareness and hosted directly in **TheSecretJuice** so anyone can load them with a single URL (no repo clone needed).

> **Why hosted here?** Oh My Posh no longer accepts new theme PRs into its main repository (`CONTRIBUTING.md`). Instead, share custom themes in [GitHub Discussions (Themes)](https://github.com/JanDeDobbeleer/oh-my-posh/discussions?discussions_q=category%3AThemes) and Discord `#themes` using the raw links below.

## Variants & Screenshots

### 1. highContext Dark *(default)*
- **File:** `Presets/highContext-dark.omp.json` (also aliased at `Presets/highContext.omp.json`)
- **Palette:** Deep teal `#002835` · Slate `#1e3d59` · Warm sand `#776750` · Copper `#C98064` · Plum `#5C1A47`

![highContext Dark Theme](assets/images/theme-highcontext-dark.png)

### 2. highContext Neon
- **File:** `Presets/highContext-neon.omp.json`
- **Palette:** Magenta `#E637BF` · Sky `#9DBBFA` · Cream `#DBDFAC` · Copper `#C98064` · Cyan `#03F7EB` · Peach `#FF9B71` · Violet `#D291FF`

![highContext Neon Theme](assets/images/theme-highcontext-neon.png)

## One-Line Remote Install

### PowerShell (`$PROFILE`)
```powershell
# Dark (default)
oh-my-posh init pwsh --config "https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/Presets/highContext-dark.omp.json" | Invoke-Expression

# Neon
oh-my-posh init pwsh --config "https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/Presets/highContext-neon.omp.json" | Invoke-Expression
```

### Bash / Zsh
```bash
# Bash
eval "$(oh-my-posh init bash --config 'https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/Presets/highContext-dark.omp.json')"

# Zsh
eval "$(oh-my-posh init zsh --config 'https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/Presets/highContext-dark.omp.json')"
```

## Font Requirement
Install a [Nerd Font](https://www.nerdfonts.com/) (e.g. **JetBrainsMono Nerd Font** or **MesloLGM Nerd Font**) and enable it in your terminal settings.

---

**Interactive showcase & copy buttons:** [themes.html](../themes.html)
