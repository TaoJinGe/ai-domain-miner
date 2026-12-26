# AI 域名挖掘器 v1.0.40

<p align="center">
  <strong>简体中文</strong> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.40)

## 新增功能

- 「低分」页点击「域名AI打分」可以重评当前页全部低分域名，包括已注册的 0 分域名。

## 问题修复

- 修复已注册域名被排除在重评队列外，导致 0.0 一直无法重新打分的问题。
- 修复评分队列只接受未检测域名、已注册域名无法重评的问题。

## 优化改进

- 手动重评不再限制域名状态，任何状态的当前页域名都能重新评分。
- 重评后仍按分数自动分类：低分留低分，高分进注册查询；已注册域名仍归不可注册。
