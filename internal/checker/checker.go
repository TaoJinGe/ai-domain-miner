package checker

import "context"

const (
	StatusAvailable  = "available"
	StatusRegistered = "registered"
	StatusReserved   = "reserved"
	StatusPremium    = "premium"
	StatusFailed     = "failed"
	StatusUnknown    = "unknown"
)

type Result struct {
	Status      string
	Registrable bool
	Message     string
	Error       string
	Fatal       bool
	Canceled    bool
}

type Checker interface {
	Check(ctx context.Context, domain string) Result
	Test(ctx context.Context) error
	Mode() string
}
