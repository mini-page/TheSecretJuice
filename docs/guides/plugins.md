# 🧩 Plugins & Custom Module System

TheSecretJuice v4 treats **every tool as a self-contained plugin**. Built-in modules live in `modules/<name>/`, and you can also register external plugin folders anywhere on disk.

---

## 🛠️ Scaffold a New Module in One Command

```powershell
juice plugin create netcheck
juice add netcheck
juice-help netcheck
juice run netcheck
```

`juice plugin create <name>` generates:

- `modules/<name>/juice.module.json` — Manifest describing binary, commands, aliases, category, risk level, health check, and interactive TUI help
- `modules/<name>/go.mod` — Standalone Go module referencing `../../pkg/juicekit`
- `modules/<name>/cmd/<name>/main.go` — Entrypoint wired to `--juice-health`, `--version`, unified `-help` TUI, and telemetry
- `modules/<name>/README.md` — Ready-to-edit module docs

---

## 📋 Anatomy of `juice.module.json`

```json
{
  "name": "netcheck",
  "version": "0.1.0",
  "category": "Productivity",
  "description": "Custom standalone & Secret Juice module: netcheck",
  "binary": "netcheck",
  "commands": ["netcheck"],
  "aliases": [],
  "default_enabled": true,
  "build_pkg": "./cmd/netcheck",
  "health_args": ["--juice-health"],
  "help": {
    "title": "netcheck",
    "tagline": "Standalone & Secret Juice plugin module",
    "usage": "netcheck [command] [flags]",
    "commands": [],
    "global_flags": []
  }
}
```

## 🔌 Register an External Plugin Folder

```powershell
# Folder must contain a valid juice.module.json
juice add C:\path\to\my-plugin

# Later, uninstall binary (and optionally unregister with --purge)
juice remove my-plugin --purge
```

## 🗂️ Legacy PowerShell `legacy/Plugins/` Folder

The archived [`legacy/Plugins/`](https://github.com/mini-page/TheSecretJuice/tree/main/legacy/Plugins) directory holds **v3.1 PowerShell wrapper scripts** (`acllock-enhance.ps1`, `cipher-enhance.ps1`, `fzf-enhance.ps1`, `git-enhance.ps1`, `go-muscles-enhance.ps1`, `nav-enhance.ps1`, `pdfy-enhance.ps1`, `syncmaster-enhance.ps1`, `winbatched-enhance.ps1`). In v4, all of these are replaced by native compiled Go modules under `modules/<name>/`.

---

**Source:** [cmd/juice/scaffold.go](https://github.com/mini-page/TheSecretJuice/blob/main/cmd/juice/scaffold.go) · **Manifest SDK:** [pkg/juicekit/manifest/](https://github.com/mini-page/TheSecretJuice/tree/main/pkg/juicekit/manifest)
