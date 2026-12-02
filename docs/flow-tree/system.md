# FLOW_TREE —— 启动、窗口与托盘

## FLOW_ID：APP_BOOTSTRAP_001

- 功能名称：应用启动与界面初始化
- 入口页面：应用启动
- 触发点：`wailsApp.Run()` / 新建窗口
- 前端文件：`frontend/src/App.vue`、`frontend/src/main.ts`
- 前端函数或事件：`onMounted` → `Service.GetBootstrap`；`Events.On`
- API/后端入口：Wails binding `Service.GetBootstrap`
- 后端核心文件：`main.go`、`internal/app/controller.go`、`internal/app/service.go`
- 数据影响：读取 settings、domains 统计、miner_state；启动时 RebuildQueues
- 状态变化：恢复为 paused/idle；绝不自动开始 API 工作
- 关联功能：APP_SINGLE_INSTANCE_001、MINER_LOOP_001、TRAY_SHOW_001
- 风险等级：中
- 验证方式：冷启动显示历史数据；上次异常退出后显示暂停与提示；无 Key 可正常进入界面

## FLOW_ID：APP_SINGLE_INSTANCE_001

- 功能名称：单实例运行与第二实例唤醒
- 入口页面：重复双击 EXE
- 触发点：第二进程启动
- 前端文件：无
- 前端函数或事件：无
- API/后端入口：Wails `SingleInstance.OnSecondInstanceLaunch`
- 后端核心文件：`main.go`、`internal/app/controller.go`
- 数据影响：无
- 状态变化：第二进程退出；第一进程显示/创建窗口
- 关联功能：TRAY_SHOW_001、APP_BOOTSTRAP_001
- 风险等级：中（避免多进程写同一 SQLite）
- 验证方式：启动一个实例后再次运行 EXE，进程数保持 1，窗口被唤醒

## FLOW_ID：TRAY_CLOSE_HIDE_001

- 功能名称：关闭主窗口时隐藏到托盘或退出
- 入口页面：标题栏关闭按钮 / 系统关闭
- 触发点：WindowClosing Hook
- 前端文件：`frontend/src/components/AppTitleBar.vue`
- 前端函数或事件：`windowAction('close')` → `Service.CloseWindow`
- API/后端入口：Wails binding `Service.CloseWindow`；`RegisterHook(WindowClosing)`
- 后端核心文件：`internal/app/controller.go`、`window.go`
- 数据影响：app_state（运行状态）
- 状态变化：closeBehavior=tray → 隐藏窗口并根据 TrayMode 暂停/延时休眠；quit → 退出
- 关联功能：TRAY_SLEEP_001、APP_QUIT_001
- 风险等级：中（隐藏后可能继续产生费用）
- 验证方式：关闭后进程仍在、窗口句柄为 0；设置为直接退出时进程结束

## FLOW_ID：TRAY_SLEEP_001

- 功能名称：托盘自动休眠并释放 WebView
- 入口页面：隐藏到托盘后（延时模式）
- 触发点：`time.AfterFunc(TraySleepMinutes)`
- 前端文件：无（窗口被销毁）
- 前端函数或事件：无
- API/后端入口：无；Go 定时器
- 后端核心文件：`internal/app/controller.go`、`internal/miner/engine_lifecycle.go`
- 数据影响：app_state（sleeping）
- 状态变化：暂停/取消 API → 保存状态 → Close 窗口销毁 WebView；主进程与托盘保留
- 关联功能：TRAY_CLOSE_HIDE_001、TRAY_SHOW_001、MINER_PAUSE_001
- 风险等级：高（资源释放必须真实）
- 验证方式：隐藏后等待设定时间，`MainWindowHandle=0`、WebView2 子进程为 0、CDP 不可达；再次唤醒显示暂停

## FLOW_ID：TRAY_SHOW_001

- 功能名称：托盘/第二实例恢复主界面
- 入口页面：点击托盘图标/「打开主界面」
- 触发点：Tray OnClick / menu / second instance
- 前端文件：`frontend/src/App.vue`（重新加载）
- 前端函数或事件：`onMounted` → `GetBootstrap`
- API/后端入口：Wails 托盘事件 → `Controller.ShowWindow`
- 后端核心文件：`internal/app/tray.go`、`controller.go`、`window.go`
- 数据影响：无
- 状态变化：sleeping → paused；窗口不存在则重建；默认保持暂停
- 关联功能：TRAY_SLEEP_001、APP_BOOTSTRAP_001
- 风险等级：中
- 验证方式：休眠后点击托盘/重复启动 EXE，窗口恢复、历史数据在、任务为暂停

## FLOW_ID：WINDOW_MINIMIZE_001

- 功能名称：最小化行为
- 入口页面：标题栏最小化按钮 / 系统最小化
- 触发点：`Service.MinimiseWindow` 或 WindowMinimise 事件
- 前端文件：`frontend/src/components/AppTitleBar.vue`
- 前端函数或事件：`windowAction('minimise')`
- API/后端入口：Wails binding `Service.MinimiseWindow`
- 后端核心文件：`internal/app/controller.go`、`window.go`
- 数据影响：app_state（托盘模式可能暂停）
- 状态变化：taskbar → 最小化；tray → 隐藏并按托盘模式处理
- 关联功能：TRAY_CLOSE_HIDE_001
- 风险等级：低
- 验证方式：切换设置验证最小化到任务栏/托盘

## FLOW_ID：APP_QUIT_001

- 功能名称：彻底退出软件
- 入口页面：托盘「退出软件」/ 关闭行为=退出
- 触发点：`Controller.Quit`
- 前端文件：无
- 前端函数或事件：无
- API/后端入口：Wails binding `Service.QuitApp` / 关闭 Hook
- 后端核心文件：`internal/app/controller.go`
- 数据影响：停止引擎、checkpoint、关闭 SQLite、销毁托盘
- 状态变化：所有任务停止；进程结束
- 关联功能：TRAY_CLOSE_HIDE_001、MINER_STOP_001
- 风险等级：高（必须真正释放）
- 验证方式：退出后进程数 0；重新启动历史数据完整

## FLOW_ID：BUILD_PACKAGE_001

- 功能名称：Windows 构建与安装包
- 入口页面：命令行
- 触发点：`wails3 build` / `wails3 package`
- 前端文件：`frontend/*`
- 前端函数或事件：无
- API/后端入口：无
- 后端核心文件：`main.go`、`build/Taskfile.yml`、`build/windows/*`
- 数据影响：无；生成 `bin/ai-domain-miner.exe` 与安装包
- 状态变化：无
- 关联功能：APP_BOOTSTRAP_001
- 风险等级：低
- 验证方式：构建成功、EXE 图标与版本资源、启动可用；安装包需 makensis
