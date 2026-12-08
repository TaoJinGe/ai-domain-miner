# AI Domain Miner v1.0.33

<p align="center">
  <a href="README.md">简体中文</a> ·
  <strong>English</strong> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Back to the official release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.33)

## New features

- AI and Alibaba Cloud calls now retry a limited number of times on quota or rate-limit errors instead of failing immediately.
- After the configured consecutive-error threshold, the task pauses automatically so an unattended run cannot keep spinning or spending quota.
- The pause reason is shown in the status bar, for example “5 consecutive AI call failures; quota or rate limit may be exhausted”.
- A pause never resumes by itself; clicking “Resume mining” later continues from the saved progress.

## Fixes

- Fixed endless looping while APIs kept failing after automatic pausing had been removed.
- Fixed successful scoring resetting the Alibaba Cloud failure streak and masking repeated lookup errors.

## Improvements

- The failure streak is shared across phases and resets only after a fully clean round.
- Single transient failures still back off and retry without interrupting the task.
- Keeps score-before-lookup and no lookups for low-quality domains.
