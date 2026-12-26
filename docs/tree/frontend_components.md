# TREE_MAP —— frontend/src/components

| 文件 | 职责 | 关联 FLOW_ID / 影响 |
| --- | --- | --- |
| `AppTitleBar.vue` | Logo/名称/设置/窗口控制 | WINDOW_MINIMIZE_001、TRAY_CLOSE_HIDE_001 |
| `PromptPanel.vue` | 提示词输入、后缀选择入口与四个任务按钮 | MINER_START_001、MINER_PAUSE_001、MINER_RESUME_001、MINER_STOP_001、SUFFIX_PICK_001 |
| `SuffixPicker.vue` | 首页后缀多选弹层：勾选即只生成这些后缀，优先于提示词 | SUFFIX_PICK_001 |
| `StatsBar.vue` | 十项统计 | 运行状态展示 |
| `ResultsPanel.vue` | 结果页状态：标签、分页、刷新、多选、批量动作 | DOMAIN_LIST_001、DOMAIN_BATCH_COPY_001、MINER_MANUAL_REQUERY_001 |
| `ResultsTabs.vue` | 七类数据标签、导出入口 | DOMAIN_LIST_001、DATA_EXPORT_001 |
| `FilterBar.vue` | 搜索、评分/长度范围、状态筛选 | DOMAIN_LIST_001 |
| `DomainTable.vue` | 结果表、排序、双击复制、注册商入口 | DOMAIN_BATCH_COPY_001、DOMAIN_OPEN_REGISTRATION_001 |
| `BatchBar.vue` | 批量复制/导出/重查/重评/取消选择 | DOMAIN_BATCH_COPY_001、DATA_EXPORT_001、MINER_MANUAL_REQUERY_001、MINER_MANUAL_RESCORE_001 |
| `PaginationBar.vue` | 数据库分页与页大小 | DOMAIN_LIST_001 |
| `StatusBar.vue` | 运行状态、AI/查询配置、速度、记录数、版本 | 状态展示 |
| `SettingsDialog.vue` | 设置弹窗、分类（含软件更新）、保存、测试连接 | SETTINGS_SAVE_001、SETTINGS_TEST_AI_001、SETTINGS_TEST_ALIYUN_001、STARTUP_WINDOW_001、UPDATE_CHECK_001 |
| `BaseIcon.vue` | 内联 SVG 图标集 | 视觉 |
| `ConfirmDialog.vue` | 删除/覆盖二次确认 | DATA_CLEAR_001、DATA_RESTORE_001 |
| `ToastHost.vue` | 轻提示堆叠 | 反馈 |
