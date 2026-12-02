package ai

import (
	"context"
	"errors"
	"strings"
)

func (c *Client) Generate(ctx context.Context, req GenerateRequest) ([]DomainCandidate, Usage, error) {
	if req.Count <= 0 {
		req.Count = 100
	}
	if req.Round <= 0 {
		req.Round = 1
	}
	content, usage, err := c.chat(ctx, c.cfg.GenerateModelName(),
		generationSystemPrompt(req.CustomPrompt), generationUserPrompt(req), c.cfg.MaxTokens)
	if err != nil {
		return nil, usage, err
	}
	items, err := parseGenerated(content)
	if err != nil {
		return nil, usage, err
	}
	seen := make(map[string]bool, len(items))
	out := make([]DomainCandidate, 0, len(items))
	for _, item := range items {
		key := strings.ToLower(strings.TrimSpace(item.Domain))
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		item.Domain = key
		out = append(out, item)
	}
	if len(out) == 0 {
		return nil, usage, errors.New("AI 未返回有效域名")
	}
	return out, usage, nil
}
