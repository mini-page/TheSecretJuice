package scanner

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
	"regexp"
	"strings"
)

type pdfRule struct {
	id    string
	token []byte
	sev   Severity
	title string
	why   string
	fix   string
}

var pdfRules = []pdfRule{
	{"PDF_LAUNCH", []byte("/Launch"), SevCritical, "PDF Launch action detected", "Can execute external OS commands or programs when opened.", "Do NOT open in standard reader; inspect or discard immediately."},
	{"PDF_JS_FULL", []byte("/JavaScript"), SevHigh, "Embedded JavaScript action", "Attackers embed JS to exploit reader vulnerabilities or drop payloads.", "Open only in a hardened sandboxed viewer with JavaScript disabled."},
	{"PDF_JS_SHORT", []byte("/JS"), SevHigh, "Abbreviated /JS script marker", "Often paired with obfuscated JavaScript payloads inside PDF objects.", "Inspect decoded object streams before trusting this document."},
	{"PDF_OPENACTION", []byte("/OpenAction"), SevMedium, "Automatic OpenAction trigger", "Runs an action automatically as soon as the PDF is opened.", "Confirm whether the trigger opens a script, URI, or external file."},
	{"PDF_AA", []byte("/AA"), SevMedium, "Additional Actions (/AA) trigger", "Triggers actions on page open/close, mouse events, or document print.", "Inspect linked objects for unexpected script or network actions."},
	{"PDF_EMBEDDED", []byte("/EmbeddedFile"), SevMedium, "Embedded file attachment", "PDFs can smuggle executables, scripts, or macro docs inside streams.", "Extract attachments in an isolated directory and scan each separately."},
	{"PDF_RICHMEDIA", []byte("/RichMedia"), SevMedium, "RichMedia/Flash embedded content", "Legacy multimedia streams have been abused for exploit delivery.", "Reject unless specifically expected from a verified sender."},
	{"PDF_XFA", []byte("/XFA"), SevMedium, "Dynamic XFA XML form", "Complex XFA forms are frequently abused in phishing/script attacks.", "Convert to flat PDF/A or open with scripts disabled."},
	{"PDF_SUBMITFORM", []byte("/SubmitForm"), SevMedium, "Form submits data externally", "May exfiltrate entered credentials or form fields to a remote URL.", "Verify the target URL before typing any sensitive data."},
	{"PDF_GOTOR", []byte("/GoToR"), SevLow, "Remote GoToR document jump", "Attempts to open another external PDF or SMB share path.", "Be cautious of NTLM leak or follow-up lure files."},
	{"PDF_JBIG2", []byte("/JBIG2Decode"), SevLow, "JBIG2 compression stream", "Historically associated with PDF reader memory-corruption exploits.", "Ensure your PDF viewer is fully patched."},
	{"PDF_URI", []byte("/URI"), SevInfo, "External URI hyperlink(s)", "Document links out to external websites or resources.", "Review extracted IOCs for suspicious or shortened domains."},
	{"PDF_ENCRYPT", []byte("/Encrypt"), SevInfo, "Encrypted/password-protected PDF", "Encryption can hide embedded payloads from static scanners.", "If unexpected, treat carefully and scan again after decrypting safely."},
}

var (
	pdfMetaRe   = regexp.MustCompile(`/(Title|Author|Creator|Producer|Subject|CreationDate|ModDate)\s*\(([^)]{0,160})\)`)
	pdfStreamRe = regexp.MustCompile(`stream\r?\n`)
)

