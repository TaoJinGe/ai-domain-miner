# AI 域名挖掘器 v1.0.42

<p align="center">
  <strong>简体中文</strong> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.42)

## 新增功能

- 任何分类点击「域名AI打分」都会评分该分类全部域名，包括已注册域名。
- 已注册域名也会正常评分，分数可用于判断是否值得高价收购。

## 问题修复

- 修复部分模型用 `_score` 后缀、中文维度名或对象数组返回维度时，被算成 0.0 的问题。
- 修复任意嵌套对象中的六维分数无法识别的问题。

## 优化改进

- 维度解析支持别名、字符串数字与对象数组。
- 已注册 0 分域名重评有专门测试，保证不再被状态过滤。
