# AI 域名挖掘器 v1.0.49

<p align="center">
  <strong>简体中文</strong> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.49)

## 新增功能

- 首页「挖掘要求」旁新增「后缀」按钮，点开可勾选要生成的后缀，默认仅 `.com`。
- 勾选决定生成结果：取消 `.com`、只勾 `.cc`，之后生成的域名全部是 `.cc`。
- 选择框优先级高于提示词：提示词里写 `.cc`、选择框仍是 `.com` 时，以选择框为准。
- 支持 22 个常用后缀：`.com .net .org .io .ai .co .us .cc .cn .top .xyz .shop .app .dev .info .vip .biz .me .tv .online .store .club`。

## 问题修复

- 修复提示词里要求 `.cc`、实际仍生成 `.com` 的问题：模型输出不符合所选后缀的域名会被直接丢弃，不再混入结果。
- 修复后缀与提示词冲突时约束不明确的问题。

## 优化改进

- 至少保留一个后缀；一个都不勾时保持上一次有效选择，不会产生空集合。
- 一键「重置为 .com」。
- 修改后缀时若任务正在运行，会自动暂停并提示，避免同一轮混用两套后缀。
- 提示词中明确写「只能使用这些后缀，忽略需求描述中出现的其它后缀」。
- 选择器逻辑独立为 `SuffixPicker.vue`，服务端写回独立为 `service_suffix.go`，单文件均不超过 300 行。
