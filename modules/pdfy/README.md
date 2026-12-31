# PDFy v2 — Native Go Multi-Format Malware & Threat Analyzer

Fast, zero-Python, zero-web static analyzer for PDFs, OOXML Office docs (`.docx`, `.docm`, `.xlsx`, `.xlsm`, `.pptx`, `.pptm`, ODF), legacy OLE2/RTF, archives (`.zip`), scripts (`.ps1`, `.bat`, `.vbs`, `.js`, `.hta`), markup (`.svg`, `.html`), emails (`.eml`), PE/LNK binaries, and polyglot images.

## Standalone Usage

```powershell
go build -o bin/pdfy.exe ./cmd/pdfy
./bin/pdfy.exe scan suspicious.pdf --deep
./bin/pdfy.exe ./downloads -r --export md
./bin/pdfy.exe -help
```

## With TheSecretJuice

```powershell
juice add pdfy
juice scan invoice.docx
juice-help pdfy
```
