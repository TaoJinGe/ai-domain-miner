# AI Domain Miner v1.0.32

<p align="center">
  <a href="README.md">简体中文</a> ·
  <strong>English</strong> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Back to the official release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.32)

## New features

- The default mining order is now generate → AI scoring → registration lookup for high scores only → automatic classification.
- The AI scoring tab only lists unscored, not-yet-checked domains; registered results leave it immediately.
- The unavailable tab no longer requires a score threshold, so all registered/reserved domains land there.
- The quality threshold is persisted in backend settings and shared by the mining loop and table filters.

## Fixes

- Fixed registered domains staying in the AI scoring tab after a lookup.
- Fixed the unavailable tab missing registered domains because of the score filter.
- Fixed the scoring queue requiring a registrable domain, which blocked score-before-check.

## Improvements

- Low-quality domains no longer trigger paid registration lookups.
- The available tab also shows legacy registrable domains without a score.
- New domains enter both queues; only high-quality names are checked after scoring.
