# AI Domain Miner v1.0.49

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <strong>日本語</strong>
</p>

[正式 Release に戻る](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.49)

## 新機能

- 挖掘要件の隣に「サフィックス」ボタンを追加。生成するサフィックスを選択でき、既定は `.com` のみ。
- 選択が結果を決めます。`.com` を外して `.cc` だけにすると、生成されるドメインはすべて `.cc` になります。
- 選択はプロンプトより優先されます。プロンプトが `.cc` でも選択が `.com` なら `.com` になります。
- 22 種類のサフィックスに対応: `.com .net .org .io .ai .co .us .cc .cn .top .xyz .shop .app .dev .info .vip .biz .me .tv .online .store .club`。

## 修正

- プロンプトで `.cc` を求めても `.com` が生成される問題を修正。許可外サフィックスのドメインは破棄されます。
- サフィックスの衝突時に制約が曖昧だった問題を修正。

## 改善

- サフィックスは最低 1 つ保持。すべて外すと直前の有効な選択を維持します。
- 「.com に戻す」をワンクリック。
- 実行中にサフィックスを変更すると自動で一時停止し、1 ラウンドで混在させません。
- プロンプトに「このサフィックスのみ使用し、要件内の他のサフィックスは無視する」と明記。
- 選択 UI は `SuffixPicker.vue`、書き戻しは `service_suffix.go`、いずれも 300 行以内。
