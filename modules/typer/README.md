# ⚡ typer — Modern Terminal Typing TUI & Game

A gorgeous, modern, fast, and terminal-native typing game and speed test built with Go, Bubble Tea, and Lip Gloss. 

Designed to be highly visual and mimic modern desktop apps, `typer` avoids slow and vertical lists in favor of modern TUI components like **button groups**, **segmented controls**, and **tab bars**, dramatically reducing keyboard navigation friction.

---

## ✨ Features

- **Modern TUI Styling**: Styled with beautiful terminal palettes, rounded panels, glassmorphism aesthetics, and clean layouts.
- **Unified Selection Components**: Uses modern button groups and horizontal segmented controls instead of traditional vertical menus.
- **Multiple Game Modes & Durations**: Run tests for `15s`, `30s`, `60s`, or `120s`. Test typing with random common words, famous quote snippets, or paragraphs.
- **Text Source Browser**: Browse and configure text sources, including Quotes (by author), Programming fragments (Go, Python, Javascript), or Custom text.
- **Session & Period Analytics**: Detailed dashboards tracking tests completed, best WPM, average WPM, accuracy, backspace count, and specific "trouble keys" where you make the most typos. Filter stats by *Today*, *Week*, *Month*, or *All Time*.
- **Configurable Settings**: Custom settings including dark/light themes, toggle typing sounds, cursor styles (block, line, underline), toggle live WPM display, and font sizes.
- **Offline First**: All game text lists, quotes, code templates, and settings are fully self-contained and run offline.

---

## 🚀 Installation

### A. One-Line Script Installer (Recommended)

Install `typer` instantly without needing Go or manual compilation:

#### macOS & Linux (Bash/Zsh)
```bash
curl -sSfL https://raw.githubusercontent.com/mini-page/typer/main/install.sh | sh
```

#### Windows (PowerShell)
Open PowerShell and run:
```powershell
irm https://raw.githubusercontent.com/mini-page/typer/main/install.ps1 | iex
```

---

### B. Precompiled Binaries

Download the precompiled binary directly for your OS from the [Latest Release Page](https://github.com/mini-page/typer/releases/latest):
* **Windows (x64)**: `typer-windows-amd64.exe`
* **macOS (Apple Silicon)**: `typer-darwin-arm64`
* **macOS (Intel)**: `typer-darwin-amd64`
* **Linux (x64)**: `typer-linux-amd64`

*(On Linux and macOS, make it executable with `chmod +x typer` and move it to a folder in your `$PATH`.)*

---

### C. Compile from Source (Requires Go)

If you have Go installed on your system:
```bash
go install github.com/mini-page/typer@latest
```
Or manually clone and compile:
```bash
git clone https://github.com/mini-page/typer.git
cd typer
go build -o typer.exe
```

---

## ⌨️ Controls & Navigation

### 🏠 General Navigation
* `← / →` or `h / l` / `Tab`: Switch focused options / buttons / input groups.
* `↑ / ↓` or `j / k`: Navigate rows / inputs.
* `Enter`: Click button or select active option.
* `Esc`: Go back / exit current screen.

### 🎮 Active Test Controls
* `Esc`: Pause test (opens the Pause overlay).
* `Tab` or `Ctrl+R`: Restart test immediately.
* `Ctrl+N`: Skip current test and load next text.
* `Backspace`: Delete and fix incorrect typed characters.

---

## 🛠️ Technology Stack
- **Framework**: [Bubble Tea](https://github.com/charmbracelet/bubbletea) (The Elm Architecture in Go)
- **Styling**: [Lip Gloss](https://github.com/charmbracelet/lipgloss) (ANSI styles, colors, and layout builder)
- **Core Compiler**: Go 1.26+

---

## 📄 License
MIT License.
