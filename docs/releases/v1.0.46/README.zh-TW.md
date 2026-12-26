# AI 域名挖掘器 v1.0.46

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <strong>繁體中文</strong> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.46)

## 新增功能

- 「匯入歷史域名」支援 Excel（`.xlsx`）。
- 讀取第一個工作表與每行第一個非空儲存格。
- 支援共用字串與內嵌字串。

## 問題修復

- 修復檔案對話框只允許 `*.txt;*.csv`。
- 修復表頭「域名」被匯入。

## 優化改進

- 匯出的 `.xlsx` 可直接再匯入。
- 仍會去重並進入待查詢佇列。
- 原生 OOXML 解析，無第三方依賴。
