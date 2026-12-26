# AI 域名挖掘器 v1.0.50

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <strong>繁體中文</strong> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.50)

## 新增功能

- 「挖掘要求」旁新增「長度」輸入：最短–最長，例如 4–4 代表前綴必須正好 4 位。
- 提示詞寫「四位數」「4 位」「4 個字母」時會自動折算成固定長度。
- 手動設定長度後，優先於提示詞裡的位數要求。

## 問題修復

- 修復要求 4 位前綴卻生成 10–13 位前綴的問題。
- 修復長度只管提示、沒有硬性攔截的問題：不合長度的候選直接丟棄。

## 優化改進

- 固定長度時提示詞改為「必須恰好 N 個字元」。
- 修改長度時若任務執行中會自動暫停。
- 解析支援阿拉伯數字與中文數字（四、十、十四、二十），規則獨立在 `length_hint.go`。
- 首頁約束邏輯抽到 `useGenerationLimits`，主檔維持 300 行以內。
