package miner

import (
	"context"
	"errors"
	"fmt"

	"aidomainminer/internal/ai"
	"aidomainminer/internal/config"
	"aidomainminer/internal/domain"
	"aidomainminer/internal/logging"
	"aidomainminer/internal/store"
)

func (e *Engine) generateRound(ctx context.Context) error {
	providers, err := e.providersOrError()
	if err != nil {
		return err
	}
	settings := e.cfg.Get()
	// 提示词里写死的「N 位」在用户没有手动设定长度时生效；选择框设定过则优先。
	if !settings.AI.LengthPinned {
		if n, ok := lengthHint(e.currentPrompt()); ok {
			settings.AI.MinPrefixLen = n
			settings.AI.MaxPrefixLen = n
		}
	}
	recent, _ := e.db.RecentDomainNames(ctx, 120)

	e.mu.Lock()
	e.round++
	round := e.round
	hint := e.styleHint
	e.mu.Unlock()

	req := ai.GenerateRequest{
		UserPrompt:   e.currentPrompt(),
		CustomPrompt: settings.AI.CustomGeneratePrompt,
		Count:        settings.AI.GeneratePerRound,
		Round:        round,
		MinPrefixLen: settings.AI.MinPrefixLen,
		MaxPrefixLen: settings.AI.MaxPrefixLen,
		Suffixes:     settings.AI.Suffixes,
		AllowDigits:  settings.AI.AllowDigits,
		AllowHyphens: settings.AI.AllowHyphens,
		Existing:     recent,
		StyleHint:    hint,
	}
	logging.Infof("miner generate request round=%d model=%s count=%d prompt_len=%d", round,
		settings.AI.GenerateModelName(), req.Count, len(req.UserPrompt))
	if streamer, ok := providers.AI.(streamingAI); ok {
		return e.generateRoundStream(ctx, streamer, req, round, settings.AI)
	}
	var candidates []ai.DomainCandidate
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		items, usage, err := providers.AI.Generate(ctx, req)
		e.recordUsage(ctx, "generate", settings.AI.GenerateModelName(), usage)
		if err != nil {
			lastErr = err
			if isFatalAI(err) {
				return err
			}
			continue
		}
		candidates = items
		lastErr = nil
		break
	}
	if lastErr != nil {
		logging.Errorf("miner generate failed round=%d err=%v", round, lastErr)
		return lastErr
	}
	inputs := e.normalizeCandidates(candidates, settings.AI)
	if len(inputs) == 0 {
		logging.Warnf("miner generate empty round=%d candidates=%d", round, len(candidates))
		e.mu.Lock()
		e.lowStreak++
		e.saveLocked()
		e.mu.Unlock()
		return fmt.Errorf("本轮没有产生符合约束的新域名（AI 输出 %d 个，格式或重复被过滤）", len(candidates))
	}
	result, err := e.db.InsertDomains(ctx, inputs)
	if err != nil {
		return err
	}
	e.mu.Lock()
	e.generated += int64(result.Inserted)
	if result.Inserted < settings.AI.GeneratePerRound/4 || result.Duplicates*3 > result.Inserted {
		e.lowStreak++
	} else {
		e.lowStreak = 0
	}
	if e.lowStreak >= 2 {
		e.styleHint = "最近多轮命中率偏低或重复率偏高。请彻底更换词根与命名方向，优先使用未曾出现过的行业词、自然词和轻度造词，避免同义反复和机械拼接。"
		e.lowStreak = 0
	}
	e.lastMsg = fmt.Sprintf("本轮生成 %d 个域名，新增 %d 个，去重 %d 个，格式过滤 %d 个",
		len(candidates), result.Inserted, result.Duplicates, len(candidates)-len(inputs))
	logging.Infof("miner generate done round=%d candidates=%d inserted=%d duplicates=%d filtered=%d",
		round, len(candidates), result.Inserted, result.Duplicates, len(candidates)-len(inputs))
	e.saveLocked()
	e.mu.Unlock()
	e.publish()
	return nil
}

func (e *Engine) normalizeCandidates(items []ai.DomainCandidate, settings config.AISettings) []store.InsertInput {
	constraints := domain.Constraints{
		Suffixes:     settings.Suffixes,
		MinPrefixLen: settings.MinPrefixLen,
		MaxPrefixLen: settings.MaxPrefixLen,
		AllowDigits:  settings.AllowDigits,
		AllowHyphens: settings.AllowHyphens,
	}
	out := make([]store.InsertInput, 0, len(items))
	seen := make(map[string]bool, len(items))
	promptID := e.currentPromptID()
	for _, item := range items {
		n, err := domain.Normalize(item.Domain, constraints)
		if err != nil || seen[n.Full] {
			continue
		}
		seen[n.Full] = true
		out = append(out, store.InsertInput{
			Full: n.Full, Prefix: n.Prefix, Suffix: n.Suffix,
			LabelLen: n.LabelLen, LetterLen: n.LetterLen,
			PromptID: promptID, Source: "ai",
		})
	}
	return out
}

func (e *Engine) currentPromptID() int64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.promptID
}

func (e *Engine) currentPrompt() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.prompt
}

func (e *Engine) recordUsage(ctx context.Context, kind, model string, usage ai.Usage) {
	if usage.Total() <= 0 {
		return
	}
	e.mu.Lock()
	e.tokens += usage.Total()
	promptID := e.promptID
	e.saveLocked()
	e.mu.Unlock()
	_ = e.db.RecordTokenUsage(context.Background(), promptID, kind, model, usage.PromptTokens, usage.CompletionTokens)
}

func isFatalAI(err error) bool {
	var apiErr *ai.Error
	return errors.As(err, &apiErr) && apiErr.Fatal
}
