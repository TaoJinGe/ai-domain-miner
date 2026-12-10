import { Service } from "../api";
import type { Domain, DomainQuery } from "../api";

type Toast = (message: string, kind: "success" | "error" | "warning" | "info") => void;

function errorText(error: unknown): string {
  if (error instanceof Error) return error.message;
  if (typeof error === "string") return error;
  return "操作失败，请稍后重试";
}

/** Clipboard actions shared by the result table header and batch bar. */
export function useDomainClipboard(
  selectedItems: () => Domain[],
  toDomainQuery: () => DomainQuery,
  toast: Toast,
) {
  async function copyText(text: string, label: string) {
    try {
      await Service.CopyText(text);
      toast(`${label}已复制`, "success");
    } catch (error) {
      toast(errorText(error), "error");
    }
  }

  async function copyCategoryColumn() {
    try {
      const count = await Service.CopyCategoryDomains(toDomainQuery());
      toast(`已复制当前分类 ${count} 个域名`, "success");
    } catch (error) {
      toast(errorText(error), "error");
    }
  }

  function copySelected(full: boolean) {
    const values = selectedItems().map((item) => (full ? item.domain : item.prefix));
    if (values.length === 0) return;
    void copyText(values.join("\n"), `${values.length} 个${full ? "域名" : "前缀"}`);
  }

  return { copyText, copyCategoryColumn, copySelected };
}
