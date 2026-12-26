package miner

import (
	"regexp"
	"strconv"
	"strings"
)

var arabicLengthPattern = regexp.MustCompile(`(\d+)\s*(?:位|个字符|个字母)`)

var chineseDigits = map[rune]int{
	'一': 1, '二': 2, '三': 3, '四': 4, '五': 5,
	'六': 6, '七': 7, '八': 8, '九': 9, '十': 10,
}

var chineseLengthPattern = regexp.MustCompile(`[一二三四五六七八九十]{1,2}\s*(?:位|个字符|个字母)`)

// lengthHint reads an explicit "N 位 / N 个字母" requirement from the prompt.
// Only unambiguous single numbers are accepted; anything else returns false and
// the configured range stays in charge.
func lengthHint(prompt string) (int, bool) {
	for _, match := range arabicLengthPattern.FindAllStringSubmatch(prompt, -1) {
		n, err := strconv.Atoi(match[1])
		if err == nil && n >= 1 && n <= 63 {
			return n, true
		}
	}
	for _, match := range chineseLengthPattern.FindAllString(prompt, -1) {
		text := strings.TrimSpace(match)
		text = strings.TrimSuffix(text, "位")
		text = strings.TrimSuffix(text, "个字符")
		text = strings.TrimSuffix(text, "个字母")
		if n, ok := chineseNumber(text); ok && n >= 1 && n <= 63 {
			return n, true
		}
	}
	return 0, false
}

// chineseNumber parses values from 一 to 九十九, e.g. 四, 十, 十四, 二十.
func chineseNumber(text string) (int, bool) {
	runes := []rune(text)
	if len(runes) == 0 {
		return 0, false
	}
	tenIndex := -1
	for i, r := range runes {
		if r == '十' {
			tenIndex = i
			break
		}
		if _, ok := chineseDigits[r]; !ok {
			return 0, false
		}
	}
	if tenIndex < 0 {
		if len(runes) != 1 {
			return 0, false
		}
		digit, ok := chineseDigits[runes[0]]
		return digit, ok
	}
	left := 1
	if tenIndex > 0 {
		digit, ok := chineseDigits[runes[0]]
		if !ok {
			return 0, false
		}
		left = digit
	}
	right := 0
	if tenIndex+1 < len(runes) {
		digit, ok := chineseDigits[runes[tenIndex+1]]
		if !ok || digit >= 10 {
			return 0, false
		}
		right = digit
	}
	return left*10 + right, true
}
