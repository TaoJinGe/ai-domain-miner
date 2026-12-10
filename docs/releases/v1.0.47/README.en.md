# AI Domain Miner v1.0.47

<p align="center">
  <a href="README.md">简体中文</a> ·
  <strong>English</strong> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Back to the official release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.47)

## New features

- “Domain registration check” now checks the whole current category, not just the current 100-row page.
- It runs continuously at the Alibaba Cloud QPS and stops automatically when the queue is empty.
- Tens of thousands of domains can be queued at once.

## Fixes

- Fixed only 100 domains being submitted per click.
- Fixed large categories being impossible to check in one go.

## Improvements

- Removed the “check by score” button to avoid duplication.
- Uses the current category and filters; results still land in available/unavailable.
- Progress stays visible in the status bar.
