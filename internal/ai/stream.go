package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"aidomainminer/internal/logging"
)

type streamChunk struct {
	Choices []struct {
		Delta struct {
			Content          string `json:"content"`
			ReasoningContent string `json:"reasoning_content"`
		} `json:"delta"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int64 `json:"prompt_tokens"`
		CompletionTokens int64 `json:"completion_tokens"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// GenerateStream parses the OpenAI-compatible SSE stream and emits each
// complete domain object immediately so the table can update while the model
// is still generating.
func (c *Client) generateStream(ctx context.Context, req GenerateRequest,
	onItem func(DomainCandidate) error, onReasoning func(string)) (Usage, error) {
	if req.Count <= 0 {
		req.Count = 40
	}
	if req.Round <= 0 {
		req.Round = 1
	}
	if strings.TrimSpace(c.apiKey) == "" {
		return Usage{}, newError(401, "missing_key", "尚未配置 AI API Key，请在设置中填写")
	}
	body, err := json.Marshal(chatRequest{
		Model: c.cfg.GenerateModelName(),
		Messages: []chatMessage{
			{Role: "system", Content: generationSystemPrompt(req.CustomPrompt)},
			{Role: "user", Content: generationUserPrompt(req)},
		},
		Temperature:     c.cfg.Temperature,
		MaxTokens:       c.cfg.MaxTokens,
		Stream:          true,
		ReasoningEffort: reasoningEffortFor(c.cfg.GenerateModelName()),
	})
	if err != nil {
		return Usage{}, err
	}
	endpoint := strings.TrimRight(c.cfg.BaseURL, "/") + "/chat/completions"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return Usage{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	logging.Infof("ai.stream start model=%s count=%d max_tokens=%d",
		c.cfg.GenerateModelName(), req.Count, c.cfg.MaxTokens)
	started := time.Now()
	resp, err := c.http.Do(httpReq)
	if err != nil {
		if ctx.Err() != nil {
			return Usage{}, ctx.Err()
		}
		logging.Errorf("ai.stream network error elapsed=%s err=%v", time.Since(started), err)
		return Usage{}, &Error{Message: friendlyNetError(err), Retryable: true}
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		payload, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
		apiErr := parseAPIError(resp.StatusCode, payload)
		logging.Errorf("ai.stream http error status=%d elapsed=%s err=%v",
			resp.StatusCode, time.Since(started), apiErr)
		return Usage{}, apiErr
	}

	parser := &domainStreamParser{onItem: onItem}
	usage := Usage{}
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			break
		}
		var chunk streamChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			logging.Warnf("ai.stream chunk parse error err=%v", err)
			continue
		}
		if chunk.Error != nil {
			return usage, newError(resp.StatusCode, "api_error", chunk.Error.Message)
		}
		for _, choice := range chunk.Choices {
			if onReasoning != nil && choice.Delta.ReasoningContent != "" {
				onReasoning(choice.Delta.ReasoningContent)
			}
			if choice.Delta.Content == "" {
				continue
			}
			if err := parser.Feed(choice.Delta.Content); err != nil {
				return usage, err
			}
		}
		if chunk.Usage.PromptTokens > 0 || chunk.Usage.CompletionTokens > 0 {
			usage = Usage{PromptTokens: chunk.Usage.PromptTokens, CompletionTokens: chunk.Usage.CompletionTokens}
		}
	}
	if err := scanner.Err(); err != nil {
		if ctx.Err() != nil {
			return usage, ctx.Err()
		}
		logging.Errorf("ai.stream read error elapsed=%s err=%v", time.Since(started), err)
		return usage, &Error{Message: friendlyNetError(err), Retryable: true}
	}
	if err := parser.Finish(); err != nil {
		return usage, err
	}
	if parser.Count() == 0 {
		logging.Warnf("ai.stream no JSON content raw_len=%d preview=%q", parser.raw.Len(), preview(parser.raw.String()))
		return usage, newError(resp.StatusCode, "empty", "AI 未返回有效域名")
	}
	logging.Infof("ai.stream done count=%d elapsed=%s prompt_tokens=%d completion_tokens=%d",
		parser.Count(), time.Since(started), usage.PromptTokens, usage.CompletionTokens)
	return usage, nil
}

type domainStreamParser struct {
	buf     string
	raw     strings.Builder
	started bool
	emitted int
	onItem  func(DomainCandidate) error
}

func (p *domainStreamParser) Feed(content string) error {
	p.raw.WriteString(content)
	p.buf += content
	if !p.started {
		index := strings.Index(p.buf, "[")
		if index < 0 {
			return nil
		}
		p.buf = p.buf[index+1:]
		p.started = true
	}
	for {
		start := strings.Index(p.buf, "{")
		if start < 0 {
			return nil
		}
		end := matchingBrace(p.buf, start)
		if end < 0 {
			return nil
		}
		object := p.buf[start : end+1]
		p.buf = p.buf[end+1:]
		var item DomainCandidate
		if json.Unmarshal([]byte(object), &item) != nil || strings.TrimSpace(item.Domain) == "" {
			continue
		}
		p.emitted++
		if err := p.onItem(item); err != nil {
			return err
		}
	}
}

func (p *domainStreamParser) Finish() error {
	if p.emitted > 0 {
		return nil
	}
	items, err := parseGenerated(p.raw.String())
	if err != nil {
		return err
	}
	for _, item := range items {
		if strings.TrimSpace(item.Domain) == "" {
			continue
		}
		p.emitted++
		if err := p.onItem(item); err != nil {
			return err
		}
	}
	return nil
}

func (p *domainStreamParser) Count() int { return p.emitted }

func reasoningEffortFor(model string) string {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(model)), "minimax-m3") {
		return "low"
	}
	return ""
}

func preview(value string) string {
	value = strings.TrimSpace(value)
	if len(value) > 500 {
		value = value[:500] + "..."
	}
	return value
}

func matchingBrace(value string, start int) int {
	depth := 0
	inString := false
	escaped := false
	for i := start; i < len(value); i++ {
		ch := value[i]
		if inString {
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
				continue
			}
			if ch == '"' {
				inString = false
			}
			continue
		}
		switch ch {
		case '"':
			inString = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}
