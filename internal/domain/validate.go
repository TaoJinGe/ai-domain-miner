package domain

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/idna"
)

var asciiLabel = regexp.MustCompile(`^[a-z0-9-]+$`)

// Constraints mirror the relevant AI settings that must be enforced in Go,
// independently of what the model returns.
type Constraints struct {
	Suffixes     []string
	MinPrefixLen int
	MaxPrefixLen int
	AllowDigits  bool
	AllowHyphens bool
}

// Normalized is a validated, lower-case, ASCII (Punycode) domain.
type Normalized struct {
	Full      string `json:"full"`
	Prefix    string `json:"prefix"`
	Suffix    string `json:"suffix"`
	LabelLen  int    `json:"labelLen"`
	LetterLen int    `json:"letterLen"`
}

var (
	ErrEmpty   = errors.New("域名为空")
	ErrFormat  = errors.New("域名格式不合法")
	ErrSuffix  = errors.New("域名后缀不在允许范围内")
	ErrLength  = errors.New("域名前缀长度不符合限制")
	ErrDigits  = errors.New("域名不允许包含数字")
	ErrHyphens = errors.New("域名不允许包含连字符")
	ErrTooLong = errors.New("域名过长")
	ErrIDN     = errors.New("国际化域名转换失败")
)

// Normalize cleans pasted/AI-produced text and validates it against user settings.
func Normalize(raw string, c Constraints) (Normalized, error) {
	cleaned := Clean(raw)
	if cleaned == "" {
		return Normalized{}, ErrEmpty
	}
	hadUnicode := false
	for _, r := range cleaned {
		if r > 127 {
			hadUnicode = true
			break
		}
	}
	ascii, err := idna.Lookup.ToASCII(cleaned)
	if err != nil {
		return Normalized{}, fmt.Errorf("%w: %v", ErrIDN, err)
	}
	ascii = strings.ToLower(strings.TrimSuffix(ascii, "."))
	if len(ascii) > 253 {
		return Normalized{}, ErrTooLong
	}
	if strings.Contains(ascii, "..") || !strings.Contains(ascii, ".") {
		return Normalized{}, ErrFormat
	}
	if strings.HasPrefix(ascii, ".") || strings.HasSuffix(ascii, ".") {
		return Normalized{}, ErrFormat
	}
	suffix := matchSuffix(ascii, c.Suffixes)
	if suffix == "" {
		return Normalized{}, ErrSuffix
	}
	prefix := strings.TrimSuffix(ascii, suffix)
	if prefix == "" || strings.Contains(prefix, ".") {
		return Normalized{}, ErrFormat
	}
	if !asciiLabel.MatchString(prefix) {
		return Normalized{}, ErrFormat
	}
	if strings.HasPrefix(prefix, "-") || strings.HasSuffix(prefix, "-") {
		return Normalized{}, ErrFormat
	}
	if len(prefix) > 63 {
		return Normalized{}, ErrTooLong
	}
	if !c.AllowHyphens && !hadUnicode && strings.Contains(prefix, "-") {
		return Normalized{}, ErrHyphens
	}
	if !c.AllowDigits && !hadUnicode && strings.ContainsAny(prefix, "0123456789") {
		return Normalized{}, ErrDigits
	}
	n := Normalized{
		Full:      ascii,
		Prefix:    prefix,
		Suffix:    suffix,
		LabelLen:  utf8.RuneCountInString(prefix),
		LetterLen: countLetters(prefix),
	}
	if c.MinPrefixLen > 0 && n.LabelLen < c.MinPrefixLen {
		return Normalized{}, fmt.Errorf("%w: 至少 %d 个字符", ErrLength, c.MinPrefixLen)
	}
	if c.MaxPrefixLen > 0 && n.LabelLen > c.MaxPrefixLen {
		return Normalized{}, fmt.Errorf("%w: 最多 %d 个字符", ErrLength, c.MaxPrefixLen)
	}
	return n, nil
}

// Clean extracts a bare domain from common copy/paste and AI output shapes.
func Clean(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.Trim(s, "`\"'<>[](){}，。；;、 ")
	s = strings.TrimPrefix(s, "https://")
	s = strings.TrimPrefix(s, "http://")
	s = strings.TrimPrefix(s, "//")
	if i := strings.IndexAny(s, "/?#"); i >= 0 {
		s = s[:i]
	}
	if i := strings.IndexAny(s, " \t\r\n"); i >= 0 {
		s = s[:i]
	}
	s = strings.TrimPrefix(s, "*.")
	s = strings.TrimSuffix(s, ".")
	return strings.ToLower(strings.TrimSpace(s))
}

// Extract finds plausible domains inside arbitrary text and returns unique values.
func Extract(text string) []string {
	var out []string
	seen := map[string]bool{}
	for _, field := range strings.FieldsFunc(text, func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune(",;，；、|()[]{}\"'`<>“”：:/／", r)
	}) {
		candidate := Clean(field)
		if !strings.Contains(candidate, ".") || seen[candidate] {
			continue
		}
		seen[candidate] = true
		out = append(out, candidate)
	}
	return out
}

func matchSuffix(ascii string, suffixes []string) string {
	best := ""
	for _, raw := range suffixes {
		s := strings.ToLower(strings.TrimSpace(raw))
		if !strings.HasPrefix(s, ".") {
			s = "." + s
		}
		if strings.HasSuffix(ascii, s) && len(s) > len(best) {
			best = s
		}
	}
	return best
}

func countLetters(s string) int {
	n := 0
	for _, r := range s {
		if r >= 'a' && r <= 'z' {
			n++
		}
	}
	return n
}
