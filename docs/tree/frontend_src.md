# TREE_MAP —— frontend/src

| 文件 | 职责 | 关联 FLOW_ID / 影响 |
| --- | --- | --- |
| `main.ts` | 创建 Vue App、导入全部 CSS | 前端入口 |
| `App.vue` | 全局 bootstrap、Wails 事件订阅、主题、提示词自动保存、动作分发 | APP_BOOTSTRAP_001、SETTINGS_PROMPT_AUTOSAVE_001、MINER_START_001 |
| `api.ts` | 绑定 Service、事件常量、模型类型统一导出（含 update:state） | 前后端契约、UPDATE_CHECK_001 |
| `env.d.ts` | Vue/Vite 类型声明 | 类型检查 |
| `types/ui.ts` | Tab、筛选、排序、Toast 类型与状态选项 | DOMAIN_LIST_001 |
| `utils/format.ts` | 数字/时间/时长/字节/评分样式 | 展示 |
| `utils/status.ts` | 注册状态中文标签与 class | 展示 |
