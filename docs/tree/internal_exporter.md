# TREE_MAP —— internal/exporter

| 文件 | 职责 | 影响 |
| --- | --- | --- |
| `export.go` | TXT/CSV 导出、状态中文化、CSV 公式注入防护 | DATA_EXPORT_001 |
| `import.go` | TXT/CSV 候选读取、BOM/空白/重复清理 | DATA_IMPORT_001 |
| `export_test.go` | 导入导出回归测试 | 测试文件 |
