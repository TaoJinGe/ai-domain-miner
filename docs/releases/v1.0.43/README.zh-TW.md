# AI 域名挖掘器 v1.0.43

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <strong>繁體中文</strong> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.43)

## 新增功能

- 所有域名都會得到真實評分，不再有 0.0。
- 硬性規則不合格改為上限 3.5 分。

## 問題修復

- 修復 `qualified: false` 時被強制寫成 0.0。
- 修復維度缺失時落到 0.0。
- 修復歷史 0.0 無法重新評分。

## 優化改進

- 資料庫升級到 v3，歷史 0.0 自動清空並重新排隊。
- 空白評分顯示「—」。
- 更新後點「域名 AI 打分」即可補齊。
