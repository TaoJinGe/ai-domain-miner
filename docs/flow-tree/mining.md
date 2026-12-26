# FLOW_TREE —— 挖掘任务

## FLOW_ID：MINER_START_001

- 功能名称：开始自动挖掘 / 开始生成 / 开始检测
- 入口页面：主界面提示词面板
- 触发点：点击「开始挖掘」「开始生成」「开始检测」或 Ctrl+Enter（自动挖掘）
- 前端文件：`frontend/src/components/PromptPanel.vue`、`frontend/src/App.vue`
- 前端函数或事件：`startMining`、`startGenerating`、`startScanning` → 对应 Service 方法
- API/后端入口：Wails binding `Service.StartMining`、`Service.StartGenerating`、`Service.StartScanning`
- 后端核心文件：`internal/app/service.go`、`internal/miner/engine_lifecycle.go`、`engine_scan_lifecycle.go`
- 数据影响：prompts、domains、queue、app_state、ai_usage
- 状态变化：idle/paused/stopped → running；mode 为 mining/generate/scan；Start 清空本次计数，检测模式只处理待查询/失败域名
- 关联功能：MINER_LOOP_001、SETTINGS_PROMPT_AUTOSAVE_001、TRAY_SLEEP_001
- 风险等级：高（开始产生 AI/阿里云费用）
- 验证方式：三个开始按钮互斥；对应关闭按钮只关闭当前模式；生成模式不调用阿里云；检测模式不调用 AI；无 Key/无阿里云凭据时给出明确错误

## FLOW_ID：MINER_GENERATE_ONLY_001

- 功能名称：仅持续生成域名
- 入口页面：主界面提示词面板
- 触发点：点击「开始生成」
- 前端文件：`frontend/src/components/PromptPanel.vue`、`App.vue`
- 前端函数或事件：`startGenerating` → `Service.StartGenerating`
- API/后端入口：Wails binding `Service.StartGenerating(prompt)`
- 后端核心文件：`internal/miner/engine_loop.go`、`generate.go`、`generate_stream.go`
- 数据影响：domains、ai_usage；新域名为 pending，不自动查询
- 状态变化：mode=generate，phase=generating；持续生成直到「关闭生成」
- 关联功能：MINER_START_001、MINER_LOOP_001、DOMAIN_LIST_001
- 风险等级：中（只消耗 AI Token）
- 验证方式：生成时表格逐条出现；扫描数不增长；关闭后停止 AI 请求

## FLOW_ID：MINER_SCAN_ONLY_001

- 功能名称：仅检测待查询域名
- 入口页面：主界面提示词面板
- 触发点：点击「开始检测」
- 前端文件：`frontend/src/components/PromptPanel.vue`、`App.vue`
- 前端函数或事件：`startScanning` → `Service.StartScanning`
- API/后端入口：Wails binding `Service.StartScanning()`
- 后端核心文件：`internal/miner/engine_scan_lifecycle.go`、`engine_loop.go`、`scan.go`
- 数据影响：domains/queue；启动时把 failed/unknown 重新入队
- 状态变化：mode=scan，phase=querying；没有待查询域名时保持运行并轮询；关闭后停止
- 关联功能：MINER_START_001、MINER_LOOP_001、DOMAIN_LIST_001
- 风险等级：中（只消耗阿里云查询额度）
- 验证方式：生成停止后可单独检测；失败/未知域名可重试；不调用 AI

## FLOW_ID：MINER_LOOP_001

