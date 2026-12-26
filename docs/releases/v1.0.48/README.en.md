# AI Domain Miner v1.0.48

<p align="center">
  <a href="README.md">简体中文</a> ·
  <strong>English</strong> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Back to the official release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.48)

## New features

- Registration checks are resumable: closing the app mid-run keeps every finished result, and the next click continues with the rest.

## Fixes

- Fixed repeated clicks resetting already-classified domains to pending and spending quota again.
- Fixed not being able to tell which domains were finished after an interruption.

## Improvements

- Only pending / failed / unknown domains are re-queued.
- A fully checked category reports “already finished” instead of starting an empty run.
- Each batch is written and dequeued immediately, so a shutdown loses at most one small batch.
