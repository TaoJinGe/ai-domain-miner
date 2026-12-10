# AI Domain Miner v1.0.46

<p align="center">
  <a href="README.md">简体中文</a> ·
  <strong>English</strong> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Back to the official release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.46)

## New features

- “Import history domains” now accepts Excel (`.xlsx`), not just TXT/CSV.
- Reads the first worksheet and each row's first non-empty cell, domains only.
- Supports both shared strings and inline strings.

## Fixes

- Fixed the file dialog only allowing `*.txt;*.csv`, hiding Excel files.
- Fixed the Excel header “域名” being imported as a domain.

## Improvements

- Exported `.xlsx` files re-import cleanly.
- Imports are still de-duplicated and queued for lookup.
- Native OOXML parsing with no third-party dependency.
