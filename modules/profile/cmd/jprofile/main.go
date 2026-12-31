package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/mini-page/TheSecretJuice/pkg/juicekit/helpui"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/manifest"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/telemetry"
)

const version = "2.0.0"

func profilePath() string {
	home, _ := os.UserHomeDir()
	for _, cand := range []string{
		filepath.Join(home, "Documents", "PowerShell", "Microsoft.PowerShell_profile.ps1"),
		filepath.Join(home, "Documents", "WindowsPowerShell", "Microsoft.PowerShell_profile.ps1"),
	} {
		if _, err := os.Stat(cand); err == nil {
			return cand
		}
	}
	return filepath.Join(home, "Documents", "PowerShell", "Microsoft.PowerShell_profile.ps1")
}

func main() {
	args := os.Args[1:]
	if slices.Contains(args, "--juice-health") {
		fmt.Println("ok v" + version)
		return
	}
	if slices.Contains(args, "--version") {
		fmt.Println("jprofile v" + version)
		return
	}
	if len(args) == 0 || args[0] == "-help" || args[0] == "--help" || args[0] == "-h" || args[0] == "help" {
		_, _ = helpui.ShowToolHelp(manifest.HelpSpec{
			Title:   "jprofile — Shell Profile Manager & Benchmarker",
			Tagline: "Backup, inspect & benchmark shell boot times",
			Usage:   "jprofile [path | backup | bench | show]",
			Commands: []manifest.CommandSpec{
				{Name: "path", Usage: "jprofile path", Category: "Inspect", Summary: "Print active profile path"},
				{Name: "backup", Usage: "jprofile backup", Category: "Safety", Summary: "Save timestamped backup"},
				{Name: "bench", Usage: "jprofile bench", Category: "Perf", Summary: "Benchmark shell boot & log to juice.db"},
				{Name: "show", Usage: "jprofile show", Category: "Inspect", Summary: "Print profile file"},
			},
		}, helpui.Options{Plain: slices.Contains(args, "--plain"), JSON: slices.Contains(args, "--json")})
		return
	}

	p := profilePath()
	switch strings.ToLower(args[0]) {
	case "path":
		fmt.Println(p)
	case "show":
		raw, err := os.ReadFile(p)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(string(raw))
	case "backup":
		raw, err := os.ReadFile(p)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		dir := filepath.Join(manifest.ResolveDataDir(), "profile-backups")
		_ = os.MkdirAll(dir, 0o755)
		dst := filepath.Join(dir, "profile-"+time.Now().Format("20060102-150405")+".ps1")
		if err := os.WriteFile(dst, raw, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("Backup saved:", dst)
	case "bench":
		t0 := time.Now()
		cmd := exec.Command("powershell", "-NoLogo", "-NoProfile", "-Command", "exit 0")
		if _, err := exec.LookPath("pwsh"); err == nil {
			cmd = exec.Command("pwsh", "-NoLogo", "-NoProfile", "-Command", "exit 0")
		}
		_ = cmd.Run()
		ms := float64(time.Since(t0).Microseconds()) / 1000.0
		fmt.Printf("NoProfile shell boot: %.2fms\n", ms)
		if tel, err := telemetry.Open(); err == nil {
			_ = tel.RecordBoot(telemetry.BootSample{Shell: "pwsh", TotalMs: ms, BreakdownJSON: `{"kind":"noprofile"}`})
			_ = tel.Close()
		}
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", args[0])
		os.Exit(1)
	}
}
