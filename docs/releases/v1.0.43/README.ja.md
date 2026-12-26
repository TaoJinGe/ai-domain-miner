# AI Domain Miner v1.0.43

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <strong>日本語</strong>
</p>

[正式 Release に戻る](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.43)

## 新機能

- すべてのドメインに実スコアが付き、0.0 は存在しません。
- 厳格ルール違反は 0 ではなく上限 3.5 に。

## 修正

- `qualified: false` で 0.0 になる問題を修正。
- 次元欠落時に 0.0 になる問題を修正。
- 過去の 0.0 を再評価できない問題を修正。

## 改善

- DB v3 で過去の 0.0 をクリアし再キュー。
- 空スコアは「—」表示。
- 更新後は通常のスコアリングで修復。
