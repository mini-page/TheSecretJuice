package scanner

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	extRelRe     = regexp.MustCompile(`(?i)TargetMode\s*=\s*"External"[^>]*Target\s*=\s*"([^"]+)"|Target\s*=\s*"((?:https?|file|mhtml|ftp)://[^"]+)"`)
	ddeRe        = regexp.MustCompile(`(?i)(DDEAUTO|DDE\s+[a-z0-9\\/\-]+\s+"?)`)
	xxeRe        = regexp.MustCompile(`(?i)<!\s*(ENTITY|DOCTYPE\s+\w+\s+SYSTEM)`)
	hiddenShtRe  = regexp.MustCompile(`(?i)<sheet[^>]+state\s*=\s*"(hidden|veryHidden)"`)
	oleSuspRe    = regexp.MustCompile(`(?i)\b(AutoOpen|Document_Open|Workbook_Open|Auto_Open|Shell\s*\(|WScript\.Shell|CreateObject|PowerShell|cmd\.exe|URLDownloadToFile)\b`)
	rtfObjRe     = regexp.MustCompile(`(?i)\\(objdata|objautolink|objupdate|objlink|bin\d+)`)
	doubleExtRe  = regexp.MustCompile(`(?i)\.(pdf|docx?|xlsx?|pptx?|txt|png|jpe?g)\.(exe|scr|bat|cmd|ps1|vbs|js|hta|msi|lnk|com|pif)$`)
)

