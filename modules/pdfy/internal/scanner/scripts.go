package scanner

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"regexp"
	"strings"
)

type patternRule struct {
	id    string
	re    *regexp.Regexp
	sev   Severity
	cat   string
	title string
	why   string
	fix   string
}

var scriptRules = []patternRule{
	{"SCR_PIPE_EXEC", regexp.MustCompile(`(?i)(curl|wget|iwr|invoke-webrequest|downloadstring)[^\n|]{0,120}\|\s*(sh|bash|iex|invoke-expression|pwsh|powershell)`), SevCritical, "Execution", "Remote download piped straight to shell/IEX", "Classic fileless dropper pattern that runs untrusted code in memory.", "Never run or open; verify the remote URL and intent."},
	{"SCR_ENC_PS", regexp.MustCompile(`(?i)(powershell|pwsh).{0,50}\s-(enc|encodedcommand)\s+[A-Za-z0-9+/=]{16,}`), SevHigh, "Obfuscation", "Base64-encoded PowerShell invocation", "Used to hide the real command from casual inspection and antivirus.", "Decode the base64 payload offline before trusting."},
	{"SCR_IEX", regexp.MustCompile(`(?i)\b(invoke-expression|\biex\b|frombase64string)\b`), SevHigh, "Obfuscation", "Dynamic code evaluation / Base64 decoding", "Often paired with obfuscated stagers or droppers.", "Inspect the exact string passed to IEX/eval."},
	{"SCR_LOLBIN", regexp.MustCompile(`(?i)\b(mshta|certutil\s+-urlcache|rundll32|regsvr32\s+/s|bitsadmin\s+/transfer|wmic\s+process\s+call\s+create)\b`), SevHigh, "LOLBin", "Living-off-the-land binary (LOLBin) execution", "Built-in Windows utilities frequently abused to download or launch malware.", "Verify why a document or script invokes this system binary."},
	{"SCR_COM_SHELL", regexp.MustCompile(`(?i)(wscript\.shell|shell\.application|activexobject|adodb\.stream|scripting\.filesystemobject)`), SevMedium, "Execution", "COM/WScript automation object usage", "Common in malicious VBS/JS/HTA droppers to write files or spawn commands.", "Inspect surrounding code before running."},
	{"SCR_SHADOW_DEL", regexp.MustCompile(`(?i)vssadmin\s+delete\s+shadows|wbadmin\s+delete\s+catalog`), SevCritical, "Ransomware", "Shadow copy deletion command", "Strong indicator of ransomware attempting to prevent recovery.", "Isolate immediately and do NOT execute."},
	{"SCR_SVG_SCRIPT", regexp.MustCompile(`(?i)(<script\b|<foreignobject\b|javascript:|onload\s*=|onerror\s*=|data:text/html)`), SevHigh, "Active Markup", "Active script or handler inside markup/SVG", "SVG and HTML attachments can run JavaScript for phishing or XSS.", "Do not open directly in a logged-in browser session."},
}

var peSuspectAPIs = []string{
	"VirtualAlloc", "VirtualProtect", "WriteProcessMemory", "CreateRemoteThread",
	"NtUnmapViewOfSection", "SetWindowsHookEx", "URLDownloadToFile", "InternetOpen",
	"ShellExecute", "WinExec", "IsDebuggerPresent", "RegSetValueEx",
}

func scanScriptIndicators(data []byte, location string, rep *ScanReport) {
	seen := map[string]bool{}
	for _, f := range rep.Findings {
		if f.Location == location {
			seen[f.RuleID] = true
		}
	}
	for _, rl := range scriptRules {
		if seen[rl.id] {
			continue
		}
		if m := rl.re.Find(data); m != nil {
			seen[rl.id] = true
			rep.addFinding(Finding{
				RuleID:         rl.id,
				Severity:       rl.sev,
				Category:       rl.cat,
				Title:          rl.title,
				Location:       location,
				Evidence:       previewBytes(m),
				Explanation:    rl.why,
				Recommendation: rl.fix,
			})
		}
	}
}

