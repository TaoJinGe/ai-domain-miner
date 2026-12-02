# ai-domain-miner

> AI 域名挖掘器 —— 智能域名生成、批量查询与自动评分工具。

[![Private](https://img.shields.io/badge/repository-private-red)](https://github.com/TaoJinGe/ai-domain-miner)
![Status](https://img.shields.io/badge/status-initialized-blue)

---

## 项目状态

**当前阶段：仓库初始化完成，尚未开始编码。**

本仓库已从 [`TaoJinGe/ai-index-protocol-template`](https://github.com/TaoJinGe/ai-index-protocol-template)
以 GitHub Template 方式生成独立仓库（非 Fork），保留了模板的通用开发规范与 AI 协作协议。
软件功能需求文档将在后续单独提供，确认需求后再进入开发。

## 仓库结构

```text
.
├── AGENTS.md                       # 项目级触发器：强制读规则、缺索引先建、改完回写
├── README.md                       # 本文件
├── LICENSE                         # MIT
├── .gitignore                      # 密钥 / 本地数据 / 日志 / 构建产物忽略规则
├── .env.example                    # 环境变量示例（仅空值与占位符，禁止填真实密钥）
└── docs/
    ├── AI_SYSTEM_RULES.md          # 唯一规则文件（不可拆分）
    ├── AI项目开发补充指南.md         # 项目级补充（可裁剪，路径不可改）
    ├── root/                       # 一级目录索引 ROOT_MAP_*.md
    ├── tree/                       # 二级文件索引 <path>.md
    ├── flow-root/                  # 功能域总览 FLOW_ROOT_MAP_*.md
    └── flow-tree/                  # 功能链路 FLOW_*.md
```

四个索引目录目前仅含 `.gitkeep` 占位，表示**尚未接入协议**。
按 `AGENTS.md` 的自举规则，首次接入时只生成索引、不改业务代码，生成后向用户报告并确认。

## 开发规范

本仓库沿用模板的 AI 文件系统索引协议，开发前必读：

1. [`docs/AI_SYSTEM_RULES.md`](docs/AI_SYSTEM_RULES.md) —— 唯一规则文件
2. [`docs/AI项目开发补充指南.md`](docs/AI项目开发补充指南.md) —— 项目级补充约束
3. 本次任务相关的 `docs/root/`、`docs/tree/`、`docs/flow-root/`、`docs/flow-tree/` 索引

核心约束摘要：先读规则与索引再动手、单文件 ≤ 300 行、单文件单职责、
索引必须来源于真实文件系统、改完必须回写索引。

## 敏感信息规则（强制）

即使仓库为 **Private**，以下规则同样严格执行：

- 真实 API Key、Token、阿里云 AccessKey ID / Secret、AI 模型密钥**一律禁止**写入源码、
  配置模板、README、测试用例、提交信息或任何受版本控制的文件。
- 所有本地密钥只放在 `.env`（已被 `.gitignore` 忽略），示例配置只允许空值或占位符。
- 本地 SQLite 数据库、用户历史数据、运行日志、数据备份、构建产物、`node_modules` 均不提交。
- 提交前必须检查暂存区内容，确认不含敏感信息。

## 本地初始化

```bash
git clone https://github.com/TaoJinGe/ai-domain-miner.git
cd ai-domain-miner
cp .env.example .env    # 填入本机真实配置，.env 不会入库
```

依赖安装、启动方式等将在需求文档确认、技术选型定稿后补充。

## License

[MIT](LICENSE)
