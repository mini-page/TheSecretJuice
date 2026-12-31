package scanner

import (
	"archive/zip"
	"bytes"
	"path/filepath"
	"strings"
)

// detectFileType inspects magic bytes (and ZIP contents for OOXML/ODF) and flags spoofing mismatches.
func detectFileType(data []byte, fileName string) (detected, category string, mismatch bool) {
	ext := strings.ToLower(filepath.Ext(fileName))

	switch {
	case len(data) >= 5 && bytes.HasPrefix(data, []byte("%PDF-")):
		detected, category = "pdf", "pdf"
	case bytes.Index(data[:min(len(data), 1024)], []byte("%PDF-")) > 0:
		detected, category = "pdf-polyglot", "pdf"
	case len(data) >= 8 && bytes.HasPrefix(data, []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}):
		switch ext {
		case ".doc", ".dot":
			detected = "doc-ole2"
		case ".xls", ".xlt":
			detected = "xls-ole2"
		case ".ppt":
			detected = "ppt-ole2"
		case ".msg":
			detected = "msg-ole2"
		case ".msi":
			detected = "msi-ole2"
		default:
			detected = "ole2"
		}
		category = "ole2"
	case len(data) >= 5 && bytes.HasPrefix(bytes.TrimSpace(data), []byte("{\\rtf")):
		detected, category = "rtf", "rtf"
	case len(data) >= 4 && bytes.HasPrefix(data, []byte{0x50, 0x4B, 0x03, 0x04}):
		detected, category = classifyZIP(data, ext)
	case len(data) >= 2 && bytes.HasPrefix(data, []byte("MZ")):
		detected, category = "pe-executable", "binary"
	case len(data) >= 4 && bytes.HasPrefix(data, []byte{0x7F, 'E', 'L', 'F'}):
		detected, category = "elf-binary", "binary"
	case len(data) >= 8 && bytes.HasPrefix(data, []byte{0x4C, 0x00, 0x00, 0x00, 0x01, 0x14, 0x02, 0x00}):
		detected, category = "lnk-shortcut", "binary"
	case len(data) >= 6 && bytes.HasPrefix(data, []byte{0x37, 0x7A, 0xBC, 0xAF, 0x27, 0x1C}):
		detected, category = "7z", "archive"
	case len(data) >= 4 && bytes.HasPrefix(data, []byte{0x52, 0x61, 0x72, 0x21}):
		detected, category = "rar", "archive"
	case len(data) >= 2 && bytes.HasPrefix(data, []byte{0x1F, 0x8B}):
		detected, category = "gzip", "archive"
	case len(data) >= 265 && bytes.Equal(data[257:262], []byte("ustar")):
		detected, category = "tar", "archive"
	case len(data) >= 8 && bytes.HasPrefix(data, []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}):
		detected, category = "png", "image"
	case len(data) >= 3 && bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF}):
		detected, category = "jpeg", "image"
	case len(data) >= 6 && (bytes.HasPrefix(data, []byte("GIF87a")) || bytes.HasPrefix(data, []byte("GIF89a"))):
		detected, category = "gif", "image"
	case len(data) >= 12 && bytes.HasPrefix(data, []byte("RIFF")) && bytes.Equal(data[8:12], []byte("WEBP")):
		detected, category = "webp", "image"
	default:
		detected, category = classifyTextByContentOrExt(data, ext)
	}

	mismatch = isExtensionMismatch(ext, detected, category)
	return
}

func classifyZIP(data []byte, ext string) (string, string) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "zip", "archive"
	}
	hasWord, hasXL, hasPPT, hasODF, hasMacro, hasManifest := false, false, false, false, false, false
	for _, f := range zr.File {
		ln := strings.ToLower(f.Name)
		if strings.HasPrefix(ln, "word/") {
			hasWord = true
		}
		if strings.HasPrefix(ln, "xl/") {
			hasXL = true
		}
		if strings.HasPrefix(ln, "ppt/") {
			hasPPT = true
		}
		if ln == "mimetype" {
			hasODF = true
		}
		if strings.HasSuffix(ln, "vbaproject.bin") {
			hasMacro = true
		}
		if ln == "meta-inf/manifest.mf" {
			hasManifest = true
		}
	}
	switch {
	case hasWord:
		if hasMacro {
			return "docm", "ooxml"
		}
		return "docx", "ooxml"
	case hasXL:
		if hasMacro {
			return "xlsm", "ooxml"
		}
		return "xlsx", "ooxml"
	case hasPPT:
		if hasMacro {
			return "pptm", "ooxml"
		}
		return "pptx", "ooxml"
	case hasODF:
		if ext == ".ods" || ext == ".odp" || ext == ".odt" {
			return strings.TrimPrefix(ext, "."), "ooxml"
		}
		return "odf", "ooxml"
	case hasManifest && (ext == ".jar" || ext == ".apk"):
		return strings.TrimPrefix(ext, "."), "archive"
	default:
		return "zip", "archive"
	}
}

func classifyTextByContentOrExt(data []byte, ext string) (string, string) {
	switch ext {
	case ".ps1", ".psm1":
		return "powershell", "script"
	case ".bat", ".cmd":
		return "batch", "script"
	case ".vbs", ".vbe":
		return "vbscript", "script"
	case ".js", ".mjs", ".jse":
		return "javascript", "script"
	case ".hta":
		return "hta", "script"
	case ".sh":
		return "shell", "script"
	case ".py":
		return "python", "script"
	case ".svg":
		return "svg", "markup"
	case ".html", ".htm":
		return "html", "markup"
	case ".xml":
		return "xml", "markup"
	case ".eml":
		return "eml", "email"
	}
	head := strings.ToLower(string(data[:min(len(data), 512)]))
	switch {
	case strings.Contains(head, "<svg"):
		return "svg", "markup"
	case strings.Contains(head, "<html") || strings.Contains(head, "<!doctype html"):
		return "html", "markup"
	case strings.Contains(head, "<?xml"):
		return "xml", "markup"
	case strings.Contains(head, "from:") && strings.Contains(head, "subject:"):
		return "eml", "email"
	}
	return "text/unknown", "text"
}

func isExtensionMismatch(ext, detected, category string) bool {
	if ext == "" {
		return false
	}
	docExts := map[string]bool{
		".pdf": true, ".doc": true, ".docx": true, ".docm": true,
		".xls": true, ".xlsx": true, ".xlsm": true, ".ppt": true,
		".pptx": true, ".pptm": true, ".odt": true, ".ods": true, ".odp": true,
		".rtf": true, ".txt": true, ".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true,
	}
	// Executable disguised as document/image = classic malware lure!
	if category == "binary" && docExts[ext] {
		return true
	}
	// PDF extension not actually PDF
	if ext == ".pdf" && category != "pdf" {
		return true
	}
	// Standard OOXML extension (.docx/.xlsx/.pptx) secretly containing VBA macros
	if (ext == ".docx" && detected == "docm") || (ext == ".xlsx" && detected == "xlsm") || (ext == ".pptx" && detected == "pptm") {
		return true
	}
	// Script disguised as image/pdf/office
	if (category == "script" || category == "markup") && (ext == ".pdf" || ext == ".png" || ext == ".jpg" || ext == ".jpeg" || ext == ".gif") {
		return true
	}
	// Image extension not actually image
	if (ext == ".png" && detected != "png") || ((ext == ".jpg" || ext == ".jpeg") && detected != "jpeg") || (ext == ".gif" && detected != "gif") {
		return true
	}
	return false
}
