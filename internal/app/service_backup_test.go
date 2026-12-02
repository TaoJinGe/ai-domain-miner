package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"aidomainminer/internal/backup"
	"aidomainminer/internal/config"
	"aidomainminer/internal/credentials"
	"aidomainminer/internal/miner"
	"aidomainminer/internal/store"
)

func TestServiceRestoreMergeAndReplace(t *testing.T) {
	root := t.TempDir()
	paths := config.Paths{
		ConfigDir: root,
		DataDir:   filepath.Join(root, "data"),
		BackupDir: filepath.Join(root, "backups"),
		DBPath:    filepath.Join(root, "data", "domains.db"),
		Settings:  filepath.Join(root, "settings.json"),
	}
	if err := os.MkdirAll(paths.BackupDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.NewStore(paths)
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(paths.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	c := &Controller{
		Paths: paths, Config: cfg, DB: db, Creds: credentials.NewManager(), Version: "test",
	}
	c.Hub = newEventHub(db)
	c.Engine = miner.NewEngine(db, cfg, nil, c.Hub.Publish)
	c.Engine.Init(context.Background())
	c.Hub.Start()
	t.Cleanup(func() {
		c.Engine.Shutdown()
		c.Hub.Close()
		db.Close()
	})
	svc := NewService(c)

	source, err := store.Open(filepath.Join(root, "source.db"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = source.InsertDomains(context.Background(), []store.InsertInput{
		{Full: "restoreda.com", Prefix: "restoreda", Suffix: ".com", LabelLen: 9, LetterLen: 9},
		{Full: "restoredb.com", Prefix: "restoredb", Suffix: ".com", LabelLen: 9, LetterLen: 9},
	})
	if err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(root, "backup.zip")
	if _, err := backup.Create(context.Background(), source, config.Defaults(), "test", archive); err != nil {
		t.Fatal(err)
	}
	source.Close()

	if _, err := db.InsertDomains(context.Background(), []store.InsertInput{
		{Full: "local.com", Prefix: "local", Suffix: ".com", LabelLen: 5, LetterLen: 5},
	}); err != nil {
		t.Fatal(err)
	}
	merged, err := svc.RestoreBackup(archive, "merge")
	if err != nil {
		t.Fatal(err)
	}
	if merged.Imported != 2 {
		t.Fatalf("unexpected merged rows: %+v", merged)
	}
	stats, err := db.Stats(context.Background())
	if err != nil || stats.Generated != 3 {
		t.Fatalf("merge stats: %+v %v", stats, err)
	}
	replaced, err := svc.RestoreBackup(archive, "replace")
	if err != nil {
		t.Fatal(err)
	}
	if replaced.SafetyBackup == "" {
		t.Fatal("replace must create a safety backup first")
	}
	if _, err := os.Stat(replaced.SafetyBackup); err != nil {
		t.Fatalf("safety backup missing: %v", err)
	}
	stats, err = db.Stats(context.Background())
	if err != nil || stats.Generated != 2 {
		t.Fatalf("replace stats: %+v %v", stats, err)
	}
}
