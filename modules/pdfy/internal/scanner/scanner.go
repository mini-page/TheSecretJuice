package scanner

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

var (
	urlRe    = regexp.MustCompile("https?://[^\\s<>\"')\\]\\\\`]{4,180}")
	ipRe     = regexp.MustCompile(`\b(?:(?:25[0-5]|2[0-4]\d|[01]?\d\d?)\.){3}(?:25[0-5]|2[0-4]\d|[01]?\d\d?)\b`)
	emailRe  = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,12}`)
	lolbinRe = regexp.MustCompile(`(?i)\b(certutil|mshta|rundll32|regsvr32|bitsadmin|powershell|pwsh|wscript|cscript|cmd\.exe|wmic)\b`)
	pathRe   = regexp.MustCompile(`(?i)(?:[a-z]:\\(?:windows|users|programdata|temp|appdata)\\[^\s"'<>|]{3,90})`)
)

func (r *ScanReport) addFinding(f Finding) {
	r.Findings = append(r.Findings, f)
}

// ScanFile analyzes a single file statically (never executes it).
func ScanFile(path string, opts Options) ScanReport {
	t0 := time.Now()
	if opts.MaxBytes <= 0 {
		opts.MaxBytes = 64 * 1024 * 1024
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	rep := ScanReport{
		FilePath:    abs,
		FileName:    filepath.Base(abs),
		DeclaredExt: strings.ToLower(filepath.Ext(abs)),
		Deep:        opts.Deep,
		ScannedAt:   time.Now(),
	}

	info, err := os.Stat(abs)
	if err != nil {
		rep.Error = err.Error()
		rep.Verdict = "ERROR"
		return rep
	}
	rep.FileSize = info.Size()
	if info.Size() > opts.MaxBytes {
		rep.Error = fmt.Sprintf("file size (%d bytes) exceeds max limit (%d bytes)", info.Size(), opts.MaxBytes)
		rep.Verdict = "ERROR"
		return rep
	}

	data, err := os.ReadFile(abs)
	if err != nil {
		rep.Error = err.Error()
		rep.Verdict = "ERROR"
		return rep
	}

	return ScanBytes(data, abs, opts, t0)
}

// ScanBytes analyzes raw file content in memory (great for tests and nested streams).
func ScanBytes(data []byte, filePath string, opts Options, started time.Time) ScanReport {
	if started.IsZero() {
		started = time.Now()
	}
	name := filepath.Base(filePath)
	rep := ScanReport{
		FilePath:    filePath,
		FileName:    name,
		FileSize:    int64(len(data)),
		DeclaredExt: strings.ToLower(filepath.Ext(name)),
		Deep:        opts.Deep,
		ScannedAt:   time.Now(),
	}

	// Hashes
	md5Sum := md5.Sum(data)
	sha1Sum := sha1.Sum(data)
	sha256Sum := sha256.Sum256(data)
	rep.Hashes = FileHashes{
		MD5:    hex.EncodeToString(md5Sum[:]),
		SHA1:   hex.EncodeToString(sha1Sum[:]),
		SHA256: hex.EncodeToString(sha256Sum[:]),
	}

	// Entropy
	rep.Entropy = shannonEntropy(data)
	if rep.Entropy >= 7.5 && len(data) > 4096 {
		rep.addFinding(Finding{
			RuleID:         "HIGH_ENTROPY",
			Severity:       SevLow,
			Category:       "Obfuscation",
			Title:          fmt.Sprintf("High overall Shannon entropy (%.2f / 8.0)", rep.Entropy),
			Location:       "entire file",
			Explanation:    "High entropy is normal for compressed archives/images, but suspicious in scripts or plain documents (may indicate encryption/packing).",
			Recommendation: "Verify whether compression or encryption is expected for this file type.",
		})
	}

	// Magic-byte detection + extension spoofing check
	detected, category, mismatch := detectFileType(data, name)
	rep.DetectedType = detected
	rep.TypeCategory = category
	rep.TypeMismatch = mismatch

	if doubleExtRe.MatchString(name) {
		rep.addFinding(Finding{
			RuleID:         "FILE_DOUBLE_EXT",
			Severity:       SevCritical,
			Category:       "Spoofing",
			Title:          "Filename uses deceptive double extension",
			Location:       name,
			Explanation:    "Double-extension filenames trick users into launching executables disguised as documents.",
			Recommendation: "Do NOT open or run this file.",
		})
	}
	if mismatch {
		sev := SevHigh
		if category == "binary" {
			sev = SevCritical
		}
		rep.addFinding(Finding{
			RuleID:         "FILE_TYPE_MISMATCH",
			Severity:       sev,
			Category:       "Spoofing",
			Title:          fmt.Sprintf("Extension mismatch: declared %q but magic bytes match %q", rep.DeclaredExt, detected),
			Location:       "file header",
			Evidence:       previewBytes(data[:min(len(data), 16)]),
			Explanation:    "Disguising a file's real format (especially executable or macro-bearing content under a benign extension) is a common delivery tactic.",
			Recommendation: "Treat as untrusted until verified in an isolated environment.",
		})
	}

	// Format-specific deep analysis
	iocCorpus := data
	switch category {
	case "pdf":
		extra := scanPDF(data, &rep, opts)
		if len(extra) > 0 {
			iocCorpus = append(append([]byte{}, data...), extra...)
		}
	case "ooxml", "archive":
		if detected == "docx" || detected == "docm" || detected == "xlsx" || detected == "xlsm" || detected == "pptx" || detected == "pptm" || detected == "odt" || detected == "ods" || detected == "odp" || detected == "odf" || detected == "zip" || detected == "jar" || detected == "apk" {
			extra := scanZipContainer(data, &rep, opts, 0)
			if len(extra) > 0 {
				iocCorpus = append(append([]byte{}, data...), extra...)
			}
		} else {
			scanScriptIndicators(data, "archive-raw", &rep)
		}
	case "ole2":
		scanOLE2(data, &rep)
	case "rtf":
		scanRTF(data, &rep)
	case "script", "markup":
		scanScriptIndicators(data, detected, &rep)
	case "email":
		scanEML(data, &rep)
	case "binary":
		if detected == "pe-executable" {
			scanPE(data, &rep)
		} else {
			scanScriptIndicators(data, detected, &rep)
		}
	case "image":
		scanImagePolyglot(data, detected, &rep)
	default:
		scanScriptIndicators(data, "text", &rep)
	}

	// Extract IOCs across raw + decoded content
	rep.IOCs = extractIOCs(iocCorpus)

	// Sort findings highest severity first
	sort.Slice(rep.Findings, func(i, j int) bool {
		return severityRank(rep.Findings[i].Severity) > severityRank(rep.Findings[j].Severity)
	})

	// Score & verdict
	score := 0
	for _, f := range rep.Findings {
		score += severityPoints(f.Severity)
	}
	if len(rep.Findings) > 0 || category != "text" {
		if len(rep.IOCs.URLs) > 0 {
			score += min(10, len(rep.IOCs.URLs)*3)
		}
		if len(rep.IOCs.IPs) > 0 {
			score += min(10, len(rep.IOCs.IPs)*4)
		}
	}
	if score > 100 {
		score = 100
	}
	rep.Score = score

	switch {
	case score >= 75:
		rep.Verdict = "MALICIOUS"
		rep.Confidence = "high"
	case score >= 50:
		rep.Verdict = "HIGH RISK"
		rep.Confidence = "high"
	case score >= 25:
		rep.Verdict = "SUSPICIOUS"
		rep.Confidence = "medium"
	case score >= 8:
		rep.Verdict = "LOW RISK"
		rep.Confidence = "medium"
	default:
		rep.Verdict = "CLEAN"
		rep.Confidence = "high"
	}

	rep.DurationMs = float64(time.Since(started).Microseconds()) / 1000.0
	return rep
}

// ScanDir scans every file in a directory (optionally recursive).
func ScanDir(dir string, opts Options) BatchReport {
	t0 := time.Now()
	batch := BatchReport{TargetDir: dir}

	walkFn := func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			batch.Errors++
			return nil
		}
		if d.IsDir() {
			if path != dir && !opts.Recursive {
				return filepath.SkipDir
			}
			return nil
		}
		rep := ScanFile(path, opts)
		batch.TotalFiles++
		if rep.Error != "" {
			batch.Errors++
		} else {
			switch rep.Verdict {
			case "MALICIOUS":
				batch.Malicious++
			case "HIGH RISK":
				batch.HighRisk++
			case "SUSPICIOUS":
				batch.Suspicious++
			case "LOW RISK":
				batch.LowRisk++
			default:
				batch.Clean++
			}
		}
		batch.Reports = append(batch.Reports, rep)
		return nil
	}
	_ = filepath.WalkDir(dir, walkFn)

	sort.Slice(batch.Reports, func(i, j int) bool {
		return batch.Reports[i].Score > batch.Reports[j].Score
	})
	batch.DurationMs = float64(time.Since(t0).Microseconds()) / 1000.0
	return batch
}

