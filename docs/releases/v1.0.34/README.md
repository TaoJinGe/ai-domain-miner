# AI 域名挖掘器 v1.0.34

<p align="center">
  <strong>简体中文</strong> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.34)

## 新增功能

- 点击「开始挖掘」时，先补做之前遗留的失败、超时和未完成域名，再生成新域名。
- 补做顺序固定：先 AI 打分 → 低质留在低质页 → 高质再做注册检测 → 按结果分类。
- 启动时自动把 failed/unknown 状态重新入队，不会因为上次失败而永久跳过。
- 状态栏会显示「正在补做之前未完成的 AI 打分 / 注册检测」。
- 暂停后点击「继续挖掘」同样会先补做遗留数据。

## 问题修复

- 修复重新打开软件后直接生成新域名、把历史失败数据一直跳过的问题。
- 修复失败域名状态不是 pending、永远不进入重试队列的问题。

## 优化改进

- 遗留数据全部处理完才继续生成，避免新旧数据混在一起。
- 低质历史数据只归类、不消耗阿里云查询额度。
- 新增测试验证「历史域名先评分、后生成新域名」。
