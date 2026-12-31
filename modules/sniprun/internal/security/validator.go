package security

import (
	"fmt"
	"strings"

	"github.com/mini-page/TheSecretJuice/pkg/juicekit/safety"
)

type RiskLevel string

const (
	RiskSafe      RiskLevel = "safe"
	RiskWarning   RiskLevel = "warning"
	RiskDangerous RiskLevel = "dangerous"
)

type ValidationResult struct {
	Safe      bool
	RiskLevel RiskLevel
	Reason    string
	Rules     []string
}

// ValidateCommand runs fast offline static safety analysis (no external API key required).
func ValidateCommand(command string) (*ValidationResult, error) {
	rep := safety.Check(command)
	res := &ValidationResult{
		Safe:      rep.Level == safety.Safe,
		RiskLevel: RiskLevel(rep.Level),
	}
	if len(rep.Findings) == 0 {
		res.Reason = "Passed local static safety rules"
		return res, nil
	}
	var reasons []string
	for _, f := range rep.Findings {
		res.Rules = append(res.Rules, f.Rule)
		reasons = append(reasons, fmt.Sprintf("[%s] %s", f.Rule, f.Reason))
	}
	res.Reason = strings.Join(reasons, "; ")
	return res, nil
}

// PromptUserConfirmation asks user to confirm execution of risky commands.
func PromptUserConfirmation(command string, reason string) bool {
	fmt.Printf("\nWARNING: This command may be risky\n")
	fmt.Printf("Command: %s\n", command)
	fmt.Printf("Reason : %s\n\n", reason)
	return safety.Confirm("Do you want to continue?")
}
