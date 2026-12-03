# 项目工作规范（AI 文件系统索引协议）

本文件是「AI 编程文件系统索引协议」的**项目级触发器**，随仓库一起分发。
它只负责一件事：把 Agent 逼进 `docs/` 里的索引体系，让改代码这件事从「全项目扫描」变成「按地图导航」。

本文件**不重复** Git 提交、回滚、排错等通用工程规范——那些由用户全局规范负责（如 `~/.dsh/AGENTS.md`）。
若本文件与 `docs/AI_SYSTEM_RULES.md` 冲突，一律以 `docs/AI_SYSTEM_RULES.md` 为准。

## 项目固定技术栈（摘要）

- Wails **v3.0.0** + Go **1.26+** + Vue **3.5.46** + TypeScript **5.9.3** + Vite **8.4.1**。
- SQLite 纯 Go 驱动 **modernc.org/sqlite v1.53.0**；禁止 ORM、Electron、Tauri、Redis、Docker、微服务、大型 UI 库。
- 阿里云只调用 **CheckDomain** 官方 Go SDK；密钥只存系统凭据（Windows Credential Manager / macOS Keychain）。
- 业务逻辑全部在 Go；前端只做展示与交互。所有代码文件 **≤300 行**、单文件单职责。
- 完整命令与边界见 `docs/PROJECT_AGENTS.md`。修改代码后必须同步四类索引。

## 一、强制阅读顺序

只要本次任务涉及项目文件改动，动手前必须按顺序完整读取：

1. `docs/AI_SYSTEM_RULES.md` —— 唯一规则文件，不可拆分、不可省略
2. `docs/AI项目开发补充指南.md` —— 项目级补充约束
3. `docs/PROJECT_AGENTS.md` —— 本项目固定技术栈、目录、命令与红线（必读）
4. 本次任务相关的 `docs/root/ROOT_MAP_*.md` 与 `docs/tree/*.md`
5. 涉及页面、按钮、表单、链接、弹窗、上传、下载、API、数据库、状态、后台操作的，再读相关的 `docs/flow-root/FLOW_ROOT_MAP_*.md` 与 `docs/flow-tree/*.md`

## 二、索引缺失时怎么办（自举规则）

**情形 A：两份规则文档缺失、不可读或明显不完整**

暂停一切项目文件改动，告知用户具体缺哪一份、缺什么，等补齐后再继续。不得跳过、不得自建替代文件。

**情形 B：规则文档在，但四棵索引树为空**

`docs/root/`、`docs/tree/`、`docs/flow-root/`、`docs/flow-tree/` 四个目录由模板自带（用 `.gitkeep` 占位），
所以「目录存在但只有 `.gitkeep`」＝ **尚未接入协议**，不是「没有索引也照样能改」。

此时本轮的唯一任务是**生成索引**：读取真实文件系统，按 `AI_SYSTEM_RULES.md` 第六、七、十三章生成四类索引文件，**不修改任何业务代码**。
生成完成后向用户报告索引结果，得到确认再转入正常开发。

> 这条是为了破一个真实的死锁：规则要求「先读 ROOT_MAP 再读代码」，
> 而新项目还没有 ROOT_MAP，生成 ROOT_MAP 又必须先读代码。
> 自举只能由这一条显式授权。

## 三、改代码之前

严格按 `docs/AI_SYSTEM_RULES.md` 第八章执行：

```text
Step 1  读规则
Step 2  读 ROOT_MAP 判断目标区域   ← 禁止在读到 ROOT_MAP 之前直接读真实代码
Step 3  定位目标 TREE_MAP
Step 3.5 变更影响分析              ← 未完成禁止改代码
Step 4  只读 1~3 个必要代码文件
Step 5  执行修改
Step 6  同步更新索引
```

影响分析必须逐条回答：

- 本次涉及哪些文件
- 涉及哪些 `FLOW_ID`，是否新增
- 是否影响已有功能链路、关联功能
- 是否影响 API、数据库、状态、权限、跳转、公共区域
- 需要同步更新哪些 `ROOT_MAP` / `TREE_MAP` / `FLOW_ROOT_MAP` / `FLOW_TREE`

