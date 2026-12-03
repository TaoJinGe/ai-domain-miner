# TREE_MAP —— build

| 文件 / 目录 | 职责 | 影响 |
| --- | --- | --- |
| `config.yml` | Wails 产品信息、版本、开发模式配置 | 构建/安装包 |
| `Taskfile.yml` | 通用构建、前端安装、bindings、图标生成 | 构建流程 |
| `appicon.png` | 从 Logo 导出的 1024 图标输入 | ICO/ICNS |
| `windows/Taskfile.yml` | Windows 构建、syso、NSIS/MSIX | Windows 产物 |
| `windows/info.json` | EXE 版本信息（Unicode 转义） | 文件属性 |
| `windows/wails.exe.manifest` | Windows 清单、DPI、普通权限 | 启动 |
| `windows/icon.ico` | Windows 程序/安装包图标 | 图标 |
| `windows/nsis/` | NSIS 安装包模板（Wails 备用，不参与正式发布） | 备用安装器 |
| `windows/inno/setup.iss` | Inno Setup 6 正式安装包脚本：现代向导、Program Files 默认目录、D 盘浏览 | Windows 正式安装包 |
| `windows/inno/ChineseSimplified.isl` | Inno Setup 简体中文语言包（MIT，见同目录 `ChineseSimplified.LICENSE.txt`） | 安装向导语言 |
| `windows/inno/wizard-image.bmp` | 安装向导左侧品牌图 | 安装视觉 |
| `windows/inno/wizard-small.bmp` | 安装向导右上角小图 | 安装视觉 |
| `windows/msix/` | MSIX 模板 | MSIX |
| `darwin/Taskfile.yml` | macOS 构建/打包 | macOS（未实测） |
| `darwin/Info.plist` | macOS Bundle 元数据 | macOS |
| `darwin/icons.icns` | macOS 应用图标 | macOS |
| `darwin/dmg-background.png` | 使用自有 Logo 的 DMG 背景 | macOS 安装包 |
| `darwin/dmg-file-icon.icns` | 使用自有图标的 DMG 磁盘图标 | macOS 安装包 |
| `darwin/dmg-file-icon.png` | DMG 文件图标位图 | macOS 安装包 |
| `linux/Taskfile.yml` | Linux 原生 CGO 构建、AppImage/deb/rpm 任务 | Linux 构建（CI） |
| `linux/desktop/` | Linux .desktop 文件模板 | Linux 桌面集成 |
| `linux/appimage/` | AppImage 打包脚本 | Linux 安装包 |
| `linux/nfpm/` | deb/rpm 打包配置 | Linux 安装包 |
| `windows/nsis/project.nsi` | NSIS 备用安装器模板，不参与正式发布 | 备用安装包 |
| `windows/msix/` | 已替换产品名/可执行文件名的 MSIX 模板 | MSIX（未签名） |