func extractIOCs(data []byte) IOCSet {
	limit := min(len(data), 4*1024*1024)
	slice := data[:limit]
	iocs := IOCSet{}

	urlSeen, domSeen, ipSeen, emSeen, lolSeen, pathSeen := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, m := range urlRe.FindAll(slice, 60) {
		u := strings.ReplaceAll(string(m), "&amp;", "&")
		u = strings.TrimRight(u, ".,;:)`'")
		if !urlSeen[u] {
			urlSeen[u] = true
			iocs.URLs = append(iocs.URLs, u)
			if parsed, err := url.Parse(u); err == nil && parsed.Hostname() != "" {
				d := strings.ToLower(parsed.Hostname())
				if !domSeen[d] {
					domSeen[d] = true
					iocs.Domains = append(iocs.Domains, d)
				}
			}
		}
	}
	for _, m := range ipRe.FindAll(slice, 40) {
		ip := string(m)
		if !ipSeen[ip] && ip != "0.0.0.0" && ip != "127.0.0.1" && !strings.HasPrefix(ip, "255.") {
			ipSeen[ip] = true
			iocs.IPs = append(iocs.IPs, ip)
		}
	}
	for _, m := range emailRe.FindAll(slice, 30) {
		em := strings.ToLower(string(m))
		if !emSeen[em] {
			emSeen[em] = true
			iocs.Emails = append(iocs.Emails, em)
		}
	}
	for _, m := range lolbinRe.FindAll(slice, 30) {
		lb := strings.ToLower(string(m))
		if !lolSeen[lb] {
			lolSeen[lb] = true
			iocs.LOLBins = append(iocs.LOLBins, lb)
		}
	}
	for _, m := range pathRe.FindAll(slice, 20) {
		p := string(m)
		if !pathSeen[p] {
			pathSeen[p] = true
			iocs.Paths = append(iocs.Paths, p)
		}
	}
	return iocs
}

