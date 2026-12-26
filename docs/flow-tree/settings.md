# FLOW_TREE —— 设置与凭据

## FLOW_ID：SETTINGS_SAVE_001

- 功能名称：打开并保存设置
- 入口页面：主界面设置弹窗
- 触发点：标题栏齿轮 → 修改 →「保存设置」
- 前端文件：`frontend/src/components/SettingsDialog.vue`、`.../settings/*.vue`、`App.vue`
- 前端函数或事件：`openSettings`、`save`、`Service.SaveSettings`
- API/后端入口：Wails binding `Service.SaveSettings(SettingsInput)`
- 后端核心文件：`internal/app/service_settings.go`、`internal/config/store.go`、`internal/app/tray.go`、`internal/app/window_bounds.go`
- 状态变化：设置更新；保存后设置窗口保持打开，可继续获取模型/测试连接；AI/阿里云设置有变化且任务运行中 → 自动暂停；autoCheckUpdates 同步到更新管理器；startupWindow 下次启动生效，选择 last 时记录当前窗口边界
- 数据影响：settings.json（非敏感设置，含 startupWindow/windowBounds）；系统凭据（仅当输入新密钥）
- 关联功能：SETTINGS_TEST_AI_001、SETTINGS_TEST_ALIYUN_001、AUTOSTART_001、STARTUP_WINDOW_001、SETTINGS_PROMPT_AUTOSAVE_001、UPDATE_CHECK_001
- 风险等级：中（错误配置影响 API 调用）
- 验证方式：修改主题/休眠/启动窗口/模型/限制后保存；保存后窗口不关闭；重新打开保持；密钥不以明文出现在 settings.json

## FLOW_ID：SETTINGS_TEST_AI_001

- 功能名称：测试 AI 连接 / 获取可用模型
- 入口页面：设置 → AI 接口
- 触发点：点击「测试连接」或「获取模型」
- 前端文件：`frontend/src/components/settings/AISettings.vue`、`SettingsDialog.vue`
- 前端函数或事件：`testAI` → `Service.TestAI`；`fetchModels` → `Service.ListAIModels` → 模型下拉列表
- API/后端入口：Wails binding `Service.TestAI(SettingsInput)`、`Service.ListAIModels(SettingsInput)`
- 后端核心文件：`internal/app/service_ai.go`、`internal/ai/client.go`、`internal/ai/models.go`
- 数据影响：不保存设置；「获取模型」读取 `/models`，不发送聊天消息、不消耗生成 Token；「测试连接」可能产生极少量 Token
- 状态变化：检测到的模型写入草稿；模型为空或 MiniMax M2.x 已下线时自动选择当前模型；生成/评分模型失效时清空并跟随默认模型
- 关联功能：SETTINGS_SAVE_001
- 风险等级：低
- 验证方式：错误 Key 显示认证失败；mock server 返回 OK 时显示成功；MiniMax M3.x 仅返回 reasoning_content、最终 content 为空时仍判定连接成功

## FLOW_ID：SETTINGS_TEST_ALIYUN_001

- 功能名称：测试阿里云连接
- 入口页面：设置 → 阿里云 API
- 触发点：点击「测试连接」
- 前端文件：`frontend/src/components/settings/AliyunSettings.vue`
- 前端函数或事件：`testAliyun` → `Service.TestAliyun`
- API/后端入口：Wails binding `Service.TestAliyun(SettingsInput)`
- 后端核心文件：`internal/app/service.go`、`internal/checker/aliyun.go`
- 数据影响：不保存设置；调用 CheckDomain(example.com)
- 状态变化：无
- 关联功能：SETTINGS_SAVE_001、MINER_LOOP_001
- 风险等级：低（真实查询会消耗额度）
- 验证方式：缺 AK/Secret 提示；错误签名提示认证失败；成功返回（不评判 example.com 是否可注册）

## FLOW_ID：SETTINGS_PROMPT_AUTOSAVE_001

- 功能名称：提示词自动保存与版本激活
- 入口页面：主界面提示词框
- 触发点：输入后 550ms 防抖
- 前端文件：`frontend/src/App.vue`、`PromptPanel.vue`
- 前端函数或事件：`watch(prompt)` → `Service.SavePrompt`
- API/后端入口：Wails binding `Service.SavePrompt(prompt)`
- 后端核心文件：`internal/app/service.go`、`internal/store/prompts.go`、`internal/store/scores.go`、`internal/miner/engine_lifecycle.go`
- 数据影响：settings.lastPrompt；编辑内容与激活版本不同时将所有评分标记 stale；Start 时写入 prompts 版本
- 状态变化：评分 stale 标记；不启动任务
- 关联功能：MINER_START_001、MINER_RESUME_001、MINER_LOOP_001
- 风险等级：中（影响评分有效性）
- 验证方式：修改提示词后旧评分显示「旧」；改回原提示词并开始/继续后恢复有效；历史版本可查

