package miner

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"

	"aidomainminer/internal/checker"
	"aidomainminer/internal/logging"
	"aidomainminer/internal/store"
)

type checkOutcome struct {
	id     int64
	domain string
	result checker.Result
}

func (e *Engine) scanQueue(ctx context.Context) error {
	providers, err := e.providersOrError()
	if err != nil {
		return err
	}
	settings := e.cfg.Get()
	workers := settings.Aliyun.Concurrency
	if workers < 1 {
		workers = 1
	}
	if workers > 32 {
		workers = 32
	}
	batchSize := workers * 2
	if batchSize < 8 {
		batchSize = 8
	}
	if batchSize > 64 {
		batchSize = 64
	}
	limiter := newLimiter(settings.Aliyun.QPS)
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		items, err := e.db.PendingForScanAbove(ctx, batchSize, e.currentScanMinScore())
		if err != nil {
			return err
		}
		if len(items) == 0 {
			return nil
		}
		e.mu.Lock()
		e.setPhaseLocked(PhaseQuerying, fmt.Sprintf("正在查询域名注册状态（本批 %d 个）…", len(items)))
		e.mu.Unlock()
		e.publish()
		logging.Infof("checker batch start count=%d qps=%.1f", len(items), settings.Aliyun.QPS)
		outcomes := e.runCheckBatch(ctx, providers.Checker, items, workers, limiter)
		if len(outcomes) == 0 {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			continue
		}
		fatalMessage, err := e.saveCheckOutcomes(outcomes)
		if err != nil {
			return err
		}
		if fatalMessage != "" {
			e.Pause("阿里云认证、余额或权限异常，任务已暂停：" + fatalMessage)
			return errors.New(fatalMessage)
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
}

func (e *Engine) runCheckBatch(ctx context.Context, c checker.Checker, items []store.Domain, workers int, limiter *limiter) []checkOutcome {
	jobs := int64(len(items))
	var idx atomic.Int64
	var abort atomic.Bool
	results := make(chan checkOutcome, len(items))
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for !abort.Load() {
				n := idx.Add(1) - 1
				if n >= jobs {
					return
				}
				item := items[n]
				if err := limiter.Wait(ctx); err != nil {
					return
				}
				if ctx.Err() != nil {
					return
				}
				res := c.Check(ctx, item.Domain)
				if res.Error != "" {
					logging.Warnf("checker failed domain=%s status=%s fatal=%v error=%s",
						item.Domain, res.Status, res.Fatal, res.Error)
				}
				if res.Canceled || ctx.Err() != nil {
					return
				}
				if res.Fatal {
					abort.Store(true)
				}
				select {
				case results <- checkOutcome{id: item.ID, domain: item.Domain, result: res}:
				case <-ctx.Done():
					return
				}
				if res.Fatal {
					return
				}
			}
		}()
	}
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	out := make([]checkOutcome, 0, len(items))
	collecting := true
	for collecting {
		select {
		case r := <-results:
			out = append(out, r)
		case <-done:
			for {
				select {
				case r := <-results:
					out = append(out, r)
				default:
					collecting = false
				}
				if !collecting {
					break
				}
			}
		case <-ctx.Done():
			// Keep results that already completed; stop waiting for in-flight work.
			collecting = false
		}
	}
	return out
}

func (e *Engine) saveCheckOutcomes(outcomes []checkOutcome) (string, error) {
	updates := make([]store.CheckUpdate, 0, len(outcomes))
	fatalMessage := ""
	counts := map[string]int{}
	for _, o := range outcomes {
		if o.result.Canceled {
			continue
		}
		status := o.result.Status
		if status == "" {
			status = checker.StatusUnknown
		}
		counts[status]++
		updates = append(updates, store.CheckUpdate{
			ID: o.id,
			Result: store.CheckResult{
				Status: status, Registrable: o.result.Registrable,
				Message: o.result.Message, Error: o.result.Error,
			},
		})
		if o.result.Fatal && fatalMessage == "" {
			fatalMessage = o.result.Error
			if fatalMessage == "" {
				fatalMessage = "阿里云接口拒绝了请求"
			}
			logging.Errorf("checker fatal domain=%s error=%s", o.domain, fatalMessage)
		}
	}
	if len(updates) == 0 {
		return fatalMessage, nil
	}
	if err := e.db.MarkCheckResults(context.Background(), updates); err != nil {
		return fatalMessage, err
	}
	e.mu.Lock()
	e.scanned += int64(len(updates))
	batchErrors := 0
	for _, o := range outcomes {
		if o.result.Canceled {
			continue
		}
		if o.result.Error != "" {
			batchErrors++
		}
	}
	if batchErrors > 0 {
		e.errors++
	} else {
		e.errors = 0
	}
	errorsNow := e.errors
	limit := e.cfg.Get().Limits.ConsecutiveErrors
	e.lastMsg = fmt.Sprintf("本批完成 %d 个：可注册 %d、不可注册 %d、保留 %d、失败 %d、未知 %d",
		len(updates), counts[checker.StatusAvailable], counts[checker.StatusRegistered],
		counts[checker.StatusReserved], counts[checker.StatusFailed], counts[checker.StatusUnknown])
	logging.Infof("checker batch done total=%d available=%d registered=%d reserved=%d premium=%d failed=%d unknown=%d",
		len(updates), counts[checker.StatusAvailable], counts[checker.StatusRegistered],
		counts[checker.StatusReserved], counts[checker.StatusPremium],
		counts[checker.StatusFailed], counts[checker.StatusUnknown])
	e.saveLocked()
	e.mu.Unlock()
	e.publish()
	if batchErrors > 0 && limit > 0 && errorsNow >= limit {
		e.Pause(fmt.Sprintf("连续 %d 批阿里云查询失败，可能已触发额度或频率限制，任务已自动暂停；请稍后点击「继续挖掘」重试", errorsNow))
	}
	return fatalMessage, nil
}