func scanZipContainer(data []byte, rep *ScanReport, opts Options, depth int) []byte {
	var extra []byte
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		rep.addFinding(Finding{
			RuleID:         "ZIP_CORRUPT",
			Severity:       SevLow,
			Category:       "Archive",
			Title:          "Archive/OOXML structure could not be parsed cleanly",
			Explanation:    "Corrupted or malformed ZIP headers can be used to evade scanners.",
			Recommendation: "Verify the file is complete and from a trusted source.",
		})
		return nil
	}

	const maxUnpackedTotal = 64 * 1024 * 1024
	const maxMemberBytes = 4 * 1024 * 1024
	var totalUnpacked uint64

	for i, f := range zr.File {
		if i >= 512 {
			rep.Structure = append(rep.Structure, StructureNode{Path: "...truncated", Kind: fmt.Sprintf("%d total entries", len(zr.File))})
			break
		}
		name := f.Name
		ln := strings.ToLower(name)
		flag := ""

		// Zip-slip check
		if strings.Contains(name, "..\\") || strings.Contains(name, "../") || strings.HasPrefix(name, "/") || (len(name) >= 2 && name[1] == ':') {
			flag = "ZIP-SLIP"
			rep.addFinding(Finding{
				RuleID:         "ZIP_SLIP",
				Severity:       SevCritical,
				Category:       "Archive",
				Title:          "Path traversal entry (Zip-Slip)",
				Location:       name,
				Explanation:    "Archive entry attempts to write outside the extraction folder using '../' or absolute paths.",
				Recommendation: "Do NOT extract this archive with an unpatched extractor.",
			})
		}

		// Zip-bomb ratio check
		if f.CompressedSize64 > 0 && f.UncompressedSize64 > 1024*1024 {
			ratio := float64(f.UncompressedSize64) / float64(f.CompressedSize64)
			if ratio > 100 {
				flag = "ZIP-BOMB"
				rep.addFinding(Finding{
					RuleID:         "ZIP_BOMB",
					Severity:       SevHigh,
					Category:       "Archive",
					Title:          fmt.Sprintf("Extreme compression ratio (%.0fx)", ratio),
					Location:       name,
					Explanation:    "High compression ratio suggests a decompression bomb designed to exhaust disk or RAM.",
					Recommendation: "Avoid full extraction; inspect contents with bounded limits.",
				})
			}
		}

		// Double-extension lure check
		if doubleExtRe.MatchString(filepath.Base(name)) {
			flag = "DOUBLE-EXT"
			rep.addFinding(Finding{
				RuleID:         "ARCHIVE_DOUBLE_EXT",
				Severity:       SevCritical,
				Category:       "Spoofing",
				Title:          "Executable disguised with double extension",
				Location:       name,
				Explanation:    "Double-extension filenames trick users into opening executables masquerading as documents/images.",
				Recommendation: "Do NOT extract or run this file.",
			})
		}

		// OOXML macro/object checks
		if strings.HasSuffix(ln, "vbaproject.bin") || strings.HasSuffix(ln, "vbadata.xml") {
			flag = "MACRO"
			sev := SevHigh
			if rep.DeclaredExt == ".docx" || rep.DeclaredExt == ".xlsx" || rep.DeclaredExt == ".pptx" {
				sev = SevCritical
			}
			rep.addFinding(Finding{
				RuleID:         "OFFICE_MACRO",
				Severity:       sev,
				Category:       "Macros",
				Title:          "Embedded VBA macro project detected",
				Location:       name,
				Explanation:    "Office macros can execute arbitrary code or download malware when enabled.",
				Recommendation: "Never click 'Enable Content' unless verified from a trusted internal author.",
			})
		}
		if strings.Contains(ln, "embeddings/") || strings.Contains(ln, "activex/") {
			flag = "EMBED"
			rep.addFinding(Finding{
				RuleID:         "OFFICE_EMBEDDED_OBJ",
				Severity:       SevMedium,
				Category:       "Embedded",
				Title:          "Embedded OLE object or ActiveX control",
				Location:       name,
				Explanation:    "Documents can embed executables, scripts, or ActiveX controls inside package sub-folders.",
				Recommendation: "Inspect the embedded object before opening in Office.",
			})
		}

		rep.Structure = append(rep.Structure, StructureNode{
			Path: name,
			Kind: filepath.Ext(ln),
			Size: int64(f.UncompressedSize64),
			Flag: flag,
		})

		// Inspect inner text/XML/script content safely within bounds
		if !opts.Deep || totalUnpacked >= maxUnpackedTotal {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		limit := min(uint64(maxMemberBytes), maxUnpackedTotal-totalUnpacked)
		content, _ := io.ReadAll(io.LimitReader(rc, int64(limit)))
		_ = rc.Close()
		totalUnpacked += uint64(len(content))

		if strings.HasSuffix(ln, ".rels") {
			for _, m := range extRelRe.FindAllSubmatch(content, 10) {
				target := string(m[1])
				if target == "" {
					target = string(m[2])
				}
				if target != "" {
					sev := SevMedium
					if strings.HasPrefix(strings.ToLower(target), "mhtml:") || strings.HasPrefix(strings.ToLower(target), "file://") || strings.Contains(target, "\\\\") {
						sev = SevHigh
					}
					rep.addFinding(Finding{
						RuleID:         "OFFICE_EXT_REL",
						Severity:       sev,
						Category:       "Remote Template",
						Title:          "External relationship / remote template link",
						Location:       name,
						Evidence:       truncate(target, 100),
						Explanation:    "Office files can fetch malicious remote templates or leak NTLM credentials via external relationships.",
						Recommendation: "Block remote loading and verify the referenced URL/share.",
					})
					extra = append(extra, '\n')
					extra = append(extra, []byte(target)...)
				}
			}
		}

		if strings.HasSuffix(ln, ".xml") || strings.HasSuffix(ln, ".rels") {
			if m := ddeRe.Find(content); m != nil {
				rep.addFinding(Finding{
					RuleID:         "OFFICE_DDE",
					Severity:       SevHigh,
					Category:       "Execution",
					Title:          "DDE / DDEAUTO dynamic command field",
					Location:       name,
					Evidence:       previewBytes(m),
					Explanation:    "DDE fields can trigger command execution without VBA macros.",
					Recommendation: "Keep DDE disabled and inspect the full XML field.",
				})
			}
			if m := xxeRe.Find(content); m != nil {
				rep.addFinding(Finding{
					RuleID:         "OFFICE_XXE",
					Severity:       SevHigh,
					Category:       "Injection",
					Title:          "Suspicious XML DTD / ENTITY declaration",
					Location:       name,
					Evidence:       previewBytes(m),
					Explanation:    "External XML entity declarations can read local files or trigger SSRF on vulnerable parsers.",
					Recommendation: "Reject malformed XML containing DOCTYPE/ENTITY declarations.",
				})
			}
			if strings.Contains(ln, "workbook.xml") && hiddenShtRe.Match(content) {
				rep.addFinding(Finding{
					RuleID:         "OFFICE_HIDDEN_SHEET",
					Severity:       SevLow,
					Category:       "Obfuscation",
					Title:          "Hidden or veryHidden worksheet detected",
					Location:       name,
					Explanation:    "Excel malware often hides XLM 4.0 macros or lure sheets using veryHidden state.",
					Recommendation: "Inspect hidden sheets in a safe read-only viewer.",
				})
			}
			extra = append(extra, '\n')
			extra = append(extra, content...)
		}

		if strings.HasSuffix(ln, "vbaproject.bin") {
			scanScriptIndicators(content, name, rep)
		}

		// For generic archives, recursively inspect suspicious inner scripts/executables (bounded depth).
		innerExt := strings.ToLower(filepath.Ext(name))
		if rep.TypeCategory == "archive" && depth < 1 {
			switch innerExt {
			case ".ps1", ".bat", ".cmd", ".vbs", ".js", ".hta", ".svg", ".html":
				scanScriptIndicators(content, name, rep)
				extra = append(extra, '\n')
				extra = append(extra, content...)
			case ".exe", ".dll", ".scr":
				rep.addFinding(Finding{
					RuleID:         "ARCHIVE_EXECUTABLE",
					Severity:       SevMedium,
					Category:       "Archive",
					Title:          "Executable payload inside archive",
					Location:       name,
					Explanation:    "Archive contains a native binary; verify signature and origin before running.",
					Recommendation: "Extract only in an isolated folder and scan the binary directly.",
				})
			case ".pdf":
				if bytes.HasPrefix(content, []byte("%PDF-")) {
					sub := scanPDF(content, rep, opts)
					extra = append(extra, sub...)
				}
			}
		}
	}
	return extra
}

