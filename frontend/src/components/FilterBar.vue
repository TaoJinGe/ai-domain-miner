<script setup lang="ts">
import { STATUS_OPTIONS, type TableQuery } from "../types/ui";
import BaseIcon from "./BaseIcon.vue";

const props = defineProps<{
  query: TableQuery;
}>();
const emit = defineEmits<{
  update: [patch: Partial<TableQuery>];
  reset: [];
}>();

function numeric(value: string): number | null {
  if (value.trim() === "") return null;
  const n = Number(value);
  return Number.isFinite(n) ? n : null;
}
</script>

<template>
  <div class="filter-bar">
    <div class="search-box">
      <span class="search-icon"><BaseIcon name="search" :size="14" /></span>
      <input
        class="input"
        type="search"
        placeholder="搜索域名…"
        :value="query.search"
        @input="emit('update', { search: ($event.target as HTMLInputElement).value })"
      />
    </div>
    <div class="filter-sep"></div>
    <span class="filter-label">评分</span>
    <input
      class="input tiny-input"
      type="number"
      min="0"
      max="10"
      step="0.1"
      placeholder="最低"
      :value="query.minScore ?? ''"
      @input="emit('update', { minScore: numeric(($event.target as HTMLInputElement).value) })"
    />
    <span class="filter-label">—</span>
    <input
      class="input tiny-input"
      type="number"
      min="0"
      max="10"
      step="0.1"
      placeholder="最高"
      :value="query.maxScore ?? ''"
      @input="emit('update', { maxScore: numeric(($event.target as HTMLInputElement).value) })"
    />
    <div class="filter-sep"></div>
    <span class="filter-label">长度</span>
    <input
      class="input tiny-input"
      type="number"
      min="1"
      max="63"
      placeholder="最短"
      :value="query.minLen ?? ''"
      @input="emit('update', { minLen: numeric(($event.target as HTMLInputElement).value) })"
    />
    <span class="filter-label">—</span>
    <input
      class="input tiny-input"
      type="number"
      min="1"
      max="63"
      placeholder="最长"
      :value="query.maxLen ?? ''"
      @input="emit('update', { maxLen: numeric(($event.target as HTMLInputElement).value) })"
    />
    <div class="filter-sep"></div>
    <select
      class="select"
      style="width: 116px"
      :value="query.status"
      @change="emit('update', { status: ($event.target as HTMLSelectElement).value })"
    >
      <option v-for="option in STATUS_OPTIONS" :key="option.value" :value="option.value">
        {{ option.label }}
      </option>
    </select>
    <button class="btn ghost small" @click="emit('reset')">清除筛选</button>
  </div>
</template>
