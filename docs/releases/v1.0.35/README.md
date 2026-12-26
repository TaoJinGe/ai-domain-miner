# AI 域名挖掘器 v1.0.35

<p align="center">
  <strong>简体中文</strong> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.35)

## 新增功能

- Windows 安装向导的「选择目标位置」页，在路径框右侧新增磁盘下拉框。
- 下拉框自动列出本机可用磁盘，选择 D:、E: 等即可切换安装盘。
- 切换磁盘后路径仍保持 `Program Files (x86)\AI Domain Miner`，只改变盘符。
- 仍可手动编辑路径或使用「浏览」按钮。

## 问题修复

- 无需再手动把路径里的 C 改成 D，避免把 `Program Files (x86)` 子目录改错。

## 优化改进

- 下拉框只显示当前存在的磁盘，避免选择无效盘符。
- 进入页面时自动同步当前路径所在磁盘。
- 安装目录权限处理继续适用于用户选择的磁盘。
