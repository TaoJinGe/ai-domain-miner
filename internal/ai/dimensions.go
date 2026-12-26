package ai

import (
	"encoding/json"
	"strings"
)

// Dimension parsing is deliberately tolerant: different OpenAI-compatible
// models return the six dimensions nested, flattened, renamed or as an array.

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
		// Accept any nested object that carries all six named dimensions.
		for _, raw := range m {
			nested, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			if candidate := readDimensionMap(nested); candidate.filled() {
				return candidate
			}
		}
	}
	if d.empty() {
		for _, key := range []string{"dimension_scores", "dimensions"} {
			if candidate := readDimensionArray(m[key]); !candidate.empty() {
				return candidate
			}
		}
	}
	return d
}

func readDimensionArray(raw any) DimensionScores {
	switch arr := raw.(type) {
	case []any:
		if len(arr) < 6 {
			return DimensionScores{}
		}
		values := make([]float64, 0, 6)
		for _, item := range arr[:6] {
			n, ok := toNumber(item)
			if !ok {
				values = nil
				break
			}
			values = append(values, clamp(n, 0, 10))
		}
		if len(values) == 6 {
			return DimensionScores{BusinessFit: values[0], UserClarity: values[1],
				Memorability: values[2], Language: values[3], Brevity: values[4], BrandPotential: values[5]}
		}
		d := DimensionScores{}
		for _, item := range arr {
			obj, ok := item.(map[string]any)
			if !ok {
				continue
			}
			name := normalizeDimensionKey(stringField(obj, "name", "key", "dimension", "维度"))
			score := clamp(numberFieldDefault(obj, 0, "score", "value", "rating", "分数"), 0, 10)
			d.assign(name, score)
		}
		return d
	case []map[string]any:
		d := DimensionScores{}
		for _, obj := range arr {
			name := normalizeDimensionKey(stringField(obj, "name", "key", "dimension", "维度"))
			score := clamp(numberFieldDefault(obj, 0, "score", "value", "rating", "分数"), 0, 10)
			d.assign(name, score)
		}
		return d
	}
	return DimensionScores{}
}

func readDimensionMap(m map[string]any) DimensionScores {
	d := DimensionScores{}
	// Exact keys first (fast path, includes the documented schema).
	d.assign("businessfit", clamp(numberFieldDefault(m, 0, "businessFit", "business_fit"), 0, 10))
	d.assign("userclarity", clamp(numberFieldDefault(m, 0, "userClarity", "user_clarity"), 0, 10))
	d.assign("memorability", clamp(numberFieldDefault(m, 0, "memorability"), 0, 10))
	d.assign("language", clamp(numberFieldDefault(m, 0, "language"), 0, 10))
	d.assign("brevity", clamp(numberFieldDefault(m, 0, "brevity"), 0, 10))
	d.assign("brandpotential", clamp(numberFieldDefault(m, 0, "brandPotential", "brand_potential"), 0, 10))
	if d.empty() {
		// Fall back to normalized aliases, including "_score" keys and Chinese.
		for key, raw := range m {
			n, ok := toNumber(raw)
			if !ok {
				continue
			}
			d.assign(normalizeDimensionKey(key), clamp(n, 0, 10))
		}
	}
	return d
}

func (d *DimensionScores) assign(key string, score float64) {
	if score <= 0 {
		return
	}
	switch {
	case strings.Contains(key, "business"), strings.Contains(key, "fit"), strings.Contains(key, "业务"):
		if d.BusinessFit == 0 {
			d.BusinessFit = score
		}
	case strings.Contains(key, "user"), strings.Contains(key, "clarity"), strings.Contains(key, "用户"):
		if d.UserClarity == 0 {
			d.UserClarity = score
		}
	case strings.Contains(key, "memor"), strings.Contains(key, "memory"), strings.Contains(key, "记忆"):
		if d.Memorability == 0 {
			d.Memorability = score
		}
	case strings.Contains(key, "language"), strings.Contains(key, "spelling"), strings.Contains(key, "语言"):
		if d.Language == 0 {
			d.Language = score
		}
	case strings.Contains(key, "brevity"), strings.Contains(key, "concise"), strings.Contains(key, "简洁"):
		if d.Brevity == 0 {
			d.Brevity = score
		}
	case strings.Contains(key, "brand"), strings.Contains(key, "potential"), strings.Contains(key, "品牌"):
		if d.BrandPotential == 0 {
			d.BrandPotential = score
		}
	}
}

func normalizeDimensionKey(key string) string {
	key = strings.ToLower(strings.TrimSpace(key))
	key = strings.ReplaceAll(key, "_", "")
	key = strings.ReplaceAll(key, "-", "")
	key = strings.ReplaceAll(key, " ", "")
	key = strings.TrimSuffix(key, "score")
	return key
}

func toNumber(raw any) (float64, bool) {
	switch n := raw.(type) {
	case float64:
		return n, true
	case json.Number:
		value, err := n.Float64()
		return value, err == nil
	case int:
		return float64(n), true
	case string:
		value, ok := numberField(map[string]any{"v": n}, "v")
		return value, ok
	}
	return 0, false
}

func (d DimensionScores) filled() bool {
	return d.BusinessFit > 0 && d.UserClarity > 0 && d.Memorability > 0 &&
		d.Language > 0 && d.Brevity > 0 && d.BrandPotential > 0
}

func (d DimensionScores) empty() bool {
	return d.BusinessFit == 0 && d.UserClarity == 0 && d.Memorability == 0 &&
		d.Language == 0 && d.Brevity == 0 && d.BrandPotential == 0
}
