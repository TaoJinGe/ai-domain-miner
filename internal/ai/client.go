package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"aidomainminer/internal/config"
	"aidomainminer/internal/logging"
)

const maxResponseBytes = 4 << 20

type Client struct {
	cfg    config.AISettings
	apiKey string
	http   *http.Client
}

func NewClient(cfg config.AISettings, apiKey string) *Client {
	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		MaxIdleConns:          20,
		MaxIdleConnsPerHost:   10,
		IdleConnTimeout:       60 * time.Second,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: cfg.Timeout(),
		ForceAttemptHTTP2:     true,
	}
	return &Client{
		cfg:    cfg,
		apiKey: strings.TrimSpace(apiKey),
		http: &http.Client{
			Transport: transport,
			Timeout:   cfg.Timeout(),
		},
	}
}

func (c *Client) Close() {
	c.http.CloseIdleConnections()
}

type chatRequest struct {
	Model           string        `json:"model"`
	Messages        []chatMessage `json:"messages"`
	Temperature     float64       `json:"temperature"`
	MaxTokens       int           `json:"max_tokens"`
	Stream          bool          `json:"stream,omitempty"`
	ReasoningEffort string        `json:"reasoning_effort,omitempty"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int64 `json:"prompt_tokens"`
		CompletionTokens int64 `json:"completion_tokens"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
		Code    any    `json:"code"`
	} `json:"error"`
}

func (c *Client) chat(ctx context.Context, model, system, user string, maxTokens int) (string, Usage, error) {
	if strings.TrimSpace(c.apiKey) == "" {
		return "", Usage{}, newError(401, "missing_key", "尚未配置 AI API Key，请在设置中填写")
	}
	logging.Infof("ai.chat start model=%s max_tokens=%d", model, maxTokens)
	body, err := json.Marshal(chatRequest{
		Model: model,
		Messages: []chatMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		},
		Temperature: c.cfg.Temperature,
		MaxTokens:   maxTokens,
	})
	if err != nil {
		return "", Usage{}, err
	}
	endpoint := strings.TrimRight(c.cfg.BaseURL, "/") + "/chat/completions"
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return "", Usage{}, ctx.Err()
			case <-time.After(backoff(attempt - 1)):
			}
		}
		started := time.Now()
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
		if err != nil {
			return "", Usage{}, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
		resp, err := c.http.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				logging.Warnf("ai.chat canceled model=%s elapsed=%s", model, time.Since(started))
				return "", Usage{}, ctx.Err()
			}
			logging.Errorf("ai.chat network error model=%s elapsed=%s err=%v", model, time.Since(started), err)
			lastErr = &Error{Message: friendlyNetError(err), Retryable: true}
			continue
		}
		payload, readErr := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
		resp.Body.Close()
		if readErr != nil {
			lastErr = &Error{Message: "读取 AI 响应失败", Retryable: true}
			continue
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			apiErr := parseAPIError(resp.StatusCode, payload)
			logging.Errorf("ai.chat http error model=%s status=%d elapsed=%s err=%v", model,
				resp.StatusCode, time.Since(started), apiErr)
			if apiErr.Retryable && attempt < 2 {
				lastErr = apiErr
				continue
			}
			return "", Usage{}, apiErr
		}
		var parsed chatResponse
		if err := json.Unmarshal(payload, &parsed); err != nil {
			return "", Usage{}, newError(resp.StatusCode, "bad_json", "AI 返回了无法解析的响应")
		}
		if parsed.Error != nil {
			return "", Usage{}, newError(resp.StatusCode, "api_error", parsed.Error.Message)
		}
		if len(parsed.Choices) == 0 {
			return "", Usage{}, newError(resp.StatusCode, "empty", "AI 未返回任何内容")
		}
		content := strings.TrimSpace(parsed.Choices[0].Message.Content)
		if content == "" {
			logging.Warnf("ai.chat empty content model=%s elapsed=%s", model, time.Since(started))
			return "", Usage{}, newError(resp.StatusCode, "empty", "AI 返回内容为空")
		}
		logging.Infof("ai.chat done model=%s elapsed=%s prompt_tokens=%d completion_tokens=%d",
			model, time.Since(started), parsed.Usage.PromptTokens, parsed.Usage.CompletionTokens)
		return content, Usage{PromptTokens: parsed.Usage.PromptTokens, CompletionTokens: parsed.Usage.CompletionTokens}, nil
	}
	if lastErr == nil {
		lastErr = errors.New("AI 请求失败")
	}
	return "", Usage{}, lastErr
}

func parseAPIError(status int, payload []byte) *Error {
	message := strings.TrimSpace(string(payload))
	var parsed chatResponse
	if json.Unmarshal(payload, &parsed) == nil && parsed.Error != nil {
		message = parsed.Error.Message
	}
	if len(message) > 400 {
		message = message[:400]
	}
	low := strings.ToLower(message)
	switch {
	case status == 401 || strings.Contains(low, "invalid api key") || strings.Contains(low, "unauthorized"):
		return newError(401, "auth", "AI 认证失败，请检查 API Base URL 与 API Key")
	case status == 402 || strings.Contains(low, "insufficient") || strings.Contains(low, "quota"):
		return newError(402, "quota", "AI 账户余额或额度不足，任务已暂停")
	case status == 403:
		return newError(403, "forbidden", "AI 接口无权限访问，任务已暂停")
	case status == 429:
		return newError(429, "rate_limit", "AI 请求过于频繁，正在退避重试")
	default:
		return newError(status, "http", fmt.Sprintf("AI 接口错误 (%d): %s", status, message))
	}
}

func friendlyNetError(err error) string {
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return "AI 请求超时，请检查网络或增大超时时间"
	}
	return "AI 网络请求失败: " + err.Error()
}

func (c *Client) Test(ctx context.Context) error {
	if strings.TrimSpace(c.apiKey) == "" {
		return newError(401, "missing_key", "尚未配置 AI API Key，请在设置中填写")
	}
	logging.Infof("ai.test start model=%s", c.cfg.GenerateModelName())
	started := time.Now()
	body, err := json.Marshal(chatRequest{
		Model: c.cfg.GenerateModelName(),
		Messages: []chatMessage{
			{Role: "system", Content: "You are a connection test. Reply with OK."},
			{Role: "user", Content: "ping"},
		},
		Temperature: c.cfg.Temperature,
		MaxTokens:   256,
	})
	if err != nil {
		return err
	}
	endpoint := strings.TrimRight(c.cfg.BaseURL, "/") + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	resp, err := c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return &Error{Message: friendlyNetError(err), Retryable: true}
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return newError(resp.StatusCode, "read", "读取 AI 响应失败")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return parseAPIError(resp.StatusCode, payload)
	}
	var parsed chatResponse
	if err := json.Unmarshal(payload, &parsed); err != nil {
		return newError(resp.StatusCode, "bad_json", "AI 返回了无法解析的响应")
	}
	if parsed.Error != nil {
		return newError(resp.StatusCode, "api_error", parsed.Error.Message)
	}
	if len(parsed.Choices) == 0 {
		return newError(resp.StatusCode, "empty", "AI 未返回任何内容")
	}
	logging.Infof("ai.test done model=%s elapsed=%s", c.cfg.GenerateModelName(), time.Since(started))
	// MiniMax M3.x counts reasoning tokens against max_tokens; a successful
	// response with empty final content still proves the connection works.
	return nil
}
