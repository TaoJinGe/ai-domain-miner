package ai

import (
	"context"
	"errors"
	"strings"
)

func (c *Client) Score(ctx context.Context, req ScoreRequest) ([]ScoreItem, Usage, error) {
	if len(req.Items) == 0 {
		return nil, Usage{}, errors.New("没有待评分域名")
	}
	content, usage, err := c.chat(ctx, c.cfg.ScoreModelName(),
		scoringSystemPrompt(req.CustomPrompt, req.Review), scoringUserPrompt(req), c.cfg.MaxTokens)
	if err != nil {
		return nil, usage, err
	}
	items, err := parseScores(content)
	if err != nil {
		return nil, usage, err
	}
	wanted := make(map[string]bool, len(req.Items))
	for _, item := range req.Items {
		wanted[strings.ToLower(item.Domain)] = true
	}
	seen := map[string]bool{}
	out := make([]ScoreItem, 0, len(items))
	for _, item := range items {
		key := strings.ToLower(strings.TrimSpace(item.Domain))
		if !wanted[key] || seen[key] {
			continue
		}
		seen[key] = true
		item.Domain = key
		out = append(out, item)
	}
	if len(out) == 0 {
		return nil, usage, errors.New("AI 评分未覆盖任何输入域名")
	}
	return out, usage, nil
}
