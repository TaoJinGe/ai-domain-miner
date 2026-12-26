package miner

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"aidomainminer/internal/ai"
	"aidomainminer/internal/config"
	"aidomainminer/internal/logging"
	"aidomainminer/internal/quality"
	"aidomainminer/internal/store"
)

func (e *Engine) scoreRound(ctx context.Context) error {
	providers, err := e.providersOrError()
	if err != nil {
		return err
	}
	settings := e.cfg.Get()
	items, err := e.db.PendingForScore(ctx, settings.AI.ScorePerRound)
	if err != nil || len(items) == 0 {
		return err
	}
	e.mu.Lock()
	e.setPhaseLocked(PhaseScoring, fmt.Sprintf("正在调用 AI 评分（本批 %d 个）…", len(items)))
	e.mu.Unlock()
	e.publish()
	return e.scoreItems(ctx, providers, items)
}

func (e *Engine) scoreItems(ctx context.Context, providers *Providers, items []store.Domain) error {
	settings := e.cfg.Get()
	concurrency := settings.AI.Concurrency
	if concurrency < 1 {
		concurrency = 1
	}
	if concurrency > 16 {
		concurrency = 16
	}
	chunkSize := settings.AI.ScorePerRound
	if chunkSize < 1 || chunkSize > 10 {
		chunkSize = 10
	}
	chunks := splitDomainsBySize(items, chunkSize)
	if concurrency > len(chunks) {
		concurrency = len(chunks)
	}
	results := make([]batchOutcome, len(chunks))
	var wg sync.WaitGroup
	sem := make(chan struct{}, concurrency)
	for i, chunk := range chunks {
		wg.Add(1)
		go func(index int, part []store.Domain) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[index] = e.scoreChunk(ctx, providers, part, settings.AI)
		}(i, chunk)
	}
	wg.Wait()

	var marked, highCount int64
	var missing []int64
	var firstErr error
	for _, result := range results {
		marked += result.marked
		highCount += result.high
		missing = append(missing, result.missing...)
		if result.err != nil && firstErr == nil {
			firstErr = result.err
		}
	}
	e.mu.Lock()
	e.scored += marked
	e.high += highCount
	// Keep the consecutive-failure streak; a clean round resets it in loop().
	e.lastMsg = fmt.Sprintf("完成 %d 个域名评分，其中 9 分以上 %d 个；本轮 %d 个未获评分已延后", marked, highCount, len(missing))
	logging.Infof("score batch done marked=%d high=%d missing=%d chunks=%d", marked, highCount, len(missing), len(chunks))
	e.saveLocked()
	e.mu.Unlock()
	e.publish()
	if marked == 0 {
		if firstErr != nil {
			return firstErr
		}
		return fmt.Errorf("AI 评分未覆盖本批域名，稍后重试")
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return nil
}

