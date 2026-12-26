# AI 域名挖掘器 v1.0.51

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <strong>繁體中文</strong> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.51)

## 新增功能

- Windows 下更新會下載安裝程式，點「執行安裝程式」直接開啟安裝精靈；精靈進行中可關閉本軟體，安裝照常完成。
- 安裝程式與壓縮包一樣帶 Ed25519 簽章，執行前必須通過 SHA-256 與簽章雙重驗證。

## 問題修復

- 修復檢查更新總是失敗並顯示 `api 403 API rate limit exceeded`：檢查與下載改走發佈頁公開位址，不再消耗每小時 60 次的介面額度。
- 修復共用 IP、電信 NAT 下幾乎必然失敗的問題。
- 修復安裝包缺少簽章只能退回壓縮包的問題。

## 優化改進

- 不再依賴 `api.github.com`，只讀取固定名稱的 `SHA256SUMS.txt` 與 `.sig`。
- 優先使用安裝程式，其次才是免安裝壓縮包；舊版缺少簽章會自動回退。
- 下載完成後立即複驗 SHA-256 與簽章，失敗會刪除暫存檔。
- 啟動安裝程式後本程式自動結束，避免覆蓋檔案時被佔用。
- 版本比較改為逐段數字比較。
