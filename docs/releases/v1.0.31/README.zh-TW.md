# AI 域名挖掘器 v1.0.31

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <strong>繁體中文</strong> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.31)

## 新增功能

- 合併「一鍵批次評分」與「域名 AI 評分」為單一「域名 AI 評分」按鈕。
- 自動循環處理所有未評分域名，每批最多 200 個、每個 AI 請求最多 10 個，直到完成並自動分類。
- 工具列顯示批次進度；「停止評分」可中斷循環並取消目前 AI 請求。
- 連續兩批沒有新增評分時自動停止，避免重複消耗 Token。

## 問題修復

- 修復兩個評分按鈕語意重複、容易混淆的問題。
- 不需要再分開處理目前頁面與全部分類。

## 優化改進

- 評分完成後自動進入：註冊查詢、低質、可註冊、不可註冊。
- 保留評分規則、複審、品質分界、匯出與複製。
