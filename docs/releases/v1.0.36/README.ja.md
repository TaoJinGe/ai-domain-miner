# AI Domain Miner v1.0.36

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <strong>日本語</strong>
</p>

[正式 Release に戻る](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.36)

## 新機能

- 「低品質」タブを「低スコア」に改名。
- 履歴の 0.0 ドメインを再スコアする「0 点を再評価」ボタンを追加。

## 修正

- モデルが 6 次元をフラットまたは `dimensions` で返した際に 0.0 になる問題を修正。
- 次元配列と旧 `score` フィールドに対応。

## 改善

- 次元値を 0–10 に制限。
- 低スコアは引き続き登録照会しない。
- 0 点は再生成せず修復可能。
