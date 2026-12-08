# FLOW_TREE —— 域名结果表格

## FLOW_ID：DOMAIN_LIST_001

- 功能名称：分页/筛选/排序查看域名
- 入口页面：主界面结果区
- 触发点：切换标签、搜索、评分/长度/状态筛选、点击表头、翻页
- 前端文件：`frontend/src/components/ResultsPanel.vue`、`ResultsTabs.vue`、`FilterBar.vue`、`DomainTable.vue`、`PaginationBar.vue`
- 前端函数或事件：`load`、`selectTab`、`updateQuery`、`sortBy`、分页事件
- API/后端入口：Wails binding `Service.ListDomains(query)`
- 后端核心文件：`internal/app/service_data.go`、`internal/store/domains_query.go`
- 数据影响：只读 domains；不写库
- 状态变化：前端 query/page 变化；不改变挖掘任务
- 关联功能：DOMAIN_BATCH_COPY_001、MINER_LOOP_001、DATA_EXPORT_001
- 风险等级：低
- 验证方式：切换五个标签（注册查询/可注册/不可注册/AI打分/低质）、筛选、表头升降序、分页；AI打分只含未评分的待检测域名，已注册只在不可注册，低质不参与检测

## FLOW_ID：DOMAIN_BATCH_COPY_001

- 功能名称：多选批量复制域名或前缀
- 入口页面：结果表格批量栏 / 双击行
- 触发点：勾选多个域名 →「复制完整域名」或「复制前缀」；双击行复制完整域名
- 前端文件：`frontend/src/components/ResultsPanel.vue`、`BatchBar.vue`、`DomainTable.vue`
- 前端函数或事件：`toggle`、`toggleAll`、`copySelected`、`copyText`
- API/后端入口：Wails binding `Service.CopyText(text)`
- 后端核心文件：`internal/app/service.go`
- 数据影响：只读；写入系统剪贴板
- 状态变化：selectedMap 跨页保留；取消选择清空
- 关联功能：DOMAIN_LIST_001
- 风险等级：低
- 验证方式：跨页选择后复制，内容按换行分隔；前缀模式只含前缀

## FLOW_ID：DOMAIN_OPEN_REGISTRATION_001

- 功能名称：打开阿里云注册商查询页
- 入口页面：结果表格行操作
- 触发点：点击行尾外链图标
- 前端文件：`frontend/src/components/DomainTable.vue`、`ResultsPanel.vue`
- 前端函数或事件：`openRegistration` → `Service.OpenRegistration`
- API/后端入口：Wails binding `Service.OpenRegistration(domain)`
- 后端核心文件：`internal/app/service.go`
- 数据影响：无；仅打开系统浏览器
- 状态变化：无
- 关联功能：DOMAIN_LIST_001
- 风险等级：低
- 验证方式：点击后浏览器打开 `wanwang.aliyun.com` 的域名查询页；不会自动购买

## FLOW_ID：DOMAIN_EXPORT_001

- 功能名称：导出当前筛选/选中域名
- 入口页面：结果标签右侧导出按钮、批量栏导出、设置数据管理
- 触发点：点击导出；选择 CSV/TXT 保存路径
- 前端文件：`frontend/src/components/ResultsPanel.vue`、`DataSettings.vue`
- 前端函数或事件：`exportRows`
- API/后端入口：Wails binding `Service.ExportDomains(ExportRequest)`
- 后端核心文件：`internal/app/service_data.go`、`internal/exporter/export.go`、`internal/store/domains_query.go`
- 数据影响：只读 domains；写本地文件，不写库
- 状态变化：无
- 关联功能：DOMAIN_LIST_001、DATA_EXPORT_001
- 风险等级：低
- 验证方式：导出 CSV 含表头/评分/时间，TXT 一行一个域名；选中导出只含选中 IDs
