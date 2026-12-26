# TREE_MAP —— internal/update

| 文件 | 职责 | 关联 FLOW_ID / 修改影响 |
| --- | --- | --- |
| `constants.go` | 公开源码/发布仓库、Release 页面、校验文件名、固定 Ed25519 公钥 | UPDATE_CHECK_001、UPDATE_INSTALL_001；公钥变更会使旧版本拒绝新包 |
| `manager.go` | Wails Updater 初始化、检查/下载/重启、状态与事件合并、启动自动检查 | UPDATE_CHECK_001、UPDATE_INSTALL_001；错误会导致设置页更新模块不可用 |
| `provider.go` | 发布页公开地址 Provider：检查走 `releases/latest/download`、流式下载、校验 SHA-256 与 Ed25519 | UPDATE_CHECK_001、UPDATE_INSTALL_001；签名失败必须 fail closed |
| `web_lookup.go` | 解析 `SHA256SUMS.txt`、按平台/架构挑选安装程序或压缩包、抓取 `.sig`、版本比较 | UPDATE_CHECK_001；断网或资产缺失时返回明确错误 |
| `installer.go` | 安装程序下载到临时目录、复核摘要与签名、启动安装向导并退出本程序 | UPDATE_INSTALL_001；未下载或校验失败不得执行 |
| `live_test.go` | 可选联网验证（`AIDM_LIVE_UPDATE=1`），断言 Windows 首选安装程序 | 测试文件 |
| `status.go` | 前端更新状态 DTO：版本、日志、进度、错误、发布页 | UPDATE_CHECK_001、UPDATE_INSTALL_001 |

## 边界

- 只访问公开的 `TaoJinGe/ai-domain-miner`，不携带 GitHub Token。
- 检查与下载使用 `github.com/<repo>/releases/latest/download` 与 `releases/download/<tag>` 公开地址，不调用 `api.github.com`，避免每小时 60 次的接口限额。
- 只接受最新正式版本，不读取预发布。
- 私钥只存在于 GitHub Actions Secret，不进入客户端、设置、日志或 Release 资产。
