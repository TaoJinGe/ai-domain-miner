# 016 导入支持 Excel

## 目标

「导入历史域名」支持 `.xlsx`，读取第一个工作表每行第一个非空单元格，只导入域名。

## 执行清单

- [x] 新增 `xlsx_read.go` 原生 OOXML 读取
- [x] `ReadCandidates` 识别 `.xlsx`
- [x] 文件对话框加入 `*.xlsx` 过滤器
- [x] 数据管理界面提示更新
- [x] 补 xlsx 往返测试
- [x] 同步索引
- [x] 归档

## 完成记录

- `.xlsx` 读取支持共享字符串与内联字符串。
- 文件对话框与说明文案已更新。
- 新增 `TestImportXLSXRoundTrip`，导出后可直接再导入。
- v1.0.46 构建通过。

## 验收标准

- 可导入导出的 `.xlsx`
- 只取域名列，表头被忽略
- `go test ./...`、`npm run typecheck` 通过
