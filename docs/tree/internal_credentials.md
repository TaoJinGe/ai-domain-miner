# TREE_MAP —— internal/credentials

| 文件 | 职责 | 影响 |
| --- | --- | --- |
| `manager.go` | 系统凭据读写/删除，Windows Credential Manager 与 macOS Keychain；密钥不进入普通文件 | SETTINGS_SAVE_001、SETTINGS_TEST_AI_001、SETTINGS_TEST_ALIYUN_001 |
| `manager_test.go` | 内存后端生命周期测试 | 测试文件 |
