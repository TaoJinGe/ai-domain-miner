# AI Domain Miner v1.0.49

<p align="center">
  <a href="README.md">简体中文</a> ·
  <strong>English</strong> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Back to the official release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.49)

## New features

- A “Suffix” button next to the mining requirements lets you pick which suffixes to generate, defaulting to `.com` only.
- The selection decides the output: uncheck `.com`, keep `.cc`, and every generated domain uses `.cc`.
- The picker wins over the prompt: if the prompt says `.cc` but the picker is `.com`, `.com` is used.
- 22 common suffixes supported: `.com .net .org .io .ai .co .us .cc .cn .top .xyz .shop .app .dev .info .vip .biz .me .tv .online .store .club`.

## Fixes

- Fixed asking for `.cc` in the prompt while `.com` domains were still generated; mismatched names are now dropped.
- Fixed ambiguous constraints when suffixes conflict with the prompt.

## Improvements

- At least one suffix is kept; clearing everything keeps the last valid choice instead of an empty set.
- One-click “reset to .com”.
- Changing suffixes pauses a running task to avoid mixing two suffix sets in one round.
- The prompt now states “only these suffixes; ignore any other suffix in the requirements”.
- Picker UI lives in `SuffixPicker.vue` and the write path in `service_suffix.go`, both under 300 lines.
