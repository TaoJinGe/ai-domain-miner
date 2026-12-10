# AI 域名挖掘器 v1.0.45

<p align="center">
  <strong>简体中文</strong> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.45)

## 新增功能

- 「域名」列标题右侧新增一键复制按钮，一次复制当前分类的全部域名。
- 复制结果只有域名，每行一个，不含分数、含义、理由、缺点、时间等任何其它列。
- 不受分页限制：当前分类有多少页都会完整复制。

## 问题修复

- 无需再逐页选中域名再复制。

## 优化改进

- 复制时沿用当前分类与筛选条件，顺序与表格一致。
- 表格批量复制逻辑拆分到 `useDomainClipboard`，主面板保持 300 行以内。
