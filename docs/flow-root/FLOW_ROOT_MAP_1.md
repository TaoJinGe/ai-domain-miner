# FLOW_ROOT_MAP —— AI 域名挖掘器

| 功能域 | 范围说明 | 对应 FLOW_TREE | 主要入口 | 高影响提示 |
| --- | --- | --- | --- | --- |
| 启动与单实例 | 应用启动、bootstrap、第二实例唤醒 | `docs/flow-tree/system.md` | `main.go`、`App.vue` | 单实例失败会导致多进程写同一 SQLite |
| 挖掘任务 | 开始/暂停/继续/停止、自动循环、查询、评分、手动补查/补评、首页后缀选择、前缀长度约束 | `docs/flow-tree/mining.md` | 提示词面板、批量按钮、托盘菜单 | AI/阿里云费用、Token 预算、队列一致性 |
| 域名结果表格 | 分页、标签、筛选、排序、多选、复制、导出、注册商 | `docs/flow-tree/domain-table.md` | 结果区 | 大数据分页与唯一索引 |
| 设置 | 常规（含启动窗口）、阿里云、AI 服务商/模型预设、生成规则、限制、密钥、测试连接、阿里云 API 帮助入口 | `docs/flow-tree/settings.md` | 标题栏设置按钮 | 密钥安全、运行中的设置变更需暂停 |
| 数据管理 | 导入、导出、完整备份、合并/覆盖恢复、清理 | `docs/flow-tree/data.md` | 设置 → 数据管理 | 覆盖恢复会替换数据库；必须先自动备份 |
| 托盘与窗口 | 启动窗口行为、关闭/最小化到托盘、自动休眠、恢复、退出、开机启动 | `docs/flow-tree/system.md` | 标题栏控制、托盘 | 休眠必须销毁 WebView 但保留托盘进程；tray 启动不得破坏单实例 |
| 发布与软件更新 | GitHub Actions 正式发布、版本检查、签名下载、应用内更新、发布页 | `docs/flow-tree/release-update.md` | 设置 → 软件更新；Git tag | 更新包签名/回滚安全；公开仓库不得含源码或密钥 |
