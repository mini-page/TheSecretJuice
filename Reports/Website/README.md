# 🌐 TheSecretJuice Documentation Website (`docs/`)

Official documentation site for **TheSecretJuice v4** — works both on **GitHub Pages** (`https://mini-page.github.io/TheSecretJuice/`) **and** when opened directly from disk (`file://`) thanks to the generated offline bundle `assets/data/catalog-bundle.js`.

---

## 📁 Structure

```text
docs/
├── index.html                  # Homepage & Muscle Rack (in-repo modules/ links)
├── modules.html                # Searchable v4 catalog browser (Modules, Guides, Legacy Packs)
├── module.html                 # Dynamic Markdown doc viewer (with metadata bar & sanitization)
├── docbook.html                # Official complete Docbook (searchable TOC, printable)
├── themes.html                 # highContext Dark & Neon Oh My Posh showcase
├── presets.html                # Presets, Terminal settings & Juice TUI palettes
├── structure.html              # Monorepo tree, pkg/juicekit SDK, plugins & data paths
├── installation.html           # All 4 install paths & thin shell hook setup
├── contribute.html             # v4 Go module & docs contribution guide
├── changelog.html              # Release timeline (v2.0 → v4.0.0)
├── 404.html                    # Branded 404 page with working offline quick-search
├── sitemap.xml                 # Search-engine sitemap
├── robots.txt                  # Crawler directives
├── .htaccess                   # Optional Apache security headers (not used by GitHub Pages)
├── modules/                    # 14 v4 module Markdown docs + 9 legacy *-enhance.md docs
├── guides/                     # presets.md, plugins.md, structure.md
├── packs/                      # 6 legacy v2/v3 PowerShell pack docs
└── assets/
    ├── css/                    # main.css, components.css, scrollbar.css
    ├── js/                     # app.js, security.js
    ├── data/
    │   ├── modules.json        # Canonical JSON catalog (24 entries)
    │   └── catalog-bundle.js   # Generated offline JS bundle (for file:// support)
    └── images/                 # theme-highcontext-dark.png, theme-highcontext-neon.png
```

---

## 🔄 Updating Docs & Rebuilding the Offline Bundle

1. Edit or add a Markdown file under `docs/modules/`, `docs/guides/`, or `docs/packs/`.
2. Update `docs/assets/data/modules.json` if adding or renaming an entry.
3. Run the bundle script from the repository root:

```powershell
.\scripts\build-docs-bundle.ps1
```

That regenerates `docs/assets/data/catalog-bundle.js` so double-clicking `docs/index.html`, `docs/modules.html`, or `docs/module.html` works completely offline with zero `Failed to fetch` errors.

## 🛠️ Local HTTP Preview (Optional)

```powershell
cd docs
python -m http.server 8000
# Visit http://localhost:8000
```

## 🚀 Deployment

Served zero-config by **GitHub Pages** from `main` → `/docs`.

---

*Last updated: 2026-12-31*
