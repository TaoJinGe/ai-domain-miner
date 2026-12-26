package miner

import (
	"context"
	"testing"
	"time"

	"aidomainminer/internal/config"
	"aidomainminer/internal/store"
)

func TestRescoreRegisteredZeroScore(t *testing.T) {
	env := newTestEnv(t, func(s *config.Settings) {})
	ctx := context.Background()
	res, err := env.db.InsertDomains(ctx, []store.InsertInput{
		{Full: "registeredzero.com", Prefix: "registeredzero", Suffix: ".com", LabelLen: 14, LetterLen: 14},
	})
	if err != nil || res.Inserted != 1 {
		t.Fatalf("seed: %+v %v", res, err)
	}
	id := res.IDs[0]
	if err := env.db.MarkCheckResults(ctx, []store.CheckUpdate{{ID: id, Result: store.CheckResult{
		Status: store.StatusRegistered, Message: "registered",
	}}}); err != nil {
		t.Fatal(err)
	}
	if err := env.db.MarkScored(ctx, id, store.ScoreResult{Score: 0, Meaning: "错分"}); err != nil {
		t.Fatal(err)
	}
	if err := env.eng.Rescore(ctx, []int64{id}); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		rows, err := env.db.ByIDs(ctx, []int64{id})
		if err == nil && len(rows) == 1 && rows[0].Score != nil && *rows[0].Score > 0 {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	rows, _ := env.db.ByIDs(ctx, []int64{id})
	t.Fatalf("registered domain was not re-scored: %+v", rows)
}
