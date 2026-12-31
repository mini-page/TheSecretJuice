package scanner

import (
	"archive/zip"
	"bytes"
	"testing"
	"time"
)

func TestCleanTextFile(t *testing.T) {
	rep := ScanBytes([]byte("Quarterly notes for project alpha. Everything is fine."), "notes.txt", DefaultOptions(), time.Now())
	if rep.Verdict != "CLEAN" || rep.Score != 0 {
		t.Fatalf("expected CLEAN (0), got %s (%d): %+v", rep.Verdict, rep.Score, rep.Findings)
	}
}

func TestSyntheticPDFDetectsActionsAndIOCs(t *testing.T) {
	// Completely harmless synthetic marker fixture (no exploit code).
	pdf := []byte("%PDF-1.7\n1 0 obj\n<< /OpenAction 2 0 R /JavaScript (alert) /URI (https://example.invalid/phish) >>\nendobj\n%%EOF\n")
	rep := ScanBytes(pdf, "sample.pdf", DefaultOptions(), time.Now())
	if rep.DetectedType != "pdf" || rep.TypeMismatch {
		t.Fatalf("unexpected type: %s mismatch=%v", rep.DetectedType, rep.TypeMismatch)
	}
	if rep.Score < 25 || len(rep.IOCs.URLs) != 1 {
		t.Fatalf("expected suspicious PDF with 1 URL, got score=%d urls=%v", rep.Score, rep.IOCs.URLs)
	}
}

func TestSpoofedPDFContainingMZ(t *testing.T) {
	fake := append([]byte("MZ"), bytes.Repeat([]byte{0}, 128)...)
	rep := ScanBytes(fake, "invoice.pdf", DefaultOptions(), time.Now())
	if !rep.TypeMismatch || rep.DetectedType != "pe-executable" {
		t.Fatalf("expected spoofed pe-executable mismatch, got detected=%s mismatch=%v", rep.DetectedType, rep.TypeMismatch)
	}
	if rep.Score < 40 {
		t.Fatalf("expected high risk score for spoofed executable, got %d", rep.Score)
	}
}

func TestDOCXWithMacroAndExternalRel(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(name, body string) {
		w, _ := zw.Create(name)
		_, _ = w.Write([]byte(body))
	}
	add("word/document.xml", `<w:document><w:instrText>DDEAUTO cmd</w:instrText></w:document>`)
	add("word/_rels/document.xml.rels", `<Relationships><Relationship TargetMode="External" Target="https://example.invalid/template.dotm"/></Relationships>`)
	add("word/vbaProject.bin", "harmless synthetic placeholder")
	_ = zw.Close()

	rep := ScanBytes(buf.Bytes(), "report.docx", DefaultOptions(), time.Now())
	if !rep.TypeMismatch {
		t.Fatal("expected mismatch because .docx holds vbaProject.bin")
	}
	if rep.Verdict != "MALICIOUS" && rep.Verdict != "HIGH RISK" {
		t.Fatalf("expected HIGH RISK/MALICIOUS, got %s (%d)", rep.Verdict, rep.Score)
	}
}

func TestZipSlipDetected(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("../../evil.txt")
	_, _ = w.Write([]byte("synthetic"))
	_ = zw.Close()

	rep := ScanBytes(buf.Bytes(), "bundle.zip", DefaultOptions(), time.Now())
	found := false
	for _, f := range rep.Findings {
		if f.RuleID == "ZIP_SLIP" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected ZIP_SLIP finding, got %+v", rep.Findings)
	}
}

func TestPNGTrailingPayload(t *testing.T) {
	png := append([]byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}, []byte("....IEND\xAE\x42\x60\x82")...)
	png = append(png, bytes.Repeat([]byte("A"), 40)...)
	rep := ScanBytes(png, "logo.png", DefaultOptions(), time.Now())
	if rep.DetectedType != "png" {
		t.Fatalf("expected png, got %s", rep.DetectedType)
	}
	found := false
	for _, f := range rep.Findings {
		if f.RuleID == "IMG_TRAILING_PAYLOAD" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected IMG_TRAILING_PAYLOAD, got %+v", rep.Findings)
	}
}

func TestMarkdownDocURLsAndCleanup(t *testing.T) {
	md := []byte("# Notes\nSee `http://localhost:8000` and https://example.com/a?x=1&amp;y=2 for details.\n")
	rep := ScanBytes(md, "README.md", DefaultOptions(), time.Now())
	if rep.Verdict != "CLEAN" || rep.Score != 0 {
		t.Fatalf("expected CLEAN (0) for benign markdown links, got %s (%d)", rep.Verdict, rep.Score)
	}
	if len(rep.IOCs.URLs) != 2 {
		t.Fatalf("expected 2 URLs, got %v", rep.IOCs.URLs)
	}
	if rep.IOCs.URLs[0] != "http://localhost:8000" {
		t.Fatalf("expected trimmed URL without backtick, got %q", rep.IOCs.URLs[0])
	}
	if rep.IOCs.URLs[1] != "https://example.com/a?x=1&y=2" {
		t.Fatalf("expected unescaped query amp, got %q", rep.IOCs.URLs[1])
	}
}
