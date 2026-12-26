# TREE_MAP —— internal/miner

自动挖掘状态机。所有任务必须支持 Context 取消，暂停后禁止发起新 API 请求。

| 文件 | 职责 | 关联 FLOW_ID / 修改影响 |
| --- | --- | --- |
| `engine_types.go` | 状态/阶段常量、Snapshot、AI/Checker Provider 接口、引擎字段与事件发布 | 状态机契约、所有挖掘动作 |
| `engine_lifecycle.go` | Start/Resume/Pause/Stop/Sleep/Wake、状态持久化、崩溃恢复 | MINER_START_001、MINER_PAUSE_001、MINER_RESUME_001、MINER_STOP_001、TRAY_SLEEP_001 |
| `engine_prompt.go` | 提示词激活、评分失效标记、上次提示词保存 | MINER_START_001、SETTINGS_PROMPT_AUTOSAVE_001 |
| `engine_loop.go` | 生成→扫描→评分循环、仅生成/仅检测模式、限制检查、连续错误退避 | MINER_LOOP_001、MINER_GENERATE_ONLY_001、MINER_SCAN_ONLY_001 |
| `engine_scan_lifecycle.go` | 仅检测模式启动、失败/未知域名重新入队 | MINER_SCAN_ONLY_001 |
| `generate.go` | 每轮生成、提示词位数折算、规范化、去重、低命中自适应、Token 统计 | MINER_LOOP_001、GEN_LENGTH_001 |
| `length_hint.go` | 从提示词解析「N 位 / N 个字母」（支持中文数字） | GEN_LENGTH_001 |
| `generate_stream.go` | 流式生成逐条入库、实时计数/表格刷新、低命中自适应 | MINER_LOOP_001 |
| `scan.go` | 查询 Worker Pool、统一限流、批量落库、阿里云致命错误暂停 | MINER_LOOP_001 |
| `score.go` | 评分分批并发、二次复核取低分、缺失域名延后 | MINER_LOOP_001 |
| `manual.go` | 空闲时单次手动重查/重评；运行中仅入队 | MINER_MANUAL_REQUERY_001、MINER_MANUAL_RESCORE_001 |
| `limiter.go` | 共享 QPS 时间槽，无额外常驻 Goroutine | 查询速度 |
| `engine_test.go` | 完整流程、限制、暂停/恢复、重启持久化、手动操作测试 | 测试文件 |
