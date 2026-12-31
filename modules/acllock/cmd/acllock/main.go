package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/helpui"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/manifest"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/safety"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/telemetry"
	"github.com/mini-page/TheSecretJuice/pkg/juicekit/theme"
)

const version = "2.0.0"

type backupRecord struct {
	Path      string    `json:"path"`
	ACLOutput string    `json:"acl_output"`
	CreatedAt time.Time `json:"created_at"`
	User      string    `json:"user"`
	Note      string    `json:"note,omitempty"`
}

func logDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base = manifest.ResolveDataDir()
	}
	return filepath.Join(base, "acllock")
}

func appendLog(level, msg string) {
	dir := logDir()
	_ = os.MkdirAll(dir, 0o755)
	f, err := os.OpenFile(filepath.Join(dir, "acllock.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = fmt.Fprintf(f, "[%s] [%s] %s\n", time.Now().Format("2006-01-02 15:04:05"), level, msg)
}

func backupPathFor(target string) string {
	abs, _ := filepath.Abs(target)
	return filepath.Join(filepath.Dir(abs), ".acllock", filepath.Base(abs)+".acl.backup")
}

func buildHelp() manifest.HelpSpec {
	return manifest.HelpSpec{
		Title:   "acllock — Windows NTFS ACL Lock Manager",
		Tagline: "Backup, lock, unlock & inspect NTFS permissions safely",
		Usage:   "acllock [tui | lock | unlock | status | backup | restore | recover] [path] [flags]",
		Commands: []manifest.CommandSpec{
			{Name: "tui", Usage: "acllock", Category: "Interactive", Summary: "Open audit log, emergency recovery & status TUI"},
			{Name: "lock", Usage: "acllock lock <path> [--dry-run] [--force] [--recursive] [--note msg]", Category: "ACL", Summary: "Save ACL backup, remove inheritance, grant Admins, deny Everyone", Risk: "warning"},
			{Name: "unlock", Usage: "acllock unlock <path> [--dry-run] [--force]", Category: "ACL", Summary: "Remove Everyone deny rule and re-enable inheritance", Risk: "warning"},
			{Name: "status", Usage: "acllock status <path> [--json]", Category: "Inspect", Summary: "Display current ACLs and backup metadata"},
			{Name: "backup", Usage: "acllock backup <path>", Category: "Backup", Summary: "Save ACL snapshot to .acllock/"},
			{Name: "restore", Usage: "acllock restore <path> [--force]", Category: "Backup", Summary: "Restore permissions using saved icacls backup", Risk: "warning"},
			{Name: "recover", Usage: "acllock recover", Category: "Safety", Summary: "Print emergency takeown + icacls recovery commands"},
		},
		Notes: []string{"Permission-based locking only (not encryption). Administrators retain recovery access."},
	}
}

func main() {
	t0 := time.Now()
	args := os.Args[1:]
	if slices.Contains(args, "--juice-health") {
		fmt.Println("ok v" + version)
		return
	}
	if slices.Contains(args, "--version") {
		fmt.Println("acllock v" + version)
		return
	}
	if len(args) > 0 && (args[0] == "-help" || args[0] == "--help" || args[0] == "-h" || args[0] == "help") {
		_, _ = helpui.ShowToolHelp(buildHelp(), helpui.Options{
			Plain: slices.Contains(args, "--plain"),
			JSON:  slices.Contains(args, "--json"),
		})
		return
	}

	if len(args) == 0 || strings.EqualFold(args[0], "tui") {
		runTUI()
		return
	}

	action := strings.ToLower(args[0])
	dryRun := slices.Contains(args, "--dry-run") || slices.Contains(args, "-DryRun")
	force := slices.Contains(args, "--force") || slices.Contains(args, "-Force")
	recursive := slices.Contains(args, "--recursive") || slices.Contains(args, "-r") || slices.Contains(args, "-Recursive")
	asJSON := slices.Contains(args, "--json") || slices.Contains(args, "-Json")

	note := ""
	target := ""
	for i := 1; i < len(args); i++ {
		if (args[i] == "--note" || args[i] == "-Note") && i+1 < len(args) {
			i++
			note = args[i]
		} else if !strings.HasPrefix(args[i], "-") && target == "" {
			target = args[i]
		}
	}

	var code int
	switch action {
	case "recover":
		fmt.Println(recoveryText())
	case "status":
		code = cmdStatus(target, asJSON)
	case "backup":
		code = cmdBackup(target, note)
	case "lock":
		code = cmdLock(target, note, recursive, dryRun, force)
	case "unlock":
		code = cmdUnlock(target, recursive, dryRun, force)
	case "restore":
		code = cmdRestore(target, force)
	default:
		fmt.Fprintf(os.Stderr, "Unknown action '%s'. Run 'acllock -help'.\n", action)
		code = 1
	}
	telemetry.RecordRunBestEffort("acllock", "acllock "+action, float64(time.Since(t0).Microseconds())/1000.0, code, "standalone")
	os.Exit(code)
}

func recoveryText() string {
	return "Emergency Recovery (run as Administrator):\n  takeown /f \"<LockedPath>\" /r /d y\n  icacls \"<LockedPath>\" /reset /t\n"
}

func cmdStatus(target string, asJSON bool) int {
	if target == "" {
		fmt.Fprintln(os.Stderr, "Usage: acllock status <path> [--json]")
		return 1
	}
	abs, _ := filepath.Abs(target)
	out, err := exec.Command("icacls", abs).CombinedOutput()
	aclStr := strings.TrimSpace(string(out))
	locked := strings.Contains(strings.ToLower(aclStr), "everyone:(n)") || strings.Contains(strings.ToLower(aclStr), "everyone:(d")
	bp := backupPathFor(abs)
	_, bErr := os.Stat(bp)
	if asJSON {
		data, _ := json.MarshalIndent(map[string]any{
			"path":          abs,
			"locked":        locked,
			"backup_exists": bErr == nil,
			"backup_path":   bp,
			"acl":           aclStr,
		}, "", "  ")
		fmt.Println(string(data))
		if err != nil {
			return 1
		}
		return 0
	}
	fmt.Println(theme.Banner("acllock :: Status", abs))
	st := "UNLOCKED"
	if locked {
		st = "LOCKED"
	}
	fmt.Printf("  Status : %s\n  Backup : %v (%s)\n\n%s\n\n", st, bErr == nil, bp, aclStr)
	if err != nil {
		return 1
	}
	return 0
}

func cmdBackup(target, note string) int {
	if target == "" {
		fmt.Fprintln(os.Stderr, "Usage: acllock backup <path>")
		return 1
	}
	abs, _ := filepath.Abs(target)
	out, err := exec.Command("icacls", abs).CombinedOutput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "icacls failed: %s\n", strings.TrimSpace(string(out)))
		return 1
	}
	bp := backupPathFor(abs)
	if err := os.MkdirAll(filepath.Dir(bp), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	rec := backupRecord{Path: abs, ACLOutput: string(out), CreatedAt: time.Now(), User: os.Getenv("USERNAME"), Note: note}
	data, _ := json.MarshalIndent(rec, "", "  ")
	if err := os.WriteFile(bp, data, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	// Also save native icacls restore file alongside JSON backup.
	_ = exec.Command("icacls", abs, "/save", bp+".icacls", "/t", "/c").Run()
	appendLog("INFO", "Backed up ACL: "+abs)
	fmt.Printf("  Backup saved: %s\n", bp)
	return 0
}

func cmdLock(target, note string, recursive, dryRun, force bool) int {
	if target == "" {
		fmt.Fprintln(os.Stderr, "Usage: acllock lock <path> [--dry-run] [--force] [--recursive] [--note msg]")
		return 1
	}
	abs, _ := filepath.Abs(target)
	icaclsArgs := []string{abs, "/inheritance:r", "/grant:r", "Administrators:(OI)(CI)F", "/deny", "Everyone:(OI)(CI)F"}
	if recursive {
		icaclsArgs = append(icaclsArgs, "/t")
	}
	if dryRun {
		fmt.Println("[DRY-RUN] Would backup ACL and run:")
		fmt.Println("  icacls " + strings.Join(icaclsArgs, " "))
		return 0
	}
	if !force && !safety.Confirm("Lock NTFS ACLs on '"+abs+"'?") {
		fmt.Println("Cancelled.")
		return 0
	}
	if cmdBackup(abs, note) != 0 {
		return 1
	}
	out, err := exec.Command("icacls", icaclsArgs...).CombinedOutput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Lock failed (try running as Administrator): %s\n", strings.TrimSpace(string(out)))
		appendLog("ERROR", "Lock failed: "+abs)
		return 1
	}
	appendLog("SUCCESS", "Locked: "+abs+" ("+note+")")
	fmt.Println("  LOCKED:", abs)
	return 0
}

func cmdUnlock(target string, recursive, dryRun, force bool) int {
	if target == "" {
		fmt.Fprintln(os.Stderr, "Usage: acllock unlock <path> [--dry-run] [--force]")
		return 1
	}
	abs, _ := filepath.Abs(target)
	icaclsArgs := []string{abs, "/remove:d", "Everyone", "/inheritance:e"}
	if recursive {
		icaclsArgs = append(icaclsArgs, "/t")
	}
	if dryRun {
		fmt.Println("[DRY-RUN] Would run:")
		fmt.Println("  icacls " + strings.Join(icaclsArgs, " "))
		return 0
	}
	if !force && !safety.Confirm("Unlock NTFS ACLs on '"+abs+"'?") {
		fmt.Println("Cancelled.")
		return 0
	}
	out, err := exec.Command("icacls", icaclsArgs...).CombinedOutput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unlock failed: %s\n", strings.TrimSpace(string(out)))
		return 1
	}
	appendLog("SUCCESS", "Unlocked: "+abs)
	fmt.Println("  UNLOCKED:", abs)
	return 0
}

