package test

import (
	"os/exec"
	"strings"
	"testing"
)

func TestSniprunCLI(t *testing.T) {
	tmp := t.TempDir()
	saveCmd := exec.Command("go", "run", "../main.go", "--config", tmp, "save", "Hello-Snip", "echo hello")
	if out, err := saveCmd.CombinedOutput(); err != nil {
		t.Fatalf("sniprun save failed: %v\nOutput: %s", err, out)
	}

	listCmd := exec.Command("go", "run", "../main.go", "--config", tmp, "list")
	output, err := listCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("sniprun list failed: %v\nOutput: %s", err, output)
	}

	if !strings.Contains(string(output), "Hello-Snip") {
		t.Errorf("Expected 'Hello-Snip' in output, got: %s", output)
	}
}
