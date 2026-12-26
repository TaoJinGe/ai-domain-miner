package store

const (
	StatusPending    = "pending"
	StatusAvailable  = "available"
	StatusPremium    = "premium"
	StatusRegistered = "registered"
	StatusReserved   = "reserved"
	StatusFailed     = "failed"
	StatusUnknown    = "unknown"

	TabAvailable   = "available"
	TabUnavailable = "unavailable"
	TabQuery       = "query"
	TabUnscored    = "unscored"
	TabLow         = "low"
	TabScanned     = "scanned"
	TabPending     = "pending"
	TabHigh        = "high"
	TabFailed      = "failed"
	TabAll         = "all"
)

type Domain struct {
	ID            int64    `json:"id"`
	Domain        string   `json:"domain"`
	Prefix        string   `json:"prefix"`
	Suffix        string   `json:"suffix"`
	LabelLen      int      `json:"labelLen"`
	LetterLen     int      `json:"letterLen"`
	Status        string   `json:"status"`
	Registrable   bool     `json:"registrable"`
	CheckMessage  string   `json:"checkMessage"`
	LastError     string   `json:"lastError"`
	CheckAttempts int      `json:"checkAttempts"`
	GeneratedAt   string   `json:"generatedAt"`
	CheckedAt     *string  `json:"checkedAt"`
	ScoredAt      *string  `json:"scoredAt"`
	Score         *float64 `json:"score"`
	SecondScore   *float64 `json:"secondScore"`
	Meaning       string   `json:"meaning"`
	Reason        string   `json:"reason"`
	Weakness      string   `json:"weakness"`
	PromptID      int64    `json:"promptId"`
	ScorePromptID int64    `json:"scorePromptId"`
	ScoreStale    bool     `json:"scoreStale"`
	Source        string   `json:"source"`
	Tokens        int64    `json:"tokens"`
}

type Page struct {
	Items    []Domain `json:"items"`
	Total    int      `json:"total"`
	Page     int      `json:"page"`
	PageSize int      `json:"pageSize"`
}

type DomainQuery struct {
	Tab      string   `json:"tab"`
	Search   string   `json:"search"`
	Status   string   `json:"status"`
	MinScore *float64 `json:"minScore"`
	MaxScore *float64 `json:"maxScore"`
	Quality  float64  `json:"qualityScore"`
	MinLen   int      `json:"minLen"`
	MaxLen   int      `json:"maxLen"`
	SortBy   string   `json:"sortBy"`
	SortDesc bool     `json:"sortDesc"`
	Page     int      `json:"page"`
	PageSize int      `json:"pageSize"`
}

type TabCounts struct {
	Query       int64 `json:"query"`
	Available   int64 `json:"available"`
	Unavailable int64 `json:"unavailable"`
	Unscored    int64 `json:"unscored"`
	Low         int64 `json:"low"`
}

type Stats struct {
	Generated   int64 `json:"generated"`
	Scanned     int64 `json:"scanned"`
	Pending     int64 `json:"pending"`
	Unavailable int64 `json:"unavailable"`
	Available   int64 `json:"available"`
	Unscored    int64 `json:"unscored"`
	Scored      int64 `json:"scored"`
	HighScore   int64 `json:"highScore"`
	High8       int64 `json:"high8"`
	Low8        int64 `json:"low8"`
	Failed      int64 `json:"failed"`
	Reserved    int64 `json:"reserved"`
	Premium     int64 `json:"premium"`
	Tokens      int64 `json:"tokens"`
	Records     int64 `json:"records"`
}

type Prompt struct {
	ID         int64  `json:"id"`
	Content    string `json:"content"`
	Hash       string `json:"hash"`
	CreatedAt  string `json:"createdAt"`
	LastUsedAt string `json:"lastUsedAt"`
}

func validTab(tab string) string {
	switch tab {
	case TabAvailable, TabUnavailable, TabQuery, TabUnscored, TabLow, TabScanned, TabPending, TabHigh, TabFailed, TabAll:
		return tab
	default:
		return TabQuery
	}
}

func registrable(status string) bool {
	return status == StatusAvailable || status == StatusPremium
}
