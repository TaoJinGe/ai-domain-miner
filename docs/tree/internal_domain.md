# TREE_MAP —— internal/domain

| 文件 | 职责 | 影响 |
| --- | --- | --- |
| `validate.go` | 清理输入、IDN→Punycode、后缀/长度/数字/连字符校验、提取候选 | 生成格式强校验、导入校验 |
| `validate_test.go` | 规范化、IDN、规则拒绝、提取测试 | 测试文件 |
