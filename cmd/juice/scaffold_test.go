package main

import (
	"strings"
	"testing"

	"github.com/mini-page/TheSecretJuice/pkg/juicekit/manifest"
)

func sampleRuntimes(enabled map[string]bool) []moduleRuntime {
	return []moduleRuntime{
		{
			Manifest: manifest.ModuleManifest{Name: "nav", Binary: "jnav", Aliases: []string{"lbig", "bm"}, RequiresShellHook: true},
			Enabled:  enabled["nav"],
		},
		{
			Manifest: manifest.ModuleManifest{Name: "git", Binary: "jgit", Aliases: []string{"g"}},
			Enabled:  enabled["git"],
		},
		{
			Manifest: manifest.ModuleManifest{Name: "fzf", Binary: "jfzf", Aliases: []string{"fz"}},
			Enabled:  enabled["fzf"],
		},
		{
			Manifest: manifest.ModuleManifest{Name: "winbatched", Binary: "winbatched", Aliases: []string{"wb"}},
			Enabled:  enabled["winbatched"],
		},
	}
}

func TestGenerateShellScriptPowerShellShortcuts(t *testing.T) {
	rts := sampleRuntimes(map[string]bool{"nav": true, "git": true, "fzf": true, "winbatched": true})
	out := generateShellScript("pwsh", rts, `C:\Users\test\.juice\bin`, "")

	want := []string{
		"function global:lb ",
		"function global:ll ",
		"function global:la ",
		"function global:lt ",
		"function global:lt3 ",
		"function global:lta ",
		"function global:ltt ",
		"function global:ld ",
		"function global:lz ",
		"function global:lm ",
		"function global:lc ",
		"function global:ldo ",
		"function global:lf ",
		"function global:lg ",
		"function global:lperm ",
		"function global:lr ",
		"function global:lmedia ",
		"function global:lcode ",
		"function global:ldoc ",
		"function global:lst ",
		"function global:lgrep ",
		"function global:lbig ",
		"function global:bm ",
		"function global:bm-add ",
		"function global:bm-list ",
		"function global:bm-rm ",
		"function global:bm-cd ",
		"function global:pj ",
		"function global:.. ",
		"function global:... ",
		"function global:.... ",
		"function global:cdg ",
		"function global:zz ",
		"function global:zi ",
		"function global:zlt ",
		"function global:zc ",
		"function global:ze ",
		"function global:z- ",
		"function global:za ",
		"function global:g-status ",
		"function global:g-log ",
		"function global:g-branch ",
		"function global:fz-procs ",
		"function global:fz-hist ",
		"function global:sys ",
		"function global:jnet ",
		"function global:tools ",
	}
	for _, s := range want {
		if !strings.Contains(out, s) {
			t.Errorf("expected pwsh init script to contain %q", s)
		}
	}

	forbidden := []string{
		"Set-Alias -Name 'lbig'",
		"Set-Alias -Name 'bm'",
		"function global:net ",
		"function global:lp ",
	}
	for _, s := range forbidden {
		if strings.Contains(out, s) {
			t.Errorf("pwsh init script must not contain %q", s)
		}
	}
}

func TestGenerateShellScriptRespectsDisabledModules(t *testing.T) {
	rts := sampleRuntimes(map[string]bool{"nav": false, "git": true, "fzf": false, "winbatched": false})
	out := generateShellScript("pwsh", rts, `C:\Users\test\.juice\bin`, "")

	if strings.Contains(out, "function global:ll ") {
		t.Errorf("disabled nav module should not emit ll")
	}
	if strings.Contains(out, "function global:sys ") {
		t.Errorf("disabled winbatched module should not emit sys")
	}
	if strings.Contains(out, "function global:fz-procs ") {
		t.Errorf("disabled fzf module should not emit fz-procs")
	}
	if !strings.Contains(out, "function global:g-status ") {
		t.Errorf("enabled git module should emit g-status")
	}
}

func TestGenerateShellScriptBashShortcuts(t *testing.T) {
	rts := sampleRuntimes(map[string]bool{"nav": true, "git": true, "fzf": true, "winbatched": true})
	out := generateShellScript("bash", rts, "/home/test/.juice/bin", "")

	for _, s := range []string{"alias ll=", "alias la=", "alias lt=", "alias lbig='jnav lbig'", "alias ..=", "alias g-status=", "alias sys=", "alias jnet=", "alias tools="} {
		if !strings.Contains(out, s) {
			t.Errorf("expected bash init script to contain %q", s)
		}
	}
	if strings.Contains(out, "alias bm='jnav'") || strings.Contains(out, "alias lbig='jnav'") {
		t.Errorf("bash init script must not emit broken bare lbig/bm aliases")
	}
}
