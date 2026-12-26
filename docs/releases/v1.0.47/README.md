# AI 域名挖掘器 v1.0.47

<p align="center">
  <strong>简体中文</strong> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.47)

## 新增功能

- 「域名注册检测」改为检测当前分类的全部域名，不再只提交当前页 100 个。
- 检测按阿里云 QPS 持续进行，队列清空后自动停止。
- 支持数万个域名一次排队，例如「AI打分」35052 个可全部检测。

## 问题修复

- 修复点击后只提示「已提交本页 100 个」，需要反复点击的问题。
- 修复大分类无法一次检测完成的问题。

## 优化改进

- 移除工具栏「按分数检测」按钮，避免与整类检测重复。
- 检测沿用当前分类与筛选条件，结果仍自动进入可注册/不可注册。
- 检测过程中可在状态栏看到进度与当前相位。
