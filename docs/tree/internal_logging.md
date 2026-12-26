# TREE_MAP —— internal/logging

本地运行日志与诊断导出。禁止把 API Key、阿里云 Secret、提示词全文或数据库内容写入日志。

| 文件 | 职责 | 关联 FLOW_ID / 修改影响 |
| --- | --- | --- |
| `logger.go` | 滚动 `app.log`、级别日志、敏感字段脱敏、诊断 ZIP 打包 | SETTINGS_LOG_EXPORT_001；日志格式变化会影响问题排查 |
