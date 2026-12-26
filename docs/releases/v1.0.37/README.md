# AI 域名挖掘器 v1.0.37

<p align="center">
  <strong>简体中文</strong> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.37)

## 新增功能

- 无新增功能。

## 问题修复

- 无行为变更。

## 优化改进

- 将评分维度解析拆到独立文件 `internal/ai/dimensions.go`，评分解析主文件回到 300 行以内，便于维护。
- 保持 v1.0.36 的平铺维度、`dimensions` 别名、维度数组与旧 `score` 兼容逻辑不变。
