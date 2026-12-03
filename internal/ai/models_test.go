package ai

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"aidomainminer/internal/config"
)

func TestListModels(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer secret-key" {
			t.Errorf("unexpected auth: %s", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"object":"list","data":[
			{"id":"MiniMax-M3.1-Flash"},
			{"id":"MiniMax-M3"},
			{"id":"MiniMax-M3.1-Flash"}
		]}`))
	}))
	defer server.Close()

	cfg := config.AISettings{BaseURL: server.URL + "/v1", Model: "MiniMax-M3.1-Flash", TimeoutSec: 5}
	client := NewClient(cfg, "secret-key")
	defer client.Close()

	got, err := client.ListModels(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"MiniMax-M3.1-Flash", "MiniMax-M3"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestListModelsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"message":"invalid api key"}}`))
	}))
	defer server.Close()

	cfg := config.AISettings{BaseURL: server.URL, TimeoutSec: 5}
	client := NewClient(cfg, "bad-key")
	defer client.Close()

	if _, err := client.ListModels(context.Background()); err == nil {
		t.Fatal("expected an error")
	}
}
