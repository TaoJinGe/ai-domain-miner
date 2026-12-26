# AI Domain Miner v1.0.44

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <strong>日本語</strong>
</p>

[正式 Release に戻る](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.44)

## 新機能

- スコアはモデルの 0–10 判断のみ。固定値は使いません。
- 固定フロー：生成 → 評価 → 分類 → 登録照会 → 照会 → 登録可/不可。

## 修正

- v1.0.43 の 3.5 下限を削除。
- 厳格ルール違反はスコアを書き換えない。
- 次元欠落時は 0 を保存せず再試行。

## 改善

- 分類はスコアのみ。
- 照会は高スコアのみ。
- 過去の 0 は v3 移行でクリア。
