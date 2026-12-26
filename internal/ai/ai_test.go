package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"aidomainminer/internal/config"
	"aidomainminer/internal/quality"
)

func TestParseGeneratedLooseJSON(t *testing.T) {
	content := "```json\n{\"domains\":[{\"domain\":\"Alpha.com\",\"meaning\":\"阿尔法\"},{\"name\":\"beta.com\"}]}\n```"
	items, err := parseGenerated(content)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].Domain != "Alpha.com" || items[1].Domain != "beta.com" {
		t.Fatalf("unexpected items: %#v", items)
	}
}

func TestParseGeneratedArray(t *testing.T) {
	items, err := parseGenerated(`["one.com","two.com"]`)
	if err != nil || len(items) != 2 {
		t.Fatalf("unexpected: %v %#v", err, items)
	}
}

func TestParseScoresClamp(t *testing.T) {
	content := `{"scores":[{"domain":"a.com","score":"12.34","meaning":"甲","reason":"好","weakness":"略长"},
		{"domain":"b.com","score":-2},{"domain":"c.com","rating":"8.44"}]}`
	items, err := parseScores(content)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 {
		t.Fatalf("unexpected items: %#v", items)
	}
	if items[0].Score != 10 || items[1].Score != 0 || items[2].Score != 8.4 {
		t.Fatalf("scores not clamped: %#v", items)
	}
	// A negative/absent answer is not a real score; it must stay queued.
	if items[1].Scored {
		t.Fatalf("negative score must not be persisted: %#v", items[1])
	}
	if !items[0].Scored || !items[2].Scored {
		t.Fatalf("parsed scores must be marked scorable: %#v", items)
	}
	if items[2].ReviewScore != 8.4 {
		t.Fatalf("review score should equal the parsed score: %#v", items[2])
	}
}

func TestParseStructuredScoresUsesGoWeightedCap(t *testing.T) {
	content := `{"scores":[{"domain":"ordinary.com","qualified":true,
		"dimension_scores":{"businessFit":9,"userClarity":9,"memorability":9,"language":9,"brevity":9,"brandPotential":9},
		"defect_codes":["keyword_stuffing"],"strengths":"ok","weaknesses":"stacked"}]}`
	items, err := parseScores(content)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Score != 7.0 {
		t.Fatalf("expected cap 7.0, got %#v", items)
	}
	if items[0].Cap != 7.0 || items[0].CapReason == "" || len(items[0].DefectCodes) != 1 {
		t.Fatalf("unexpected cap details: %#v", items[0])
	}
	if items[0].Dimensions.BusinessFit != 9 || items[0].Confidence <= 0 {
		t.Fatalf("dimensions not parsed: %#v", items[0])
	}
}

func TestParseFlatDimensionScores(t *testing.T) {
	// Some models flatten the six dimensions instead of nesting them.
	content := `{"scores":[{"domain":"flat.com","qualified":true,
		"businessFit":8,"userClarity":8,"memorability":8,"language":8,"brevity":8,"brandPotential":8,
		"meaning":"含义","strengths":"优点","weaknesses":"缺点"}]}`
	items, err := parseScores(content)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Score < 7.5 {
		t.Fatalf("flat dimensions must be scored, got %#v", items)
	}
}

func TestParseDimensionsAlias(t *testing.T) {
	content := `{"scores":[{"domain":"alias.com","dimensions":{"businessFit":9,"userClarity":9,"memorability":9,"language":9,"brevity":9,"brandPotential":9}}]}`
	items, err := parseScores(content)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Score < 8.5 {
		t.Fatalf("dimensions alias must be parsed, got %#v", items)
	}
}

func TestParseLegacyScoreFallback(t *testing.T) {
	items, err := parseScores(`{"scores":[{"domain":"legacy.com","score":7.8}]}`)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Score < 7.7 {
		t.Fatalf("legacy score fallback failed: %#v", items)
	}
}

func TestParseDimensionAliasesAndScores(t *testing.T) {
	content := `{"scores":[{"domain":"alias2.com","business_fit_score":9,"user_clarity_score":9,
		"memorability_score":9,"language_score":9,"brevity_score":9,"brand_potential_score":9}]}`
	items, err := parseScores(content)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Score < 8.5 {
		t.Fatalf("alias *_score keys must parse, got %#v", items)
	}
}

