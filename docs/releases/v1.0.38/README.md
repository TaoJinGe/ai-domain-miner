# AI 域名挖掘器 v1.0.38

<p align="center">
  <strong>简体中文</strong> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.38)

## 新增功能

- 无新增按钮。

## 问题修复

- 删除「重评0分」按钮，避免工具栏多出额外入口。
- 「域名AI打分」现在自动包含 0 分且评分规则版本过期的域名，错误分数会被自动重评。
- 已经正常评分的域名不会重复打分。

## 优化改进

- 0 分重评只执行一次：重评后写入当前规则版本，不会陷入无限重评。
- 低分域名仍不进入注册检测。
