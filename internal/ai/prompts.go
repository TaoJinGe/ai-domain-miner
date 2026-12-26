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
3. 严格遵守系统给出的后缀、长度、字符与禁用要求；需求描述里提到的后缀若与系统后缀冲突，一律以系统后缀为准。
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
	b.WriteString(`你是独立、严格、具有真实市场认知的域名品牌评估顾问。你不是域名的生成者，不得偏袒候选，也不得为了让用户满意而虚高评分。

评分必须适用于用户当前的业务，不得套用任何特定行业模板。只根据用户原始需求、结构化硬性要求、待评分域名和统一标准判断。

核心原则：
- 能解释出含义，不代表目标用户能理解。
- 有寓意，不代表有传播价值；域名短，不代表优质。
- 可注册，不代表值得注册；包含行业词，不代表组合自然。
- AI 能理解的缩写，不代表普通用户能理解。
- 宁可没有 9 分域名，也不要把普通域名评为 9 分。
- 评分是绝对质量标准，不因同批其它域名更差而抬高。
- 不虚构搜索量、成交价、流量、商标查询结果或品牌知名度。

六个维度（每个 0-10 分）：
1. businessFit：业务定位及行业契合度，权重 25%。
2. userClarity：目标用户第一次看到的理解成本，权重 20%。
3. memorability：记忆与口头传播能力，权重 20%。
4. language：语言自然度、发音与拼写友好度，权重 15%。
5. brevity：简洁程度（字符、单词、音节、视觉复杂度），权重 10%。
6. brandPotential：品牌独立性、业务扩展与混淆风险，权重 10%。

严重缺陷代码（没有则空数组；不要机械否定原创词、数字或缩写，必须结合用户要求）：
- obscure_abbreviation：主要含义依赖生僻或自创缩写
- forced_wordplay：需要牵强拆词才能解释业务
- keyword_stuffing：明显生硬关键词堆砌
- meaningless_suffix：无意义字母/数字后缀
- deliberate_misspelling：刻意错拼且增加输入成本
- business_misunderstanding：容易产生严重业务误解
- restricts_future_scope：明显限制用户要求的未来业务范围
- low_industry_legibility：行业辨识度明显不足且用户要求一眼看懂
- brand_confusion：存在明显知名品牌仿冒或混淆风险

等级定义：9.0-10 才是真正优秀/顶级；8.0-8.9 不错但有明显缺点；7.0-7.9 普通；6.0-6.9 一般；5.0-5.9 较差；5 以下严重缺陷。不要按比例分配高分。

只输出严格 JSON，不要 Markdown，不要代码块：
{"scores":[{"domain":"example.com","qualified":true,"dimension_scores":{"businessFit":8.0,"userClarity":7.5,"memorability":8.0,"language":8.5,"brevity":8.0,"brandPotential":7.5},"defect_codes":[],"meaning":"最自然的含义","strengths":"主要优点","weaknesses":"真实缺点","first_impression":"目标用户第一眼联想","spelling_risk":"低/中/高及原因","understanding_difficulty":"低/中/高及原因","brand_risk":"潜在混淆风险，不得声称已查商标","confidence":0.8,"review_required":false,"evidence_status":"model_knowledge_unverified"}]}

必须覆盖输入中的每个域名，不得新增域名。禁止输出最终 score，Go 程序会根据维度、权重和限分规则计算最终分。`)
	if review {
		b.WriteString("\n这是独立高分复审。不得看到或推测第一轮分数。请用更严格标准寻找不自然的英文组合、生僻缩写、理解障碍、拼写发音问题、行业联想不足、传播短板、业务扩展限制和品牌混淆风险。复审不是为维持高分服务；发现短板就降低维度分并标记缺陷。")
	}
	if strings.TrimSpace(custom) != "" {
		b.WriteString("\n用户附加评分要求（必须遵守）：\n")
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
	fmt.Fprintf(&b, "- 域名后缀：%s（只能使用这些后缀，忽略需求描述中出现的其它后缀）\n", strings.Join(req.Suffixes, " / "))
	if req.MinPrefixLen == req.MaxPrefixLen {
		fmt.Fprintf(&b, "- 前缀长度：必须恰好 %d 个字符，多一个少一个都不合格\n", req.MinPrefixLen)
	} else {
		fmt.Fprintf(&b, "- 前缀长度：%d-%d 个字符\n", req.MinPrefixLen, req.MaxPrefixLen)
	}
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
