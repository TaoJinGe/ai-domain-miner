package miner

import (
	"context"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"aidomainminer/internal/ai"
	"aidomainminer/internal/checker"
	"aidomainminer/internal/config"
	"aidomainminer/internal/store"
)

type fakeAI struct {
	mu         sync.Mutex
	generated  int
	scoreCalls int
	events     []string
}

func (f *fakeAI) Generate(_ context.Context, req ai.GenerateRequest) ([]ai.DomainCandidate, ai.Usage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.events = append(f.events, "generate")
	items := make([]ai.DomainCandidate, 0, req.Count)
	for i := 0; i < req.Count; i++ {
		n := f.generated
		f.generated++
		items = append(items, ai.DomainCandidate{Domain: fakeWord(n) + ".com", Meaning: "测试词"})
	}
	return items, ai.Usage{PromptTokens: 10, CompletionTokens: 5}, nil
}

func (f *fakeAI) Score(_ context.Context, req ai.ScoreRequest) ([]ai.ScoreItem, ai.Usage, error) {
	f.mu.Lock()
	f.scoreCalls++
	f.events = append(f.events, "score")
	f.mu.Unlock()
	items := make([]ai.ScoreItem, 0, len(req.Items))
	for _, item := range req.Items {
		items = append(items, ai.ScoreItem{
			Domain: item.Domain, Score: 9.2, Scored: true,
			Dimensions: ai.DimensionScores{BusinessFit: 9.2, UserClarity: 9.2, Memorability: 9.2,
				Language: 9.2, Brevity: 9.2, BrandPotential: 9.2},
			Meaning: "测试", Reason: "契合", Weakness: "无",
		})
	}
	return items, ai.Usage{PromptTokens: 30, CompletionTokens: 10}, nil
}

func (f *fakeAI) Close() {}

func (f *fakeAI) calls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.generated
}

func (f *fakeAI) firstEvent() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.events) == 0 {
		return ""
	}
	return f.events[0]
}

func fakeWord(n int) string {
	b := make([]byte, 3)
	for i := 2; i >= 0; i-- {
		b[i] = byte('a' + n%26)
		n /= 26
	}
	return string(b)
}

type fakeChecker struct{}

func (fakeChecker) Check(context.Context, string) checker.Result {
	return checker.Result{Status: checker.StatusAvailable, Registrable: true, Message: "available"}
}
func (fakeChecker) Test(context.Context) error { return nil }
func (fakeChecker) Mode() string               { return "fake" }

type testEnv struct {
	cfg *config.Store
	db  *store.DB
	eng *Engine
	ai  *fakeAI
}

