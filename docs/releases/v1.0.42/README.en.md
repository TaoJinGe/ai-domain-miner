# AI Domain Miner v1.0.42

<p align="center">
  <a href="README.md">简体中文</a> ·
  <strong>English</strong> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Back to the official release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.42)

## New features

- Scoring a category now scores every domain in it, including registered ones.
- Registered domains are scored too, so a high score can justify a premium purchase.

## Fixes

- Fixed 0.0 when models use `_score` keys, Chinese dimension names or object arrays.
- Fixed six dimensions hidden in arbitrary nested objects.

## Improvements

- Aliases, numeric strings and object arrays are supported.
- Added a registered zero-score re-scoring test.
