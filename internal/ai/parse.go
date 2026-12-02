package ai

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

// decodeLooseJSON accepts a JSON value embedded in markdown or prose.
func decodeLooseJSON(content string) (any, error) {
	text := strings.TrimSpace(content)
	if strings.HasPrefix(text, "```") {
		if i := strings.IndexByte(text, '\n'); i >= 0 {
			text = text[i+1:]
		}
		text = strings.TrimSuffix(strings.TrimSpace(text), "```")
	}
	start := firstJSONStart(text)
	if start < 0 {
		return nil, fmt.Errorf("AI 输出中没有 JSON 数据")
	}
	dec := json.NewDecoder(strings.NewReader(text[start:]))
	dec.UseNumber()
	var value any
	if err := dec.Decode(&value); err != nil {
		return nil, fmt.Errorf("AI JSON 解析失败: %w", err)
	}
	return value, nil
}

func firstJSONStart(text string) int {
	obj := strings.IndexByte(text, '{')
	arr := strings.IndexByte(text, '[')
	switch {
	case obj < 0:
		return arr
	case arr < 0:
		return obj
	case obj < arr:
		return obj
	default:
		return arr
	}
}

func parseGenerated(content string) ([]DomainCandidate, error) {
	value, err := decodeLooseJSON(content)
	if err != nil {
		return nil, err
	}
	items := findItems(value, "domains", "results", "data", "items")
	out := make([]DomainCandidate, 0, len(items))
	for _, item := range items {
		switch v := item.(type) {
		case string:
			out = append(out, DomainCandidate{Domain: v})
		case map[string]any:
			d := stringField(v, "domain", "name", "domainName", "domain_name")
			if d == "" {
				continue
			}
			out = append(out, DomainCandidate{Domain: d, Meaning: stringField(v, "meaning", "meaningCn", "cn", "description")})
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("AI 未返回可用域名")
	}
	return out, nil
}

func parseScores(content string) ([]ScoreItem, error) {
	value, err := decodeLooseJSON(content)
	if err != nil {
		return nil, err
	}
	items := findItems(value, "scores", "results", "data", "items")
	out := make([]ScoreItem, 0, len(items))
	for _, item := range items {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		d := stringField(m, "domain", "name", "domainName")
		if d == "" {
			continue
		}
		score, ok := numberField(m, "score", "rating", "value")
		if !ok {
			continue
		}
		if score < 0 {
			score = 0
		}
		if score > 10 {
			score = 10
		}
		score = math.Round(score*10) / 10
		out = append(out, ScoreItem{
			Domain:   d,
			Score:    score,
			Meaning:  stringField(m, "meaning", "meaningCn", "cn", "description"),
			Reason:   stringField(m, "reason", "recommendation", "comment", "why"),
			Weakness: stringField(m, "weakness", "drawback", "downside", "cons"),
		})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("AI 未返回有效评分")
	}
	return out, nil
}

func findItems(value any, keys ...string) []any {
	switch v := value.(type) {
	case []any:
		return v
	case map[string]any:
		for _, k := range keys {
			if raw, ok := v[k]; ok {
				switch items := raw.(type) {
				case []any:
					return items
				case map[string]any:
					return mapValues(items)
				}
			}
		}
		if _, ok := v["domain"]; ok {
			return []any{v}
		}
		// Some compatible APIs return {"example.com": {...}}.
		return mapValues(v)
	}
	return nil
}

func mapValues(m map[string]any) []any {
	out := make([]any, 0, len(m))
	for key, value := range m {
		if item, ok := value.(map[string]any); ok {
			if _, exists := item["domain"]; !exists {
				item["domain"] = key
			}
			out = append(out, item)
			continue
		}
		if score, ok := value.(json.Number); ok {
			out = append(out, map[string]any{"domain": key, "score": score})
			continue
		}
		if f, ok := value.(float64); ok {
			out = append(out, map[string]any{"domain": key, "score": f})
		}
	}
	return out
}

func stringField(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if s, ok := v.(string); ok {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

func numberField(m map[string]any, keys ...string) (float64, bool) {
	for _, k := range keys {
		v, ok := m[k]
		if !ok {
			continue
		}
		switch n := v.(type) {
		case json.Number:
			f, err := n.Float64()
			return f, err == nil
		case float64:
			return n, true
		case string:
			var f float64
			if _, err := fmt.Sscanf(strings.TrimSpace(n), "%f", &f); err == nil {
				return f, true
			}
		}
	}
	return 0, false
}
