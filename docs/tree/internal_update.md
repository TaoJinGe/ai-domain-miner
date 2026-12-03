# TREE_MAP —— internal/update

| 文件 | 职责 | 关联 FLOW_ID / 修改影响 |
| --- | --- | --- |
| `constants.go` | 公开 release-only 仓库、Release 页面、校验文件名、固定 Ed25519 公钥 | UPDATE_CHECK_001、UPDATE_INSTALL_001；公钥变更会使旧版本拒绝新包 |
| `manager.go` | Wails Updater 初始化、检查/下载/重启、状态与事件合并、启动自动检查 | UPDATE_CHECK_001、UPDATE_INSTALL_001；错误会导致设置页更新模块不可用 |
| `provider.go` | Wails GitHub Provider 封装、按平台/架构选择更新包、校验 SHA-256 与 Ed25519 签名 | UPDATE_CHECK_001、UPDATE_INSTALL_001；签名失败必须 fail closed |
| `status.go` | 前端更新状态 DTO：版本、日志、进度、错误、发布页 | UPDATE_CHECK_001、UPDATE_INSTALL_001 |

## 边界

- 只访问公开的 `TaoJinGe/ai-domain-miner-releases`，不携带 GitHub Token。
- 只接受 `/releases/latest` 正式版本，不读取预发布。
- 私钥只存在于私有源码仓库的 GitHub Actions Secret，不进入客户端、设置、日志或公开仓库。