## FLOW_ID：SETTINGS_AI_PRESET_001

- 功能名称：AI 服务商与模型预设
- 入口页面：设置 → AI 接口
- 触发点：选择「模型公司」/ 展开默认模型建议
- 前端文件：`frontend/src/components/settings/AISettings.vue`、`SettingsDialog.vue`
- 前端函数或事件：`applyProvider`、`detectProvider`、`datalist`
- API/后端入口：无；最终仍通过 `SettingsInput` 保存
- 后端核心文件：`internal/config/settings.go`、`internal/ai/client.go`
- 数据影响：settings.ai.baseUrl/model/generateModel/scoreModel；不读取或写入 API Key
- 状态变化：切换预置服务商时自动填 Base URL、默认模型，并清空生成/评分模型使其跟随默认
- 关联功能：SETTINGS_SAVE_001、SETTINGS_TEST_AI_001、SETTINGS_PROMPT_AUTOSAVE_001
- 风险等级：低（只修改本地设置草稿；不自动发起请求）
- 验证方式：分别选择 MiniMax/OpenAI/DeepSeek/Qwen/Moonshot，URL 与默认模型正确切换；MiniMax 当前为 M3.1-Flash / M3；自定义模式保留当前值；未保存时关闭不写入设置

## FLOW_ID：SETTINGS_ALIYUN_HELP_001

- 功能名称：从设置页获取阿里云 API 凭证与查看官方文档
- 入口页面：设置 → 阿里云 API
- 触发点：「获取 API（AccessKey）」/「查看 CheckDomain 文档」
- 前端文件：`frontend/src/components/settings/AliyunSettings.vue`、`SettingsDialog.vue`
- 前端函数或事件：`open-api`、`open-docs` → `Service.OpenAliyunAPI`、`Service.OpenAliyunAPIDocs`
- API/后端入口：Wails binding `Service.OpenAliyunAPI`、`Service.OpenAliyunAPIDocs`
- 后端核心文件：`internal/app/service_links.go`
- 数据影响：无；不写设置、不访问数据库、不读取密钥
- 状态变化：无；仅调用系统默认浏览器打开固定官方 HTTPS 地址
- 关联功能：SETTINGS_SAVE_001、SETTINGS_TEST_ALIYUN_001
- 风险等级：低（固定官方域名，不接受前端传入任意 URL）
- 验证方式：点击两个按钮分别打开阿里云 AccessKey 管理页和 CheckDomain 文档；无网络/浏览器异常时显示错误提示

## FLOW_ID：SETTINGS_LOG_EXPORT_001

- 功能名称：导出诊断日志
- 入口页面：设置 → 数据管理
- 触发点：点击「导出日志」并选择保存路径
- 前端文件：`frontend/src/components/settings/DataSettings.vue`
- 前端函数或事件：`exportLogs` → `Service.ExportLogs`
- API/后端入口：Wails binding `Service.ExportLogs()`
- 后端核心文件：`internal/app/service_logs.go`、`internal/logging/logger.go`
- 数据影响：不保存设置；写出用户选择的 ZIP，包含滚动日志和 diagnostics.txt
- 状态变化：无任务状态变化
- 关联功能：SETTINGS_TEST_AI_001、SETTINGS_SAVE_001
- 风险等级：低；日志脱敏，禁止包含 API Key、阿里云 Secret、提示词全文或数据库内容
- 验证方式：导出 ZIP 可解压；包含 app.log 与 diagnostics.txt；日志含 AI 请求开始/结束/错误、模型与耗时；不出现 Key

## FLOW_ID：AUTOSTART_001

- 功能名称：开机启动与静默启动配置
- 入口页面：设置 → 常规
- 触发点：勾选/取消「开机自动启动」「静默进入托盘」并保存
- 前端文件：`frontend/src/components/settings/GeneralSettings.vue`
- 前端函数或事件：`v-model` → `Service.SaveSettings`
- API/后端入口：Wails binding `Service.SaveSettings`
- 后端核心文件：`internal/app/service_settings.go`、`internal/app/tray.go`、Wails AutostartManager
- 数据影响：settings.json；Windows HKCU Run / macOS 登录项（由 Wails 实现）
- 状态变化：启用时参数 `--silent`（若静默）；关闭时删除注册项；静默启动与 startupWindow=tray 都不创建主窗口
- 关联功能：APP_SINGLE_INSTANCE_001、SETTINGS_SAVE_001、STARTUP_WINDOW_001
- 风险等级：中（系统启动项）
- 验证方式：启用后查 `HKCU\...\Run\AIDomainMiner` 含 `--silent`；关闭后删除；开机启动不自动开始挖掘
