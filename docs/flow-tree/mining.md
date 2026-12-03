# FLOW_TREE —— 挖掘任务

## FLOW_ID：MINER_START_001

- 功能名称：开始自动挖掘
- 入口页面：主界面提示词面板
- 触发点：点击「开始挖掘」或 Ctrl+Enter
- 前端文件：`frontend/src/components/PromptPanel.vue`、`frontend/src/App.vue`
- 前端函数或事件：`startMining` → `Service.StartMining`
- API/后端入口：Wails binding `Service.StartMining(prompt)`
- 后端核心文件：`internal/app/service.go`、`internal/miner/engine_lifecycle.go`
- 数据影响：prompts、domains、queue、app_state、ai_usage
- 状态变化：idle/paused/stopped → running；清空本次计数（Start）；激活提示词版本并重算 stale
- 关联功能：MINER_LOOP_001、SETTINGS_PROMPT_AUTOSAVE_001、TRAY_SLEEP_001
- 风险等级：高（开始产生 AI/阿里云费用）
- 验证方式：输入提示词点击开始，观察状态从生成→查询→评分，统计与表格增长；无 Key 时提示错误

## FLOW_ID：MINER_LOOP_001

- 功能名称：自动生成→查询→评分循环
- 入口页面：无（后台自动）
- 触发点：`Engine.loop`
- 前端文件：`frontend/src/App.vue`（监听 miner:update）
- 前端函数或事件：`Events.On(miner:update)`
- API/后端入口：无 HTTP；Wails 事件 `miner:update`
- 后端核心文件：`internal/miner/engine_loop.go`、`generate.go`、`generate_stream.go`、`scan.go`、`score.go`、`internal/ai/stream.go`
- 数据影响：domains、queue、ai_usage、app_state；流式生成每完成一个域名即写入并发布事件
- 状态变化：phase 在 generating/querying/scoring/waiting 间切换；generated 随每个流式域名递增；达到限制自动 paused
- 关联功能：MINER_START_001、MINER_PAUSE_001、DOMAIN_LIST_001
- 风险等级：高（Token/查询额度）
- 验证方式：`go test ./internal/miner`；模拟模式下观察 10 个域名生成、查询、评分与去重；流式生成时表格逐条出现，不必等待全部 40 个完成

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