func scanPDF(data []byte, rep *ScanReport, opts Options) []byte {
	var extraBytes []byte

	// Polyglot check: %PDF- shifted past offset 0
	if idx := bytes.Index(data[:min(len(data), 1024)], []byte("%PDF-")); idx > 0 {
		rep.addFinding(Finding{
			RuleID:         "PDF_POLYGLOT",
			Severity:       SevHigh,
			Category:       "Spoofing",
			Title:          "PDF header shifted past byte 0 (polyglot risk)",
			Location:       fmt.Sprintf("offset %d", idx),
			Evidence:       previewBytes(data[:min(len(data), idx+16)]),
			Explanation:    "Valid PDFs start with '%PDF-' at offset 0. A shifted header suggests a polyglot file (e.g., ZIP/PE/HTML + PDF).",
			Recommendation: "Treat as suspicious; verify file origin and scan with an isolated sandbox.",
		})
	}

	// Incremental updates
	eofCount := bytes.Count(data, []byte("%%EOF"))
	if eofCount > 3 {
		rep.addFinding(Finding{
			RuleID:         "PDF_MANY_UPDATES",
			Severity:       SevLow,
			Category:       "Structure",
			Title:          fmt.Sprintf("Multiple incremental updates (%d %%EOF markers)", eofCount),
			Location:       "document structure",
			Explanation:    "Excessive incremental updates are sometimes used to append malicious revisions after signing.",
			Recommendation: "Check revision history or re-verify document integrity.",
		})
	}

	// Keyword rules on raw PDF
	for _, rl := range pdfRules {
		if idx := indexTokenWordBoundary(data, rl.token); idx >= 0 {
			rep.addFinding(Finding{
				RuleID:         rl.id,
				Severity:       rl.sev,
				Category:       "PDF Structure",
				Title:          rl.title,
				Location:       fmt.Sprintf("offset %d", idx),
				Evidence:       previewSlice(data, idx, 60),
				Explanation:    rl.why,
				Recommendation: rl.fix,
			})
		}
	}

	// Metadata extraction
	metaMatches := pdfMetaRe.FindAllSubmatch(data, 12)
	if len(metaMatches) > 0 {
		if rep.Metadata == nil {
			rep.Metadata = map[string]string{}
		}
		for _, m := range metaMatches {
			k := string(m[1])
			v := strings.TrimSpace(string(m[2]))
			if v != "" {
				rep.Metadata[k] = v
			}
		}
	}

	// Count PDF objects
	objCount := bytes.Count(data, []byte(" endobj"))
	if objCount > 0 {
		rep.Structure = append(rep.Structure, StructureNode{
			Path: "pdf/objects",
			Kind: fmt.Sprintf("%d object(s), %d revision(s)", objCount, max(1, eofCount)),
			Size: int64(len(data)),
		})
	}

	// Deep scan: decompress bounded FlateDecode streams and re-scan inside!
	if opts.Deep {
		const maxStreams = 64
		const maxPerStream = 2 * 1024 * 1024
		const maxTotalDecoded = 12 * 1024 * 1024
		decompressedCount := 0
		decodedTotal := 0

		searchPos := 0
		for decompressedCount < maxStreams && decodedTotal < maxTotalDecoded {
			loc := pdfStreamRe.FindIndex(data[searchPos:])
			if loc == nil {
				break
			}
			start := searchPos + loc[1]
			endRel := bytes.Index(data[start:], []byte("endstream"))
			if endRel < 0 {
				break
			}
			rawStream := bytes.TrimRight(data[start:start+endRel], "\r\n")
			searchPos = start + endRel + len("endstream")
			if len(rawStream) < 8 || len(rawStream) > maxPerStream {
				continue
			}
			zr, err := zlib.NewReader(bytes.NewReader(rawStream))
			if err != nil {
				continue
			}
			decoded, err := io.ReadAll(io.LimitReader(zr, maxPerStream))
			_ = zr.Close()
			if err != nil && len(decoded) == 0 {
				continue
			}
			decompressedCount++
			decodedTotal += len(decoded)
			extraBytes = append(extraBytes, '\n')
			extraBytes = append(extraBytes, decoded...)

			// Check decoded stream for suspicious script/LOLBin markers
			scanScriptIndicators(decoded, fmt.Sprintf("flate-stream#%d", decompressedCount), rep)
		}
		if decompressedCount > 0 {
			rep.Structure = append(rep.Structure, StructureNode{
				Path: "pdf/flate-streams",
				Kind: fmt.Sprintf("decompressed %d stream(s)", decompressedCount),
				Size: int64(decodedTotal),
			})
		}
	}

	return extraBytes
}

func indexTokenWordBoundary(data, token []byte) int {
	offset := 0
	for {
		idx := bytes.Index(data[offset:], token)
		if idx < 0 {
			return -1
		}
		abs := offset + idx
		after := abs + len(token)
		if after >= len(data) {
			return abs
		}
		b := data[after]
		// Ensure /JS doesn't falsely match /JSON or /JavaScript doesn't match longer words
		if b == ' ' || b == '\r' || b == '\n' || b == '\t' || b == '/' || b == '<' || b == '>' || b == '[' || b == '(' || b == ')' {
			return abs
		}
		offset = abs + 1
	}
}