func scanOLE2(data []byte, rep *ScanReport) {
	markers := []struct {
		tok []byte
		sev Severity
		msg string
	}{
		{[]byte("_VBA_PROJECT"), SevHigh, "Legacy VBA macro stream found inside OLE2 document"},
		{[]byte("Macros"), SevMedium, "OLE2 Macros storage marker found"},
		{[]byte("ObjectPool"), SevMedium, "Embedded OLE2 ObjectPool detected"},
		{[]byte("Equation Native"), SevHigh, "Equation Editor object (historically targeted by exploit kits)"},
	}
	for _, mk := range markers {
		if idx := bytes.Index(data, mk.tok); idx >= 0 {
			rep.addFinding(Finding{
				RuleID:         "OLE2_" + strings.ToUpper(strings.ReplaceAll(string(mk.tok), " ", "_")),
				Severity:       mk.sev,
				Category:       "Legacy Office",
				Title:          mk.msg,
				Location:       fmt.Sprintf("offset %d", idx),
				Explanation:    "Legacy binary Office formats (.doc/.xls/.ppt) frequently carry VBA macros or embedded exploits.",
				Recommendation: "Open only in Protected View or convert safely inside an isolated sandbox.",
			})
		}
	}
	if m := oleSuspRe.Find(data); m != nil {
		rep.addFinding(Finding{
			RuleID:         "OLE2_AUTO_EXEC",
			Severity:       SevHigh,
			Category:       "Macros",
			Title:          "Auto-execution or shell API keyword in OLE2 stream",
			Evidence:       previewBytes(m),
			Explanation:    "Macro auto-open hooks or shell execution APIs indicate active behavior on open.",
			Recommendation: "Do not enable macros; escalate for sandbox inspection.",
		})
	}
	scanScriptIndicators(data, "ole2-raw", rep)
}

func scanRTF(data []byte, rep *ScanReport) {
	matches := rtfObjRe.FindAll(data, 12)
	if len(matches) > 0 {
		sev := SevMedium
		joined := strings.ToLower(string(bytes.Join(matches, []byte(" "))))
		if strings.Contains(joined, "objautolink") || strings.Contains(joined, "objupdate") {
			sev = SevHigh
		}
		rep.addFinding(Finding{
			RuleID:         "RTF_EMBEDDED_OBJ",
			Severity:       sev,
			Category:       "RTF",
			Title:          "RTF embedded/auto-linked object directive",
			Evidence:       truncate(joined, 90),
			Explanation:    "RTF \\objdata and \\objautolink directives are heavily abused to embed exploits or fetch remote payloads.",
			Recommendation: "Open only as plain text; do not open in Word with auto-update enabled.",
		})
	}
	scanScriptIndicators(data, "rtf-raw", rep)
}
