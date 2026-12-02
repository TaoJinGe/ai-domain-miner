# TREE_MAP —— internal/store

SQLite 数据层。所有查询/写入都必须支持 Context；跨表写入使用事务；禁止把 SQL 散落到 handler。

| 文件 | 职责 | 关联 FLOW_ID / 修改影响 |
| --- | --- | --- |
| `db.go` | 连接、WAL/pragma、迁移、完整性检查、空值工具 | 数据库启动、版本 |
| `models.go` | Domain/DomainQuery/Page/Stats/Prompt 与状态常量 | 前后端数据模型 |
| `domains_write.go` | 生成写入/去重、队列、查询与评分结果、清理 | MINER_LOOP_001、DATA_CLEAR_001 |
| `domains_query.go` | 分页、条件筛选、排序、搜索、导出查询 | DOMAIN_LIST_001、DOMAIN_EXPORT_001 |
| `prompts.go` | 提示词版本、激活、评分 stale 重算 | SETTINGS_PROMPT_AUTOSAVE_001 |
| `queue.go` | 待扫描/待评分队列、延后、计数、按 ID 取项 | 崩溃恢复、手动操作 |
| `checks.go` | 查询结果批量事务写入 | MINER_LOOP_001 |
| `stats.go` | 统计聚合、记录数、提示词数 | 顶部统计/状态栏 |
| `state.go` | app_state、active prompt、运行状态 | 重启恢复 |
| `merge.go` | 合并备份：提示词 ID 映射、域名去重、Token 记录 | DATA_RESTORE_001 |
| `restore.go` | 覆盖恢复、VACUUM INTO 快照、校验 | DATA_RESTORE_001、DATA_BACKUP_001 |
| `recent.go` | 最近生成域名样本、按 ID 查待处理 | 去重与手动操作 |
| `scores.go` | 提示词修改后标记旧评分 | SETTINGS_PROMPT_AUTOSAVE_001 |
| `store_test.go` | 去重/分页/队列/提示词版本/状态测试 | 测试文件 |
