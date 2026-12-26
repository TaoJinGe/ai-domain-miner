# AI 域名挖掘器 v1.0.51

<p align="center">
  <strong>简体中文</strong> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.51)

## 新增功能

- 软件更新下载 Windows 安装程序后，点「运行安装程序」直接弹出安装向导；向导里可以关闭本软件，安装继续完成。
- 安装程序与压缩包一样带 Ed25519 签名，执行前必须通过 SHA-256 与签名双重校验。

## 问题修复

- 修复检查更新总是失败、提示 `api 403 API rate limit exceeded` 的问题：检查与下载改走 GitHub 发布页公开地址，不再消耗每小时 60 次的接口额度。
- 修复更新检查在共享 IP、运营商 NAT 下几乎必然失败的问题。
- 修复安装包缺少签名导致只能退回压缩包、无法走安装向导的问题。

## 优化改进

- 更新检查不再依赖 `api.github.com`，只读取固定名称的 `SHA256SUMS.txt` 与对应 `.sig`。
- 首选安装程序，其次才用免安装压缩包；旧版本若没有安装包签名会自动回退。
- 下载完成后立即校验文件 SHA-256 与 Ed25519 签名，校验失败自动删除临时文件。
- 启动安装程序后本程序自动退出，避免安装向导覆盖文件时文件被占用。
- 版本比较改为逐段数字比较，避免 `1.0.9` 与 `1.0.10` 误判。
