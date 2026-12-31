package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMaterializeEmbeddedScriptsAndDiscover(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "winbatched-scripts", version)
	if err := materializeEmbeddedScripts(dst); err != nil {
		t.Fatalf("materializeEmbeddedScripts failed: %v", err)
	}
	// Second call should hit fast marker path cleanly.
	if err := materializeEmbeddedScripts(dst); err != nil {
		t.Fatalf("second materializeEmbeddedScripts failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dst, "registry", "monitor.py")); err != nil {
		t.Fatalf("expected nested registry/monitor.py to be extracted: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dst, "lib", "WinBatched-Helpers.ps1")); err != nil {
		t.Fatalf("expected lib/WinBatched-Helpers.ps1 to be extracted: %v", err)
	}

	items := discoverScripts(dst)
	if len(items) != 20 {
		t.Fatalf("expected 20 runnable scripts (excluding lib/), got %d", len(items))
	}
	for _, it := range items {
		if strings.EqualFold(it.Group, "lib") {
			t.Fatalf("lib helper script must not be listed as runnable: %+v", it)
		}
	}
}
