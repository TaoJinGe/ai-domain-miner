# AI Domain Miner v1.0.44

<p align="center">
  <a href="README.md">简体中文</a> ·
  <strong>English</strong> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Back to the official release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.44)

## New features

- Scoring is entirely the model's 0–10 judgement; no fixed score is ever forced.
- Fixed pipeline: generate → AI score → classify → registration query → lookup → available/unavailable.

## Fixes

- Removed the 3.5 floor added in v1.0.43, which overrode the model's judgement.
- Hard-rule failures no longer rewrite the score; they are recorded as weaknesses.
- Missing dimensions no longer store 0; the domain stays queued and is retried.

## Improvements

- Classification is score-only: ≥ threshold → registration query, below → low score.
- Lookups only touch high-score domains, so low scores cost no quota.
- Legacy zeros are cleared by the v3 migration and re-queued.
