<script setup lang="ts">
import { formatCompact } from "../utils/format";
import { TABS, type TabKey } from "../types/ui";

interface TabCounts {
  query: number;
  available: number;
  unavailable: number;
  unscored: number;
  low: number;
}

const props = defineProps<{
  active: TabKey;
  counts: TabCounts | null;
  busy: boolean;
}>();
const emit = defineEmits<{
  change: [tab: TabKey];
  export: [];
}>();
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
      <span class="count">{{ formatCompact(props.counts?.[tab.key] ?? 0) }}</span>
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
