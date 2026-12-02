package ai

import (
	"time"
)

type Usage struct {
	PromptTokens     int64 `json:"promptTokens"`
	CompletionTokens int64 `json:"completionTokens"`
}

func (u Usage) Total() int64 { return u.PromptTokens + u.CompletionTokens }

type DomainCandidate struct {
	Domain  string `json:"domain"`
	Meaning string `json:"meaning"`
}

type ScoreItem struct {
	Domain   string  `json:"domain"`
	Score    float64 `json:"score"`
	Meaning  string  `json:"meaning"`
	Reason   string  `json:"reason"`
	Weakness string  `json:"weakness"`
}

type GenerateRequest struct {
	UserPrompt   string
	CustomPrompt string
	Count        int
	Round        int
	MinPrefixLen int
	MaxPrefixLen int
	Suffixes     []string
	AllowDigits  bool
	AllowHyphens bool
	Existing     []string
	StyleHint    string
}

type ScoreRequest struct {
	UserPrompt   string
	CustomPrompt string
	Review       bool
	Items        []DomainCandidate
}

type Error struct {
	StatusCode int
	Code       string
	Message    string
	Fatal      bool
	Retryable  bool
}

func (e *Error) Error() string {
	return e.Message
}

func newError(status int, code, message string) *Error {
	e := &Error{StatusCode: status, Code: code, Message: message}
	switch status {
	case 401, 402, 403:
		e.Fatal = true
	case 408, 409, 425, 429:
		e.Retryable = true
	default:
		e.Retryable = status >= 500
	}
	return e
}

func backoff(attempt int) time.Duration {
	d := time.Duration(1<<attempt) * time.Second
	if d > 8*time.Second {
		d = 8 * time.Second
	}
	return d
}
