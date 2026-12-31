# ⌨️ typer — Modern Terminal Typing Speed TUI

**Folder:** `modules/typer/` · **Binary:** `typer` · **Category:** Productivity · **Version:** `1.3.0` · **Platforms:** Windows, Linux, macOS · **Default:** Enabled

A fast, offline-first terminal typing game and speed test built with Go, Bubble Tea, and Lip Gloss — featuring button groups, segmented controls, themes, quotes/code packs, and trouble-key analytics.

---

## ✨ Highlights

- **Modern TUI Controls** — Button groups, segmented controls & tab bars instead of clunky vertical lists.
- **Game Modes & Durations** — Practice `15s`, `30s`, `60s`, or `120s` with words, quotes, or programming snippets.
- **Analytics** — Track WPM, accuracy, backspace count, streaks, and specific **trouble keys** across Today / Week / Month / All Time.
- **100% Offline** — All quotes, word lists, code fragments, and history are self-contained locally.

---

## ⌨️ Commands & Flags

| Command / Flag | Description |
| :--- | :--- |
| `typer` | Launch the interactive typing dashboard & tests |
| `typer -help` / `juice-help typer` | Open unified interactive TUI help |
| `--plain` | Plain text output |
| `--json` | JSON output |
| `--version` | Print version |

## 🎯 Keyboard Shortcuts

| Key | Action |
| :--- | :--- |
| `←` `→` / `h` `l` / `Tab` | Switch controls, buttons & tabs |
| `↑` `↓` / `j` `k` | Navigate rows |
| `Enter` | Select / Start test |
| `Esc` | Pause test / Go back |
| `Ctrl+R` | Restart active test |
| `Ctrl+N` | Skip to next text |

---

## 🛠️ Build Standalone

```powershell
cd modules/typer
go build -buildvcs=false -o bin/typer.exe .
./bin/typer.exe -help
```

**Source:** [modules/typer/](https://github.com/mini-page/TheSecretJuice/tree/main/modules/typer) · **With Juice:** `juice add typer` · `juice-help typer`
