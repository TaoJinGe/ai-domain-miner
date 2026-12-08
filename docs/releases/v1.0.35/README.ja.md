# AI Domain Miner v1.0.35

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <strong>日本語</strong>
</p>

[正式 Release に戻る](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.35)

## 新機能

- Windows インストーラーの「インストール先の選択」ページで、パス欄の右側にドライブ選択を追加。
- 利用可能なドライブを一覧表示し、D: や E: を選んでインストール先を変更できます。
- パスは `Program Files (x86)\AI Domain Miner` のまま、ドライブ文字だけ変わります。
- パスの手動編集や「参照」も引き続き使用できます。

## 修正

- C: を手動で D: に書き換える必要がなくなり、`Program Files (x86)` を壊す心配がありません。

## 改善

- 現在存在するドライブだけを表示。
- ページ表示時に現在のパスのドライブへ自動同期。
- フォルダー権限処理は選択したドライブにも適用。
