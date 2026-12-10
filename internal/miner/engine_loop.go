package miner

import (
	"context"
	"errors"
	"fmt"
	"time"

	"aidomainminer/internal/ai"
	"aidomainminer/internal/logging"
)

func (e *Engine) loop(ctx context.Context, runID uint64) {
	logging.Infof("miner loop started run=%d mode=%s", runID, e.currentMode())
	for e.canRun(ctx) {
		if !e.checkLimits(ctx) {
			logging.Infof("miner loop stopped by limits run=%d", runID)
			return
		}
		mode := e.currentMode()
		if mode == ModeGenerate {
			e.mu.Lock()
			if e.runID != runID {
				e.mu.Unlock()
				return
			}
			e.setPhaseLocked(PhaseGenerating, "正在持续生成域名…")
			e.mu.Unlock()
			e.publish()
			if err := e.generateRound(ctx); err != nil {
				if ctx.Err() != nil {
					return
				}
				if e.handleRoundError(ctx, err) {
					return
				}
			} else {
				e.resetErrorStreak()
			}
			if !sleepContext(ctx, 800*time.Millisecond) {
				return
			}
			continue
		}
		if mode == ModeScan {
			if !e.checkLimits(ctx) {
				return
			}
			e.mu.Lock()
			if e.runID != runID {
				e.mu.Unlock()
				return
			}
			e.setPhaseLocked(PhaseQuerying, "正在检测待查询域名…")
			e.mu.Unlock()
			e.publish()
			if err := e.scanQueue(ctx); err != nil {
				if ctx.Err() != nil {
					return
				}
				if e.handleRoundError(ctx, err) {
					return
				}
			} else {
				e.resetErrorStreak()
				// A category scan stops once its queue is drained; the mining
				// loop keeps waiting for the next round instead.
				if e.scanAutoStop && !e.scanQueuePending(ctx) {
					e.StopScanOnly()
					return
				}
			}
			if !sleepContext(ctx, 2*time.Second) {
				return
			}
			continue
		}
		if !e.checkLimits(ctx) {
			logging.Infof("miner loop stopped by limits run=%d", runID)
			return
		}
		// Finish the previous backlog before generating anything new: score
		// first, then pay for lookups only on the high-quality names.
		quality := e.cfg.Get().AI.QualityScore
		if counts, err := e.db.TabCounts(ctx, quality); err == nil {
			if counts.Unscored > 0 {
				e.mu.Lock()
				e.setPhaseLocked(PhaseScoring, "正在补做之前未完成的 AI 打分…")
				e.mu.Unlock()
				e.publish()
				if err := e.scoreRound(ctx); err != nil {
					if ctx.Err() != nil {
						return
					}
					if e.handleRoundError(ctx, err) {
						return
					}
				}
				if !sleepContext(ctx, 300*time.Millisecond) {
					return
				}
				continue
			}
			if counts.Query > 0 {
				e.mu.Lock()
				e.setPhaseLocked(PhaseQuerying, "正在补做之前未完成的注册检测…")
				e.mu.Unlock()
				e.publish()
				if err := e.scanQueue(ctx); err != nil {
					if ctx.Err() != nil {
						return
					}
					if e.handleRoundError(ctx, err) {
						return
					}
				}
				if !sleepContext(ctx, 300*time.Millisecond) {
					return
				}
				continue
			}
		}
		e.mu.Lock()
		if e.runID != runID {
			e.mu.Unlock()
			return
		}
		e.setPhaseLocked(PhaseGenerating, "正在调用 AI 生成域名…")
		e.mu.Unlock()
		e.publish()
		logging.Infof("miner phase=generating run=%d", runID)
		if err := e.generateRound(ctx); err != nil {
			if ctx.Err() != nil {
				logging.Infof("miner generate canceled run=%d", runID)
				return
			}
			logging.Errorf("miner generate error run=%d err=%v", runID, err)
			if e.handleRoundError(ctx, err) {
				return
			}
			continue
		}
		if !e.checkLimits(ctx) {
			return
		}
		scoreErr := e.scoreRound(ctx)
		if scoreErr != nil {
			if ctx.Err() != nil {
				return
			}
			if e.handleRoundError(ctx, scoreErr) {
				return
			}
		}
		if !e.checkLimits(ctx) {
			return
		}
		if err := e.scanQueue(ctx); err != nil {
			if ctx.Err() != nil {
				return
			}
			if e.handleRoundError(ctx, err) {
				return
			}
		}
		// A clean full round proves the APIs recovered: reset the streak.
		e.resetErrorStreak()
		e.mu.Lock()
		e.setPhaseLocked(PhaseWaiting, "等待进入下一轮…")
		e.saveLocked()
		e.mu.Unlock()
		e.publish()
		if !sleepContext(ctx, 800*time.Millisecond) {
			return
		}
	}
}

