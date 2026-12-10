package store

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func testDB(t *testing.T) *DB {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func seedDomains(t *testing.T, db *DB) []int64 {
	t.Helper()
	ctx := context.Background()
	inputs := []InsertInput{
		{Full: "alpha.com", Prefix: "alpha", Suffix: ".com", LabelLen: 5, LetterLen: 5, Source: "ai"},
		{Full: "beta.com", Prefix: "beta", Suffix: ".com", LabelLen: 4, LetterLen: 4, Source: "ai"},
		{Full: "gamma.com", Prefix: "gamma", Suffix: ".com", LabelLen: 5, LetterLen: 5, Source: "import"},
	}
	result, err := db.InsertDomains(ctx, inputs)
	if err != nil {
		t.Fatal(err)
	}
	if result.Inserted != 3 {
		t.Fatalf("expected 3 inserted, got %+v", result)
	}
	dup, err := db.InsertDomains(ctx, inputs[:1])
	if err != nil || dup.Duplicates != 1 || dup.Inserted != 0 {
		t.Fatalf("dedupe failed: %+v %v", dup, err)
	}
	return result.IDs
}

func TestStoreFlow(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	ids := seedDomains(t, db)
	if len(ids) != 3 {
		t.Fatalf("ids: %v", ids)
	}
	// Scoring now happens before any registration lookup.
	unscored, err := db.PendingForScore(ctx, 10)
	if err != nil || len(unscored) != 3 {
		t.Fatalf("unscored before scan: %d %v", len(unscored), err)
	}
	for i, id := range ids {
		score := 9.2
		if i == 2 {
			score = 5.0
		}
		if err := db.MarkScored(ctx, id, ScoreResult{Score: score, Meaning: "含义", Reason: "理由", Weakness: "缺点"}); err != nil {
			t.Fatal(err)
		}
	}
	high, err := db.PendingForScanAbove(ctx, 10, 8)
	if err != nil || len(high) != 2 {
		t.Fatalf("only high scores may be scanned: %d %v", len(high), err)
	}
	if err := db.MarkCheckResults(ctx, []CheckUpdate{
		{ID: ids[0], Result: CheckResult{Status: StatusAvailable, Registrable: true, Message: "ok"}},
		{ID: ids[1], Result: CheckResult{Status: StatusRegistered, Message: "in use"}},
	}); err != nil {
		t.Fatal(err)
	}
	page, err := db.ListDomains(ctx, DomainQuery{Tab: TabAvailable, Page: 1, PageSize: 100})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].Domain != "alpha.com" {
		t.Fatalf("available page should only contain registrable alpha: %+v", page)
	}
	unavailable, err := db.ListDomains(ctx, DomainQuery{Tab: TabUnavailable, Page: 1, PageSize: 100})
	if err != nil || unavailable.Total != 1 || unavailable.Items[0].Domain != "beta.com" {
		t.Fatalf("registered domains must leave the scoring tab: %+v %v", unavailable, err)
	}
	unscoredPage, err := db.ListDomains(ctx, DomainQuery{Tab: TabUnscored, Page: 1, PageSize: 100})
	if err != nil || unscoredPage.Total != 0 {
		t.Fatalf("no domain should remain unscored: %+v %v", unscoredPage, err)
	}
	low, err := db.ListDomains(ctx, DomainQuery{Tab: TabLow, Page: 1, PageSize: 100})
	if err != nil || low.Total != 1 || low.Items[0].Domain != "gamma.com" {
		t.Fatalf("low quality tab: %+v %v", low, err)
	}
	stats, err := db.Stats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stats.Generated != 3 || stats.Scanned != 2 || stats.Available != 1 || stats.Unavailable != 1 || stats.Scored != 3 || stats.HighScore != 2 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
}

