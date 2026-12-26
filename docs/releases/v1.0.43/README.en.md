# AI Domain Miner v1.0.43

<p align="center">
  <a href="README.md">简体中文</a> ·
  <strong>English</strong> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Back to the official release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.43)

## New features

- Every domain now gets a real score; 0.0 no longer exists.
- Hard-rule failures are capped at 3.5 instead of being zeroed.

## Fixes

- Fixed scores forced to 0.0 when a model returned `qualified: false`.
- Fixed missing dimensions falling back to 0.0; they now fall back to a low score.
- Fixed historical 0.0 rows being impossible to re-score.

## Improvements

- Database v3: legacy 0.0 rows are cleared and queued for scoring.
- Empty scores render as “—” instead of “0.0 不建议”.
- After upgrading, the normal AI scoring action repairs them.
