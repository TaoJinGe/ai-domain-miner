package ai

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"aidomainminer/internal/config"
)

func TestGenerateStreamEmitsIncrementally(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"{\\\"domains\\\":[{\\\"domain\\\":\\\"alpha.com\\\",\\\"meaning\\\":\\\"a\\\"},\"}}]}\n\n")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"{\\\"domain\\\":\\\"beta.com\\\",\\\"meaning\\\":\\\"b\\\"}]}\"}}]}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer server.Close()

	cfg := config.Defaults().AI
	cfg.BaseURL = server.URL
	cfg.TimeoutSec = 5
	client := NewClient(cfg, "secret-key")
	defer client.Close()

	var got []string
	usage, err := client.GenerateStream(context.Background(), GenerateRequest{
		UserPrompt: "test", Count: 2, Round: 1, Suffixes: []string{".com"},
	}, func(item DomainCandidate) error {
		got = append(got, item.Domain)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != "alpha.com" || got[1] != "beta.com" {
		t.Fatalf("unexpected streamed domains: %#v", got)
	}
	if usage.Total() != 0 {
		t.Fatalf("unexpected usage: %+v", usage)
	}
}

func TestDomainStreamParserHandlesSplitObject(t *testing.T) {
	var got []string
	parser := &domainStreamParser{onItem: func(item DomainCandidate) error {
		got = append(got, item.Domain)
		return nil
	}}
	if err := parser.Feed(`{"domains":[{"domain":"alpha.com","meaning":"a`); err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("must wait for complete object: %#v", got)
	}
	if err := parser.Feed(`lpha"}]}`); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != "alpha.com" {
		t.Fatalf("unexpected parsed domain: %#v", got)
	}
}
