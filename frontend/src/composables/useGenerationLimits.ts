import type { Ref } from "vue";
import { computed } from "vue";
import { Service, type Bootstrap } from "../api";
import type { Settings } from "../api";

// 首页生成约束：后缀与前缀长度。两者的选择都优先于提示词里写的同名约束。
export function useGenerationLimits(
  bootstrap: Ref<Bootstrap | null>,
  errorText: (error: unknown) => string,
  toast: (message: string, kind: "success" | "error" | "warning" | "info") => void,
) {
  const suffixes = computed<string[]>(() => {
    const list = bootstrap.value?.settings.ai?.suffixes ?? [];
    return list.length > 0 ? list : [".com"];
  });

  const minLen = computed(() => bootstrap.value?.settings.ai?.minPrefixLen ?? 2);
  const maxLen = computed(() => bootstrap.value?.settings.ai?.maxPrefixLen ?? 15);

  function patchAI(patch: Partial<Settings["ai"]>) {
    const boot = bootstrap.value;
    if (boot?.settings?.ai) Object.assign(boot.settings.ai, patch);
  }

  async function saveSuffixes(next: string[]) {
    try {
      const saved = (await Service.SetSuffixes(next)) ?? next;
      patchAI({ suffixes: saved });
      toast(`后续只生成 ${saved.join(" ")} 域名`, "success");
    } catch (error) {
      toast(errorText(error), "error");
    }
  }

  async function saveLength(range: [number, number]) {
    try {
      const result = (await Service.SetLengthRange(range[0], range[1])) ?? null;
      if (result) {
        patchAI({ minPrefixLen: result[0], maxPrefixLen: result[1], lengthPinned: true });
        toast(`前缀长度固定为 ${result[0]}-${result[1]} 位`, "success");
      }
    } catch (error) {
      toast(errorText(error), "error");
    }
  }

  return { suffixes, minLen, maxLen, saveSuffixes, saveLength };
}
