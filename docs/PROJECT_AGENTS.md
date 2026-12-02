# AI 域名挖掘器 —— 项目级开发约束

> 本文件同时承担项目级触发器与工程约束。上半部分为 AI 文件系统索引协议；
> 本节规定本项目固定的技术栈、边界、命令与已知限制。两者冲突时，
> 以 `docs/AI_SYSTEM_RULES.md` 的索引规则和用户当前指令为准。

## 一、技术栈（禁止更换）

- 桌面框架：**Wails v3.0.0**（禁止 Electron、Tauri、Wails v2）。
- 后端：**Go 1.26+**，业务逻辑全部在 Go；前端禁止直连数据库或第三方 API。
- 前端：**Vue 3.5.46 + TypeScript 5.9.3 + Vite 8.4.1**；原生 CSS，禁止引入大型 UI 组件库。
- 数据库：**SQLite**，必须使用纯 Go 驱动 `modernc.org/sqlite v1.53.0`；禁止 ORM、Redis、Docker、微服务。
- 阿里云查询：官方 Go SDK `github.com/alibabacloud-go/domain-20180129/v5 v5.0.1`，只允许 CheckDomain 查询。
- 系统凭据：`github.com/zalando/go-keyring v0.2.6`；禁止把密钥写入 JSON、日志、备份或前端。
- 依赖版本固定；升级依赖必须说明原因并同步 `README.md`、`go.mod`/`package.json`。
- 不实现用户系统、服务器后端、复杂任务管理、统计图表等与核心需求无关的功能。

## 二、目录与职责

```text
main.go                 Wails 入口 / 单实例 / 资源嵌入
internal/app/           Controller、绑定 Service、窗口、托盘、事件合并
internal/ai/            OpenAI Compatible 客户端、提示词、输出解析
internal/checker/       查询接口、阿里云实现、显式测试用 Mock
internal/miner/         自动循环状态机、限流、Worker Pool、评分
internal/store/         SQLite 结构、分页、队列、恢复
internal/backup/        ZIP 快照、校验、提取
internal/exporter/      TXT / CSV 导入导出
internal/config/        设置、路径、JSON 持久化
internal/credentials/   系统凭据存储
internal/domain/        域名规范化、IDN/Punycode、限制校验
frontend/src/           Vue 主界面、设置、表格、样式
frontend/bindings/      Wails 自动生成，禁止手改
build/                  Wails 构建配置与图标（属于源码，不要删除）
assets/                 Logo 设计源文件（唯一设计源：assets/logo.svg）
tools/mock-ai-server.mjs 仅测试用模拟 AI，不得打进桌面应用
```

- 每个文件只承担一个业务职责，**单文件不超过 300 行**。
- 业务流：`用户提示词 → AI 生成 → Go 校验/去重 → 阿里云队列 → AI 评分 → SQLite`。
- 查询必须走统一 `checker.Checker` 接口；新增注册商时新增实现，不改挖掘流程。
- 分页、筛选、去重和统计必须走 `internal/store`，前端只调用 bindings。
- 所有网络请求必须支持 Context 取消；暂停/休眠后不得继续发起新的 API 调用。

## 三、数据与密钥红线

- 规范化完整域名建立 UNIQUE 索引，永久去重；已扫描域名不得被自动重复查询。
- 评分必须关联 `prompt_id`；提示词变化后将旧评分标记为 stale。
- SQLite 写操作使用事务；退出/休眠前 checkpoint，恢复时重建未完成队列。
- 完整备份使用一致性快照；覆盖恢复前必须先自动备份当前数据，并校验版本/完整性。
- API 密钥只允许 `internal/credentials` 读写；日志中禁止输出密钥、Authorization 头。
- 不得伪造真实域名注册状态。测试只能使用明确标注的 mock 模式，并在 UI 显示「模拟查询」。

## 四、固定命令

```powershell
# 依赖
go mod download
cd frontend; npm install; cd ..

# 校验
gofmt -w main.go internal
go vet ./internal/... .
go test ./internal/...
cd frontend; npm run typecheck; npm run build; cd ..

# 运行 / 构建
wails3 dev
wails3 build
# 产物：bin/ai-domain-miner.exe

# 打包（需 makensis）
wails3 package
```

Windows 使用 `CGO_ENABLED=0`，不要求 gcc。macOS 必须在 macOS 上原生构建；
当前项目仅在 Windows 实测，macOS 的托盘、Keychain、登录项与窗口行为标注为未验证。

## 五、索引与交付

- 修改任何源码后必须同步 `docs/root`、`docs/tree`、`docs/flow-root`、`docs/flow-tree` 中受影响的记录。
- 索引必须描述真实存在的文件；新增/删除/移动文件时同步更新。
- 功能链路变化的记录必须带唯一 `FLOW_ID`；废弃保留记录并标记废弃原因。
- 禁止全项目扫描式改代码；先读对应的 ROOT/TREE/FLOW 索引，再读 1–3 个必要文件。
- 交付前运行 `gofmt`、`go vet`、`go test ./internal/...`、`npm run typecheck`、`npm run build`。
