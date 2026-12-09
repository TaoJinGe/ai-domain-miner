# AI Domain Miner v1.0.39

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <strong>日本語</strong>
</p>

[正式 Release に戻る](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.39)

## 新機能

- 「ドメイン AI スコアリング」は現在ページのみ対象。
- ページ完了後すぐ停止。
- 低スコアは「低スコア」、高スコアは「登録照会」へ。
- 低スコアタブでは現在ページを再評価。

## 修正

- 停止しないバッチ評価を修正。
- 正常スコアの再評価を修正。

## 改善

- 未評価または 0 点のみキューに入る。
- 1 ページ最大 100 件。
- 低スコアは登録照会しない。