func TestPromptStaleness(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	ids := seedDomains(t, db)
	if err := db.MarkCheckResults(ctx, []CheckUpdate{{ID: ids[0], Result: CheckResult{Status: StatusAvailable, Registrable: true}}}); err != nil {
		t.Fatal(err)
	}
	p1, created, err := db.EnsurePrompt(ctx, "金融门户，.com")
	if err != nil || !created {
		t.Fatalf("prompt create: %+v %v %v", p1, created, err)
	}
	if err := db.MarkScored(ctx, ids[0], ScoreResult{Score: 8.8, PromptID: p1.ID}); err != nil {
		t.Fatal(err)
	}
	p2, created, err := db.EnsurePrompt(ctx, "面向开发者的 AI 工具，.com")
	if err != nil || !created {
		t.Fatalf("prompt 2 create: %v %v", created, err)
	}
	if err := db.MarkScoreStaleness(ctx, p2.ID); err != nil {
		t.Fatal(err)
	}
	row, err := db.ByIDs(ctx, []int64{ids[0]})
	if err != nil || len(row) != 1 {
		t.Fatalf("by ids: %v %v", row, err)
	}
	if !row[0].ScoreStale || row[0].ScorePromptID != p1.ID {
		t.Fatalf("score should be stale: %+v", row[0])
	}
	if err := db.MarkScoreStaleness(ctx, p1.ID); err != nil {
		t.Fatal(err)
	}
	row, _ = db.ByIDs(ctx, []int64{ids[0]})
	if row[0].ScoreStale {
		t.Fatalf("score should become valid again for the same prompt")
	}
}

func TestFiltersAndQueues(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	ids := seedDomains(t, db)
	if err := db.MarkCheckResults(ctx, []CheckUpdate{
		{ID: ids[0], Result: CheckResult{Status: StatusAvailable, Registrable: true}},
		{ID: ids[1], Result: CheckResult{Status: StatusFailed, Error: "network"}},
	}); err != nil {
		t.Fatal(err)
	}
	page, err := db.ListDomains(ctx, DomainQuery{Tab: TabFailed, Search: "beta", Page: 1, PageSize: 10})
	if err != nil || page.Total != 1 || page.Items[0].Domain != "beta.com" {
		t.Fatalf("failed tab: %+v %v", page, err)
	}
	if err := db.RequeueChecks(ctx, []int64{ids[1]}); err != nil {
		t.Fatal(err)
	}
	status, err := db.DomainStatus(ctx, ids[1])
	if err != nil || status != StatusPending {
		t.Fatalf("requeue: %s %v", status, err)
	}
	scan, score, err := db.QueueCounts(ctx)
	if err != nil || scan != 2 || score != 2 {
		t.Fatalf("queue counts: %d %d %v", scan, score, err)
	}
}

func TestRequeueScoresAllowsRegisteredDomains(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	ids := seedDomains(t, db)
	if err := db.MarkCheckResults(ctx, []CheckUpdate{
		{ID: ids[0], Result: CheckResult{Status: StatusRegistered, Message: "in use"}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.MarkScored(ctx, ids[0], ScoreResult{Score: 0, Meaning: "错分"}); err != nil {
		t.Fatal(err)
	}
	if err := db.RequeueScores(ctx, []int64{ids[0]}); err != nil {
		t.Fatal(err)
	}
	pending, err := db.PendingForScore(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range pending {
		if item.ID == ids[0] {
			return
		}
	}
	t.Fatalf("registered zero-score domain must be requeued, got %+v", pending)
}

func TestListNamesReturnsOnlyDomains(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	seedDomains(t, db)
	names, err := db.ListNames(ctx, DomainQuery{Tab: TabUnscored, Page: 1, PageSize: 10}, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 3 {
		t.Fatalf("expected three names, got %v", names)
	}
	for _, name := range names {
		if !strings.HasSuffix(name, ".com") || strings.ContainsAny(name, " \t") {
			t.Fatalf("unexpected name: %q", name)
		}
	}
}

func TestIDsNeedingCheckSkipsCheckedDomains(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	ids := seedDomains(t, db)
	if err := db.MarkCheckResults(ctx, []CheckUpdate{
		{ID: ids[0], Result: CheckResult{Status: StatusAvailable, Registrable: true}},
	}); err != nil {
		t.Fatal(err)
	}
	pending, err := db.IDsNeedingCheck(ctx, DomainQuery{Tab: TabUnscored, Page: 1, PageSize: 10}, 100)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range pending {
		if id == ids[0] {
			t.Fatalf("already checked domain must not be requeued: %v", pending)
		}
	}
	if len(pending) != 2 {
		t.Fatalf("expected the two unchecked domains, got %v", pending)
	}
}

func TestSaveState(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	if err := db.PutState(ctx, "k", "v"); err != nil {
		t.Fatal(err)
	}
	got, err := db.GetState(ctx, "k")
	if err != nil || got != "v" {
		t.Fatalf("state: %s %v", got, err)
	}
}
