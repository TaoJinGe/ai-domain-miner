# AI 域名挖掘器 v1.0.39

<p align="center">
  <strong>简体中文</strong> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.39)

## 新增功能

- 「域名AI打分」改为只给当前页域名打分，不再扫描全库。
- 当前页打分全部完成后立即停止，不会持续循环。
- 打分完成后自动分类：低分进「低分」，高分进「注册查询」。
- 低分页点击「域名AI打分」会重评当前页低分域名。

## 问题修复

- 修复点击一次后持续批量打分、停不下来的问题。
- 修复正常已评分域名被重复打分的问题。

## 优化改进

- 未评分或 0 分域名才会进入当前页评分队列。
- 每页最多 100 个，单次请求可控，Token 消耗可预期。
- 低分仍不进入注册检测。