func scanPE(data []byte, rep *ScanReport) {
	if len(data) < 0x40 || !bytes.HasPrefix(data, []byte("MZ")) {
		return
	}
	peOff := int(binary.LittleEndian.Uint32(data[0x3C:0x40]))
	if peOff > 0 && peOff+24 < len(data) && bytes.Equal(data[peOff:peOff+4], []byte("PE\x00\x00")) {
		numSections := int(binary.LittleEndian.Uint16(data[peOff+6 : peOff+8]))
		optSize := int(binary.LittleEndian.Uint16(data[peOff+20 : peOff+22]))
		secStart := peOff + 24 + optSize
		packedCount := 0
		for i := 0; i < numSections && i < 16; i++ {
			off := secStart + i*40
			if off+40 > len(data) {
				break
			}
			secName := strings.TrimRight(string(data[off:off+8]), "\x00")
			rawSize := int(binary.LittleEndian.Uint32(data[off+16 : off+20]))
			rawPtr := int(binary.LittleEndian.Uint32(data[off+20 : off+24]))
			var ent float64
			flag := ""
			if rawPtr > 0 && rawSize > 0 && rawPtr+rawSize <= len(data) {
				ent = shannonEntropy(data[rawPtr : rawPtr+rawSize])
				if ent >= 7.2 {
					flag = "PACKED"
					packedCount++
				}
			}
			rep.Structure = append(rep.Structure, StructureNode{
				Path:    "pe/" + secName,
				Kind:    "PE section",
				Size:    int64(rawSize),
				Entropy: ent,
				Flag:    flag,
			})
		}
		if packedCount > 0 {
			rep.addFinding(Finding{
				RuleID:         "PE_HIGH_ENTROPY_SECTION",
				Severity:       SevHigh,
				Category:       "Binary",
				Title:          fmt.Sprintf("%d high-entropy (likely packed/encrypted) PE section(s)", packedCount),
				Location:       "PE section table",
				Explanation:    "Entropy above 7.2 often indicates a packer, crypter, or embedded encrypted payload.",
				Recommendation: "Verify digital signature and submit hash to your threat-intel source before executing.",
			})
		}
	}

	var matchedAPIs []string
	for _, api := range peSuspectAPIs {
		if bytes.Contains(data, []byte(api)) {
			matchedAPIs = append(matchedAPIs, api)
		}
	}
	if len(matchedAPIs) >= 3 {
		rep.addFinding(Finding{
			RuleID:         "PE_SUSPECT_APIS",
			Severity:       SevMedium,
			Category:       "Binary",
			Title:          "Multiple process-injection/downloader API strings found",
			Location:       "import/strings",
			Evidence:       strings.Join(matchedAPIs, ", "),
			Explanation:    "Combination of memory-allocation, injection, hook, or network APIs warrants closer review.",
			Recommendation: "Verify publisher signature; do not run if unexpected.",
		})
	}
}

func scanImagePolyglot(data []byte, detected string, rep *ScanReport) {
	var eofIdx int = -1
	switch detected {
	case "png":
		if idx := bytes.Index(data, []byte("IEND")); idx >= 0 {
			eofIdx = idx + 8 // IEND + CRC32
		}
	case "jpeg":
		if idx := bytes.LastIndex(data, []byte{0xFF, 0xD9}); idx >= 0 {
			eofIdx = idx + 2
		}
	case "gif":
		if idx := bytes.LastIndexByte(data, 0x3B); idx >= 0 {
			eofIdx = idx + 1
		}
	}
	if eofIdx > 0 && eofIdx < len(data)-16 {
		tail := data[eofIdx:]
		rep.addFinding(Finding{
			RuleID:         "IMG_TRAILING_PAYLOAD",
			Severity:       SevMedium,
			Category:       "Polyglot",
			Title:          fmt.Sprintf("%d extra byte(s) appended after %s EOF marker", len(tail), strings.ToUpper(detected)),
			Location:       fmt.Sprintf("offset %d", eofIdx),
			Evidence:       previewBytes(tail[:min(len(tail), 64)]),
			Explanation:    "Data hidden after an image's end marker can hide scripts, archives, or payloads (polyglot technique).",
			Recommendation: "Inspect the trailing payload safely or re-encode the image before sharing.",
		})
		scanScriptIndicators(tail, "image-trailing-bytes", rep)
	}
}

func scanEML(data []byte, rep *ScanReport) {
	attachRe := regexp.MustCompile(`(?i)filename\s*=\s*"?([^"\r\n;]+)"?`)
	for _, m := range attachRe.FindAllSubmatch(data, 10) {
		fn := strings.TrimSpace(string(m[1]))
		rep.Structure = append(rep.Structure, StructureNode{Path: "attachment/" + fn, Kind: "email attachment"})
		if doubleExtRe.MatchString(fn) {
			rep.addFinding(Finding{
				RuleID:         "EML_DOUBLE_EXT_ATTACH",
				Severity:       SevCritical,
				Category:       "Phishing",
				Title:          "Email attachment uses disguised double extension",
				Location:       fn,
				Explanation:    "Classic phishing lure attempting to run malware disguised as an invoice or PDF.",
				Recommendation: "Do not download or open the attachment.",
			})
		}
	}
	scanScriptIndicators(data, "eml-body", rep)
}
