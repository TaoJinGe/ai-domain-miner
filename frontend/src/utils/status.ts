export function statusLabel(status: string): string {
  switch (status) {
    case "pending":
      return "待查询";
    case "available":
      return "可以注册";
    case "premium":
      return "溢价可注册";
    case "registered":
      return "已被注册";
    case "reserved":
      return "保留域名";
    case "failed":
      return "查询失败";
    case "unknown":
      return "状态未知";
    default:
      return status;
  }
}

export function statusClass(status: string): string {
  switch (status) {
    case "available":
    case "premium":
    case "registered":
    case "reserved":
    case "failed":
    case "unknown":
    case "pending":
      return status;
    default:
      return "unknown";
  }
}
