# TREE_MAP —— frontend/src/components/settings

| 文件 | 职责 | 关联 FLOW_ID / 影响 |
| --- | --- | --- |
| `GeneralSettings.vue` | 主题、启动窗口、关闭/最小化、托盘模式、休眠、开机启动 | SETTINGS_SAVE_001、AUTOSTART_001、STARTUP_WINDOW_001 |
| `AliyunSettings.vue` | AK/Secret/Endpoint/QPS/并发/超时/测试，获取 AccessKey 与官方文档入口 | SETTINGS_SAVE_001、SETTINGS_TEST_ALIYUN_001、SETTINGS_ALIYUN_HELP_001 |
| `AISettings.vue` | BaseURL/Key/模型/服务商预设/模型建议/评分复核/测试 | SETTINGS_SAVE_001、SETTINGS_TEST_AI_001、SETTINGS_AI_PRESET_001 |
| `GenerationSettings.vue` | 后缀/长度/字符限制、自定义生成/评分提示词 | SETTINGS_SAVE_001 |
| `LimitsSettings.vue` | 扫描/时间/高分/Token/连续错误限制 | SETTINGS_SAVE_001 |
| `DataSettings.vue` | 数据库路径、导入/导出、备份/恢复、清理 | DATA_IMPORT_001、DATA_EXPORT_001、DATA_BACKUP_001、DATA_RESTORE_001、DATA_CLEAR_001 |
| `UpdateSettings.vue` | 当前/最新版本、自动检查开关、更新日志、实时下载进度、立即更新/重启、发布页 | UPDATE_CHECK_001、UPDATE_INSTALL_001、UPDATE_MANUAL_DOWNLOAD_001、SETTINGS_SAVE_001 |
