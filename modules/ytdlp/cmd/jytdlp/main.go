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

func settingsPath() string {
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".ytdlp-settings.json")
}

func main() {
	t0 := time.Now()
	args := os.Args[1:]
	if slices.Contains(args, "--juice-health") {
		fmt.Println("ok v" + version)
		return
	}
	if slices.Contains(args, "--version") {
		fmt.Println("jytdlp v" + version)
		return
	}
	if len(args) == 0 || args[0] == "-help" || args[0] == "--help" || args[0] == "-h" || args[0] == "help" {
		_, _ = helpui.ShowToolHelp(manifest.HelpSpec{
			Title:   "jytdlp (yt) — Media Downloader Wrapper",
			Tagline: "Clean video, audio & playlist presets around yt-dlp",
			Usage:   "jytdlp [video | audio | playlist | config] <url> [--cookies browser]",
			Commands: []manifest.CommandSpec{
				{Name: "video", Usage: "jytdlp video <url>", Category: "Download", Summary: "Best video+audio"},
				{Name: "audio", Usage: "jytdlp audio <url>", Category: "Download", Summary: "Extract MP3 audio"},
				{Name: "playlist", Usage: "jytdlp playlist <url>", Category: "Download", Summary: "Download full playlist with archive"},
				{Name: "config", Usage: "jytdlp config", Category: "Settings", Summary: "View ~/.ytdlp-settings.json"},
			},
		}, helpui.Options{Plain: slices.Contains(args, "--plain"), JSON: slices.Contains(args, "--json")})
		return
	}
	mode := strings.ToLower(args[0])
	if mode == "config" {
		raw, err := os.ReadFile(settingsPath())
		if err != nil {
			fmt.Println("No saved settings yet at", settingsPath())
			return
		}
		fmt.Println(string(raw))
		return
	}
	cookies := ""
	target := ""
	for i := 1; i < len(args); i++ {
		if args[i] == "--cookies" && i+1 < len(args) {
			i++
			cookies = args[i]
		} else if !strings.HasPrefix(args[i], "-") && target == "" {
			target = args[i]
		}
	}
	if target == "" {
		if strings.HasPrefix(mode, "http") {
			target = args[0]
			mode = "video"
		} else {
			fmt.Fprintln(os.Stderr, "Usage: jytdlp <video|audio|playlist> <url> [--cookies chrome|edge|firefox]")
			os.Exit(1)
		}
	}
	var yArgs []string
	switch mode {
	case "audio":
		yArgs = []string{"-x", "--audio-format", "mp3", target}
	case "playlist":
		home, _ := os.UserHomeDir()
		yArgs = []string{"--download-archive", filepath.Join(home, ".ytdlp-archive.txt"), "--yes-playlist", target}
	default:
		yArgs = []string{"-f", "bv*+ba/b", target}
	}
	if cookies != "" {
		yArgs = append([]string{"--cookies-from-browser", cookies}, yArgs...)
	}
	cmd := exec.Command("yt-dlp", yArgs...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		code = 1
	}
	telemetry.RecordRunBestEffort("ytdlp", "jytdlp "+mode, float64(time.Since(t0).Microseconds())/1000.0, code, "standalone")
	os.Exit(code)
}