func cmdRestore(target string, force bool) int {
	if target == "" {
		fmt.Fprintln(os.Stderr, "Usage: acllock restore <path> [--force]")
		return 1
	}
	abs, _ := filepath.Abs(target)
	icFile := backupPathFor(abs) + ".icacls"
	if _, err := os.Stat(icFile); err != nil {
		fmt.Fprintf(os.Stderr, "No icacls restore file found at: %s\n", icFile)
		return 1
	}
	if !force && !safety.Confirm("Restore ACLs for '"+abs+"' from backup?") {
		fmt.Println("Cancelled.")
		return 0
	}
	out, err := exec.Command("icacls", filepath.Dir(abs), "/restore", icFile).CombinedOutput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Restore failed: %s\n", strings.TrimSpace(string(out)))
		return 1
	}
	appendLog("SUCCESS", "Restored ACL: "+abs)
	fmt.Println("  RESTORED:", abs)
	return 0
}

type tuiModel struct {
	styles theme.Styles
	tab    int
	logs   []string
	width  int
	height int
}

func (m tuiModel) Init() tea.Cmd { return nil }
func (m tuiModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			return m, tea.Quit
		case "tab", "right", "l":
			m.tab = (m.tab + 1) % 3
		case "shift+tab", "left", "h":
			m.tab = (m.tab - 1 + 3) % 3
		case "1", "2", "3":
			m.tab = int(msg.String()[0] - '1')
		}
	}
	return m, nil
}
func (m tuiModel) View() string {
	s := m.styles
	w := max(68, m.width)
	h := max(18, m.height)
	hdr := s.HeaderBar.Width(w).Render(s.Title.Render("◆ acllock v2") + s.Muted.Render("  •  Windows NTFS ACL Lock Manager"))
	tabs := []string{"1 Audit Log", "2 Commands", "3 Emergency Recovery"}
	tLine := ""
	for i, t := range tabs {
		if i == m.tab {
			tLine += s.TabActive.Render(t) + " "
		} else {
			tLine += s.Tab.Render(t) + " "
		}
	}
	var body string
	switch m.tab {
	case 0:
		if len(m.logs) == 0 {
			body = s.Muted.Render("  No ACL audit logs yet at " + filepath.Join(logDir(), "acllock.log"))
		} else {
			body = strings.Join(m.logs[max(0, len(m.logs)-18):], "\n")
		}
	case 1:
		body = strings.Join([]string{
			"  acllock lock <path> --dry-run      Preview lock changes",
			"  acllock lock <path> --note \"...\"   Backup & lock NTFS ACLs",
			"  acllock status <path>              Check lock state & backup",
			"  acllock unlock <path>              Remove deny & restore inheritance",
			"  acllock restore <path>             Restore from .icacls backup",
		}, "\n")
	case 2:
		body = recoveryText() + "\nNote: acllock is NTFS permission control, not cryptographic encryption."
	}
	panel := s.PanelAct.Width(w - 2).Height(max(10, h-7)).Render(body)
	footer := s.FooterBar.Width(w).Render(s.RenderKeyHints("1-3/Tab", "views", "q", "quit"))
	return hdr + "\n" + tLine + "\n" + panel + "\n" + footer
}

func runTUI() {
	var logs []string
	if raw, err := os.ReadFile(filepath.Join(logDir(), "acllock.log")); err == nil {
		logs = strings.Split(strings.TrimSpace(string(raw)), "\n")
	}
	_, _ = tea.NewProgram(tuiModel{styles: theme.DefaultStyles(), logs: logs, width: 96, height: 26}, tea.WithAltScreen()).Run()
}
