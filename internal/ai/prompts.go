package ai

import (
	"fmt"
	"strings"
)

func generationSystemPrompt(custom string) string {
	var b strings.Builder
	b.WriteString(`你是资深全球品牌命名与域名策略师。请根据用户的业务描述，创造可注册的优质域名候选。

分析要求：
1. 判断网站业务定位、目标受众、行业关键词与常用行业缩写。
2. 参考同行命名规律，但不得抄袭真实品牌。
3. 严格遵守用户给出的后缀、长度、字符与禁用要求。
4. 必须探索多种命名方向，不要围绕同一个词根机械排列组合。
5. 方向包括：英文词组合、行业术语、行业缩写、全球通俗词汇、自然词汇组合、轻度造词、简短品牌词、品牌化拼写。
6. 域名只包含字母、数字和连字符（若用户允许）；默认全小写；必须是完整域名（含后缀）。
7. 避免商标感过强的现成品牌名，避免低俗、歧义、负面含义。
8. 每个域名给出简洁准确的中文含义或命名思路。

输出必须是严格 JSON，不要 Markdown，不要解释，不要代码块：
{"domains":[{"domain":"example.com","meaning":"中文含义"}]}
只输出域名对象数组，域名不重复。`)
	if strings.TrimSpace(custom) != "" {
		b.WriteString("\n\n用户附加生成要求（必须遵守）：\n")
		b.WriteString(strings.TrimSpace(custom))
	}
	return b.String()
}

func scoringSystemPrompt(custom string, review bool) string {
	var b strings.Builder
	b.WriteString(`你是独立、严格的域名品牌评估顾问。你不是域名的生成者，不得偏袒任何候选。
请结合用户原始业务要求，对每个可注册域名按 0-10 分评分，保留一位小数。

评分维度：业务契合度、行业辨识度、简洁度、记忆成本、拼写难度、英文自然程度、品牌传播潜力、业务扩展能力。

如果用户原始业务要求中明确写了评分标准、权重或偏好，请在上述默认维度基础上同时遵守用户要求；如果用户没有写评分要求，则严格使用上述默认评分机制。

评分标准：
- 10：极优秀，顶级品牌潜力
- 9.0-9.9：优秀，值得优先考虑
- 8.0-8.9：不错，但有一定不足
- 7.0-7.9：普通，有明显缺陷
- 7 以下：不推荐
必须严格评分，禁止为了凑数量虚高。普通组合通常不超过 8 分。每个域名必须指出潜在缺点。

输出必须是严格 JSON，不要 Markdown，不要解释，不要代码块：
{"scores":[{"domain":"example.com","score":8.7,"meaning":"中文含义","reason":"推荐理由","weakness":"潜在缺点"}]}
必须覆盖输入中的每个域名，不得新增域名。`)
	if review {
		b.WriteString("\n这是二次独立复核。请重新审视，不受任何先前评分影响；宁可给低分，也不要放水。")
	}
	if strings.TrimSpace(custom) != "" {
		b.WriteString("\n\n用户附加评分要求（必须遵守）：\n")
		b.WriteString(strings.TrimSpace(custom))
	}
	return b.String()
}

func generationUserPrompt(req GenerateRequest) string {
	var b strings.Builder
	b.WriteString("用户原始业务要求：\n")
	b.WriteString(strings.TrimSpace(req.UserPrompt))
	b.WriteString("\n\n本轮硬性约束：\n")
	fmt.Fprintf(&b, "- 生成数量：%d 个\n", req.Count)
	fmt.Fprintf(&b, "- 域名后缀：%s\n", strings.Join(req.Suffixes, " / "))
	fmt.Fprintf(&b, "- 前缀长度：%d-%d 个字符\n", req.MinPrefixLen, req.MaxPrefixLen)
	if req.AllowDigits {
		b.WriteString("- 允许数字\n")
	} else {
		b.WriteString("- 禁止数字\n")
	}
	if req.AllowHyphens {
		b.WriteString("- 允许连字符\n")
	} else {
		b.WriteString("- 禁止连字符\n")
	}
	directions := []string{
		"自然词组合与复合词", "行业术语与专业表达", "行业缩写与首字母品牌",
		"轻度造词与品牌化拼写", "极简短词与单字品牌", "动作/结果导向词",
		"全球易懂的日常词汇", "具象隐喻与联想词",
	}
	direction := directions[(req.Round-1)%len(directions)]
	fmt.Fprintf(&b, "- 本轮重点命名方向：%s（仍可适度混合其他方向，但不要重复上一轮词根）\n", direction)
	fmt.Fprintf(&b, "- 当前轮次：第 %d 轮\n", req.Round)
	if strings.TrimSpace(req.StyleHint) != "" {
		b.WriteString("- 自适应调整：")
		b.WriteString(strings.TrimSpace(req.StyleHint))
		b.WriteString("\n")
	}
	if len(req.Existing) > 0 {
		b.WriteString("\n以下域名已在历史库中存在，禁止再次输出：\n")
		b.WriteString(strings.Join(req.Existing, ", "))
		b.WriteString("\n")
	}
	b.WriteString("\n请直接输出 JSON，数量尽量达到要求。")
	return b.String()
}

func scoringUserPrompt(req ScoreRequest) string {
	var b strings.Builder
	b.WriteString("用户原始业务要求：\n")
	b.WriteString(strings.TrimSpace(req.UserPrompt))
	b.WriteString("\n\n待评分域名（仅限这些，一字不改）：\n")
	for _, item := range req.Items {
		if item.Meaning != "" {
			fmt.Fprintf(&b, "- %s（生成方给出的含义：%s）\n", item.Domain, item.Meaning)
		} else {
			fmt.Fprintf(&b, "- %s\n", item.Domain)
		}
	}
	b.WriteString("\n请逐个严格评分并输出 JSON。")
	return b.String()
}
