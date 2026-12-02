package miner

import (
	"context"
	"sync"
	"time"
)

// limiter spaces requests across workers with a shared next-slot timestamp.
// It avoids spawning a timer goroutine per request.
type limiter struct {
	mu       sync.Mutex
	interval time.Duration
	next     time.Time
}

func newLimiter(qps float64) *limiter {
	if qps <= 0 {
		qps = 1
	}
	if qps > 100 {
		qps = 100
	}
	return &limiter{interval: time.Duration(float64(time.Second) / qps)}
}

func (l *limiter) Wait(ctx context.Context) error {
	l.mu.Lock()
	now := time.Now()
	if l.next.Before(now) {
		l.next = now
	}
	wait := l.next.Sub(now)
	l.next = l.next.Add(l.interval)
	l.mu.Unlock()
	if wait <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
