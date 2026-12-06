# AI Domain Miner v1.0.31

<p align="center">
  <a href="README.md">简体中文</a> ·
  <strong>English</strong> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Back to the official release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.31)

## New features

- Merged “batch scoring” and “current-page AI scoring” into one “Domain AI scoring” button.
- Scores all unscored domains in a loop, up to 200 per batch and 10 per AI request, until done and classified.
- Shows batch progress; “Stop scoring” cancels the loop and the in-flight AI request.
- Stops automatically after two consecutive batches with no progress, avoiding wasted tokens.

## Fixes

- Removed the duplicate/misleading scoring buttons.
- No longer need separate current-page and all-domain scoring actions.

## Improvements

- Scored domains are classified into query, low quality, available, or unavailable.
- Retains strict scoring, review, quality threshold, export, and copy.
