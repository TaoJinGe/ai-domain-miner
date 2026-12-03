package credentials

import (
	"testing"

	"github.com/zalando/go-keyring"
)

type memoryBackend struct {
	data map[string]string
}

func (m *memoryBackend) Get(service, user string) (string, error) {
	if v, ok := m.data[service+":"+user]; ok {
		return v, nil
	}
	return "", keyring.ErrNotFound
}
func (m *memoryBackend) Set(service, user, password string) error {
	m.data[service+":"+user] = password
	return nil
}
func (m *memoryBackend) Delete(service, user string) error {
	delete(m.data, service+":"+user)
	return nil
}

func TestManagerLifecycle(t *testing.T) {
	backend := &memoryBackend{data: map[string]string{}}
	m := NewManagerWithBackend(backend)
	if !m.Available() {
		t.Fatal("store should be available")
	}
	if got, err := m.Get(KeyAIAPI); err != nil || got != "" {
		t.Fatalf("missing secret should be empty: %q %v", got, err)
	}
	if err := m.Set(KeyAIAPI, "  secret  "); err != nil {
		t.Fatal(err)
	}
	if got, _ := m.Get(KeyAIAPI); got != "secret" {
		t.Fatalf("unexpected secret: %q", got)
	}
	if err := m.Set(KeyAIAPI, ""); err != nil {
		t.Fatal(err)
	}
	if got, _ := m.Get(KeyAIAPI); got != "" {
		t.Fatalf("secret should be deleted: %q", got)
	}
	if err := m.Delete(KeyAIAPI); err != nil {
		t.Fatal(err)
	}
}
