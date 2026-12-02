# FLOW_TREE —— 数据管理

## FLOW_ID：DATA_IMPORT_001

- 功能名称：导入历史域名 TXT/CSV
- 入口页面：设置 → 数据管理
- 触发点：点击「导入」并选择文件
- 前端文件：`frontend/src/components/settings/DataSettings.vue`
- 前端函数或事件：`importDomains` → `Service.ImportDomains`
- API/后端入口：Wails binding `Service.ImportDomains()`
- 后端核心文件：`internal/app/service_data.go`、`internal/exporter/import.go`、`internal/domain/validate.go`、`internal/store/domains_write.go`
- 数据影响：domains（source=import）、queue（scan）
- 状态变化：导入统计（新增/重复/无效）；不自动开始挖掘
- 关联功能：DOMAIN_LIST_001、MINER_LOOP_001
- 风险等级：中（写入数据库）
- 验证方式：导入 TXT/CSV 后重复域名不新增；非法格式计入无效；新域名进入待扫描

## FLOW_ID：DATA_EXPORT_001

- 功能名称：导出全部历史域名
- 入口页面：设置 → 数据管理
- 触发点：点击「导出全部」并选择保存路径
- 前端文件：`frontend/src/components/settings/DataSettings.vue`
- 前端函数或事件：`exportAll` → `Service.ExportDomains`
- API/后端入口：Wails binding `Service.ExportDomains`
- 后端核心文件：`internal/app/service_data.go`、`internal/exporter/export.go`
- 数据影响：只读 domains；写本地 TXT/CSV
- 状态变化：无
- 关联功能：DOMAIN_LIST_001、DOMAIN_EXPORT_001
- 风险等级：低
- 验证方式：导出全量历史，CSV 表头/评分/时间完整，TXT 仅域名

## FLOW_ID：DATA_BACKUP_001

- 功能名称：完整数据 ZIP 备份
- 入口页面：设置 → 数据管理
- 触发点：点击「立即备份」并选择 ZIP 路径
- 前端文件：`frontend/src/components/settings/DataSettings.vue`
- 前端函数或事件：`backupNow` → `Service.BackupData`
- API/后端入口：Wails binding `Service.BackupData()`
- 后端核心文件：`internal/app/service_backup.go`、`internal/backup/backup.go`、`internal/backup/archive.go`、`internal/store/restore.go`
- 数据影响：只读数据库快照；写 ZIP（manifest/settings/db）
- 状态变化：不暂停任务；VACUUM INTO 一致性快照
- 关联功能：DATA_RESTORE_001
- 风险等级：中（磁盘占用；但只读快照）
- 验证方式：生成 ZIP 可被 Inspect 校验；manifest schema/version/hash 正确；不含 API Key

## FLOW_ID：DATA_RESTORE_001

- 功能名称：完整数据恢复（合并/覆盖）
- 入口页面：设置 → 数据管理
- 触发点：选择备份 → 选择模式 → 确认
- 前端文件：`frontend/src/components/settings/DataSettings.vue`、`ConfirmDialog.vue`
- 前端函数或事件：`chooseBackup`、`restoreBackup` → `Service.ChooseBackup` / `Service.RestoreBackup`
- API/后端入口：Wails binding `Service.ChooseBackup()`、`Service.RestoreBackup(path, mode)`
- 后端核心文件：`internal/app/service_backup.go`、`internal/backup/*`、`internal/store/merge.go`、`internal/store/restore.go`
- 数据影响：domains/prompts/queue/ai_usage/app_state；覆盖模式替换全部；恢复非敏感设置
- 状态变化：暂停/停止任务；恢复后引擎重新 Init，任务保持暂停
- 关联功能：DATA_BACKUP_001、MINER_LOOP_001、SETTINGS_SAVE_001
- 风险等级：高（覆盖会替换当前数据库）
- 验证方式：合并后数量增加且去重；覆盖后数量等于备份；覆盖前安全备份存在；版本/完整性校验拒绝坏包

## FLOW_ID：DATA_CLEAR_001

- 功能名称：清理历史数据
- 入口页面：设置 → 数据管理
- 触发点：选择范围 →「清理」→ 二次确认
- 前端文件：`frontend/src/components/settings/DataSettings.vue`、`ConfirmDialog.vue`
- 前端函数或事件：`clearData` → `Service.ClearData`
- API/后端入口：Wails binding `Service.ClearData(scope)`
- 后端核心文件：`internal/app/service_data.go`、`internal/store/domains_write.go`
- 数据影响：按范围 DELETE domains；级联 queue
- 状态变化：重建队列；运行中禁止清理
- 关联功能：DATA_BACKUP_001
- 风险等级：高（不可撤销）
- 验证方式：确认后只删除选定范围；运行中返回错误；建议先备份
