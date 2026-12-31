# 📖 mean v2 — Terminal Vocabulary OS & Learning System

A fast, offline-first dictionary, A–Z browser, Leitner spaced repetition review system, and vocabulary building suite for developers in the terminal. Built with Go, Bubble Tea, and SQLite.

> Part of [**TheSecretJuice v4**](../../README.md) · **Platforms:** Windows, Linux, macOS · **Binary:** `mean` (`mean-cli`) · **Zero Web Runtime**

![Mean TUI Dashboard](assets/tui_mockup.jpg)

---

## ✨ Features

- **TUI Navigation Dashboard & A–Z Browser**: Double-panel sidebar linking **Lookup**, **Starred lists**, **Search History**, **Daily Learning pipeline**, **Spaced Repetition reviews**, **Analytics**, and **Games**, plus `mean browse`.
- **Multi-Source Free Fallbacks**: Offline SQLite cache → `dictionaryapi.dev` → Wiktionary → Datamuse → built-in offline seed dictionary.
- **Leitner Spaced Repetition (SRM)**: Active recall queues that automatically schedule practice across **5 progressive confidence boxes**.
- **Word Intensity Ladders**: Synonyms ranked and displayed as **stair-stepping ladders** mapping semantic strength.
- **Developer Features**: Global JSON flag **`--json`** and **full stdin stream pipe** support (e.g. `echo recursion | mean --json`).
- **Predefined Domain Focuses**: Domain-specific vocabularies for **`cybersecurity`**, **`finance`**, **`medical`**, **`legal`**, and **`business`**.
- **Pronunciation Audio**: TUI voice player and background audio utility for **multi-platform native playback**.

---

## 🚀 Installation

### A. With TheSecretJuice Control Center (Recommended)
```powershell
juice add mean
juice-help mean
```

### B. One-Line Script Installer
Install `mean` directly from [TheSecretJuice Releases](https://github.com/mini-page/TheSecretJuice/releases/latest) without needing Go:

#### macOS & Linux (Bash/Zsh)
```bash
curl -sSfL https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/modules/mean/install.sh | sh
```

#### Windows (PowerShell)
```powershell
irm https://raw.githubusercontent.com/mini-page/TheSecretJuice/main/modules/mean/install.ps1 | iex
```

### C. Precompiled Binaries
Download directly from [TheSecretJuice Releases](https://github.com/mini-page/TheSecretJuice/releases/latest):
* **Windows (x64)**: `mean-windows-amd64.exe`
* **macOS (Apple Silicon)**: `mean-darwin-arm64`
* **macOS (Intel)**: `mean-darwin-amd64`
* **Linux (x64 / ARM64)**: `mean-linux-amd64`, `mean-linux-arm64`

*(On Linux and macOS, rename the downloaded asset to `mean`, make it executable with `chmod +x mean`, and move it to a directory in your `$PATH`.)*

### D. Compile from Source (Requires Go 1.26.4+)
```powershell
git clone https://github.com/mini-page/TheSecretJuice.git
cd TheSecretJuice/modules/mean
$env:GOWORK = 'off'
$env:CGO_ENABLED = '0'
go build -buildvcs=false -o bin/mean.exe ./cmd/mean
```

---

## ⌨️ Usage

### Quick Lookup & Developer Features
```bash
# Look up word definition directly
mean serendipity

# Stdin Pipe support
echo recursion | mean

# JSON formatted output
mean ephemeral --json
echo paradox | mean --json
```

### Missing Core Commands
```bash
# Related: Shows semantically connected words
mean related recursion

# Compare: Shows differences, parts of speech, and definitions of two words side-by-side
mean compare affect effect

# Similar: Shows synonyms of a word
mean similar happy

# Opposite: Shows antonyms of a word
mean opposite courage

# Pronounce: Shows IPA and plays audio pronunciation
mean pronounce ephemeral

# Translate: Translates words or phrases to a target language (supports ISO codes & names)
mean translate hello hindi
mean tr "good morning" es
```

### Knowledge Commands
```bash
# Origin: Shows etymology / origin breakdown
mean origin algorithm

# Usage: Classifies casual, formal, and academic sentences
mean usage irony

# Examples: Lists sentence examples containing the word
mean examples paradox

# Phrase: Lists common compound phrases containing the word
mean phrase break

# Idiom: Lists idioms and expressions containing the word
mean idiom cat
```

### Learning OS & Gamification
```bash
# Learn: Enqueues today's candidate words to your Leitner queue
mean learn

# Review: Starts interactive spaced repetition active recall session
mean review

# Streak: Outputs current and longest daily active learning streaks
mean streak

# Stats: Displays comprehensive database and learning analytics
mean stats

# Ladder: Synonym intensity staircases
mean ladder happy

# Domain: Lists specialized domain vocab lists
mean domain cybersecurity
```

### Offline Dictionary Browser & SQLite Store
```bash
# Launch dedicated A-Z offline dictionary browser
mean browse
mean browse serendipity

# Check offline dictionary stats or download full Webster's 1913 SQLite dictionary
mean dict stats
mean dict download
mean dict import path/to/dict.json
```

> **Note:** The legacy `mean serve` local HTTP server was removed in v4 in favor of the strict zero-web CLI/TUI architecture. Use `echo <word> | mean --json` for scriptable programmatic access.

---

## 🖥️ Interactive Dashboard (TUI)
Simply run the command with no arguments:
```bash
mean
```

### TUI Keyboard Navigation
- **Focus Menu (Left column active)**:
  - `↑ / ↓` or `k / j`: Navigate menu options
  - `Enter` or `→` or `l`: Focus right panel content
- **Focus Panel (Right column active)**:
  - `Esc` or `←` or `h`: Defocus panel and return to sidebar menu
  - **In Search tab**:
    - `/`: Focus search input box
    - `Tab`: Toggle focus between search box and definition viewport (for scrolling)
    - `s`: Star / Unstar active word
    - `c`: Copy definition text to clipboard
    - `p`: Play pronunciation audio
  - **In Starred & History tabs**:
    - `↑ / ↓` or `k / j`: Scroll list of words
    - `Enter`: Open selected word definition
    - `s`: Unstar selected word
  - **In Daily Learn tab**:
    - `L`: Enqueue 3 new daily words to Leitner system
  - **In Review tab**:
    - `Enter`: Reveal word definition
    - `y` / `n`: Mark card as correct / incorrect
  - **In Games tab**:
    - `↑ / ↓`: Move cursor
    - `Enter`: Select game (Hangman, Matcher, Quiz, Flashcards)

---

## 🛠️ Stack & Architecture

- **Go 1.26+**
- **Bubble Tea + Lip Gloss**: Terminal UI framework and design styling
- **Cobra**: Command line interface framework
- **Pure Go SQLite (`modernc.org/sqlite`)**: Zero-dependency SQLite driver (allows seamless cross-compilation without CGO/gcc)

---

## 📄 License
MIT License. Open source and free to use.
