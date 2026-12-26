# AI Domain Miner v1.0.46

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <strong>日本語</strong>
</p>

[正式 Release に戻る](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.46)

## 新機能

- 「履歴ドメインのインポート」が Excel（`.xlsx`）に対応。
- 最初のシートと各行の最初の非空セルを読み取ります。
- 共有文字列とインライン文字列に対応。

## 修正

- ファイルダイアログが `*.txt;*.csv` のみだった問題を修正。
- ヘッダー「域名」が取り込まれる問題を修正。

## 改善

- エクスポートした `.xlsx` をそのまま再インポート可能。
- 重複排除と照会キューは維持。
- 外部ライブラリなしの OOXML 解析。
