package miner

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Requery queues selected domains and, when idle, runs a one-off query without
// starting the continuous mining loop.
func (e *Engine) Requery(ctx context.Context, ids []int64) error {
	ids = normalizeIDs(ids)
	if len(ids) == 0 {
		return fmt.Errorf("没有有效的域名 ID")
	}
	if e.Snapshot().Status == StatusRunning {
		if err := e.db.RequeueChecks(ctx, ids); err != nil {
			return err
		}
		e.publish()
		return nil
	}
	if err := e.db.RequeueChecks(ctx, ids); err != nil {
		return err
	}
	providers, err := e.factory()
	if err != nil {
		return err
	}
	e.mu.Lock()
	e.phase = PhaseQuerying
	e.lastMsg = "正在手动重新查询域名…"
	e.saveLocked()
	e.mu.Unlock()
	e.publish()
	go e.manualChecks(ids, providers)
	return nil
}

func (e *Engine) manualChecks(ids []int64, providers *Providers) {
	if providers.AI != nil {
		defer providers.AI.Close()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	settings := e.cfg.Get()
	workers := settings.Aliyun.Concurrency
	if workers < 1 {
		workers = 1
	}
	limiter := newLimiter(settings.Aliyun.QPS)
	remaining := ids
	for len(remaining) > 0 {
		items, err := e.db.PendingOrUnscoredByIDs(ctx, remaining, false)
		if err != nil || len(items) == 0 {
			break
		}
		outcomes := e.runCheckBatch(ctx, providers.Checker, items, workers, limiter)
		if len(outcomes) == 0 {
			break
		}
		fatalMessage, err := e.saveCheckOutcomes(outcomes)
		if err != nil {
			e.setLastError("手动重新查询失败: " + err.Error())
			break
		}
		if fatalMessage != "" {
			e.setLastError("阿里云认证、余额或权限异常: " + fatalMessage)
			break
		}
		done := map[int64]bool{}
		for _, o := range outcomes {
			done[o.id] = true
		}
		next := make([]int64, 0, len(remaining))
		for _, id := range remaining {
			if !done[id] {
				next = append(next, id)
			}
		}
		if len(next) == len(remaining) {
			break
		}
		remaining = next
	}
	e.mu.Lock()
	e.phase = PhaseWaiting
	e.lastMsg = "手动重新查询完成"
	e.saveLocked()
	e.mu.Unlock()
	e.publish()
}

// Rescore queues selected domains and performs a one-off AI review when idle.
func (e *Engine) Rescore(ctx context.Context, ids []int64) error {
	ids = normalizeIDs(ids)
	if len(ids) == 0 {
		return fmt.Errorf("没有有效的域名 ID")
	}
	if e.Snapshot().Status == StatusRunning {
		if err := e.db.RequeueScores(ctx, ids); err != nil {
			return err
		}
		e.publish()
		return nil
	}
	if e.currentPrompt() == "" {
		e.mu.Lock()
		e.prompt = e.cfg.Get().LastPrompt
		e.mu.Unlock()
	}
	providers, err := e.factory()
	if err != nil {
		return err
	}
	if providers == nil || providers.AI == nil {
		return fmt.Errorf("尚未配置 AI API Key，无法重新评分")
	}
	if err := e.db.RequeueScores(ctx, ids); err != nil {
		providers.AI.Close()
		return err
	}
	items, err := e.db.PendingOrUnscoredByIDs(ctx, ids, true)
	if err != nil {
		providers.AI.Close()
		return err
	}
	if len(items) == 0 {
		providers.AI.Close()
		return fmt.Errorf("所选域名都已有评分或已不存在")
	}
	e.mu.Lock()
	e.phase = PhaseScoring
	e.clearReasoningLocked()
	e.lastMsg = "正在手动重新评分…"
	e.saveLocked()
	e.mu.Unlock()
	e.publish()
	runCtx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	e.mu.Lock()
	e.scoreCancel = cancel
	e.mu.Unlock()
	go func() {
		defer providers.AI.Close()
		defer cancel()
		defer func() {
			e.mu.Lock()
			e.scoreCancel = nil
			e.mu.Unlock()
		}()
		err := e.scoreItems(runCtx, providers, items)
		if errors.Is(err, context.Canceled) {
			return
		}
		if err != nil {
			e.setLastError("手动重新评分失败: " + err.Error())
		}
		e.mu.Lock()
		e.phase = PhaseWaiting
		if err == nil {
			e.lastMsg = "手动重新评分完成"
		}
		e.saveLocked()
		e.mu.Unlock()
		e.publish()
	}()
	return nil
}

// CancelScoring stops a manual batch score and cancels the in-flight AI
// request. It returns false when no manual score is running.
func (e *Engine) CancelScoring() bool {
	e.mu.Lock()
	cancel := e.scoreCancel
	if cancel == nil {
		e.mu.Unlock()
		return false
	}
	e.scoreCancel = nil
	e.clearReasoningLocked()
	e.phase = PhaseWaiting
	e.lastMsg = "已停止批量打分"
	e.saveLocked()
	e.mu.Unlock()
	cancel()
	e.publish()
	return true
}

func normalizeIDs(ids []int64) []int64 {
	out := make([]int64, 0, len(ids))
	seen := map[int64]bool{}
	for _, id := range ids {
		if id > 0 && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}
