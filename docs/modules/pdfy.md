# ☣️ pdfy — Document Malware & Threat Analyzer

**Folder:** `modules/pdfy/` · **Binary:** `pdfy` · **Aliases:** `docscan` · **Category:** Security · **Version:** `2.0.0` · **Platforms:** Windows, Linux, macOS · **Default:** Enabled

A fast, zero-Python, zero-web native Go **static malware and threat analyzer** for suspicious files.

> **Safety Guarantee:** Static analysis only — PDFy **never** executes scanned files. Magic-byte detection catches disguised executables (e.g., an `MZ` binary renamed to `.pdf`).

---

## 🔍 Supported Formats

- **Documents:** PDF (including FlateDecode stream inflation with `--deep`), OOXML (`.docx`, `.docm`, `.xlsx`, `.xlsm`, `.pptx`, `.pptm`, ODF), legacy OLE2 & RTF
- **Archives:** `.zip` (including ZIP-Slip & nested inspection)
- **Scripts & Markup:** `.ps1`, `.bat`, `.vbs`, `.js`, `.hta`, `.svg`, `.html`, `.eml`
- **Binaries & Media:** PE/LNK executables and polyglot images with trailing payloads

---

## ⌨️ Commands & Flags

| Command | Usage | Summary |
| :--- | :--- | :--- |
| **scan** | `pdfy scan <file-or-dir> [flags]` | Analyze a file or directory for threats, macros, spoofing & IOCs |
| **history** | `pdfy history [--limit 25]` | Browse recent scans saved in `~/.juice/juice.db` |
| **help** | `pdfy -help` | Open unified interactive TUI help |

| Flag | Description |
| :--- | :--- |
| `--deep` | Inflate PDF FlateDecode streams and recursively inspect nested archives |
| `--recursive`, `-r` | Recurse into subdirectories when scanning a folder |
| `--json` | Output structured JSON report |
| `--plain` | Clean non-interactive text report |
| `--export md\|json\|txt` | Save report alongside the target file |
| `--max-size <mb>` | Max file size to inspect (default: `64`) |

## 🎯 Report TUI Shortcuts

| Key | Action |
| :--- | :--- |
| `1`–`4` / `Tab` | Switch Summary, Findings, IOCs, Structure tabs |
| `↑` `↓` / `j` `k` | Navigate findings or batch results |
| `f` | Cycle severity filter (`ALL` / `CRIT` / `HIGH` / `MED` / `LOW`) |
| `c` | Copy selected finding, IOC, or SHA-256 |
| `e` | Export structured Markdown report |
| `q` / `Esc` | Close report |

---

## 🚀 Usage Examples

```powershell
pdfy invoice.pdf
pdfy scan report.docx --deep
pdfy scan ./downloads -r --export md
juice scan suspicious.zip --json
```

## 🛠️ Build & Test Standalone

```powershell
cd modules/pdfy
go test ./...
go build -buildvcs=false -o bin/pdfy.exe ./cmd/pdfy
./bin/pdfy.exe -help
```

**Source:** [modules/pdfy/](https://github.com/mini-page/TheSecretJuice/tree/main/modules/pdfy) · **With Juice:** `juice add pdfy` · `juice scan <file>` · `juice-help pdfy`
