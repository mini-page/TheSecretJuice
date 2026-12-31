package main

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mini-page/TheSecretJuice/modules/pdfy/internal/scanner"
	"github.com/mini-page/TheSecretJuice/modules/pdfy/internal/tui"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/helpui"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/manifest"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/telemetry"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/theme"
)

const version = "2.0.0"

func buildHelp() manifest.HelpSpec {
	return manifest.HelpSpec{
		Title:   "PDFy v2 — Document Malware & Threat Analyzer",
		Tagline: "Fast native static scanner for PDFs, Office docs, archives, scripts, executables & images",
		Usage:   "pdfy [scan] <file-or-dir> [flags]",
		Commands: []manifest.CommandSpec{
			{
				Name:     "scan",
				Usage:    "pdfy scan <file-or-dir> [--deep] [--export md|json|txt]",
				Category: "Analysis",
				Summary:  "Scan a file or folder for threats, macros, spoofing, polyglots, LOLBins & IOCs",
				Flags: []manifest.FlagSpec{
					{Name: "--deep", Description: "Inflate PDF streams and inspect nested archives"},
					{Name: "--recursive, -r", Description: "Recurse into subdirectories"},
					{Name: "--json", Description: "Print structured JSON output"},
					{Name: "--plain", Description: "Print clean non-interactive report"},
					{Name: "--export <fmt>", Description: "Write md, json, or txt report alongside target"},
					{Name: "--max-size <mb>", Default: "64", Description: "Max file size in MB"},
				},
				Examples: []string{"pdfy invoice.pdf", "pdfy scan report.docx --deep", "pdfy scan ./downloads -r --export md"},
			},
			{
				Name:     "history",
				Usage:    "pdfy history [--limit 25]",
				Category: "Reports",
				Summary:  "Browse recent threat scans from ~/.juice/juice.db",
				Examples: []string{"pdfy history", "pdfy history --limit 50"},
			},
		},
		GlobalFlags: []manifest.FlagSpec{
			{Name: "-help, --help", Description: "Open interactive TUI help"},
			{Name: "--plain", Description: "Non-interactive output"},
			{Name: "--json", Description: "JSON output"},
			{Name: "--version", Description: "Print version"},
		},
		Shortcuts: []manifest.ShortcutSpec{
			{Key: "1-4 / Tab", Action: "Switch Summary, Findings, IOCs, Structure"},
			{Key: "f", Action: "Cycle severity filter"},
			{Key: "c", Action: "Copy SHA-256 or selected finding"},
			{Key: "e", Action: "Export Markdown report"},
			{Key: "q / Esc", Action: "Quit"},
		},
		Notes: []string{
			"Static analysis only — files are never executed.",
			"Zero Python/web runtime required.",
		},
	}
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	t0 := time.Now()
	if slices.Contains(args, "--juice-health") {
		fmt.Println("ok v" + version)
		return 0
	}
	if slices.Contains(args, "--version") || slices.Contains(args, "-v") {
		fmt.Println("pdfy v" + version)
		return 0
	}
	if len(args) == 0 || args[0] == "-help" || args[0] == "--help" || args[0] == "-h" || args[0] == "help" {
		_, _ = helpui.ShowToolHelp(buildHelp(), helpui.Options{
			Plain: slices.Contains(args, "--plain"),
			JSON:  slices.Contains(args, "--json"),
		})
		return 0
	}

	if strings.EqualFold(args[0], "history") {
		return cmdHistory(args[1:])
	}

	// Parse scan options and target (supports both `pdfy scan <target>` and `pdfy <target>`).
	opts := scanner.DefaultOptions()
	asJSON := false
	plain := false
	exportFmt := ""
	var positional []string

	startIdx := 0
	if strings.EqualFold(args[0], "scan") {
		startIdx = 1
	}
	for i := startIdx; i < len(args); i++ {
		a := args[i]
		switch a {
		case "--deep":
			opts.Deep = true
		case "--fast":
			opts.Deep = false
		case "--recursive", "-r":
			opts.Recursive = true
		case "--json":
			asJSON = true
		case "--plain":
			plain = true
		case "--export":
			if i+1 < len(args) {
				i++
				exportFmt = args[i]
			}
		case "--max-size":
			if i+1 < len(args) {
				i++
				if mb, err := strconv.ParseInt(args[i], 10, 64); err == nil && mb > 0 {
					opts.MaxBytes = mb * 1024 * 1024
				}
			}
		default:
			if !strings.HasPrefix(a, "-") {
				positional = append(positional, a)
			}
		}
	}

	if len(positional) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: pdfy scan <file-or-dir> [--deep] [--recursive] [--json] [--plain] [--export md|json|txt]")
		return 1
	}

	target := positional[0]
	info, err := os.Stat(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}

	if info.IsDir() {
		batch := scanner.ScanDir(target, opts)
		telemetry.RecordRunBestEffort("pdfy", "pdfy scan-dir", float64(time.Since(t0).Microseconds())/1000.0, 0, "standalone")
		if asJSON {
			data, _ := json.MarshalIndent(batch, "", "  ")
			fmt.Println(string(data))
			return 0
		}
		if plain || !isStdoutInteractive() {
			fmt.Printf("PDFy Batch Scan: %s (%d files in %.2fms)\n", batch.TargetDir, batch.TotalFiles, batch.DurationMs)
			fmt.Printf("  CLEAN:%d  LOW:%d  SUSPICIOUS:%d  HIGH:%d  MALICIOUS:%d  ERR:%d\n", batch.Clean, batch.LowRisk, batch.Suspicious, batch.HighRisk, batch.Malicious, batch.Errors)
			for _, r := range batch.Reports {
				fmt.Printf("  [%-10s] %3d/100  %-12s %s\n", r.Verdict, r.Score, r.DetectedType, r.FileName)
			}
			return 0
		}
		if err := tui.RunBatch(batch); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	}

	rep := scanner.ScanFile(target, opts)
	if tel, err := telemetry.Open(); err == nil {
		_ = tel.RecordScan(telemetry.ScanRecord{
			FileName:     rep.FileName,
			FileType:     rep.DetectedType,
			SHA256:       rep.Hashes.SHA256,
			Score:        rep.Score,
			Verdict:      rep.Verdict,
			DurationMs:   rep.DurationMs,
			FindingCount: len(rep.Findings),
		})
		_ = tel.RecordRun(telemetry.RunRecord{
			Module:     "pdfy",
			Command:    "pdfy scan",
			DurationMs: float64(time.Since(t0).Microseconds()) / 1000.0,
			ExitCode:   0,
			InvokedVia: "standalone",
		})
		_ = tel.Close()
	}

	if exportFmt != "" {
		if out, err := scanner.ExportReport(rep, exportFmt); err == nil {
			fmt.Fprintf(os.Stderr, "Saved report: %s\n", out)
		} else {
			fmt.Fprintf(os.Stderr, "Export failed: %v\n", err)
		}
	}

	if asJSON {
		data, _ := json.MarshalIndent(rep, "", "  ")
		fmt.Println(string(data))
		return 0
	}
	if plain || !isStdoutInteractive() {
		fmt.Print(scanner.FormatPlain(rep))
		return 0
	}
	if err := tui.RunSingle(rep); err != nil {
		fmt.Print(scanner.FormatPlain(rep))
	}
	return 0
}

