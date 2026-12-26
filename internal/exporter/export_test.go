package exporter

import (
	"os"
	"path/filepath"
	"testing"

	"aidomainminer/internal/store"
)

func TestExportCSVAndRead(t *testing.T) {
	score := 9.1
	checked := "2026-01-01T00:00:00Z"
	rows := []store.Domain{
		{ID: 1, Domain: "alpha.com", Prefix: "alpha", LabelLen: 5, Status: store.StatusAvailable, Score: &score, CheckedAt: &checked, GeneratedAt: checked, Meaning: "阿尔法", Reason: "简洁", Weakness: "无"},
		{ID: 2, Domain: "beta.com", Prefix: "beta", LabelLen: 4, Status: store.StatusRegistered, GeneratedAt: checked},
	}
	dir := t.TempDir()
	csvPath := filepath.Join(dir, "domains.csv")
	if err := Write(csvPath, rows, false); err != nil {
		t.Fatal(err)
	}
	candidates, err := ReadCandidates(csvPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(candidates) != 2 || candidates[0] != "alpha.com" || candidates[1] != "beta.com" {
		t.Fatalf("unexpected candidates: %#v", candidates)
	}
	txtPath := filepath.Join(dir, "domains.txt")
	if err := Write(txtPath, rows, true); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(txtPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "alpha\nbeta\n" {
		t.Fatalf("unexpected txt: %q", raw)
	}
}

func TestImportXLSXRoundTrip(t *testing.T) {
	rows := []store.Domain{
		{ID: 1, Domain: "alpha.com", Prefix: "alpha", LabelLen: 5, Status: store.StatusAvailable, GeneratedAt: "2026-01-01T00:00:00Z"},
		{ID: 2, Domain: "beta.com", Prefix: "beta", LabelLen: 4, Status: store.StatusRegistered, GeneratedAt: "2026-01-01T00:00:00Z"},
	}
	path := filepath.Join(t.TempDir(), "domains.xlsx")
	if err := Write(path, rows, false); err != nil {
		t.Fatal(err)
	}
	names, err := ReadCandidates(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 2 || names[0] != "alpha.com" || names[1] != "beta.com" {
		t.Fatalf("xlsx import should only read the domain column: %#v", names)
	}
}

func TestImportTXT(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input.txt")
	if err := os.WriteFile(path, []byte("# comment\nAlpha.com\nbeta.com, Alpha.com\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	items, err := ReadCandidates(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0] != "Alpha.com" || items[1] != "beta.com" {
		t.Fatalf("unexpected items: %#v", items)
	}
}