func (e *Engine) handleRoundError(ctx context.Context, err error) bool {
	var apiErr *ai.Error
	fatal := errors.As(err, &apiErr) && apiErr.Fatal
	e.mu.Lock()
	e.errors++
	errorsNow := e.errors
	e.lastErr = err.Error()
	limit := e.cfg.Get().Limits.ConsecutiveErrors
	e.saveLocked()
	e.mu.Unlock()
	e.publish()
	if fatal {
		e.Pause("AI 接口错误，任务已自动暂停：" + err.Error())
		return true
	}
	if limit > 0 && errorsNow >= limit {
		e.Pause(fmt.Sprintf("连续 %d 次 AI 调用失败，可能已触发额度或频率限制，任务已自动暂停；请稍后点击「继续挖掘」重试：%s", errorsNow, err.Error()))
		return true
	}
	logging.Warnf("miner round error (%d/%d), retrying: %v", errorsNow, limit, err)
	_ = sleepContext(ctx, 3*time.Second)
	return false
}

// resetErrorStreak clears the consecutive-failure counter after a clean round.
func (e *Engine) resetErrorStreak() {
	e.mu.Lock()
	if e.errors != 0 || e.lastErr != "" {
		e.errors = 0
		e.lastErr = ""
		e.saveLocked()
	}
	e.mu.Unlock()
}

func (e *Engine) checkLimits(ctx context.Context) bool {
	if ctx.Err() != nil {
		return false
	}
	e.mu.Lock()
	settings := e.cfg.Get()
	elapsed := e.elapsedBase
	if !e.activeSince.IsZero() {
		elapsed += int64(time.Since(e.activeSince).Seconds())
	}
	reason := ""
	switch {
	case settings.Limits.MaxScans > 0 && e.scanned >= int64(settings.Limits.MaxScans):
		reason = fmt.Sprintf("已达到最大扫描数量 %d，任务自动暂停", settings.Limits.MaxScans)
	case settings.Limits.MaxRuntimeMinutes > 0 && elapsed >= int64(settings.Limits.MaxRuntimeMinutes)*60:
		reason = fmt.Sprintf("已达到最大运行时间 %d 分钟，任务自动暂停", settings.Limits.MaxRuntimeMinutes)
	case settings.Limits.TargetHighScores > 0 && e.high >= int64(settings.Limits.TargetHighScores):
		reason = fmt.Sprintf("已达到目标高分域名数量 %d，任务自动暂停", settings.Limits.TargetHighScores)
	case settings.Limits.MaxTokens > 0 && e.tokens >= settings.Limits.MaxTokens:
		reason = fmt.Sprintf("已达到 AI Token 预算 %d，任务自动暂停", settings.Limits.MaxTokens)
	}
	e.mu.Unlock()
	if reason != "" {
		e.Pause(reason)
		return false
	}
	return true
}

func (e *Engine) setLastError(msg string) {
	e.mu.Lock()
	e.lastErr = msg
	e.saveLocked()
	e.mu.Unlock()
	e.publish()
}

func sleepContext(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func (e *Engine) providersOrError() (*Providers, error) {
	e.mu.Lock()
	p := e.providers
	e.mu.Unlock()
	if p == nil || p.AI == nil || p.Checker == nil {
		return nil, errors.New("任务运行资源已释放，请重新开始或继续")
	}
	return p, nil
}
