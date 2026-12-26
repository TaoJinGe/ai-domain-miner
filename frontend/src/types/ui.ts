export type ToastKind = "success" | "error" | "warning" | "info";

export interface ToastItem {
  id: number;
  message: string;
  kind: ToastKind;
}

export type TabKey = "query" | "available" | "unavailable" | "unscored" | "low";

export interface TabDef {
  key: TabKey;
  label: string;
}

export const TABS: TabDef[] = [
  { key: "query", label: "注册查询" },
  { key: "available", label: "可注册" },
  { key: "unavailable", label: "不可注册" },
  { key: "unscored", label: "AI打分" },
  { key: "low", label: "低分" },
];

export const STATUS_OPTIONS = [
  { value: "all", label: "全部状态" },
  { value: "available", label: "可以注册" },
  { value: "premium", label: "溢价可注册" },
  { value: "registered", label: "已被注册" },
  { value: "reserved", label: "保留域名" },
  { value: "pending", label: "待查询" },
  { value: "failed", label: "查询失败" },
  { value: "unknown", label: "状态未知" },
];

export type SortKey = "domain" | "score" | "labelLen" | "status" | "generatedAt" | "checkedAt";

export interface TableQuery {
  tab: TabKey;
  search: string;
  status: string;
  qualityScore: number;
  minScore: number | null;
  maxScore: number | null;
  minLen: number | null;
  maxLen: number | null;
  sortBy: SortKey;
  sortDesc: boolean;
  page: number;
  pageSize: number;
}
