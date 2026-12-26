# AI 域名挖掘器 v1.0.46

<p align="center">
  <strong>简体中文</strong> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.46)

## 新增功能

- 「导入历史域名」支持 Excel（`.xlsx`），不再只能导入 TXT / CSV。
- 自动读取第一个工作表和每行第一个非空单元格，只取域名本身。
- 支持 Excel 共享字符串与内联字符串两种写法。

## 问题修复

- 修复此前导入窗口只接受 `*.txt;*.csv`、选择 Excel 文件时看不到或无法导入的问题。
- 修复 Excel 表头「域名」被当成域名导入的问题。

## 优化改进

- 导出 `.xlsx` 后再导入可原样往返，方便手动整理名单。
- 导入后仍会自动去重并进入待查询队列。
- 原生解析 OOXML，不引入第三方库。
