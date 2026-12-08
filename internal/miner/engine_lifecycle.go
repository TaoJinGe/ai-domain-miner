package miner

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"aidomainminer/internal/config"
	"aidomainminer/internal/logging"
	"aidomainminer/internal/store"
)

func (e *Engine) Init(ctx context.Context) {
	if err := e.db.RebuildQueues(ctx); err != nil {
		e.setLastError("恢复待处理队列失败: " + err.Error())
	}
	raw, err := e.db.GetState(ctx, "miner_state")
	if err == nil && raw != "" {
		var snap Snapshot
		if json.Unmarshal([]byte(raw), &snap) == nil {
			e.restore(snap)
		}
	}
	e.mu.Lock()
	if e.promptID > 0 {
		if p, err := e.db.PromptByID(ctx, e.promptID); err == nil {
			e.prompt = p.Content
		}
	}
	if e.status == StatusRunning {
		e.status = StatusPaused
		e.phase = PhasePaused
		e.lastErr = "上次运行未正常结束，已恢复为暂停状态；未完成任务已重新入队"
	}
	if e.status == "" {
		e.status = StatusIdle
		e.phase = PhaseWaiting
	}
	e.startedAt = time.Now()
	e.saveLocked()
	e.mu.Unlock()
	e.publish()
}

func (e *Engine) restore(snap Snapshot) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.status = snap.Status
	e.mode = snap.Mode
	e.phase = snap.Phase
	e.promptID = snap.PromptID
	e.round = snap.Round
	e.generated = snap.Generated
	e.scanned = snap.Scanned
	e.scored = snap.Scored
	e.high = snap.HighScore
	e.tokens = snap.Tokens
	e.errors = snap.ConsecutiveErrors
	e.lastErr = snap.LastError
	e.lastMsg = snap.LastMessage
	e.provider = snap.Provider
	e.qps = snap.QPS
	e.elapsedBase = snap.ElapsedSeconds
	if snap.StartedAt != "" {
		if t, err := time.Parse(time.RFC3339, snap.StartedAt); err == nil {
			e.startedAt = t
		}
	}
}

func (e *Engine) Start(prompt string) error {
	return e.start(prompt, true)
}

func (e *Engine) StartGeneration(prompt string) error {
	return e.startMode(prompt, ModeGenerate, true)
}

func (e *Engine) StartScanning() error {
	return e.startScanMode(0)
}

func (e *Engine) StartScanningAbove(minScore float64) error {
	return e.startScanMode(minScore)
}

func (e *Engine) Resume() error {
	settings := e.cfg.Get()
	prompt := strings.TrimSpace(settings.LastPrompt)
	if prompt == "" {
		prompt = e.currentPrompt()
	}
	if prompt == "" {
		return errors.New("没有可继续的提示词")
	}
	return e.start(prompt, false)
}

func (e *Engine) start(prompt string, reset bool) error {
	return e.startMode(prompt, ModeMining, reset)
}

func (e *Engine) startMode(prompt string, mode string, reset bool) error {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" {
		return errors.New("请输入提示词后再开始挖掘")
	}
	logging.Infof("engine start mode=%s prompt_len=%d reset=%v", mode, len(prompt), reset)
	e.mu.Lock()
	if e.status == StatusRunning {
		e.mu.Unlock()
		return errors.New("挖掘任务正在运行")
	}
	providers, err := e.factory()
	if err != nil {
		e.mu.Unlock()
		return err
	}
	if providers == nil || providers.AI == nil {
		if providers != nil && providers.Checker == nil {
			e.mu.Unlock()
			return errors.New("查询模块未就绪，请检查阿里云设置")
		}
		e.mu.Unlock()
		return errors.New("尚未配置 AI API Key，请在设置中填写并测试连接")
	}
	if mode == ModeMining && providers.Checker == nil {
		e.mu.Unlock()
		return errors.New("查询模块未就绪，请检查阿里云设置")
	}
	p, err := e.preparePrompt(prompt)
	if err != nil {
		providers.AI.Close()
		e.mu.Unlock()
		return err
	}
	old := e.providers
	e.providers = providers
	e.mode = mode
	e.scanMinScore = 0
	if mode == ModeMining {
		// Mining scores first and only pays for lookups on high-quality names.
		e.scanMinScore = e.cfg.Get().AI.QualityScore
	}
	if providers.Checker != nil {
		e.provider = providers.Checker.Mode()
	} else {
		e.provider = "ai"
	}
	e.qps = e.cfg.Get().Aliyun.QPS
	e.prompt = prompt
	e.promptID = p.ID
	e.errors = 0
	e.lastErr = ""
	if reset || e.status == StatusIdle || e.status == StatusStopped {
		e.generated, e.scanned, e.scored, e.high, e.tokens = 0, 0, 0, 0, 0
		e.round = 0
		e.elapsedBase = 0
		e.startedAt = time.Now()
	}
	e.status = StatusRunning
	e.phase = PhaseWaiting
	e.clearReasoningLocked()
	e.lastMsg = "任务已开始"
	e.activeSince = time.Now()
	e.runID++
	runID := e.runID
	ctx, cancel := context.WithCancel(context.Background())
	e.ctx = ctx
	e.cancel = cancel
	e.saveLocked()
	e.mu.Unlock()
	logging.Infof("engine running mode=%s provider=%s model=%s generate_model=%s", mode, e.provider,
		e.cfg.Get().AI.Model, e.cfg.Get().AI.GenerateModelName())
	e.publish()
	if old != nil && old.AI != nil {
		old.AI.Close()
	}
	go e.loop(ctx, runID)
	return nil
}

