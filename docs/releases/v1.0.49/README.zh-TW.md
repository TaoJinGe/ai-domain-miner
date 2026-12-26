# AI 域名挖掘器 v1.0.49

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <strong>繁體中文</strong> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.49)

## 新增功能

- 「挖掘要求」旁新增「後綴」按鈕，可勾選要生成的後綴，預設僅 `.com`。
- 勾選決定結果：取消 `.com`、只留 `.cc`，之後生成的域名全部是 `.cc`。
- 選擇框優先於提示詞：提示詞寫 `.cc`、選擇框仍為 `.com` 時，以選擇框為準。
- 支援 22 個常用後綴：`.com .net .org .io .ai .co .us .cc .cn .top .xyz .shop .app .dev .info .vip .biz .me .tv .online .store .club`。

## 問題修復

- 修復提示詞要求 `.cc` 卻仍生成 `.com` 的問題；不符合所選後綴的域名會被丟棄。
- 修復後綴與提示詞衝突時約束不明的問題。

## 優化改進

- 至少保留一個後綴；全部取消時維持上一次有效選擇。
- 一鍵「重設為 .com」。
- 修改後綴時若任務執行中會自動暫停，避免同一輪混用兩套後綴。
- 提示詞明確寫「只能使用這些後綴，忽略需求描述中的其它後綴」。
- 選擇器獨立為 `SuffixPicker.vue`，寫回獨立為 `service_suffix.go`，皆不超過 300 行。
