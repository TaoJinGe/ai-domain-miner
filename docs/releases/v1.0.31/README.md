# AI 域名挖掘器 v1.0.31

<p align="center">
  <strong>简体中文</strong> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.31)

## 新增功能

- 合并「一键批量打分」和「域名AI打分」为一个「域名AI打分」按钮。
- 点击后自动循环处理所有未评分域名，每批最多 200 个、每批内每请求最多 10 个，直到全部完成并自动分类。
- 工具栏显示当前批次进度；「停止打分」可随时中断循环并取消当前 AI 请求。
- 连续两批没有新增评分时自动停止，避免重复消耗 Token。

## 问题修复

- 修复两个打分按钮语义重复、容易混淆的问题。
- 当前页和全部分类不再需要分别点两个按钮。

## 优化改进

- 打分完成后自动进入：注册查询、低质、可注册、不可注册。
- 保留评分规则、复审、质量分界、导出和复制。
