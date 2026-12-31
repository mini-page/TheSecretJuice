# 🎨 Presets, Themes & Terminal Configs

Everything under [`Presets/`](https://github.com/mini-page/TheSecretJuice/tree/main/Presets) and [`Terminal/`](https://github.com/mini-page/TheSecretJuice/tree/main/Terminal) gives your terminal a clean, high-context look with zero repo cloning required.

---

## 📦 What's Included

| File | Type | Purpose |
| :--- | :--- | :--- |
| `Presets/highContext-dark.omp.json` | Oh My Posh Theme | Default dark powerline prompt (deep teal, slate, sand, copper, plum) |
| `Presets/highContext-neon.omp.json` | Oh My Posh Theme | Vibrant neon powerline prompt (magenta, sky, cream, cyan, peach, violet) |
| `Presets/highContext.omp.json` | Oh My Posh Theme | Default alias config |
| `Presets/Terminal/settings.json` | Windows Terminal | Terminal appearance/keybinding preset (also mirrored at `Terminal/settings.json`) |
| `Presets/Microsoft.PowerShell_profile.ps1` | PowerShell Template | Legacy v3.1 Master Profile template *(for v4, prefer `shell/juice.ps1`)* |
| `powershell.config.json` | PowerShell Config | Execution policy preset (`RemoteSigned`) |

---

## 🚀 One-Line Oh My Posh Theme Install

> Requires a [Nerd Font](https://www.nerdfonts.com/) (e.g., **JetBrainsMono Nerd Font** or **MesloLGM Nerd Font**).

### PowerShell (`$PROFILE`)
```powershell
# highContext Dark (default)
oh-my-posh init pwsh --config "https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/Presets/highContext-dark.omp.json" | Invoke-Expression

# highContext Neon
oh-my-posh init pwsh --config "https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/Presets/highContext-neon.omp.json" | Invoke-Expression
```

### Bash / Zsh
```bash
# Bash
eval "$(oh-my-posh init bash --config 'https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/Presets/highContext-dark.omp.json')"

# Zsh
eval "$(oh-my-posh init zsh --config 'https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/Presets/highContext-dark.omp.json')"
```

## 🎛️ Juice v4 Built-in TUI Themes

Inside the native Go Control Center & modules, switch color palettes anytime:

```powershell
juice theme juice        # Default pink/cyan Juice palette
juice theme nord         # Cool Nord palette
juice theme catppuccin   # Catppuccin palette
```

---

**Interactive theme showcase:** [themes.html](../themes.html) · **Presets page:** [presets.html](../presets.html)
