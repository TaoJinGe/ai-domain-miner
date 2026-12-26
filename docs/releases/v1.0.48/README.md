# AI 域名挖掘器 v1.0.48

<p align="center">
  <strong>简体中文</strong> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.48)

## 新增功能

- 注册检测支持断点续检：中途关闭软件不会丢失已检测结果，下次点击只继续剩下的域名。

## 问题修复

- 修复重复点击「域名注册检测」会把已分类域名重置为待查询、重复消耗额度的问题。
- 修复检测中途关闭后无法确认哪些已完成的问题。

## 优化改进

- 已检测并分类的域名不再重新排队，只处理 pending / failed / unknown。
- 当前分类全部检测完成时提示「当前分类的域名都已检测完成」，不再发起空任务。
- 每批结果立即写入数据库并移出队列，关闭软件最多丢失正在检测的一小批。
