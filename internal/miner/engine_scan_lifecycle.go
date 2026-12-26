package miner

import (
	"context"
	"errors"
	"time"

	"aidomainminer/internal/logging"
)

func (e *Engine) startScanMode(minScore float64) error {
	logging.Infof("engine start mode=%s min_score=%.1f", ModeScan, minScore)
	e.mu.Lock()
	if e.status == StatusRunning {
		e.mu.Unlock()
		return errors.New("任务正在运行")
	}
	providers, err := e.factory()
	if err != nil {
		e.mu.Unlock()
		return err
	}
	if providers == nil || providers.Checker == nil {
		e.mu.Unlock()
		return errors.New("查询模块未就绪，请检查阿里云设置")
	}
	requeued, err := e.db.RequeueFailedChecks(context.Background())
	if err != nil {
		e.mu.Unlock()
		return err
	}
	logging.Infof("scan requeued failed/unknown count=%d", requeued)
	old := e.providers
	e.providers = providers
	e.mode = ModeScan
	e.scanMinScore = minScore
	e.provider = providers.Checker.Mode()
	e.qps = e.cfg.Get().Aliyun.QPS
	e.errors = 0
	e.lastErr = ""
	if e.startedAt.IsZero() {
		e.startedAt = time.Now()
	}
	e.status = StatusRunning
	e.phase = PhaseQuerying
	e.clearReasoningLocked()
	e.lastMsg = "开始检测待查询域名"
	e.activeSince = time.Now()
	e.runID++
	runID := e.runID
	ctx, cancel := context.WithCancel(context.Background())
	e.ctx = ctx
	e.cancel = cancel
	e.saveLocked()
	e.mu.Unlock()
	logging.Infof("engine running mode=%s provider=%s", ModeScan, e.provider)
	e.publish()
	if old != nil && old.AI != nil {
		old.AI.Close()
	}
	go e.loop(ctx, runID)
	return nil
}

// StartScanningCategory scans every queued domain and then stops by itself,
// which is what the "domain registration check" button needs.
func (e *Engine) StartScanningCategory() error {
	if err := e.startScanMode(0); err != nil {
		return err
	}
	e.mu.Lock()
	e.scanAutoStop = true
	e.lastMsg = "正在检测当前分类全部域名"
	e.mu.Unlock()
	return nil
}

// scanQueuePending reports whether any domain still waits for a lookup.
func (e *Engine) scanQueuePending(ctx context.Context) bool {
	items, err := e.db.PendingForScanAbove(ctx, 1, e.currentScanMinScore())
	return err == nil && len(items) > 0
}

// StopScanOnly ends a category scan after its queue is drained.
func (e *Engine) StopScanOnly() {
	e.mu.Lock()
	e.scanAutoStop = false
	e.mu.Unlock()
	e.Stop()
	e.mu.Lock()
	e.lastMsg = "当前分类检测完成，任务已自动停止"
	e.saveLocked()
	e.mu.Unlock()
	e.publish()
}
