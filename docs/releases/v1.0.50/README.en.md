# AI Domain Miner v1.0.50

<p align="center">
  <a href="README.md">简体中文</a> ·
  <strong>English</strong> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Back to the official release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.50)

## New features

- A “Length” field next to the mining requirements: min–max, e.g. 4–4 forces exactly 4-character prefixes.
- “Four characters”, “4 位”, “4 letters” in the prompt are converted into a fixed length automatically.
- Once the length field is set by hand it overrides any length written in the prompt.

## Fixes

- Fixed prompts asking for 4-character prefixes while 10–13 character names like `cccgoldenhour.cc` were generated.
- Fixed the length rule being advisory only; out-of-range candidates are now dropped before insert.

## Improvements

- With a fixed length the prompt says “exactly N characters, not one more or less”.
- Changing the length pauses a running task so one round never mixes two lengths.
- The parser accepts both Arabic and Chinese numerals (四、十、十四、二十) and lives in `length_hint.go`.
- Home-page constraint logic moved into `useGenerationLimits`, keeping the main file under 300 lines.