func (e *Engine) scoreChunk(ctx context.Context, providers *Providers, items []store.Domain, settings config.AISettings) batchOutcome {
	outcome := batchOutcome{}
	candidates := make([]ai.DomainCandidate, 0, len(items))
	byDomain := make(map[string]store.Domain, len(items))
	for _, item := range items {
		candidates = append(candidates, ai.DomainCandidate{Domain: item.Domain})
		byDomain[item.Domain] = item
	}
	req := ai.ScoreRequest{
		UserPrompt: e.currentPrompt(), CustomPrompt: settings.CustomScorePrompt, Items: candidates,
	}
	scores, usage, err := e.scoreWithRetry(ctx, providers, req)
	e.recordUsage(ctx, "score", settings.ScoreModelName(), usage)
	if err != nil {
		outcome.err = err
		return outcome
	}
	rules := quality.RuleSet{
		Suffixes: settings.Suffixes, MinLength: settings.MinPrefixLen, MaxLength: settings.MaxPrefixLen,
		AllowDigits: settings.AllowDigits, AllowHyphen: settings.AllowHyphens,
	}
	for i := range scores {
		// Hard rules are a deterministic guard rail, not a scoring formula:
		// they flag the domain and are recorded, but the model's own 0-10
		// score is kept untouched.
		if hard := quality.Validate(scores[i].Domain, rules); !hard.Qualified {
			scores[i].Qualified = false
			note := "硬性要求不合格: " + hard.Reason
			if scores[i].Weaknesses == "" {
				scores[i].Weaknesses = note
			} else {
				scores[i].Weaknesses = note + "；" + scores[i].Weaknesses
			}
		}
	}
	if ctx.Err() != nil {
		outcome.err = ctx.Err()
		return outcome
	}
	final := make(map[string]ai.ScoreItem, len(scores))
	for _, s := range scores {
		item, ok := byDomain[s.Domain]
		if !ok || item.Score != nil {
			continue
		}
		// Only persist a score the model really produced. A missing or
		// unparseable answer stays queued so the next round can retry it.
		if !s.Scored {
			continue
		}
		final[s.Domain] = s
	}
	for domain := range byDomain {
		if _, ok := final[domain]; !ok {
			outcome.missing = append(outcome.missing, byDomain[domain].ID)
		}
	}

	secondScores := map[string]float64{}
	if settings.ReviewHighScores {
		high := make([]ai.DomainCandidate, 0)
		for _, s := range scores {
			if s.Score >= settings.ReviewThreshold {
				high = append(high, ai.DomainCandidate{Domain: s.Domain})
			}
		}
		if len(high) > 0 {
			reviewReq := req
			reviewReq.Review = true
			reviewReq.Items = high
			review, reviewUsage, rerr := e.scoreWithRetry(ctx, providers, reviewReq)
			e.recordUsage(ctx, "score_review", settings.ScoreModelName(), reviewUsage)
			if rerr == nil {
				for _, s := range review {
					secondScores[s.Domain] = s.Score
				}
			}
		}
	}

	perDomainTokens := int64(0)
	if len(final) > 0 {
		perDomainTokens = (usage.Total() + 1) / int64(len(final))
	}
	promptID := e.currentPromptID()
	for domain, s := range final {
		if ctx.Err() != nil {
			break
		}
		item := byDomain[domain]
		score := s.Score
		var second *float64
		if v, ok := secondScores[domain]; ok {
			second = &v
			if v < score {
				score = v
			}
		}
		detail, _ := json.Marshal(s)
		qualified := s.Qualified
		initial := s.InitialScore
		reviewScore := s.ReviewScore
		confidence := s.Confidence
		reviewPassed := s.ReviewPassed
		if second != nil {
			reviewScore = *second
			reviewPassed = *second >= s.InitialScore-0.1
		}
		s.Score = score
		s.ReviewScore = reviewScore
		s.ReviewPassed = reviewPassed
		s.RuleVersion = quality.RuleVersion
		detail, _ = json.Marshal(s)
		if err := e.db.MarkScored(context.Background(), item.ID, store.ScoreResult{
			Score: score, Meaning: s.Meaning, Reason: s.Strengths, Weakness: s.Weaknesses,
			PromptID: promptID, Tokens: perDomainTokens, SecondScore: second,
			InitialScore: &initial, ReviewScore: &reviewScore, Confidence: &confidence,
			Qualified: &qualified, ReviewPassed: &reviewPassed,
			RuleVersion: quality.RuleVersion, Detail: string(detail),
		}); err != nil {
			if outcome.err == nil {
				outcome.err = err
			}
			continue
		}
		outcome.marked++
		if score >= 9 {
			outcome.high++
		}
	}
	if len(outcome.missing) > 0 {
		_ = e.db.DeferScoreQueue(context.Background(), outcome.missing)
	}
	return outcome
}

type batchOutcome struct {
	marked  int64
	high    int64
	missing []int64
	err     error
}

type reasoningScorer interface {
	ScoreStream(context.Context, ai.ScoreRequest, func(string)) ([]ai.ScoreItem, ai.Usage, error)
}

func splitDomainsBySize(items []store.Domain, size int) [][]store.Domain {
	if size < 1 {
		size = 1
	}
	out := make([][]store.Domain, 0, (len(items)+size-1)/size)
	for start := 0; start < len(items); start += size {
		end := start + size
		if end > len(items) {
			end = len(items)
		}
		out = append(out, items[start:end])
	}
	return out
}

func (e *Engine) scoreWithRetry(ctx context.Context, providers *Providers, req ai.ScoreRequest) ([]ai.ScoreItem, ai.Usage, error) {
	var lastErr error
	var total ai.Usage
	for attempt := 0; attempt < 2; attempt++ {
		var items []ai.ScoreItem
		var usage ai.Usage
		var err error
		if scorer, ok := providers.AI.(reasoningScorer); ok {
			items, usage, err = scorer.ScoreStream(ctx, req, e.noteReasoning)
		} else {
			items, usage, err = providers.AI.Score(ctx, req)
		}
		total.PromptTokens += usage.PromptTokens
		total.CompletionTokens += usage.CompletionTokens
		if err == nil {
			return items, total, nil
		}
		lastErr = err
		logging.Warnf("ai.score attempt=%d count=%d err=%v", attempt+1, len(req.Items), err)
		if isFatalAI(err) || ctx.Err() != nil {
			return nil, total, err
		}
	}
	return nil, total, lastErr
}