- 功能名称：自动生成→评分→查询循环
- 入口页面：无（后台自动）
- 触发点：`Engine.loop`
- 前端文件：`frontend/src/App.vue`（监听 miner:update）
- 前端函数或事件：`Events.On(miner:update)`
- API/后端入口：无 HTTP；Wails 事件 `miner:update`
- 后端核心文件：`internal/miner/engine_loop.go`、`generate.go`、`generate_stream.go`、`score.go`、`scan.go`、`internal/ai/stream.go`
- 数据影响：domains、queue、ai_usage、app_state；流式生成每完成一个域名即写入并发布事件
- 状态变化：phase 依次 generating → scoring → querying → waiting；开始挖掘时先把 failed/unknown 重新入队，优先补做未评分和待检测域名，遗留清空后才生成新域名；仅分数 ≥ 质量分界的域名进入阿里云检测；连续失败自动暂停；手动「域名AI打分」按当前分类全量分批评分，完成即停
- 关联功能：MINER_START_001、MINER_PAUSE_001、DOMAIN_LIST_001
- 风险等级：高（Token/查询额度）
- 验证方式：`go test ./internal/miner`；模拟模式下观察生成→打分→仅高分检测；已注册域名不进入 AI打分；低分不调用阿里云

## FLOW_ID：MINER_PAUSE_001

- 功能名称：暂停挖掘
- 入口页面：提示词面板 / 托盘菜单
- 触发点：点击「暂停挖掘」或托盘「暂停挖掘」
- 前端文件：`frontend/src/components/PromptPanel.vue`、`frontend/src/App.vue`
- 前端函数或事件：`pauseMining` → `Service.PauseMining`
- API/后端入口：Wails binding `Service.PauseMining`
- 后端核心文件：`internal/app/service.go`、`internal/miner/engine_lifecycle.go`
- 数据影响：app_state（miner_state）
- 状态变化：running → paused；取消 Context；关闭空闲 AI 连接
- 关联功能：MINER_RESUME_001、MINER_LOOP_001
- 风险等级：中
- 验证方式：运行中暂停，1–2 秒内扫描数不再增长，状态显示已暂停

## FLOW_ID：MINER_RESUME_001

- 功能名称：继续挖掘
- 入口页面：提示词面板 / 托盘菜单
- 触发点：点击「继续挖掘」或托盘「开始挖掘」
- 前端文件：`frontend/src/components/PromptPanel.vue`
- 前端函数或事件：`resumeMining` → `Service.ResumeMining`
- API/后端入口：Wails binding `Service.ResumeMining`
- 后端核心文件：`internal/miner/engine_lifecycle.go`
- 数据影响：app_state；prompts（若提示词已变化）
- 状态变化：paused/sleeping/error → running；保留运行计数
- 关联功能：MINER_PAUSE_001、SETTINGS_PROMPT_AUTOSAVE_001
- 风险等级：高（恢复费用）
- 验证方式：暂停后统计保持，继续后继续增长；提示词变化后旧评分标记 stale

## FLOW_ID：MINER_STOP_001

- 功能名称：停止挖掘
- 入口页面：提示词面板
- 触发点：点击「停止挖掘」
- 前端文件：`frontend/src/components/PromptPanel.vue`
- 前端函数或事件：`stopMining` → `Service.StopMining`
- API/后端入口：Wails binding `Service.StopMining`
- 后端核心文件：`internal/miner/engine_lifecycle.go`
- 数据影响：app_state；未完成队列保留
- 状态变化：running/paused → stopped；取消 Context 并释放 Provider
- 关联功能：TRAY_SLEEP_001、MINER_START_001
- 风险等级：中
- 验证方式：停止后状态「已停止」、扫描数不变；重新开始清空本次计数

## FLOW_ID：MINER_MANUAL_REQUERY_001

- 功能名称：手动重新查询选中域名
- 入口页面：结果表格批量栏
- 触发点：选中域名 →「重新查询」
- 前端文件：`frontend/src/components/ResultsPanel.vue`、`BatchBar.vue`
- 前端函数或事件：`requerySelected` → `Service.RequeryDomains`
- API/后端入口：Wails binding `Service.RequeryDomains(ids)`
- 后端核心文件：`internal/app/service_data.go`、`internal/miner/manual.go`、`internal/store/domains_write.go`
- 数据影响：domains.status/checked_at、queue
- 状态变化：选中域名重置为 pending；运行中入队，空闲时立即一次性查询
- 关联功能：DOMAIN_LIST_001、MINER_LOOP_001
- 风险等级：中（消耗查询额度）
- 验证方式：选中可注册域名重查，状态先 pending，再变回真实/模拟结果；不删除历史

