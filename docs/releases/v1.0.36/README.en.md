# AI Domain Miner v1.0.36

<p align="center">
  <a href="README.md">简体中文</a> ·
  <strong>English</strong> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Back to the official release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.36)

## New features

- The “low quality” tab is renamed to “low score”.
- Added a “rescore zero” button to re-score historical 0.0 domains.

## Fixes

- Fixed 0.0 scores when a model returns the six dimensions flat or under `dimensions` instead of `dimension_scores`.
- Added support for dimension arrays and the legacy `score` field.

## Improvements

- Dimension values are clamped to 0–10.
- Low-score domains still skip registration lookups.
- Zero-score domains can be repaired without regenerating them.
