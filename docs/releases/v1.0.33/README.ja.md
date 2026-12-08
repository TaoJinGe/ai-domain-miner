# AI Domain Miner v1.0.33

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <strong>日本語</strong>
</p>

[正式 Release に戻る](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.33)

## 新機能

- AI と Alibaba Cloud の呼び出しは、クォータやレート制限のエラー時に限られた回数だけ再試行します。
- 連続失敗が設定しきい値に達すると自動で一時停止し、無人実行での空回りやクォータ消費を防ぎます。
- 一時停止の理由はステータスバーに表示されます。
- 自動再開はせず、「マイニングを再開」で保存済みの進捗から続行します。

## 修正

- 自動一時停止を外した後に API 失敗で無限ループする問題を修正。
- スコアリング成功が Alibaba Cloud の連続失敗カウントをリセットしてしまう問題を修正。

## 改善

- 失敗カウントはフェーズ横断で共有し、完全に成功した 1 ラウンドでのみリセット。
- 一時的な失敗はバックオフして再試行します。
- 先にスコアリングし、低品質は照会しない流れを維持。
