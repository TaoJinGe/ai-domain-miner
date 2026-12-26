package store

import (
	"context"
	"path/filepath"
	"testing"
)

// A database created by the previous version may still hold 0 scores that were
// written when the score parser failed. Opening it must clear those zeros so
// the ordinary AI scoring action can repair them.
func TestMigrationRepairsZeroScores(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	legacy, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	ids := seedDomains(t, legacy)
	if err := legacy.MarkScored(ctx, ids[0], ScoreResult{Score: 0, Meaning: "坏分"}); err != nil {
		t.Fatal(err)
	}
	if _, err := legacy.sql.ExecContext(ctx,
		`UPDATE schema_meta SET value='2' WHERE key='version'`); err != nil {
		t.Fatal(err)
	}
	legacy.Close()

	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	var version string
	if err := reopened.sql.QueryRowContext(ctx,
		`SELECT value FROM schema_meta WHERE key='version'`).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != "3" {
		t.Fatalf("schema not upgraded: %s", version)
	}
	rows, err := reopened.ByIDs(ctx, []int64{ids[0]})
	if err != nil || len(rows) != 1 {
		t.Fatalf("read back: %+v %v", rows, err)
	}
	if rows[0].Score != nil {
		t.Fatalf("legacy zero should be cleared, got %v", *rows[0].Score)
	}
	pending, err := reopened.PendingForScore(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, item := range pending {
		if item.ID == ids[0] {
			found = true
		}
	}
	if !found {
		t.Fatalf("cleared domain must be queued for scoring: %+v", pending)
	}
}
