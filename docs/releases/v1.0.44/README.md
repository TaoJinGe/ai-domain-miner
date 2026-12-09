# AI 域名挖掘器 v1.0.44

<p align="center">
  <strong>简体中文</strong> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

[返回正式 Release](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.44)

## 新增功能

- 评分完全由 AI 判断 0–10 分，不再有任何机械化的固定分数。
- 流程固定为：生成 → AI 打分 → 按分界分类 → 注册查询 → 注册检测 → 可注册/不可注册。

## 问题修复

- 移除 v1.0.43 引入的 3.5 分固定上限，该上限会覆盖 AI 的真实判断。
- 硬性规则不合格不再改写分数，只作为缺点记录。
- AI 未返回可用维度时不再写入 0 分，该域名保持待评分，下一轮自动重试。

## 优化改进

- 分类只看分数：≥ 质量分界进「注册查询」，低于分界进「低分」。
- 注册检测只处理「注册查询」中的高分域名，低分不消耗阿里云额度。
- 历史 0 分数据在 v3 迁移中自动清空并重新排队，升级后点一次「域名AI打分」即可补齐。
