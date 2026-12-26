# AI 域名挖掘器 v1.0.43

<p align="center">
  <strong>简体中文</strong> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.43)

## 新增功能

- 所有域名都会得到真实评分，不再有 0.0 这个概念。
- 硬性规则不合格的域名改为低分上限 3.5，而不是直接 0 分。

## 问题修复

- 修复模型返回 `qualified: false` 时分数被强制写成 0.0 的问题。
- 修复维度完全缺失时落到 0.0 的问题，现在回退为低分。
- 修复历史 0 分记录无法被重新评分的问题。

## 优化改进

- 数据库升级到 v3：历史 0 分记录自动清空评分并重新进入待评分队列。
- 表格对空评分显示「—」，不再显示「0.0 不建议」。
- 上传新版本后，直接点「域名AI打分」即可补齐这些历史 0 分。
