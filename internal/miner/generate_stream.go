package miner

import (
	"context"
	"fmt"

	"aidomainminer/internal/ai"
	"aidomainminer/internal/config"
	"aidomainminer/internal/logging"
)

type streamingAI interface {
	GenerateStream(context.Context, ai.GenerateRequest, func(ai.DomainCandidate) error) (ai.Usage, error)
}

type reasoningStreamingAI interface {
	GenerateStreamWithReasoning(context.Context, ai.GenerateRequest,
		func(ai.DomainCandidate) error, func(string)) (ai.Usage, error)
}

// generateRoundStream inserts each completed domain immediately, so the UI
// table and generated counter update while the model is still streaming.
func (e *Engine) generateRoundStream(ctx context.Context, streamer streamingAI,
	req ai.GenerateRequest, round int, settings config.AISettings) error {
	var total, inserted, duplicates, filtered int64
	onItem := func(item ai.DomainCandidate) error {
		total++
		inputs := e.normalizeCandidates([]ai.DomainCandidate{item}, settings)
		if len(inputs) == 0 {
			filtered++
			return nil
		}
		result, insertErr := e.db.InsertDomains(ctx, inputs)
		if insertErr != nil {
			return insertErr
		}
		inserted += int64(result.Inserted)
		duplicates += int64(result.Duplicates)
		if result.Inserted == 0 {
			return nil
		}
		e.mu.Lock()
		e.generated += int64(result.Inserted)
		e.lastMsg = fmt.Sprintf("已接收 %d 个符合条件的域名，正在继续生成…", e.generated)
		e.saveLocked()
		e.mu.Unlock()
		e.publish()
		logging.Infof("miner stream inserted round=%d total=%d inserted=%d", round, total, inserted)
		return nil
	}
	var usage ai.Usage
	var err error
	if rs, ok := streamer.(reasoningStreamingAI); ok {
		usage, err = rs.GenerateStreamWithReasoning(ctx, req, onItem, e.noteReasoning)
	} else {
		usage, err = streamer.GenerateStream(ctx, req, onItem)
	}
	e.recordUsage(ctx, "generate", settings.GenerateModelName(), usage)
	if err != nil {
		logging.Errorf("miner stream failed round=%d total=%d inserted=%d err=%v", round, total, inserted, err)
		return err
	}
	if total == 0 {
		return fmt.Errorf("本轮没有产生符合约束的新域名（AI 流式输出为空）")
	}
	e.mu.Lock()
	if inserted < int64(settings.GeneratePerRound/4) || duplicates*3 > inserted {
		e.lowStreak++
	} else {
		e.lowStreak = 0
	}
	if e.lowStreak >= 2 {
		e.styleHint = "最近多轮命中率偏低或重复率偏高。请彻底更换词根与命名方向，优先使用未曾出现过的行业词、自然词和轻度造词，避免同义反复和机械拼接。"
		e.lowStreak = 0
	}
	e.lastMsg = fmt.Sprintf("本轮流式生成 %d 个域名，新增 %d 个，去重 %d 个，格式过滤 %d 个",
		total, inserted, duplicates, filtered)
	e.saveLocked()
	e.mu.Unlock()
	e.publish()
	logging.Infof("miner stream done round=%d total=%d inserted=%d duplicates=%d filtered=%d",
		round, total, inserted, duplicates, filtered)
	return nil
}
