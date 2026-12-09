# AI Domain Miner v1.0.40

<p align="center">
  <a href="README.md">简体中文</a> ·
  <strong>English</strong> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Back to the official release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.40)

## New features

- On the low-score tab, “Domain AI scoring” re-scores the whole current page, including registered 0.0 domains.

## Fixes

- Fixed registered domains being excluded from re-scoring, leaving 0.0 forever.
- Fixed the score queue accepting only unchecked domains.

## Improvements

- Manual re-scoring ignores status; any current-page domain can be scored again.
- Classification still applies: low stays low, high goes to registration query, registered stays unavailable.
