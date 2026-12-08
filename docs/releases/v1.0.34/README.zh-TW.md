# AI 域名挖掘器 v1.0.34

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <strong>繁體中文</strong> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.34)

## 新增功能

- 點擊「開始挖掘」時，先補做之前失敗、逾時或未完成的域名，再生成新域名。
- 補做順序固定：先 AI 評分 → 低質留在低質頁 → 高質再做註冊查詢 → 自動分類。
- 啟動時自動把 failed/unknown 重新入列，不會永久跳過上次失敗。
- 狀態列顯示「正在補做之前未完成的 AI 評分 / 註冊查詢」。
- 暫停後「繼續挖掘」也會先補做遺留資料。

## 問題修復

- 修復重新開啟軟體後直接生成新域名、歷史失敗一直被跳過的問題。
- 修復失敗域名因狀態不是 pending、永遠不進入重試佇列的問題。

## 優化改進

- 遺留資料全部處理完才繼續生成。
- 低質歷史資料只分類，不消耗阿里雲查詢額度。
- 新增測試驗證歷史域名先評分、後生成。
