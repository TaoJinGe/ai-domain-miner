# AI Domain Miner v1.0.34

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <strong>日本語</strong>
</p>

[正式 Release に戻る](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.34)

## 新機能

- 「マイニング開始」時に、過去の失敗・タイムアウト・未完了ドメインを先に処理してから新規生成します。
- 順序は固定：AI スコアリング → 低品質は低品質タブへ → 高品質のみ登録照会 → 自動分類。
- 起動時に failed/unknown を再キューし、過去の失敗を飛ばしません。
- ステータスバーに「過去の未完了分を処理中」と表示。
- 一時停止後の「再開」でも未完了分を先に処理します。

## 修正

- 過去の失敗を飛ばして新規生成してしまう問題を修正。
- 失敗ドメインが pending でないため再試行キューに入らない問題を修正。

## 改善

- 未完了分がなくなるまで新規生成しない。
- 低品質の既存データは照会せず分類のみ。
- 既存ドメインを新規生成より先にスコアリングするテストを追加。
