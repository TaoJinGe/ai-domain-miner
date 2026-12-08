package ai

import (
	"encoding/json"
	"fmt"
	"strings"

	"aidomainminer/internal/quality"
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
	for _, raw := range items {
		m, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		domain := stringField(m, "domain", "name", "domainName")
		if domain == "" {
			continue
		}
		item := ScoreItem{
			Domain:          strings.ToLower(strings.TrimSpace(domain)),
			Meaning:         stringField(m, "meaning", "meaningCn", "cn", "description"),
			Strengths:       stringField(m, "strengths", "strength", "reason", "recommendation"),
			Weaknesses:      stringField(m, "weaknesses", "weakness", "drawback", "downside", "cons"),
			FirstImpression: stringField(m, "first_impression", "firstImpression"),
			SpellingRisk:    stringField(m, "spelling_risk", "spellingRisk"),
			Understanding:   stringField(m, "understanding_difficulty", "understandingDifficulty"),
			BrandRisk:       stringField(m, "brand_risk", "brandRisk"),
			EvidenceStatus:  stringField(m, "evidence_status", "evidenceStatus"),
			Recommendation:  stringField(m, "recommendation"),
		}
		item.Qualified = boolFieldDefault(m, true, "qualified")
		item.ReviewRequired = boolFieldDefault(m, false, "review_required", "reviewRequired")
		item.Confidence = clamp(numberFieldDefault(m, 0.5, "confidence"), 0, 1)
		item.Dimensions = parseDimensions(m)
		item.DefectCodes = stringListField(m, "defect_codes", "defectCodes")
		capScore, capReasons := quality.Cap(item.DefectCodes)
		item.Cap = capScore
		item.CapReason = strings.Join(capReasons, "；")
		if !item.Qualified {
			item.Score = 0
			item.Recommendation = "淘汰"
		} else {
			weighted := quality.Weighted(quality.DimensionScores{
				BusinessFit: item.Dimensions.BusinessFit, UserClarity: item.Dimensions.UserClarity,
				Memorability: item.Dimensions.Memorability, Language: item.Dimensions.Language,
				Brevity: item.Dimensions.Brevity, BrandPotential: item.Dimensions.BrandPotential,
			})
			if weighted <= 0 {
				weighted = numberFieldDefault(m, 0, "score", "rating", "value")
			}
			item.Score = quality.Final(weighted, capScore)
			if item.Recommendation == "" {
				item.Recommendation = quality.Recommendation(item.Qualified, item.Score)
			}
		}
		item.InitialScore = item.Score
		item.ReviewScore = item.Score
		item.ReviewPassed = item.Score >= 9 && item.ReviewRequired
		if item.Strengths == "" {
			item.Strengths = stringField(m, "reason")
		}
		if item.Weaknesses == "" {
			item.Weaknesses = stringField(m, "weakness")
		}
		item.Reason = item.Strengths
		item.Weakness = item.Weaknesses
		out = append(out, item)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("AI 未返回有效评分")
	}
	return out, nil
}

func parseDimensions(m map[string]any) DimensionScores {
	d := readDimensionMap(m)
	if d.empty() {
		// Models sometimes put the six scores under "dimensions" or at top level.
		for _, key := range []string{"dimension_scores", "dimensions", "dimensionScores"} {
			nested, ok := m[key].(map[string]any)
			if !ok {
				continue
			}
			if candidate := readDimensionMap(nested); !candidate.empty() {
				return candidate
			}
		}
	}
	if d.empty() {
		for _, key := range []string{"dimension_scores", "dimensions"} {
			arr, ok := m[key].([]any)
			if !ok || len(arr) < 6 {
				continue
			}
			values := make([]float64, 0, 6)
			for _, raw := range arr[:6] {
				if n, ok := raw.(float64); ok {
					values = append(values, clamp(n, 0, 10))
				}
			}
			if len(values) == 6 {
				return DimensionScores{BusinessFit: values[0], UserClarity: values[1],
					Memorability: values[2], Language: values[3], Brevity: values[4], BrandPotential: values[5]}
			}
		}
	}
	return d
}

func readDimensionMap(m map[string]any) DimensionScores {
	return DimensionScores{
		BusinessFit:    clamp(numberFieldDefault(m, 0, "businessFit", "business_fit"), 0, 10),
		UserClarity:    clamp(numberFieldDefault(m, 0, "userClarity", "user_clarity"), 0, 10),
		Memorability:   clamp(numberFieldDefault(m, 0, "memorability"), 0, 10),
		Language:       clamp(numberFieldDefault(m, 0, "language"), 0, 10),
		Brevity:        clamp(numberFieldDefault(m, 0, "brevity"), 0, 10),
		BrandPotential: clamp(numberFieldDefault(m, 0, "brandPotential", "brand_potential"), 0, 10),
	}
}

func (d DimensionScores) empty() bool {
	return d.BusinessFit == 0 && d.UserClarity == 0 && d.Memorability == 0 &&
		d.Language == 0 && d.Brevity == 0 && d.BrandPotential == 0
}

func boolFieldDefault(m map[string]any, fallback bool, keys ...string) bool {
	for _, key := range keys {
		if value, ok := m[key]; ok {
			switch v := value.(type) {
			case bool:
				return v
			case string:
				low := strings.ToLower(strings.TrimSpace(v))
				if low == "true" || low == "yes" || low == "1" {
					return true
				}
				if low == "false" || low == "no" || low == "0" {
					return false
				}
			}
		}
	}
	return fallback
}

func numberFieldDefault(m map[string]any, fallback float64, keys ...string) float64 {
	if value, ok := numberField(m, keys...); ok {
		return value
	}
	return fallback
}

func stringListField(m map[string]any, keys ...string) []string {
	for _, key := range keys {
		raw, ok := m[key]
		if !ok {
			continue
		}
		list, ok := raw.([]any)
		if !ok {
			continue
		}
		out := make([]string, 0, len(list))
		for _, item := range list {
			if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
				out = append(out, strings.TrimSpace(s))
			}
		}
		return out
	}
	return nil
}

func clamp(value, low, high float64) float64 {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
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
