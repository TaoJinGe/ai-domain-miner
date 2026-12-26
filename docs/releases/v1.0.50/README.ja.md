# AI Domain Miner v1.0.50

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <strong>日本語</strong>
</p>

[正式 Release に戻る](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.50)

## 新機能

- 挖掘要件の隣に「長さ」入力を追加。最小–最大、例: 4–4 で必ず 4 文字のプレフィックス。
- プロンプトの「4 桁」「4 文字」「4 つの文字」は自動で固定長に変換されます。
- 手動で長さを設定すると、プロンプト内の長さより優先されます。

## 修正

- 4 文字を要求しても 10–13 文字が生成される問題を修正。
- 長さが助言のみで強制されていなかった問題を修正。範囲外は破棄されます。

## 改善

- 固定長ではプロンプトが「ちょうど N 文字」と明示。
- 実行中に長さを変えると自動で一時停止。
- 数字は算用数字と漢数字（四・十・十四・二十）に対応。解析は `length_hint.go`。
- 制約ロジックは `useGenerationLimits` に分離し、メインファイルは 300 行以内。