func TestParseDimensionObjectArray(t *testing.T) {
	content := `{"scores":[{"domain":"objarr.com","dimensions":[
		{"name":"businessFit","score":8},{"name":"userClarity","score":8},
		{"name":"memorability","score":8},{"name":"language","score":8},
		{"name":"brevity","score":8},{"name":"brandPotential","score":8}]}]}`
	items, err := parseScores(content)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Score < 7.5 {
		t.Fatalf("dimension object array must parse, got %#v", items)
	}
}

func TestParseDisqualifiedScore(t *testing.T) {
	items, err := parseScores(`{"scores":[{"domain":"bad.com","qualified":false,"dimension_scores":{"businessFit":9}}]}`)
	if err != nil {
		t.Fatal(err)
	}
	// A disqualified domain keeps the model's own, unmodified score.
	if len(items) != 1 || items[0].Qualified || items[0].Score <= 0 {
		t.Fatalf("unexpected disqualified item: %#v", items)
	}
	if items[0].Score > 9.1 {
		t.Fatalf("score must not be boosted: %#v", items[0])
	}
	if items[0].Recommendation != "淘汰" {
		t.Fatalf("disqualified recommendation: %#v", items[0])
	}
	if got := qualityLevel(items[0].Score); got != "不建议" {
		t.Fatalf("low score level: %s", got)
	}
}

func qualityLevel(score float64) string { return quality.Level(score) }

func TestGenerateHTTP(t *testing.T) {
	var auth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		if r.URL.Path != "/chat/completions" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["model"] != "gen-model" {
			t.Errorf("unexpected model: %v", body["model"])
		}
		resp := map[string]any{
			"choices": []any{map[string]any{"message": map[string]any{"content": `{"domains":[{"domain":"acme.com","meaning":"顶点"}]}`}}},
			"usage":   map[string]any{"prompt_tokens": 12, "completion_tokens": 7},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	cfg := config.Defaults().AI
	cfg.BaseURL = server.URL
	cfg.GenerateModel = "gen-model"
	cfg.TimeoutSec = 5
	client := NewClient(cfg, "secret-key")
	defer client.Close()
	items, usage, err := client.Generate(context.Background(), GenerateRequest{UserPrompt: "金融门户", Count: 5, Round: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Domain != "acme.com" {
		t.Fatalf("unexpected items: %#v", items)
	}
	if usage.Total() != 19 {
		t.Fatalf("unexpected usage: %+v", usage)
	}
	if auth != "Bearer secret-key" {
		t.Fatalf("unexpected auth header: %q", auth)
	}
}

func TestConnectionAcceptsEmptyFinalContent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["max_tokens"].(float64) < 128 {
			t.Errorf("test request max_tokens too small: %v", body["max_tokens"])
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"","reasoning_content":"thinking"}}]}`))
	}))
	defer server.Close()

	cfg := config.Defaults().AI
	cfg.BaseURL = server.URL
	cfg.GenerateModel = "MiniMax-M3.1-Flash"
	cfg.TimeoutSec = 5
	client := NewClient(cfg, "secret-key")
	defer client.Close()
	if err := client.Test(context.Background()); err != nil {
		t.Fatalf("expected connectivity test to accept empty content: %v", err)
	}
}

func TestGenerateHTTPAuthFatal(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"message":"Incorrect API key provided","type":"invalid_request_error"}}`))
	}))
	defer server.Close()
	cfg := config.Defaults().AI
	cfg.BaseURL = server.URL
	cfg.TimeoutSec = 5
	client := NewClient(cfg, "bad-key")
	defer client.Close()
	_, _, err := client.Generate(context.Background(), GenerateRequest{UserPrompt: "test", Count: 1})
	if err == nil {
		t.Fatal("expected error")
	}
	apiErr, ok := err.(*Error)
	if !ok || !apiErr.Fatal || !strings.Contains(apiErr.Message, "认证失败") {
		t.Fatalf("expected fatal auth error, got %#v", err)
	}
}
