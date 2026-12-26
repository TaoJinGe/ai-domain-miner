# AI 域名挖掘器 v1.0.42

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <strong>繁體中文</strong> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.42)

## 新增功能

- 任何分類評分都會包含已註冊域名。
- 已註冊域名也會評分，高分可作為收購參考。

## 問題修復

- 修復 `_score`、中文維度名、物件陣列導致的 0.0。
- 修復任意嵌套物件六維無法識別。

## 優化改進

- 支援別名、字串數字與物件陣列。
- 新增已註冊 0 分重評測試。
