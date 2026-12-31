# 🤝 Contributing to TheSecretJuice v4

Thank you for considering contributing to **TheSecretJuice**! 💉✨

TheSecretJuice v4 is a **zero-web, native Go + Bubble Tea monorepo** where every tool lives as an independent standalone module under `modules/<name>/`.

---

## 🌈 Ways to Contribute

- **🧩 New Go Module / Plugin** — Scaffold a native standalone CLI/TUI tool with `juice plugin create <name>`
- **🐛 Bug Fixes** — Open an [Issue](https://github.com/mini-page/TheSecretJuice/issues) with OS, Go version (`go version`), module name, and reproduction steps
- **📚 Docs & Website** — Improve module docs in `docs/modules/<name>.md` or HTML pages in `docs/`
- **🎨 Themes & Presets** — Add Oh My Posh prompts or terminal presets in `Presets/`

---

## 🛠️ Creating a New v4 Module

```powershell
# 1. Scaffold standalone + Juice-integrated module
juice plugin create mytool

# 2. Build, install & verify TUI help
juice add mytool
juice-help mytool
juice run mytool
```

### Module Requirements

1. **Folder layout:** Lives in `modules/<name>/` with its own `go.mod`, `juice.module.json`, `cmd/<name>/main.go`, and `README.md`.
2. **Standalone build:** Must compile independently with `GOWORK=off` and `CGO_ENABLED=0`.
3. **Zero web:** Native CLI / Bubble Tea TUI only (no embedded HTTP servers).
4. **Standard flags:** Implement `--juice-health` (prints `ok v<ver>`), `--version`, and unified `-help` using `pkg/juicekit/helpui`.
5. **Docs:** Add `docs/modules/<name>.md`, register an entry in `docs/assets/data/modules.json`, and run `.\scripts\build-docs-bundle.ps1` so offline (`file://`) docs stay up to date.

---

## 📜 Community & Reference Docs

- **[DOCBOOK.md](DOCBOOK.md)** — Complete handbook
- **[CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)** — Community expectations
- **[SECURITY.md](SECURITY.md)** — Reporting vulnerabilities privately
- **[memory.md](memory.md)** — Architecture memory & non-negotiable design rules

---

## ✅ Testing Before Opening a PR

```powershell
# Run shared SDK unit tests
$env:GOWORK = 'off'
Push-Location pkg/juicekit; go test ./...; Pop-Location

# Verify all built modules & juice doctor
.\scripts\verify-parity.ps1
```

Preview documentation site changes locally:

```powershell
cd docs
python -m http.server 8000
# Open http://localhost:8000
```

> **Legacy note:** The `Core/`, `Plugins/`, and `Steroids/` directories contain legacy v2/v3 PowerShell scripts kept for reference. New feature modules should be written in Go under `modules/`.

---

## 📝 Pull Request Flow

1. Fork [mini-page/TheSecretJuice](https://github.com/mini-page/TheSecretJuice)
2. Create a feature branch (`git checkout -b feat/mytool`)
3. Commit with conventional commit messages (`feat:`, `fix:`, `docs:`, `chore:`)
4. Submit a Pull Request describing what changed and how you tested it

**Happy Building!** 🚀
