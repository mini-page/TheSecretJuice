package api

import "testing"

func TestStripHTMLAndDatamusePOS(t *testing.T) {
	if got := stripHTML("<i>A <b>test</b></i> &amp; more"); got != "A test & more" {
		t.Fatalf("unexpected stripHTML: %q", got)
	}
	if got := expandDatamusePOS("adj"); got != "adjective" {
		t.Fatalf("unexpected pos: %q", got)
	}
	w, ok := LookupOfflineSeed("serendipity")
	if !ok || w == nil || len(w.Definitions) == 0 {
		t.Fatalf("expected offline seed entry for serendipity")
	}
}
