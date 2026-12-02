# TREE_MAP —— internal/assets

| 文件 | 职责 | 影响 |
| --- | --- | --- |
| `assets.go` | 嵌入 App 图标、托盘彩色图标、托盘单色模板 | 窗口/托盘/EXE 图标 |
| `logo-16.png` … `logo-1024.png` | 由 `assets/logo.svg` 生成的多尺寸位图 | 运行时图标 |
| `logo-template-16.png` … `logo-template-64.png` | macOS 菜单栏单色模板位图 | macOS 托盘（未实测） |