## FLOW_ID：MINER_MANUAL_RESCORE_001

- 功能名称：手动重新评分选中域名
- 入口页面：结果表格批量栏
- 触发点：选中可注册域名 →「重新评分」
- 前端文件：`frontend/src/components/ResultsPanel.vue`、`BatchBar.vue`
- 前端函数或事件：`rescoreSelected` → `Service.RescoreDomains`
- API/后端入口：Wails binding `Service.RescoreDomains(ids)`
- 后端核心文件：`internal/app/service_data.go`、`internal/miner/manual.go`、`internal/miner/score.go`
- 数据影响：domains.score/meaning/reason/weakness/scored_at、queue、ai_usage
- 状态变化：旧评分置空 → 重新评分；评分关联当前 prompt_id
- 关联功能：MINER_LOOP_001、SETTINGS_PROMPT_AUTOSAVE_001
- 风险等级：中（产生 Token 费用）
- 验证方式：重评后分数/评价更新；不可注册域名返回错误且不评分

## FLOW_ID：SUFFIX_PICK_001

- 功能名称：首页后缀选择器（勾选即只生成这些后缀）
- 入口页面：主界面提示词面板头部的「后缀」按钮
- 触发点：点击后缀按钮展开弹层 → 勾选/取消后缀 → 自动写回设置
- 前端文件：`frontend/src/components/SuffixPicker.vue`、`frontend/src/components/PromptPanel.vue`、`frontend/src/App.vue`
- 前端函数或事件：`toggle()` → `emit('update:suffixes')` → `App.saveSuffixes` → `Service.SetSuffixes`
- API/后端入口：Wails binding `Service.SetSuffixes(suffixes)`
- 后端核心文件：`internal/app/service_suffix.go`、`internal/config/settings.go`（Normalize/Validate）、`internal/ai/prompts.go`（后缀约束行）
- 数据影响：settings.ai.suffixes；生成结果 domains.suffix 只可能来自该集合
- 状态变化：运行中的任务暂停并提示「后缀已更新」；至少保留一个后缀，空选不生效
- 关联功能：MINER_START_001、SETTINGS_SAVE_001、SETTINGS_PROMPT_AUTOSAVE_001
- 风险等级：中（错误的空集合会阻断生成，已由 Normalize/Validate 兜底）
- 验证方式：只勾 .cc 后生成结果全部为 .cc；勾选优先于提示词中写的 .com；重置回到 .com

## FLOW_ID：GEN_LENGTH_001

- 功能名称：前缀长度约束（提示词折算 + 首页长度选择）
- 入口页面：主界面提示词面板的「长度」输入；提示词正文中的「N 位」描述
- 触发点：修改长度输入 → `Service.SetLengthRange`；每次生成前解析提示词位数
- 前端文件：`frontend/src/components/PromptPanel.vue`、`frontend/src/composables/useGenerationLimits.ts`、`App.vue`
- 前端函数或事件：`changeLength` → `emit('update:length')` → `saveLength` → `Service.SetLengthRange`
- API/后端入口：Wails binding `Service.SetLengthRange(min, max)`
- 后端核心文件：`internal/app/service_length.go`、`internal/miner/generate.go`、`internal/miner/length_hint.go`、`internal/ai/prompts.go`
- 数据影响：settings.ai.minPrefixLen/maxPrefixLen/lengthPinned；domains 只接收长度合规的前缀
- 状态变化：`lengthPinned=false` 时按提示词折算为本轮固定长度；`true` 时选择框优先；运行中修改会暂停任务
- 关联功能：SUFFIX_PICK_001、MINER_START_001、SETTINGS_SAVE_001
- 风险等级：中（长度收窄会明显减少入库数量，属预期）
- 验证方式：提示词写「四位数」且未设长度 → 只入库 4 位前缀；首页设 4–4 后提示词写「不限长度」也只出 4 位；`go test ./internal/miner -run TestLengthHint`
