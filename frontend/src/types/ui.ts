export type TabKey =
  | "available"
  | "unavailable"
  | "scanned"
  | "pending"
  | "unscored"
  | "high"
  | "low"
  | "failed"
  | "all";

export interface TabDef {
  key: TabKey;
  label: string;
}

export const TABS: TabDef[] = [
  { key: "available", label: "可以注册" },
  { key: "unavailable", label: "不可注册" },
  { key: "scanned", label: "已扫描" },
  { key: "pending", label: "待扫描" },
  { key: "unscored", label: "待评分" },
  { key: "high", label: "高分 8+" },
  { key: "low", label: "低分 <8" },
  { key: "failed", label: "查询失败" },
  { key: "all", label: "全部历史" },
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

export interface ToastItem {
  id: number;
  message: string;
  kind: "success" | "error" | "warning" | "info";
}

export type SortKey = "domain" | "score" | "labelLen" | "status" | "generatedAt" | "checkedAt";

export interface TableQuery {
  tab: TabKey;
  search: string;
  status: string;
  minScore: number | null;
  maxScore: number | null;
  minLen: number | null;
  maxLen: number | null;
  sortBy: SortKey;
  sortDesc: boolean;
  page: number;
  pageSize: number;
}
