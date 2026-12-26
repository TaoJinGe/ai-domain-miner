# AI Domain Miner v1.0.31

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <strong>日本語</strong>
</p>

[正式 Release に戻る](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.31)

## 新機能

- 「一括スコアリング」と「現在ページの AI スコアリング」を「ドメイン AI スコアリング」1 つに統合。
- 未スコアの全ドメインを自動ループ処理。1 バッチ最大 200 件、1 AI リクエスト最大 10 件で、完了後に自動分類。
- バッチ進捗を表示。「スコアリング停止」でループと実行中の AI リクエストを中断。
- 2 バッチ連続で進捗がない場合は自動停止し、Token の無駄な消費を防止。

## 修正

- 重複して分かりにくかったスコアリングボタンを整理。
- 現在ページと全体を別々に操作する必要を解消。

## 改善

- スコアリング後に登録照会・低品質・登録可能・登録不可へ自動分類。
- 厳格な評価、再審査、品質しきい値、エクスポート、コピーを維持。
