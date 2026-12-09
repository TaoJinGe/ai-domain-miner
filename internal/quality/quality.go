package quality

import (
	"fmt"
	"math"
	"strings"
	"unicode"
)

const RuleVersion = "strict-v1-2026-12"

// RuleSet contains only requirements that can be checked deterministically.
// Preferences must stay in the AI prompt and must not disqualify a domain.
type RuleSet struct {
	Suffixes    []string
	MinLength   int
	MaxLength   int
	AllowDigits bool
	AllowHyphen bool
	MustContain []string
	Forbidden   []string
}

type HardResult struct {
	Qualified bool
	Reason    string
}

func Validate(domain string, rules RuleSet) HardResult {
	name := strings.ToLower(strings.TrimSpace(strings.TrimSuffix(domain, ".")))
	if name == "" {
		return HardResult{Reason: "域名为空"}
	}
	suffix := ""
	for _, candidate := range rules.Suffixes {
		candidate = strings.ToLower(strings.TrimSpace(candidate))
		if candidate != "" && strings.HasSuffix(name, candidate) && len(candidate) > len(suffix) {
			suffix = candidate
		}
	}
	if len(rules.Suffixes) > 0 && suffix == "" {
		return HardResult{Reason: "后缀不在允许范围内"}
	}
	prefix := strings.TrimSuffix(name, suffix)
	if rules.MinLength > 0 && len([]rune(prefix)) < rules.MinLength {
		return HardResult{Reason: fmt.Sprintf("前缀少于 %d 个字符", rules.MinLength)}
	}
	if rules.MaxLength > 0 && len([]rune(prefix)) > rules.MaxLength {
		return HardResult{Reason: fmt.Sprintf("前缀超过 %d 个字符", rules.MaxLength)}
	}
	for _, r := range prefix {
		switch {
		case unicode.IsLetter(r):
		case unicode.IsDigit(r):
			if !rules.AllowDigits {
				return HardResult{Reason: "包含不允许的数字"}
			}
		case r == '-':
			if !rules.AllowHyphen {
				return HardResult{Reason: "包含不允许的连字符"}
			}
		default:
			return HardResult{Reason: "包含不允许的字符"}
		}
	}
	if strings.HasPrefix(prefix, "-") || strings.HasSuffix(prefix, "-") {
		return HardResult{Reason: "连字符不能位于首尾"}
	}
	for _, word := range rules.MustContain {
		if word = strings.ToLower(strings.TrimSpace(word)); word != "" && !strings.Contains(prefix, word) {
			return HardResult{Reason: "缺少必须包含的词汇: " + word}
		}
	}
	for _, word := range rules.Forbidden {
		if word = strings.ToLower(strings.TrimSpace(word)); word != "" && strings.Contains(prefix, word) {
			return HardResult{Reason: "包含禁止词汇: " + word}
		}
	}
	return HardResult{Qualified: true}
}

// DimensionScores are 0-10. Go computes the weighted 10-point result instead
// of trusting the model's own aggregate score.
type DimensionScores struct {
	BusinessFit    float64 `json:"businessFit"`
	UserClarity    float64 `json:"userClarity"`
	Memorability   float64 `json:"memorability"`
	Language       float64 `json:"language"`
	Brevity        float64 `json:"brevity"`
	BrandPotential float64 `json:"brandPotential"`
}

var dimensionWeights = map[string]float64{
	"businessFit":    0.25,
	"userClarity":    0.20,
	"memorability":   0.20,
	"language":       0.15,
	"brevity":        0.10,
	"brandPotential": 0.10,
}

var defectCaps = map[string]float64{
	"obscure_abbreviation":      7.0,
	"forced_wordplay":           7.0,
	"keyword_stuffing":          7.0,
	"meaningless_suffix":        6.5,
	"deliberate_misspelling":    7.0,
	"business_misunderstanding": 6.5,
	"restricts_future_scope":    8.0,
	"low_industry_legibility":   7.5,
	"brand_confusion":           5.0,
}

var defectLabels = map[string]string{
	"obscure_abbreviation":      "主要含义依赖生僻缩写",
	"forced_wordplay":           "需要牵强拆词才能解释",
	"keyword_stuffing":          "明显关键词堆砌",
	"meaningless_suffix":        "无意义字母或数字后缀",
	"deliberate_misspelling":    "刻意错拼，增加输入成本",
	"business_misunderstanding": "容易产生严重业务误解",
	"restricts_future_scope":    "明显限制未来业务范围",
	"low_industry_legibility":   "行业辨识度不足",
	"brand_confusion":           "存在明显品牌混淆风险",
}

func Weighted(d DimensionScores) float64 {
	return d.BusinessFit*0.25 + d.UserClarity*0.20 + d.Memorability*0.20 +
		d.Language*0.15 + d.Brevity*0.10 + d.BrandPotential*0.10
}

// Cap returns the most restrictive applicable cap and its reasons.
func Cap(codes []string) (float64, []string) {
	capScore := 10.0
	var reasons []string
	for _, code := range codes {
		code = strings.TrimSpace(strings.ToLower(code))
		if value, ok := defectCaps[code]; ok && value < capScore {
			capScore = value
		}
		if label, ok := defectLabels[code]; ok {
			reasons = append(reasons, label)
		}
	}
	return capScore, reasons
}

func Final(weighted, capScore float64) float64 {
	value := weighted
	if capScore > 0 && capScore < value {
		value = capScore
	}
	if value < 0 {
		value = 0
	}
	if value > 10 {
		value = 10
	}
	return math.Round(value*10) / 10
}

// EliminatedCap is the ceiling applied to a domain that fails a hard rule.
// It is deliberately low but never zero: every domain must keep a real score
// so the table never shows an empty "0.0" row.
const EliminatedCap = 3.5

func Level(score float64) string {
	switch {
	case score >= 9.5:
		return "顶级"
	case score >= 9.0:
		return "优秀"
	case score >= 8.0:
		return "良好"
	case score >= 7.0:
		return "普通"
	case score >= 6.0:
		return "一般"
	case score >= 5.0:
		return "较差"
	default:
		return "不建议"
	}
}

func Recommendation(qualified bool, score float64) string {
	if !qualified {
		return "淘汰"
	}
	if score >= 9 {
		return "推荐"
	}
	if score >= 8 {
		return "备选"
	}
	return "不推荐"
}
