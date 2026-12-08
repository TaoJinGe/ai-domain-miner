package miner

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"aidomainminer/internal/ai"
	"aidomainminer/internal/config"
	"aidomainminer/internal/store"
)

// failingAI always reports a retryable quota error, like an exhausted API plan.
type failingAI struct {
	mu    sync.Mutex
	calls int
}

func (f *failingAI) Generate(context.Context, ai.GenerateRequest) ([]ai.DomainCandidate, ai.Usage, error) {
	f.mu.Lock()
	f.calls++
	f.mu.Unlock()
	return nil, ai.Usage{}, &ai.Error{Message: "AI 请求过于频繁，正在退避重试", Retryable: true}
}

func (f *failingAI) Score(context.Context, ai.ScoreRequest) ([]ai.ScoreItem, ai.Usage, error) {
	return nil, ai.Usage{}, &ai.Error{Message: "额度不足", Retryable: true}
}

func (f *failingAI) Close() {}

func (f *failingAI) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

func TestStopsAfterConsecutiveAIFailures(t *testing.T) {
	dir := t.TempDir()
	paths := config.Paths{ConfigDir: dir, Settings: dir + "/settings.json", DBPath: dir + "/test.db"}
	cfg, err := config.NewStore(paths)
	if err != nil {
		t.Fatal(err)
	}
	settings := cfg.Get()
	settings.Limits.ConsecutiveErrors = 2
	settings.Limits.MaxScans = 0
	settings.Limits.MaxRuntimeMinutes = 0
	settings.Limits.TargetHighScores = 0
	settings.Limits.MaxTokens = 0
	settings.AI.GeneratePerRound = 5
	if _, err := cfg.Save(settings); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(paths.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	fake := &failingAI{}
	eng := NewEngine(db, cfg, func() (*Providers, error) {
		return &Providers{AI: fake, Checker: fakeChecker{}}, nil
	}, nil)
	eng.Init(context.Background())
	defer eng.Shutdown()

	if err := eng.Start("测试额度限制，.com"); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		if eng.Snapshot().Status == StatusPaused {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	snap := eng.Snapshot()
	if snap.Status != StatusPaused {
		t.Fatalf("should pause after repeated failures, got %+v", snap)
	}
	if !strings.Contains(snap.LastError, "连续") && !strings.Contains(snap.LastError, "额度") {
		t.Fatalf("pause reason should mention the failure streak: %q", snap.LastError)
	}
	callsAtPause := fake.count()
	time.Sleep(1500 * time.Millisecond)
	if fake.count() != callsAtPause {
		t.Fatalf("no further AI calls may happen while paused: %d -> %d", callsAtPause, fake.count())
	}
}
