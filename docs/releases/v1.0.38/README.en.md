# AI Domain Miner v1.0.38

<p align="center">
  <a href="README.md">简体中文</a> ·
  <strong>English</strong> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Back to the official release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.38)

## New features

- No extra buttons.

## Fixes

- Removed the “rescore zero” button.
- “Domain AI scoring” now also picks up 0-score domains with an outdated rule version, repairing bad scores automatically.
- Already valid scores are not scored again.

## Improvements

- Zero-score repair runs once: the current rule version is written back.
- Low scores still skip registration lookups.
