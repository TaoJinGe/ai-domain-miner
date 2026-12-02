# TREE_MAP —— internal/backup

| 文件 | 职责 | 影响 |
| --- | --- | --- |
| `backup.go` | Manifest/Info、创建 ZIP、Inspect 校验、提取数据库、读取设置 | DATA_BACKUP_001、DATA_RESTORE_001 |
| `archive.go` | ZIP 原子写入、数据库提取、SHA256 校验、大小限制 | 备份文件安全 |
| `validate.go` | 备份 SQLite integrity_check 与 schema 版本校验 | 恢复前校验 |
| `backup_test.go` | 备份、合并、覆盖恢复测试 | 测试文件 |
