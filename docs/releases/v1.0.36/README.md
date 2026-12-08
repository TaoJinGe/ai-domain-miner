# AI 域名挖掘器 v1.0.36

<p align="center">
  <strong>简体中文</strong> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.36)

## 新增功能

- 「低质」标签改名为「低分」，明确表示所有低分域名都会归入这里。
- 新增「重评0分」按钮，可把历史遗留的 0 分域名重新提交评分。

## 问题修复

- 修复部分模型把六个维度平铺输出或放在 `dimensions` 字段时，解析不到维度、最终分被算成 0.0 的问题。
- 兼容维度数组输出，以及只返回 `score` 的旧格式，避免整批域名显示 0.0 不建议。

## 优化改进

- 维度分统一做 0–10 截断，异常值不会拉低最终分。
- 低分域名仍不进入注册检测，不消耗阿里云额度。
- 0 分修复后可一键重评，无需重新生成域名。
