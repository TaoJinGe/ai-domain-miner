# TREE_MAP —— internal/config

| 文件 | 职责 | 影响 |
| --- | --- | --- |
| `settings.go` | 设置结构、默认值、规范化、启动窗口枚举与窗口边界校验、安全上限、v1→v2 自动检查迁移 | SETTINGS_SAVE_001、STARTUP_WINDOW_001、UPDATE_CHECK_001、全部运行参数 |
| `window.go` | 启动窗口模式常量、WindowBounds 结构、合法性与归一化 | STARTUP_WINDOW_001 |
| `numbers.go` | 设置规范化使用的数值钳制辅助函数 | 设置规范化 |
| `store.go` | 设置 JSON 原子读写、Update/SaveRaw | 设置持久化、备份恢复 |
| `paths.go` | 用户配置/数据/备份/日志目录 | 本地存储位置 |
| `settings_test.go` | 规范化/持久化测试 | 测试文件 |
| `window_test.go` | 启动窗口默认值、旧设置迁移、窗口边界与持久化测试 | 测试文件（FLOW_ID：STARTUP_WINDOW_001） |
