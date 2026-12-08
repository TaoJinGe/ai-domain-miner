# AI 域名挖掘器 v1.0.36

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <strong>繁體中文</strong> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.36)

## 新增功能

- 「低質」標籤改名為「低分」。
- 新增「重評 0 分」按鈕，可把歷史 0 分網域重新評分。

## 問題修復

- 修復模型把六個維度平鋪或放在 `dimensions` 時，解析不到維度、最終分變 0.0 的問題。
- 相容維度陣列輸出與舊版 `score` 欄位。

## 優化改進

- 維度分限制在 0–10。
- 低分網域仍不進行註冊查詢。
- 0 分可一鍵重評，不需重新生成。
