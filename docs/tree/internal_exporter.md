# TREE_MAP —— internal/exporter

| 文件 | 职责 | 影响 |
| --- | --- | --- |
| `export.go` | TXT/CSV 导出、状态中文化、CSV 公式注入防护 | DATA_EXPORT_001 |
| `xlsx.go` | 原生 OOXML `.xlsx` 写出，无第三方依赖 | DATA_EXPORT_001 |
| `xlsx_read.go` | `.xlsx` 读取：共享字符串、首个工作表、每行首个非空单元格 | DATA_IMPORT_001 |
| `import.go` | TXT/CSV/XLSX 候选读取、BOM/空白/重复清理 | DATA_IMPORT_001 |
| `export_test.go` | 导入导出回归测试（含 xlsx 往返） | 测试文件 |