func shannonEntropy(data []byte) float64 {
	if len(data) == 0 {
		return 0
	}
	var counts [256]int
	for _, b := range data {
		counts[b]++
	}
	total := float64(len(data))
	ent := 0.0
	for _, c := range counts {
		if c == 0 {
			continue
		}
		p := float64(c) / total
		ent -= p * math.Log2(p)
	}
	return ent
}

func previewBytes(b []byte) string {
	var out []rune
	for _, c := range b {
		if c >= 32 && c < 127 {
			out = append(out, rune(c))
		} else {
			out = append(out, '.')
		}
		if len(out) >= 96 {
			break
		}
	}
	return string(out)
}

func previewSlice(data []byte, idx, width int) string {
	if idx < 0 {
		idx = 0
	}
	end := min(len(data), idx+width)
	return previewBytes(data[idx:end])
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}

// FormatMarkdown builds a structured portable Markdown threat report.
func FormatMarkdown(rep ScanReport) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# PDFy Threat Report — `%s`\n\n", rep.FileName))
	sb.WriteString(fmt.Sprintf("- **Verdict**: `%s` (**%d/100**, confidence: %s)\n", rep.Verdict, rep.Score, rep.Confidence))
	sb.WriteString(fmt.Sprintf("- **Type**: `%s` (declared `%s`, mismatch: `%v`)\n", rep.DetectedType, rep.DeclaredExt, rep.TypeMismatch))
	sb.WriteString(fmt.Sprintf("- **Size**: %d bytes | **Entropy**: %.2f/8.0 | **Scan Time**: %.2fms\n", rep.FileSize, rep.Entropy, rep.DurationMs))
	sb.WriteString(fmt.Sprintf("- **SHA-256**: `%s`\n", rep.Hashes.SHA256))
	sb.WriteString(fmt.Sprintf("- **SHA-1**: `%s`\n", rep.Hashes.SHA1))
	sb.WriteString(fmt.Sprintf("- **MD5**: `%s`\n\n", rep.Hashes.MD5))

	sb.WriteString("## Findings\n\n")
	if len(rep.Findings) == 0 {
		sb.WriteString("_No suspicious indicators detected._\n\n")
	} else {
		sb.WriteString("| Severity | Rule | Finding | Location | Explanation |\n")
		sb.WriteString("| :--- | :--- | :--- | :--- | :--- |\n")
		for _, f := range rep.Findings {
			sb.WriteString(fmt.Sprintf("| **%s** | `%s` | %s | `%s` | %s |\n", f.Severity, f.RuleID, f.Title, f.Location, f.Explanation))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("## Extracted IOCs\n\n")
	writeIOCList := func(label string, items []string) {
		if len(items) == 0 {
			return
		}
		sb.WriteString(fmt.Sprintf("- **%s**: %s\n", label, strings.Join(items, ", ")))
	}
	writeIOCList("URLs", rep.IOCs.URLs)
	writeIOCList("Domains", rep.IOCs.Domains)
	writeIOCList("IPs", rep.IOCs.IPs)
	writeIOCList("Emails", rep.IOCs.Emails)
	writeIOCList("LOLBins", rep.IOCs.LOLBins)
	writeIOCList("Paths", rep.IOCs.Paths)
	return sb.String()
}

// FormatPlain renders a clean terminal-friendly non-interactive report.
func FormatPlain(rep ScanReport) string {
	var sb strings.Builder
	sb.WriteString("════════════════════════════════════════════════════════════════\n")
	sb.WriteString(fmt.Sprintf("  PDFy v2 Report :: %s\n", rep.FileName))
	sb.WriteString("════════════════════════════════════════════════════════════════\n")
	if rep.Error != "" {
		sb.WriteString(fmt.Sprintf("  ERROR: %s\n", rep.Error))
		return sb.String()
	}
	sb.WriteString(fmt.Sprintf("  Verdict   : %s  (%d/100, confidence: %s)\n", rep.Verdict, rep.Score, rep.Confidence))
	sb.WriteString(fmt.Sprintf("  File Type : %s (declared: %s, mismatch: %v)\n", rep.DetectedType, rep.DeclaredExt, rep.TypeMismatch))
	sb.WriteString(fmt.Sprintf("  Size/Time : %d bytes  |  entropy %.2f/8.0  |  %.2fms\n", rep.FileSize, rep.Entropy, rep.DurationMs))
	sb.WriteString(fmt.Sprintf("  SHA-256   : %s\n", rep.Hashes.SHA256))
	sb.WriteString(fmt.Sprintf("  Findings  : %d\n", len(rep.Findings)))
	sb.WriteString("────────────────────────────────────────────────────────────────\n")
	if len(rep.Findings) == 0 {
		sb.WriteString("  No suspicious indicators found.\n")
	} else {
		for _, f := range rep.Findings {
			sb.WriteString(fmt.Sprintf("  [%-8s] %-22s %s\n", f.Severity, f.RuleID, f.Title))
			if f.Location != "" {
				sb.WriteString(fmt.Sprintf("             loc: %s\n", f.Location))
			}
			if f.Evidence != "" {
				sb.WriteString(fmt.Sprintf("             evd: %s\n", f.Evidence))
			}
			sb.WriteString(fmt.Sprintf("             why: %s\n", f.Explanation))
			sb.WriteString(fmt.Sprintf("             fix: %s\n", f.Recommendation))
		}
	}
	if len(rep.IOCs.URLs)+len(rep.IOCs.IPs)+len(rep.IOCs.Emails)+len(rep.IOCs.LOLBins) > 0 {
		sb.WriteString("────────────────────────────────────────────────────────────────\n")
		sb.WriteString("  IOCs:\n")
		if len(rep.IOCs.URLs) > 0 {
			sb.WriteString("    URLs   : " + strings.Join(rep.IOCs.URLs, ", ") + "\n")
		}
		if len(rep.IOCs.IPs) > 0 {
			sb.WriteString("    IPs    : " + strings.Join(rep.IOCs.IPs, ", ") + "\n")
		}
		if len(rep.IOCs.Emails) > 0 {
			sb.WriteString("    Emails : " + strings.Join(rep.IOCs.Emails, ", ") + "\n")
		}
		if len(rep.IOCs.LOLBins) > 0 {
			sb.WriteString("    LOLBins: " + strings.Join(rep.IOCs.LOLBins, ", ") + "\n")
		}
	}
	sb.WriteString("════════════════════════════════════════════════════════════════\n")
	return sb.String()
}

// ExportReport writes a report to disk alongside targetPath (or in cwd).
func ExportReport(rep ScanReport, format string) (string, error) {
	ext := strings.ToLower(strings.TrimSpace(format))
	var content []byte
	var err error
	switch ext {
	case "json":
		content, err = json.MarshalIndent(rep, "", "  ")
	case "md", "markdown":
		ext = "md"
		content = []byte(FormatMarkdown(rep))
	default:
		ext = "txt"
		content = []byte(FormatPlain(rep))
	}
	if err != nil {
		return "", err
	}
	out := rep.FilePath + ".pdfy-report." + ext
	return out, os.WriteFile(out, content, 0o644)
}
