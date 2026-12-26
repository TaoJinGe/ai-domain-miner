# AI Domain Miner v1.0.39

<p align="center">
  <a href="README.md">简体中文</a> ·
  <strong>English</strong> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Back to the official release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.39)

## New features

- “Domain AI scoring” now scores only the current page.
- Stops immediately when that page is finished.
- Low scores go to “low score”, high scores to “registration query”.
- On the low-score tab it re-scores the current page.

## Fixes

- Fixed continuous batch scoring that would not stop.
- Fixed valid scores being scored again.

## Improvements

- Only unscored or zero-score domains enter the queue.
- At most 100 per page keeps token usage predictable.
- Low scores still skip registration lookups.
