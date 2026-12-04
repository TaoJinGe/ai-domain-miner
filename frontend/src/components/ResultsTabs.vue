<script setup lang="ts">
import { computed } from "vue";
import type { Stats } from "../api";
import { formatCompact } from "../utils/format";
import { TABS, type TabKey } from "../types/ui";

const props = defineProps<{
  active: TabKey;
  stats: Stats | null;
  busy: boolean;
}>();
const emit = defineEmits<{
  change: [tab: TabKey];
  export: [];
}>();

const counts = computed<Record<TabKey, number>>(() => ({
  available: props.stats?.available ?? 0,
  unavailable: props.stats?.unavailable ?? 0,
  scanned: props.stats?.scanned ?? 0,
  pending: props.stats?.pending ?? 0,
  unscored: props.stats?.unscored ?? 0,
  high: props.stats?.high8 ?? 0,
  low: props.stats?.low8 ?? 0,
  failed: props.stats?.failed ?? 0,
  all: props.stats?.generated ?? 0,
}));
</script>

<template>
  <div class="results-tabs">
    <button
      v-for="tab in TABS"
      :key="tab.key"
      class="result-tab"
      :class="{ active: active === tab.key }"
      @click="emit('change', tab.key)"
    >
      {{ tab.label }}
      <span class="count">{{ formatCompact(counts[tab.key]) }}</span>
    </button>
    <div class="tabs-spacer"></div>
    <button class="icon-btn" title="导出当前筛选结果" :disabled="busy" @click="emit('export')">
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
        <path d="M12 3v12m0 0 4.5-4.5M12 15l-4.5-4.5" />
        <path d="M4 19h16" />
      </svg>
    </button>
  </div>
</template>
