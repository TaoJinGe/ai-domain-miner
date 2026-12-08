# AI 域名挖掘器 v1.0.33

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <strong>繁體中文</strong> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.33)

## 新增功能

- AI 與阿里雲介面遇到額度或頻率限制時會先有限重試，不會立即失敗。
- 連續失敗達到設定的「連續錯誤」門檻後自動暫停，避免無人看管時持續空轉或消耗額度。
- 暫停原因顯示於狀態列。
- 暫停後不會自動恢復；使用者稍後點「繼續挖掘」再從進度繼續。

## 問題修復

- 修復取消自動暫停後，介面持續失敗仍無限循環的問題。
- 修復評分成功會把阿里雲連續失敗計數歸零、掩蓋錯誤的問題。

## 優化改進

- 連續失敗計數跨階段累計，完整一輪成功後才歸零。
- 單次失敗仍會退避重試，不因偶發逾時中斷任務。
- 保留先評分後查詢、低質不查詢的流程。
