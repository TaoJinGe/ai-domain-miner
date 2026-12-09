# AI 域名挖掘器 v1.0.39

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <strong>繁體中文</strong> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.39)

## 新增功能

- 「域名 AI 打分」只評分目前頁面。
- 目前頁面完成後立即停止。
- 低分進「低分」，高分進「註冊查詢」。
- 低分頁會重評目前頁面。

## 問題修復

- 修復批次評分停不下來的問題。
- 修復正常分數被重複評分。

## 優化改進

- 只有未評分或 0 分域名進入佇列。
- 每頁最多 100 個。
- 低分仍不查詢註冊。