func isStdoutInteractive() bool {
	info, err := os.Stdout.Stat()
	return err == nil && (info.Mode()&os.ModeCharDevice) != 0
}

func cmdHistory(args []string) int {
	limit := 25
	for i := 0; i < len(args)-1; i++ {
		if args[i] == "--limit" {
			if n, err := strconv.Atoi(args[i+1]); err == nil && n > 0 {
				limit = n
			}
		}
	}
	tel, err := telemetry.Open()
	if err != nil {
		fmt.Fprintf(os.Stderr, "History DB unavailable: %v\n", err)
		return 1
	}
	defer tel.Close()
	scans, err := tel.RecentScans(limit)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if len(scans) == 0 {
		fmt.Println("No PDFy scan history yet.")
		return 0
	}
	fmt.Println(theme.Banner("PDFy :: Recent Threat Scans", telemetry.DBPath()))
	for _, sc := range scans {
		fmt.Printf("  %s  [%-10s] %3d/100  %-12s  %-26s  %d findings  (%.1fms)\n",
			sc.ScannedAt.Format("2006-01-02 15:04"), sc.Verdict, sc.Score, sc.FileType, theme.PadRight(sc.FileName, 26), sc.FindingCount, sc.DurationMs)
	}
	fmt.Println()
	return 0
}
