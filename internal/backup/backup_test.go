package backup

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"aidomainminer/internal/config"
	"aidomainminer/internal/store"
)

func makeDB(t *testing.T) *store.DB {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "source.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	_, err = db.InsertDomains(context.Background(), []store.InsertInput{
		{Full: "alpha.com", Prefix: "alpha", Suffix: ".com", LabelLen: 5, LetterLen: 5},
		{Full: "beta.com", Prefix: "beta", Suffix: ".com", LabelLen: 4, LetterLen: 4},
	})
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func TestBackupRoundTrip(t *testing.T) {
	db := makeDB(t)
	cfg := config.Defaults()
	cfg.Aliyun.AccessKeyID = "should-not-be-backed-up"
	archive := filepath.Join(t.TempDir(), "backup.zip")
	info, err := Create(context.Background(), db, cfg, "0.1.0", archive)
	if err != nil {
		t.Fatal(err)
	}
	if info.Domains != 2 || info.SizeBytes == 0 {
		t.Fatalf("unexpected info: %+v", info)
	}
	inspected, err := Inspect(archive)
	if err != nil {
		t.Fatal(err)
	}
	if inspected.Domains != 2 || inspected.Schema != store.SchemaVersion {
		t.Fatalf("unexpected inspection: %+v", inspected)
	}
	restoredSettings, err := ReadSettings(archive)
	if err != nil {
		t.Fatal(err)
	}
	if restoredSettings == nil || restoredSettings.Aliyun.AccessKeyID != "" {
		t.Fatalf("sensitive settings leaked into backup: %+v", restoredSettings)
	}
}

func TestMergeAndReplace(t *testing.T) {
	source := makeDB(t)
	archive := filepath.Join(t.TempDir(), "backup.zip")
	if _, err := Create(context.Background(), source, config.Defaults(), "0.1.0", archive); err != nil {
		t.Fatal(err)
	}
	dbPath, err := ExtractDatabase(archive)
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(filepath.Dir(dbPath))

	target, err := store.Open(filepath.Join(t.TempDir(), "target.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer target.Close()
	if _, err := target.InsertDomains(context.Background(), []store.InsertInput{
		{Full: "local.com", Prefix: "local", Suffix: ".com", LabelLen: 5, LetterLen: 5},
	}); err != nil {
		t.Fatal(err)
	}
	imported, err := target.MergeSource(context.Background(), dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if imported != 2 {
		t.Fatalf("expected 2 merged rows, got %d", imported)
	}
	stats, err := target.Stats(context.Background())
	if err != nil || stats.Generated != 3 {
		t.Fatalf("merge stats: %+v %v", stats, err)
	}
	if err := target.ReplaceFrom(context.Background(), dbPath); err != nil {
		t.Fatal(err)
	}
	stats, err = target.Stats(context.Background())
	if err != nil || stats.Generated != 2 {
		t.Fatalf("replace stats: %+v %v", stats, err)
	}
}