func (e *Engine) preparePrompt(prompt string) (store.Prompt, error) {
	ctx := context.Background()
	p, created, err := e.db.EnsurePrompt(ctx, prompt)
	if err != nil {
		return p, err
	}
	settings := e.cfg.Get()
	if created || settings.ActivePromptID != p.ID {
		if err := e.db.MarkScoreStaleness(ctx, p.ID); err != nil {
			return p, err
		}
		_ = e.db.SetActivePromptID(ctx, p.ID)
		_, err = e.cfg.Update(func(s *config.Settings) error {
			s.ActivePromptID = p.ID
			s.LastPrompt = prompt
			return nil
		})
		return p, err
	}
	if settings.LastPrompt != prompt {
		_, err = e.cfg.Update(func(s *config.Settings) error {
			s.LastPrompt = prompt
			return nil
		})
	}
	return p, err
}

func (e *Engine) Pause(reason string) {
	e.mu.Lock()
	if e.status != StatusRunning {
		e.mu.Unlock()
		return
	}
	if e.cancel != nil {
		e.cancel()
	}
	e.status = StatusPaused
	e.phase = PhasePaused
	e.clearReasoningLocked()
	e.accumulateLocked()
	if reason != "" {
		e.lastErr = reason
	}
	e.lastMsg = "已暂停"
	e.saveLocked()
	provider := e.providers
	e.providers = nil
	e.mu.Unlock()
	if provider != nil && provider.AI != nil {
		provider.AI.Close()
	}
	e.publish()
}

func (e *Engine) Stop() {
	e.mu.Lock()
	if e.cancel != nil {
		e.cancel()
	}
	e.status = StatusStopped
	e.phase = PhaseWaiting
	e.clearReasoningLocked()
	e.accumulateLocked()
	e.lastMsg = "已停止"
	e.saveLocked()
	provider := e.providers
	e.providers = nil
	e.mu.Unlock()
	if provider != nil && provider.AI != nil {
		provider.AI.Close()
	}
	e.publish()
}

func (e *Engine) Sleep() {
	e.mu.Lock()
	if e.cancel != nil {
		e.cancel()
	}
	e.accumulateLocked()
	e.status = StatusSleeping
	e.phase = PhasePaused
	e.lastMsg = "已进入托盘休眠，任务暂停"
	e.saveLocked()
	provider := e.providers
	e.providers = nil
	e.mu.Unlock()
	if provider != nil && provider.AI != nil {
		provider.AI.Close()
	}
	e.publish()
}

// WakePaused converts tray sleep back to a normal paused state. It never
// resumes API work automatically.
func (e *Engine) WakePaused() {
	e.mu.Lock()
	if e.status != StatusSleeping {
		e.mu.Unlock()
		return
	}
	e.status = StatusPaused
	e.phase = PhasePaused
	e.lastMsg = "窗口已恢复，任务保持暂停"
	e.saveLocked()
	e.mu.Unlock()
	e.publish()
}

func (e *Engine) Shutdown() {
	e.Stop()
}

func (e *Engine) accumulateLocked() {
	if e.status == StatusRunning && !e.activeSince.IsZero() {
		e.elapsedBase += int64(time.Since(e.activeSince).Seconds())
		e.activeSince = time.Time{}
	}
}
