# AI Domain Miner v1.0.51

<p align="center">
  <a href="README.md">简体中文</a> ·
  <strong>English</strong> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[Back to the official release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.51)

## New features

- On Windows the updater downloads the setup program; “Run installer” opens the installation wizard, and you can quit the app while the wizard finishes.
- Setup programs are Ed25519-signed like the archives and are authenticated with SHA-256 plus signature before running.

## Fixes

- Fixed update checks always failing with `api 403 API rate limit exceeded`: checks and downloads now use the public release URLs and no longer consume the 60-requests-per-hour API quota.
- Fixed update checks failing on shared IPs and carrier NAT.
- Fixed missing installer signatures forcing a fallback to the portable archive.

## Improvements

- Update checks no longer depend on `api.github.com`; only the fixed-name `SHA256SUMS.txt` and its `.sig` are read.
- The installer is preferred, with the portable archive as fallback for older releases that lack a setup signature.
- Downloaded bytes are re-verified (SHA-256 + Ed25519) and deleted on mismatch.
- The app quits right after starting the installer so file replacement is not blocked.
- Versions now compare numerically segment by segment, so `1.0.9` and `1.0.10` order correctly.
