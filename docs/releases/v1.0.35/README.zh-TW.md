# AI 域名挖掘器 v1.0.35

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <strong>繁體中文</strong> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.35)

## 新增功能

- Windows 安裝精靈的「選擇目標位置」頁，在路徑框右側新增磁碟下拉選單。
- 自動列出本機可用磁碟，選擇 D:、E: 即可切換安裝磁碟。
- 切換後路徑仍為 `Program Files (x86)\AI Domain Miner`，只改變磁碟代號。
- 仍可手動編輯路徑或使用「瀏覽」。

## 問題修復

- 不需再手動把 C 改成 D，避免改壞 `Program Files (x86)` 子目錄。

## 優化改進

- 只列出目前存在的磁碟。
- 進入頁面時自動同步目前路徑所在磁碟。
- 目錄權限處理仍套用於使用者選擇的磁碟。
