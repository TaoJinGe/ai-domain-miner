package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"aidomainminer/internal/ai"
	"aidomainminer/internal/credentials"
)

func (s *Service) aiClient(input SettingsInput) (*ai.Client, error) {
	current := s.controller.Config.Get()
	next := input.Settings
	next.DatabasePath = current.DatabasePath
	next.LastPrompt = current.LastPrompt
	if err := next.Normalize(); err != nil {
		return nil, err
	}
	key := strings.TrimSpace(input.AIAPIKey)
	if key == "" {
		var err error
		key, err = s.controller.Creds.Get(credentials.KeyAIAPI)
		if err != nil {
			return nil, err
		}
	}
	if key == "" {
		return nil, errors.New("请填写 AI API Key")
	}
	return ai.NewClient(next.AI, key), nil
}

func (s *Service) TestAI(input SettingsInput) error {
	client, err := s.aiClient(input)
	if err != nil {
		return err
	}
	defer client.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	if err := client.Test(ctx); err != nil {
		return fmt.Errorf("AI 连接测试失败: %w", err)
	}
	return nil
}

// ListAIModels returns the models available to the configured key. The
// settings UI uses this to replace retired defaults such as MiniMax-M2.7.
func (s *Service) ListAIModels(input SettingsInput) ([]string, error) {
	client, err := s.aiClient(input)
	if err != nil {
		return nil, err
	}
	defer client.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	models, err := client.ListModels(ctx)
	if err != nil {
		return nil, fmt.Errorf("读取 AI 模型列表失败: %w", err)
	}
	return models, nil
}
