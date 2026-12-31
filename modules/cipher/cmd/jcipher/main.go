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
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/safety"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/telemetry"
)

const version = "2.0.0"

func main() {
	t0 := time.Now()
	args := os.Args[1:]
	if slices.Contains(args, "--juice-health") {
		fmt.Println("ok v" + version)
		return
	}
	if slices.Contains(args, "--version") {
		fmt.Println("jcipher v" + version)
		return
	}
	if len(args) == 0 || args[0] == "-help" || args[0] == "--help" || args[0] == "-h" || args[0] == "help" {
		_, _ = helpui.ShowToolHelp(manifest.HelpSpec{
			Title:   "jcipher — Windows EFS Wrapper",
			Tagline: "Safe preview-first encrypt, decrypt, status & wipe via cipher.exe",
			Usage:   "jcipher [status | encrypt | decrypt | wipe] <path> [-r] [--dry-run] [--force]",
			Commands: []manifest.CommandSpec{
				{Name: "status", Usage: "jcipher status <path>", Category: "Inspect", Summary: "Show EFS status"},
				{Name: "encrypt", Usage: "jcipher encrypt <path> [-r] [--dry-run]", Category: "Protect", Summary: "Encrypt using Windows EFS", Risk: "warning"},
				{Name: "decrypt", Usage: "jcipher decrypt <path> [-r] [--dry-run]", Category: "Protect", Summary: "Decrypt EFS-protected files", Risk: "warning"},
				{Name: "wipe", Usage: "jcipher wipe <dir> [--dry-run]", Category: "Sanitize", Summary: "Wipe deleted free space (cipher /w)", Risk: "dangerous"},
			},
			Notes: []string{"Back up your EFS certificate before encrypting critical data."},
		}, helpui.Options{Plain: slices.Contains(args, "--plain"), JSON: slices.Contains(args, "--json")})
		return
	}
	action := strings.ToLower(args[0])
	dryRun := slices.Contains(args, "--dry-run")
	force := slices.Contains(args, "--force")
	rec := slices.Contains(args, "-r") || slices.Contains(args, "--recursive")
	target := ""
	for _, a := range args[1:] {
		if !strings.HasPrefix(a, "-") {
			target = a
			break
		}
	}
	if target == "" {
		fmt.Fprintln(os.Stderr, "Usage: jcipher <status|encrypt|decrypt|wipe> <path>")
		os.Exit(1)
	}
	abs, _ := filepath.Abs(target)
	var cArgs []string
	switch action {
	case "status":
		cArgs = []string{abs}
	case "encrypt":
		cArgs = []string{"/e"}
		if rec {
			cArgs = append(cArgs, "/s:"+abs)
		} else {
			cArgs = append(cArgs, abs)
		}
	case "decrypt":
		cArgs = []string{"/d"}
		if rec {
			cArgs = append(cArgs, "/s:"+abs)
		} else {
			cArgs = append(cArgs, abs)
		}
	case "wipe":
		cArgs = []string{"/w:" + abs}
	default:
		fmt.Fprintf(os.Stderr, "Unknown action: %s\n", action)
		os.Exit(1)
	}
	if dryRun {
		fmt.Println("[DRY-RUN] cipher.exe " + strings.Join(cArgs, " "))
		return
	}
	if action != "status" && !force && !safety.Confirm("Run cipher.exe "+strings.Join(cArgs, " ")+"?") {
		fmt.Println("Cancelled.")
		return
	}
	cmd := exec.Command("cipher.exe", cArgs...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		code = 1
	}
	telemetry.RecordRunBestEffort("cipher", "jcipher "+action, float64(time.Since(t0).Microseconds())/1000.0, code, "standalone")
	os.Exit(code)
}
