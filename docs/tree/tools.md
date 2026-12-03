# TREE_MAP —— tools

| 文件 | 职责 | 影响 |
| --- | --- | --- |
| `mock-ai-server.mjs` | 本地 OpenAI Compatible 模拟服务，生成固定假域名与评分；只在开发/测试中使用，不进入桌面应用 | 联调；不得用于真实注册状态判断 |
| `release-manifest/main.go` | 扫描 release 目录、写 SHA256SUMS.txt、对 zip/tar.gz 写 Ed25519 签名 | RELEASE_PUBLISH_001；私钥仅来自 Actions Secret |
| `release-notes/main.go` | 解析版本说明三分类，读取实际 Assets，生成中文折叠日志与平台下载区 | RELEASE_PUBLISH_001；只链接真实附件 |
| `setversion/main.go` | 将发布版本写入 VERSION、build/config.yml、Windows info.json、macOS plist | RELEASE_PUBLISH_001 |
