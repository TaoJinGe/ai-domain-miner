# AI 域名挖掘器 v1.0.44

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <strong>繁體中文</strong> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.44)

## 新增功能

- 評分完全由 AI 判斷 0–10 分，沒有機械化固定分數。
- 流程固定：生成 → AI 評分 → 分類 → 註冊查詢 → 註冊檢測 → 可註冊/不可註冊。

## 問題修復

- 移除 v1.0.43 的 3.5 固定上限。
- 硬性規則不合格不再改寫分數。
- 維度缺失不寫入 0 分，保持待評分。

## 優化改進

- 分類只看分數。
- 註冊檢測只處理高分。
- 歷史 0 分於 v3 遷移清空並重新排隊。