## 四、改完之后

只要发生下列任一变化，必须回写索引，**改完不回写视为未完成**：

- 新增、删除、移动、拆分文件
- 新增或修改页面动作、按钮、表单、链接
- 修改 API、数据库影响、状态变化
- 修改上传、下载、登录、注册、保存、删除、扣费、充值、后台操作
- 改变功能之间的关联关系

必须同步：对应的 `docs/root/`、`docs/tree/`、`docs/flow-root/`、`docs/flow-tree/`。

回复用户时必须明确说明：索引是否已同步、300 行限制是否满足、职责拆分是否完成、剩余例外文件及原因。

## 五、硬约束速查

- ✘ 全项目扫描
- ✘ 同时打开所有目录文件
- ✘ 忽略 ROOT_MAP 直接改代码
- ✘ 改完不更新索引
- ✘ 索引里写不存在的结构（必须来源于真实文件系统）
- ✘ 单文件超过 300 行
- ✘ 单文件承担多个业务职责（UI + 业务逻辑混写）
- `FLOW_ID` 全局唯一；功能废弃不删除记录，标记「状态：已废弃 / 替代 FLOW_ID / 废弃原因」

完整规则、格式示例、生成条件全部在 `docs/AI_SYSTEM_RULES.md`，本文件只做触发与摘要。

## 六、本项目结构与固定命令

```text
main.go                    Wails 入口 / 单实例 / 资源嵌入
internal/app/              控制器、绑定服务、窗口、托盘、事件
internal/ai/               OpenAI Compatible 客户端、提示词、解析
internal/checker/          统一查询接口、阿里云 SDK、显式 Mock
internal/miner/            自动循环状态机、限流 Worker、评分
internal/store/            SQLite 迁移、分页、队列、恢复
internal/backup/           ZIP 快照、校验、提取
internal/exporter/         TXT / CSV 导入导出
internal/config/           设置、路径、JSON 持久化
internal/credentials/      系统凭据存储
internal/domain/           域名规范、IDN、限制校验
internal/update/           GitHub Releases 检查、Ed25519 验签、Wails 更新器
frontend/src/              Vue 主界面与设置
build/                     Wails 构建配置与自有图标
assets/logo.svg            唯一 Logo 设计源
tools/                     Mock 服务、版本同步、Release 签名工具
.github/workflows/         正式标签触发的发布流水线
docs/                      README 截图、技术约束、四类索引
```

```powershell
# 校验
gofmt -w main.go internal
go vet ./internal/... .
go test ./internal/...
cd frontend; npm run typecheck; npm run build; cd ..

# 运行 / 构建
wails3 dev
wails3 build
# 产物：bin/ai-domain-miner.exe

# 版本与正式发布（只会由 v* 标签触发）
go run ./tools/setversion 1.0.10
git tag -a v1.0.10 -m "AI Domain Miner v1.0.10"
git push origin v1.0.10
```

源码与 Releases 合并为公开仓库；Release 资产只存放二进制、SHA256SUMS.txt、`.sig` 与发布说明。
禁止把 GitHub Token、签名私钥、数据库、日志或测试数据写入源码、Release 资产或更新包。
更新包签名私钥只允许存在于 GitHub Actions Secret `UPDATE_SIGNING_KEY`；
客户端固定公钥在 `internal/update/constants.go`。
Release 说明源文件 `docs/releases/<tag>.md` 必须包含「新增功能 / 问题修复 / 优化改进」三个二级标题；
页面由 `tools/release-notes` 根据实际 Assets 生成，下载链接不得手工编造。

密钥红线：只允许 `internal/credentials` 写入 Windows Credential Manager / macOS Keychain；
禁止出现在源码、设置 JSON、日志、ZIP 备份、导出文件或测试快照中。
禁止把模拟查询结果当作真实注册状态。

