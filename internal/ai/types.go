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

type DimensionScores struct {
	BusinessFit    float64 `json:"businessFit"`
	UserClarity    float64 `json:"userClarity"`
	Memorability   float64 `json:"memorability"`
	Language       float64 `json:"language"`
	Brevity        float64 `json:"brevity"`
	BrandPotential float64 `json:"brandPotential"`
}

type ScoreItem struct {
	Domain          string          `json:"domain"`
	Qualified       bool            `json:"qualified"`
	Score           float64         `json:"score"`
	Scored          bool            `json:"scored"`
	InitialScore    float64         `json:"initialScore"`
	ReviewScore     float64         `json:"reviewScore"`
	ReviewPassed    bool            `json:"reviewPassed"`
	Dimensions      DimensionScores `json:"dimensionScores"`
	DefectCodes     []string        `json:"defectCodes"`
	Cap             float64         `json:"scoreCap"`
	CapReason       string          `json:"scoreCapReason"`
	Meaning         string          `json:"meaning"`
	Strengths       string          `json:"strengths"`
	Weaknesses      string          `json:"weaknesses"`
	FirstImpression string          `json:"firstImpression"`
	SpellingRisk    string          `json:"spellingRisk"`
	Understanding   string          `json:"understandingDifficulty"`
	BrandRisk       string          `json:"brandRisk"`
	Confidence      float64         `json:"confidence"`
	Recommendation  string          `json:"recommendation"`
	ReviewRequired  bool            `json:"reviewRequired"`
	EvidenceStatus  string          `json:"evidenceStatus"`
	RuleVersion     string          `json:"ruleVersion"`
	Reason          string          `json:"reason"`
	Weakness        string          `json:"weakness"`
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
