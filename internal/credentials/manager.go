package credentials

import (
	"errors"
	"fmt"
	"strings"

	"github.com/zalando/go-keyring"
)

const (
	KeyAIAPI        = "ai-api-key"
	KeyAliyunSecret = "aliyun-access-key-secret"
	keyringService  = "AIDomainMiner"
)

// Backend is the small surface needed from an OS credential store.
type Backend interface {
	Get(service, user string) (string, error)
	Set(service, user, password string) error
	Delete(service, user string) error
}

type systemBackend struct{}

func (systemBackend) Get(service, user string) (string, error) {
	return keyring.Get(service, user)
}
func (systemBackend) Set(service, user, password string) error {
	return keyring.Set(service, user, password)
}
func (systemBackend) Delete(service, user string) error {
	return keyring.Delete(service, user)
}

// Manager stores secrets in Windows Credential Manager or macOS Keychain.
type Manager struct {
	backend Backend
	service string
}

func NewManager() *Manager {
	return &Manager{backend: systemBackend{}, service: keyringService}
}

func NewManagerWithBackend(backend Backend) *Manager {
	return &Manager{backend: backend, service: keyringService}
}

func (m *Manager) Available() bool {
	// A missing secret is a normal state; other failures indicate an unavailable store.
	_, err := m.backend.Get(m.service, "__availability_probe__")
	return err == nil || errors.Is(err, keyring.ErrNotFound)
}

func (m *Manager) Get(key string) (string, error) {
	value, err := m.backend.Get(m.service, key)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("读取系统凭据失败: %w", err)
	}
	return strings.TrimSpace(value), nil
}

func (m *Manager) Set(key, value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return m.Delete(key)
	}
	if err := m.backend.Set(m.service, key, value); err != nil {
		return fmt.Errorf("保存系统凭据失败: %w", err)
	}
	return nil
}

func (m *Manager) Delete(key string) error {
	err := m.backend.Delete(m.service, key)
	if err == nil || errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return fmt.Errorf("删除系统凭据失败: %w", err)
}
