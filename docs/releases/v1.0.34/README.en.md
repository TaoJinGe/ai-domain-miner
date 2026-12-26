# AI Domain Miner v1.0.34

<p align="center">
  <a href="README.md">简体中文</a> ·
  <strong>English</strong> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Back to the official release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.34)

## New features

- “Start mining” first finishes previously failed, timed-out or unfinished domains before generating new ones.
- Retry order is fixed: AI scoring first → low quality stays in the low-quality tab → high quality gets a registration lookup → automatic classification.
- failed/unknown statuses are re-queued on start, so past failures are never silently skipped.
- The status bar shows “catching up on previous AI scoring / registration lookups”.
- “Resume mining” after a pause also retries the backlog first.

## Fixes

- Fixed new domains being generated immediately while historical failures were skipped forever.
- Fixed failed domains never re-entering the retry queue because their status was not pending.

## Improvements

- New domains are only generated after the backlog is clear.
- Low-quality legacy domains are classified without spending lookup quota.
- Added a test proving legacy domains are scored before new generation.
