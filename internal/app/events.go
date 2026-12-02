package app

import (
	"context"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"aidomainminer/internal/miner"
	"aidomainminer/internal/store"
)

type Toast struct {
	Message string `json:"message"`
	Kind    string `json:"kind"`
}

type MinerEvent struct {
	State   miner.Snapshot `json:"state"`
	Stats   store.Stats    `json:"stats"`
	StatsAt string         `json:"statsAt"`
}

type eventHub struct {
	db      *store.DB
	app     *application.App
	onState func(miner.Snapshot)
	in      chan miner.Snapshot
	done    chan struct{}
	once    sync.Once
	wg      sync.WaitGroup
	mu      sync.Mutex
	latest  miner.Snapshot
}

func newEventHub(db *store.DB) *eventHub {
	return &eventHub{db: db, in: make(chan miner.Snapshot, 1), done: make(chan struct{})}
}

func (h *eventHub) SetApp(app *application.App) {
	h.mu.Lock()
	h.app = app
	h.mu.Unlock()
}

func (h *eventHub) Start() {
	h.wg.Add(1)
	go h.loop()
}

func (h *eventHub) Publish(state miner.Snapshot) {
	if h.onState != nil {
		h.onState(state)
	}
	select {
	case <-h.done:
		return
	default:
	}
	select {
	case h.in <- state:
	default:
		select {
		case <-h.in:
		default:
		}
		select {
		case h.in <- state:
		default:
		}
	}
}

func (h *eventHub) loop() {
	defer h.wg.Done()
	var timer *time.Timer
	var timerC <-chan time.Time
	var lastStats time.Time
	for {
		select {
		case <-h.done:
			if timer != nil {
				timer.Stop()
			}
			return
		case state := <-h.in:
			h.latest = state
			if timer == nil {
				delay := 200 * time.Millisecond
				if since := time.Since(lastStats); since < 1500*time.Millisecond {
					delay = 1500*time.Millisecond - since
				}
				timer = time.NewTimer(delay)
				timerC = timer.C
			}
		case <-timerC:
			timer = nil
			timerC = nil
			stats, err := h.db.Stats(context.Background())
			lastStats = time.Now()
			if err != nil {
				continue
			}
			h.mu.Lock()
			app := h.app
			h.mu.Unlock()
			if app != nil {
				app.Event.Emit("miner:update", MinerEvent{State: h.latest, Stats: stats, StatsAt: store.Now()})
			}
		}
	}
}

func (h *eventHub) Close() {
	h.once.Do(func() { close(h.done) })
	h.wg.Wait()
}

func (c *Controller) toast(message, kind string) {
	c.mu.Lock()
	app := c.app
	c.mu.Unlock()
	if app != nil {
		app.Event.Emit("toast", Toast{Message: message, Kind: kind})
	}
}
