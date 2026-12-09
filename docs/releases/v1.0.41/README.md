# AI 域名挖掘器 v1.0.41

<p align="center">
  <strong>简体中文</strong> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.41)

## 新增功能

- 「域名AI打分」改为处理当前**分类**的全部域名，而不是当前分页的 100 个。
- 适用于：注册查询、可注册、不可注册、AI打分、低分五个分类。
- 分类内全部处理完成后自动停止，不会一直循环。

## 问题修复

- 修复低分页 1,560 个域名只处理前 100 个就停止的问题。
- 修复需要逐页点击才能重评整个分类的问题。

## 优化改进

- 分类内按每批 100 个提交，避免单次请求过大。
- 工具栏显示批处理进度，例如「当前分类打分进度：300/1560」。
- 低分/高分仍按质量分界自动分类；低分不进入注册检测。
