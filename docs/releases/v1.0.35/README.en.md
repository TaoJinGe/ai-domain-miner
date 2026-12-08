# AI Domain Miner v1.0.35

<p align="center">
  <a href="README.md">简体中文</a> ·
  <strong>English</strong> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Back to the official release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.35)

## New features

- The Windows installer’s destination page now has a drive dropdown to the right of the path box.
- It lists the drives available on this PC; pick D:, E:, etc. to change the install drive.
- The path keeps `Program Files (x86)\AI Domain Miner`; only the drive letter changes.
- The path can still be edited manually or chosen with Browse.

## Fixes

- No need to hand-edit C: to D:, which could corrupt the `Program Files (x86)` subfolder.

## Improvements

- The dropdown only lists drives that currently exist.
- It syncs to the drive of the current path when the page opens.
- Folder permission handling still applies to the chosen drive.
