package miner

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"aidomainminer/internal/ai"
	"aidomainminer/internal/checker"
	"aidomainminer/internal/config"
	"aidomainminer/internal/store"
)

const (
	StatusIdle     = "idle"
	StatusRunning  = "running"
	StatusPaused   = "paused"
	StatusStopped  = "stopped"
	StatusError    = "error"
	StatusSleeping = "sleeping"

	PhaseWaiting    = "waiting"
	PhaseGenerating = "generating"
	PhaseQuerying   = "querying"
	PhaseScoring    = "scoring"
	PhasePaused     = "paused"

	ModeMining   = "mining"
	ModeGenerate = "generate"
	ModeScan     = "scan"
)

type AI interface {
	Generate(context.Context, ai.GenerateRequest) ([]ai.DomainCandidate, ai.Usage, error)
	Score(context.Context, ai.ScoreRequest) ([]ai.ScoreItem, ai.Usage, error)
	Close()
}

type Providers struct {
	AI      AI
	Checker checker.Checker
}

type Factory func() (*Providers, error)

type Snapshot struct {
	Status            string  `json:"status"`
	Mode              string  `json:"mode"`
	Phase             string  `json:"phase"`
	PromptID          int64   `json:"promptId"`
	Round             int     `json:"round"`
	Generated         int64   `json:"generated"`
	Scanned           int64   `json:"scanned"`
	Scored            int64   `json:"scored"`
	HighScore         int64   `json:"highScore"`
	Tokens            int64   `json:"tokens"`
	ConsecutiveErrors int     `json:"consecutiveErrors"`
	ElapsedSeconds    int64   `json:"elapsedSeconds"`
	StartedAt         string  `json:"startedAt"`
	LastError         string  `json:"lastError"`
	LastMessage       string  `json:"lastMessage"`
	Reasoning         string  `json:"reasoning"`
	Provider          string  `json:"provider"`
	QPS               float64 `json:"qps"`
	UpdatedAt         string  `json:"updatedAt"`
}

type Engine struct {
	mu      sync.Mutex
	db      *store.DB
	cfg     *config.Store
	factory Factory
	notify  func(Snapshot)

	ctx                                      context.Context
	cancel                                   context.CancelFunc
	runID                                    uint64
	status                                   string
	mode                                     string
	phase                                    string
	prompt                                   string
	promptID                                 int64
	round                                    int
	generated, scanned, scored, high, tokens int64
	errors                                   int
	lastErr                                  string
	lastMsg                                  string
	reasoning                                string
	reasoningAt                              time.Time
	scanMinScore                             float64
	scanAutoStop                             bool
	scoreCancel                              context.CancelFunc
	provider                                 string
	qps                                      float64
	styleHint                                string
	lowStreak                                int
	startedAt                                time.Time
	activeSince                              time.Time
	elapsedBase                              int64
	providers                                *Providers
}

func NewEngine(db *store.DB, cfg *config.Store, factory Factory, notify func(Snapshot)) *Engine {
	return &Engine{
		db: db, cfg: cfg, factory: factory, notify: notify,
		status: StatusIdle, phase: PhaseWaiting, startedAt: time.Now(),
	}
}

func (e *Engine) Snapshot() Snapshot {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.snapshotLocked()
}

func (e *Engine) snapshotLocked() Snapshot {
	elapsed := e.elapsedBase
	if e.status == StatusRunning && !e.activeSince.IsZero() {
		elapsed += int64(time.Since(e.activeSince).Seconds())
	}
	started := ""
	if !e.startedAt.IsZero() {
		started = e.startedAt.Format(time.RFC3339)
	}
	return Snapshot{
		Status: e.status, Mode: e.mode, Phase: e.phase, PromptID: e.promptID, Round: e.round,
		Generated: e.generated, Scanned: e.scanned, Scored: e.scored, HighScore: e.high,
		Tokens: e.tokens, ConsecutiveErrors: e.errors, ElapsedSeconds: elapsed,
		StartedAt: started, LastError: e.lastErr, LastMessage: e.lastMsg,
		Reasoning: e.reasoning, Provider: e.provider, QPS: e.qps, UpdatedAt: store.Now(),
	}
}

func (e *Engine) publish() {
	e.mu.Lock()
	snap := e.snapshotLocked()
	notify := e.notify
	e.mu.Unlock()
	if notify != nil {
		notify(snap)
	}
}

// noteReasoning keeps a short tail of the model's reasoning stream and
// publishes it at most a few times per second, so the UI can show progress
// without flooding the event bridge.
func (e *Engine) noteReasoning(text string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	e.mu.Lock()
	e.reasoning += text
	if len(e.reasoning) > 700 {
		e.reasoning = e.reasoning[len(e.reasoning)-700:]
	}
	if time.Since(e.reasoningAt) < 300*time.Millisecond {
		e.mu.Unlock()
		return
	}
	e.reasoningAt = time.Now()
	snap := e.snapshotLocked()
	notify := e.notify
	e.mu.Unlock()
	if notify != nil {
		notify(snap)
	}
}

func (e *Engine) clearReasoningLocked() {
	e.reasoning = ""
	e.reasoningAt = time.Time{}
}

func (e *Engine) saveLocked() {
	data, err := json.Marshal(e.snapshotLocked())
	if err != nil {
		return
	}
	_ = e.db.PutState(context.Background(), "miner_state", string(data))
}

func (e *Engine) setPhaseLocked(phase, message string) {
	if e.phase != phase {
		e.clearReasoningLocked()
	}
	e.phase = phase
	e.lastMsg = message
	e.saveLocked()
}

func (e *Engine) canRun(ctx context.Context) bool {
	if ctx.Err() != nil {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.status == StatusRunning
}

func (e *Engine) currentMode() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.mode == "" {
		return ModeMining
	}
	return e.mode
}

func (e *Engine) currentScanMinScore() float64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.scanMinScore
}
