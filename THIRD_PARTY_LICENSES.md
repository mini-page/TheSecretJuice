# 📜 Third-Party Licenses & Attributions

**TheSecretJuice** itself is released under the [MIT License](LICENSE). This file documents direct third-party dependencies, consolidated sub-module licenses, and optional external tools referenced by the ecosystem.

---

## 1. Direct Go Dependencies

| Module | Version | License | Role in TheSecretJuice |
| :--- | :--- | :--- | :--- |
| [`github.com/charmbracelet/bubbletea`](https://github.com/charmbracelet/bubbletea) | `v1.3.10` | MIT | Interactive TUI framework (Elm Architecture) |
| [`github.com/charmbracelet/bubbles`](https://github.com/charmbracelet/bubbles) | `v1.0.0` | MIT | Reusable TUI input & list components |
| [`github.com/charmbracelet/lipgloss`](https://github.com/charmbracelet/lipgloss) | `v1.1.0` | MIT | Terminal color palettes, borders & layout styling |
| [`github.com/spf13/cobra`](https://github.com/spf13/cobra) | `v1.10.2` | Apache-2.0 | CLI command parsing (used in selected modules such as `mean` and `sniprun`) |
| [`modernc.org/sqlite`](https://gitlab.com/cznic/sqlite) | `v1.53.0` | BSD-3-Clause *(SQLite engine: Public Domain)* | Pure-Go CGO-free SQLite driver (`~/.juice/juice.db`, `mean`) |
| [`github.com/atotto/clipboard`](https://github.com/atotto/clipboard) | `v0.1.4` | BSD-3-Clause | Cross-platform clipboard copy helper |
| [`golang.org/x/sys`](https://cs.opensource.google/go/x/sys) | `v0.44.0` | BSD-3-Clause | Low-level OS & Windows syscalls |
| [`gopkg.in/yaml.v3`](https://github.com/go-yaml/yaml) | `v3.0.1` | MIT / Apache-2.0 | YAML parsing for snippet manifests (`sniprun`) |

Transitive dependencies are pinned in each module's `go.sum` and the workspace `go.work.sum`.

---

## 2. Included First-Party Sub-Module Licenses

| Path | License | Notes |
| :--- | :--- | :--- |
| `modules/sniprun/LICENSE` | MIT (`Copyright (c) 2023 mini-page`) | Retained from consolidated `sniprun` repo |
| `modules/winbatched/scripts/LICENSE` | MIT (`Copyright (c) 2025 mini-page`) | Retained from consolidated `WinBatched` repo |

---

## 3. Optional External Tools & Assets (Not Bundled)

Users may optionally install these separate tools under their own licenses:

- **[Oh My Posh](https://ohmyposh.dev/)** (MIT) — renders the `Presets/highContext-*.omp.json` prompt themes
- **[Nerd Fonts](https://www.nerdfonts.com/)** (SIL OFL / various) — glyphs used by Oh My Posh themes
- **[git](https://git-scm.com/)** (GPL-2.0) — invoked by `jgit` (`modules/git/`)
- **[yt-dlp](https://github.com/yt-dlp/yt-dlp)** (Unlicense) — invoked by `jytdlp` (`modules/ytdlp/`)
- **[zoxide](https://github.com/ajeetdsouza/zoxide)** (MIT) & **[eza](https://github.com/eza-community/eza)** (EUPL-1.2) — optional shell helpers used with `jnav`
- **Windows `robocopy.exe` & `cipher.exe`** — built-in Microsoft Windows OS utilities invoked by `syncmaster` and `jcipher`
- **Docs Website CDNs (optional when viewing online):** [Tailwind CSS](https://tailwindcss.com/) (MIT), [Font Awesome 6](https://fontawesome.com/) (CC BY 4.0 / SIL OFL / MIT), and [Marked.js](https://marked.js.org/) (MIT)

---

*If you spot an attribution omission, please open an issue or pull request.*
