# AI Domain Miner v1.0.32

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <strong>日本語</strong>
</p>

[正式 Release に戻る](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.32)

## 新機能

- 既定の「マイニング開始」順序を 生成 → AI スコアリング → 高スコアのみ登録照会 → 自動分類 に変更。
- 「AI打分」タブは未スコアかつ未照会のドメインのみ表示。登録済みは即座に移動。
- 「登録不可」タブはスコア条件を廃止し、登録済み/予約ドメインをすべて表示。
- 品質しきい値をバックエンド設定に保存し、マイニングとテーブルで共有。

## 修正

- 照会後に登録済みドメインが AI打分 に残る問題を修正。
- スコア条件で登録済みドメインが登録不可に出ない問題を修正。
- スコアキューが登録可能を要求し、先にスコアリングできない問題を修正。

## 改善

- 低品質ドメインは Alibaba Cloud 照会を行わない。
- 登録可能タブは未スコアの既存ドメインも表示。
- 新規ドメインは両方のキューに入り、スコア後の高品質のみ照会。
