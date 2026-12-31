package safety

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// Level classifies command or script risk.
type Level string

const (
	Safe      Level = "safe"
	Warning   Level = "warning"
	Dangerous Level = "dangerous"
)

// Finding describes a matched safety rule.
type Finding struct {
	Rule   string
	Level  Level
	Reason string
}

// Report aggregates static safety analysis findings.
type Report struct {
	Level    Level
	Findings []Finding
}

type rule struct {
	id     string
	level  Level
	reason string
	re     *regexp.Regexp
}

var rules = []rule{
	{"PIPE_TO_SHELL", Dangerous, "Downloads and executes remote code directly in shell", regexp.MustCompile(`(?i)(curl|wget|iwr|invoke-webrequest)[^\n|]*\|\s*(sh|bash|zsh|iex|invoke-expression|pwsh|powershell)`)},
	{"ENCODED_PS", Dangerous, "Uses obfuscated/encoded PowerShell payload", regexp.MustCompile(`(?i)(powershell|pwsh).{0,40}\s-(enc|encodedcommand)\s+[A-Za-z0-9+/=]{16,}`)},
	{"ROOT_WIPE", Dangerous, "Potential recursive deletion of root or critical drive path", regexp.MustCompile(`(?i)(rm\s+-[a-z]*r[a-z]*f?\s+(/|/\*|\$HOME|~)(\s|$)|rd\s+/s\s+/q\s+[a-z]:\\(\s|$))`)},
	{"DISK_FORMAT", Dangerous, "Disk formatting or partition manipulation", regexp.MustCompile(`(?i)\b(format\s+[a-z]:|diskpart|mkfs\.)\b`)},
	{"SHADOW_DELETE", Dangerous, "Deletes Windows Volume Shadow Copies (ransomware indicator)", regexp.MustCompile(`(?i)vssadmin\s+delete\s+shadows`)},
	{"FORK_BOMB", Dangerous, "Potential fork bomb / infinite process spawn", regexp.MustCompile(`(:\(\)\s*\{\s*:\|:\s*&\s*\};:|%0\|%0)`)},
	{"LOLBIN_EXEC", Warning, "Invokes Windows LOLBin often abused for execution", regexp.MustCompile(`(?i)\b(mshta|certutil\s+-urlcache|rundll32|regsvr32\s+/s|bitsadmin\s+/transfer)\b`)},
	{"RECURSIVE_DELETE", Warning, "Recursively deletes files or folders", regexp.MustCompile(`(?i)(remove-item.{0,60}-recurse|\brm\s+-[a-z]*r|\bdel\s+/[sqf])`)},
	{"GIT_DESTRUCTIVE", Warning, "Potentially discards uncommitted or remote Git history", regexp.MustCompile(`(?i)\bgit\s+(reset\s+--hard|clean\s+-[a-z]*f|push\s+.*--force(\s|$)|push\s+-f\b)`)},
	{"ROBOCOPY_MIRROR", Warning, "Mirror mode deletes files in destination missing from source", regexp.MustCompile(`(?i)\brobocopy\b.{0,120}\s(/mir|/purge)\b`)},
	{"REG_MODIFY", Warning, "Modifies or deletes Windows Registry keys", regexp.MustCompile(`(?i)\breg(\.exe)?\s+(add|delete|import)\b`)},
	{"ACL_CIPHER", Warning, "Changes NTFS permissions or wipes free disk space", regexp.MustCompile(`(?i)(\bicacls\b|\btakeown\b|\bcipher\b.{0,40}/w)`)},
	{"SERVICE_MUTATE", Warning, "Stops or disables system services", regexp.MustCompile(`(?i)\b(stop-service|set-service|sc\s+(stop|config|delete))\b`)},
	{"PRIV_ESCALATE", Warning, "Requests elevated privileges (sudo/RunAs)", regexp.MustCompile(`(?i)(\bsudo\b|-verb\s+runas)`)},
}

// Check analyzes a shell command or script body without executing it.
func Check(input string) Report {
	rep := Report{Level: Safe}
	for _, rl := range rules {
		if rl.re.MatchString(input) {
			rep.Findings = append(rep.Findings, Finding{
				Rule:   rl.id,
				Level:  rl.level,
				Reason: rl.reason,
			})
			if rl.level == Dangerous {
				rep.Level = Dangerous
			} else if rl.level == Warning && rep.Level == Safe {
				rep.Level = Warning
			}
		}
	}
	return rep
}

// Confirm prompts the user on stdin for Y/N approval.
func Confirm(message string) bool {
	fmt.Printf("%s (y/N): ", message)
	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil {
		return false
	}
	ans := strings.ToLower(strings.TrimSpace(line))
	return ans == "y" || ans == "yes"
}
