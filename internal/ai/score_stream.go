package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"aidomainminer/internal/logging"
)

// ScoreStream asks the model for scores using SSE and reports reasoning chunks
// while the final JSON is still being produced.
func (c *Client) ScoreStream(ctx context.Context, req ScoreRequest,
	onReasoning func(string)) ([]ScoreItem, Usage, error) {
	if len(req.Items) == 0 {
		return nil, Usage{}, fmt.Errorf("没有待评分域名")
	}
	if strings.TrimSpace(c.apiKey) == "" {
		return nil, Usage{}, newError(401, "missing_key", "尚未配置 AI API Key，请在设置中填写")
	}
	body, err := json.Marshal(chatRequest{
		Model: c.cfg.ScoreModelName(),
		Messages: []chatMessage{
			{Role: "system", Content: scoringSystemPrompt(req.CustomPrompt, req.Review)},
			{Role: "user", Content: scoringUserPrompt(req)},
		},
		Temperature:     c.cfg.Temperature,
		MaxTokens:       c.cfg.MaxTokens,
		Stream:          true,
		ReasoningEffort: reasoningEffortFor(c.cfg.ScoreModelName()),
	})
	if err != nil {
		return nil, Usage{}, err
	}
	endpoint := strings.TrimRight(c.cfg.BaseURL, "/") + "/chat/completions"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, Usage{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	logging.Infof("ai.score.stream start model=%s count=%d max_tokens=%d",
		c.cfg.ScoreModelName(), len(req.Items), c.cfg.MaxTokens)
	started := time.Now()
	resp, err := c.http.Do(httpReq)
	if err != nil {
		if ctx.Err() != nil {
			return nil, Usage{}, ctx.Err()
		}
		return nil, Usage{}, &Error{Message: friendlyNetError(err), Retryable: true}
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		payload, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
		return nil, Usage{}, parseAPIError(resp.StatusCode, payload)
	}
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 2*1024*1024)
	var content strings.Builder
	var usage Usage
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			break
		}
		var chunk streamChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue
		}
		if chunk.Error != nil {
			return nil, usage, newError(resp.StatusCode, "api_error", chunk.Error.Message)
		}
		for _, choice := range chunk.Choices {
			if onReasoning != nil && choice.Delta.ReasoningContent != "" {
				onReasoning(choice.Delta.ReasoningContent)
			}
			content.WriteString(choice.Delta.Content)
		}
		if chunk.Usage.PromptTokens > 0 || chunk.Usage.CompletionTokens > 0 {
			usage = Usage{PromptTokens: chunk.Usage.PromptTokens, CompletionTokens: chunk.Usage.CompletionTokens}
		}
	}
	if err := scanner.Err(); err != nil {
		if ctx.Err() != nil {
			return nil, usage, ctx.Err()
		}
		return nil, usage, &Error{Message: friendlyNetError(err), Retryable: true}
	}
	if strings.TrimSpace(content.String()) == "" {
		return nil, usage, newError(resp.StatusCode, "empty", "AI 评分返回内容为空")
	}
	items, err := parseScores(content.String())
	if err != nil {
		return nil, usage, err
	}
	logging.Infof("ai.score.stream done count=%d elapsed=%s prompt_tokens=%d completion_tokens=%d",
		len(items), time.Since(started), usage.PromptTokens, usage.CompletionTokens)
	return items, usage, nil
}
