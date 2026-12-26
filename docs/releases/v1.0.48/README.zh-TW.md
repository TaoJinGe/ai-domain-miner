# AI 域名挖掘器 v1.0.48

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <strong>繁體中文</strong> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.48)

## 新增功能

- 註冊檢測支援中斷續檢：中途關閉軟體不會丟失已完成結果，下次只繼續剩下的域名。

## 問題修復

- 修復重複點擊會把已分類域名重置為待查詢、重複消耗額度。
- 修復中斷後無法確認哪些已完成。

## 優化改進

- 只重新排入 pending / failed / unknown。
- 分類全部完成時提示「都已檢測完成」。
- 每批結果立即寫入資料庫。
