package config

import "strings"

func defaultModelForBaseURL(baseURL string) string {
	u := strings.ToLower(baseURL)
	switch {
	case strings.Contains(u, "minimax"):
		return "MiniMax-M3.1-Flash"
	case strings.Contains(u, "deepseek"):
		return "deepseek-chat"
	case strings.Contains(u, "dashscope"):
		return "qwen-plus"
	case strings.Contains(u, "moonshot"):
		return "moonshot-v1-8k"
	default:
		return "gpt-4o-mini"
	}
}

func isMiniMaxBaseURL(baseURL string) bool {
	return strings.Contains(strings.ToLower(baseURL), "minimax")
}

func isRetiredMiniMaxModel(model string) bool {
	m := strings.ToLower(strings.TrimSpace(model))
	if !strings.HasPrefix(m, "minimax-m2") {
		return false
	}
	return len(m) == len("minimax-m2") || m[len("minimax-m2")] == '.' || m[len("minimax-m2")] == '-'
}