func newTestEnv(t *testing.T, mutate func(*config.Settings)) *testEnv {
	t.Helper()
	dir := t.TempDir()
	paths := config.Paths{ConfigDir: dir, Settings: filepath.Join(dir, "settings.json"), DBPath: filepath.Join(dir, "test.db")}
	cfg, err := config.NewStore(paths)
	if err != nil {
		t.Fatal(err)
	}
	settings := cfg.Get()
	settings.AI.GeneratePerRound = 10
	settings.AI.ScorePerRound = 10
	settings.AI.MinPrefixLen = 2
	settings.AI.MaxPrefixLen = 20
	settings.AI.Suffixes = []string{".com"}
	settings.AI.CustomGeneratePrompt = ""
	if mutate != nil {
		mutate(&settings)
	}
	if _, err := cfg.Save(settings); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(paths.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	aiFake := &fakeAI{}
	eng := NewEngine(db, cfg, func() (*Providers, error) {
		return &Providers{AI: aiFake, Checker: fakeChecker{}}, nil
	}, nil)
	eng.Init(context.Background())
	env := &testEnv{cfg: cfg, db: db, eng: eng, ai: aiFake}
	t.Cleanup(func() {
		eng.Shutdown()
		time.Sleep(100 * time.Millisecond)
		db.Close()
	})
	return env
}

func waitFor(t *testing.T, timeout time.Duration, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("condition not met before timeout")
}

func TestEngineRunsAndStopsAtScanLimit(t *testing.T) {
	env := newTestEnv(t, func(s *config.Settings) {
		s.Limits.MaxScans = 20
		s.Limits.ConsecutiveErrors = 3
	})
	if err := env.eng.Start("金融资讯门户，.com"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, 10*time.Second, func() bool {
		return env.eng.Snapshot().Status == StatusPaused
	})
	stats, err := env.db.Stats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if stats.Generated != 20 || stats.Scanned != 20 || stats.Available != 20 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
	// Mining now scores the batch first, then only scans high-quality names.
	if stats.Scored != 20 || stats.HighScore != 20 {
		t.Fatalf("scoring should happen before scanning: %+v", stats)
	}
	snap := env.eng.Snapshot()
	if snap.Tokens <= 0 || !strings.Contains(snap.LastError, "最大扫描数量") {
		t.Fatalf("unexpected snapshot: %+v", snap)
	}
}

func TestPauseResumeStop(t *testing.T) {
	env := newTestEnv(t, func(s *config.Settings) {
		s.Limits.MaxScans = 0
		s.Limits.MaxTokens = 0
		s.Limits.TargetHighScores = 0
		s.Limits.MaxRuntimeMinutes = 0
	})
	if err := env.eng.Start("开发者工具，.com"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, 6*time.Second, func() bool { return env.ai.calls() >= 3 })
	env.eng.Pause("test pause")
	waitFor(t, 2*time.Second, func() bool { return env.eng.Snapshot().Status == StatusPaused })
	before := env.ai.calls()
	time.Sleep(700 * time.Millisecond)
	if env.ai.calls() != before {
		t.Fatalf("AI called after pause: before=%d after=%d", before, env.ai.calls())
	}
	if err := env.eng.Resume(); err != nil {
		t.Fatal(err)
	}
	waitFor(t, 6*time.Second, func() bool { return env.ai.calls() > before })
	env.eng.Stop()
	if env.eng.Snapshot().Status != StatusStopped {
		t.Fatalf("expected stopped, got %s", env.eng.Snapshot().Status)
	}
}

func TestStatePersistsAcrossRestart(t *testing.T) {
	env := newTestEnv(t, func(s *config.Settings) {
		s.Limits.MaxScans = 3
	})
	if err := env.eng.Start("持久化测试，.com"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, 8*time.Second, func() bool { return env.eng.Snapshot().Status == StatusPaused })
	env.eng.Stop()
	before, err := env.db.Stats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	env.eng.Shutdown()
	time.Sleep(150 * time.Millisecond)
	env.db.Close()

	db2, err := store.Open(env.cfg.Paths().DBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db2.Close()
	eng2 := NewEngine(db2, env.cfg, func() (*Providers, error) {
		return &Providers{AI: &fakeAI{}, Checker: fakeChecker{}}, nil
	}, nil)
	eng2.Init(context.Background())
	state := eng2.Snapshot()
	if state.Status == StatusRunning {
		t.Fatal("restart must never auto-run")
	}
	after, err := db2.Stats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if after.Generated != before.Generated || after.Scanned != before.Scanned {
		t.Fatalf("data not persisted: before=%+v after=%+v", before, after)
	}
	if err := db2.RebuildQueues(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestManualRequeryAndRescore(t *testing.T) {
	env := newTestEnv(t, func(s *config.Settings) { s.Limits.MaxScans = 20 })
	if err := env.eng.Start("手动操作，.com"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, 8*time.Second, func() bool {
		stats, _ := env.db.Stats(context.Background())
		return stats.Scored >= 10
	})
	env.eng.Stop()
	time.Sleep(200 * time.Millisecond)
	page, err := env.db.ListDomains(context.Background(), store.DomainQuery{Tab: store.TabAvailable, Page: 1, PageSize: 10})
	if err != nil || len(page.Items) == 0 {
		t.Fatalf("available rows: %v %v", page, err)
	}
	ids := []int64{page.Items[0].ID}
	if err := env.eng.Requery(context.Background(), ids); err != nil {
		t.Fatal(err)
	}
	waitFor(t, 3*time.Second, func() bool {
		status, _ := env.db.DomainStatus(context.Background(), ids[0])
		return status == store.StatusAvailable
	})
	if err := env.eng.Rescore(context.Background(), ids); err != nil {
		t.Fatal(err)
	}
	waitFor(t, 4*time.Second, func() bool {
		row, _ := env.db.ByIDs(context.Background(), ids)
		return len(row) == 1 && row[0].Score != nil
	})
}
