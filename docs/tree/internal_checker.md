# TREE_MAP —— internal/checker

| 文件 | 职责 | 影响 |
| --- | --- | --- |
| `checker.go` | 统一 Checker 接口、状态常量、Result（含 Fatal/Canceled） | 注册商扩展契约 |
| `aliyun.go` | 阿里云官方 SDK CheckDomain、超时、重试、状态映射、错误分类 | MINER_LOOP_001、真实查询 |
| `mock.go` | 明确标注的测试查询、配置校验 | 仅测试流程 |
| `aliyun_test.go` | 响应映射/错误分类测试 | 测试文件 |
