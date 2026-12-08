# TREE_MAP —— internal/ai

OpenAI Compatible 客户端与提示词层。禁止把 API Key 写入本目录任何文件。

| 文件 | 职责 | 关联 FLOW_ID / 修改影响 |
| --- | --- | --- |
| `types.go` | Generate/Score 请求、Usage、错误分类与退避 | AI 契约 |
| `client.go` | Chat Completions HTTP 调用、连接复用、鉴权/额度/超时分类、测试连接 | SETTINGS_TEST_AI_001 |
| `models.go` | GET `/models` 读取当前 Key 可用模型；供设置页修正已下线模型 | SETTINGS_TEST_AI_001 |
| `stream.go` | SSE 流式生成解析，完整域名对象立即回调 | MINER_LOOP_001；表格逐条出现 |
| `prompts.go` | 生成、评分、二次复核的独立系统提示词 | 生成质量、评分严格性 |
| `parse.go` | Markdown/前后缀文本中的 JSON 容错提取、域名/评分解析 | 输出稳健性 |
| `dimensions.go` | 六维评分的嵌套/平铺/数组/别名兼容解析 | 输出稳健性 |
| `generate.go` | 生成请求、结果清洗去重 | MINER_LOOP_001 |
| `score.go` | 评分请求、仅评分输入域名、忽略越界结果 | MINER_LOOP_001 |
| `ai_test.go` | JSON 解析、HTTP、认证失败单元测试 | 测试文件 |
| `models_test.go` | `/models` 解析、去重、认证失败单元测试 | 测试文件 |
| `stream_test.go` | SSE 分块解析、逐条回调单元测试 | 测试文件 |
