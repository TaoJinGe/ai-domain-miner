package ai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"aidomainminer/internal/logging"
)

type modelsResponse struct {
	Data []struct {
		ID string `json:"id"`
	} `json:"data"`
}

// ListModels reads the OpenAI-compatible /models endpoint. It lets the
// settings UI discover the models currently available to this API key.
func (c *Client) ListModels(ctx context.Context) ([]string, error) {
	if strings.TrimSpace(c.apiKey) == "" {
		return nil, newError(401, "missing_key", "尚未配置 AI API Key，请在设置中填写")
	}
	logging.Infof("ai.models start base_url=%s", c.cfg.BaseURL)
	started := time.Now()
	endpoint := strings.TrimRight(c.cfg.BaseURL, "/") + "/models"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	resp, err := c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, &Error{Message: friendlyNetError(err), Retryable: true}
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return nil, errors.New("读取模型列表失败")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseAPIError(resp.StatusCode, payload)
	}
	var parsed modelsResponse
	if err := json.Unmarshal(payload, &parsed); err != nil {
		return nil, newError(resp.StatusCode, "bad_json", "模型列表返回了无法解析的响应")
	}
	seen := make(map[string]bool, len(parsed.Data))
	models := make([]string, 0, len(parsed.Data))
	for _, item := range parsed.Data {
		id := strings.TrimSpace(item.ID)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		models = append(models, id)
	}
	if len(models) == 0 {
		return nil, newError(resp.StatusCode, "empty_models", "服务商未返回可用模型")
	}
	logging.Infof("ai.models done count=%d elapsed=%s", len(models), time.Since(started))
	return models, nil
}
