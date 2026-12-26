# AI 域名挖掘器 v1.0.50

<p align="center">
  <strong>简体中文</strong> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.50)

## 新增功能

- 首页「挖掘要求」旁新增「长度」输入：最短–最长，例如 4–4 表示前缀必须正好 4 位。
- 提示词里写「四位数」「4 位」「4 个字母」这类要求时，会自动折算成对应的固定长度。
- 长度选择框一旦手动设定，就优先于提示词里的位数要求。

## 问题修复

- 修复提示词要求「四位数前缀」，却生成 `cccgoldenhour.cc`、`cccsoftbreeze.cc` 这类 10–13 位前缀的问题。
- 修复长度约束只被告知模型、但没有硬性拦截的问题：不符合长度的候选直接丢弃，不写入数据库。

## 优化改进

- 前缀长度设为固定值时，生成提示词改为「必须恰好 N 个字符，多一个少一个都不合格」。
- 修改长度时若任务正在运行，会自动暂停，避免同一轮混用两种长度。
- 长度提示词解析支持阿拉伯数字与中文数字（四、十、十四、二十），解析规则独立在 `length_hint.go`。
- 首页约束逻辑抽到 `useGenerationLimits`，主文件保持在 300 行以内。
