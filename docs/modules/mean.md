# 📖 mean — Terminal Dictionary OS & Browser

**Folder:** `modules/mean/` · **Binary:** `mean` · **Aliases:** `mean-cli` · **Category:** Knowledge · **Version:** `2.0.0` · **Platforms:** Windows, Linux, macOS · **Default:** Enabled

A fast, offline-first terminal dictionary, Leitner 5-box spaced repetition system, semantic explorer, and vocabulary game suite built with Go, Bubble Tea, and pure-Go SQLite.

> **v4 Note:** Strictly native CLI/TUI — the old local HTTP server (`mean serve`) was removed in v4.

---

## 🔄 Lookup Fallback Chain

1. Local SQLite cache & offline pack
2. `dictionaryapi.dev`
3. Wiktionary REST API
4. Datamuse API
5. Built-in offline seed dictionary

---

## ⌨️ Commands

| Command | Usage | Summary |
| :--- | :--- | :--- |
| **TUI Dashboard** | `mean` | Launch the interactive Dictionary OS dashboard |
| **A–Z Browser** | `mean browse [prefix]` | Browse cached, offline, starred & history words |
| **Lookup** | `mean <word> [--json]` | Look up a definition (supports `--plain` / `--json`) |
| **Compare** | `mean compare <w1> <w2>` | Side-by-side word comparison |
| **Related / Similar / Opposite** | `mean related\|similar\|opposite <word>` | Semantic links, synonyms & antonyms |
| **Ladder** | `mean ladder <word>` | Synonym intensity staircase |
| **Origin / Usage / Examples** | `mean origin\|usage\|examples <word>` | Etymology, register guide & sentences |
| **Phrase / Idiom** | `mean phrase\|idiom <word>` | Common compound phrases and idioms |
| **Translate** | `mean translate <text> <lang>` *(or `tr`)* | Translate word or phrase |
| **Offline Pack** | `mean dict stats \| download \| import <file.json>` | Manage local offline SQLite dictionary pack |
| **Leitner SRM** | `mean learn \| review \| streak \| stats` | 5-box spaced repetition pipeline & streaks |
| **Games** | `mean game [hangman\|match\|quiz\|flashcards]` | Interactive vocabulary games |

## 🎯 TUI Shortcuts

| Key | Action |
| :--- | :--- |
| `/` | Filter / focus search box |
| `Tab` / `←` `→` | Switch tabs or focus pane |
| `s` | Star / unstar active word |
| `c` | Copy definition |
| `p` | Play pronunciation audio |
| `Esc` / `q` | Back / Quit |

---

## 🚀 Usage Examples

```powershell
mean serendipity
mean ephemeral --json
mean dict download
mean compare affect effect
mean -help
```

## 🛠️ Build Standalone

```powershell
cd modules/mean
go build -buildvcs=false -o bin/mean.exe ./cmd/mean
./bin/mean.exe -help
```

**Source:** [modules/mean/](https://github.com/mini-page/TheSecretJuice/tree/main/modules/mean) · **With Juice:** `juice add mean` · `juice-help mean`
