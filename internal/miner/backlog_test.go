package miner

import (
	"context"
	"testing"
	"time"

	"aidomainminer/internal/config"
	"aidomainminer/internal/store"
)

func TestBacklogScoredBeforeNewGeneration(t *testing.T) {
	env := newTestEnv(t, func(s *config.Settings) {
		s.Limits.MaxScans = 2
		s.AI.GeneratePerRound = 5
		s.AI.ScorePerRound = 10
	})
	ctx := context.Background()
	seeded, err := env.db.InsertDomains(ctx, []store.InsertInput{
		{Full: "legacyalpha.com", Prefix: "legacyalpha", Suffix: ".com", LabelLen: 11, LetterLen: 11},
		{Full: "legacybeta.com", Prefix: "legacybeta", Suffix: ".com", LabelLen: 10, LetterLen: 10},
	})
	if err != nil || seeded.Inserted != 2 {
		t.Fatalf("seed legacy backlog: %+v %v", seeded, err)
	}
	if err := env.eng.Start("遗留数据补做测试，.com"); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if env.eng.Snapshot().Status == StatusPaused {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if first := env.ai.firstEvent(); first != "score" {
		t.Fatalf("backlog must be scored before generating new names, first AI event=%q", first)
	}
	rows, err := env.db.ByIDs(ctx, seeded.IDs)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("expected seeded backlog, got %+v", rows)
	}
	for _, item := range rows {
		if item.Score == nil {
			t.Fatalf("legacy domain %s should be scored before generating", item.Domain)
		}
	}
}
