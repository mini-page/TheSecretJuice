package store

import (
	"path/filepath"
	"testing"
)

func TestStoreSaveGetSearchExportImport(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(dir)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}

	if err := st.Save("Winget-All", "winget upgrade --all --force --include-unknown", "Upgrade all winget apps", "sys"); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	if err := st.Save("Git-Undo", "git reset --soft HEAD~1", "Undo last commit", "git"); err != nil {
		t.Fatalf("Save 2 failed: %v", err)
	}

	if err := st.RecordUse("Winget-All"); err != nil {
		t.Fatalf("RecordUse failed: %v", err)
	}

	e, ok := st.Get("winget-all")
	if !ok || e.UseCount != 1 {
		t.Fatalf("Expected case-insensitive match with UseCount=1, got ok=%v, entry=%+v", ok, e)
	}

	results := st.Search("upgrade")
	if len(results) != 1 || results[0].Alias != "Winget-All" {
		t.Fatalf("Unexpected search results: %+v", results)
	}

	exportFile := filepath.Join(dir, "backup.json")
	if err := st.Export(exportFile); err != nil {
		t.Fatalf("Export failed: %v", err)
	}

	dir2 := t.TempDir()
	st2, _ := Open(dir2)
	n, err := st2.Import(exportFile)
	if err != nil || n != 2 {
		t.Fatalf("Import failed: n=%d err=%v", n, err)
	}

	if !st2.Remove("Git-Undo") {
		t.Fatalf("Expected Remove to return true")
	}
}
