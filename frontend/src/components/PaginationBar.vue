<script setup lang="ts">
import { computed } from "vue";
import BaseIcon from "./BaseIcon.vue";

const props = defineProps<{
  total: number;
  page: number;
  pageSize: number;
}>();
const emit = defineEmits<{
  "update:page": [page: number];
  "update:pageSize": [size: number];
}>();

const pageCount = computed(() => Math.max(1, Math.ceil(props.total / props.pageSize)));
const pages = computed(() => {
  const count = pageCount.value;
  const current = props.page;
  const result: number[] = [];
  let start = Math.max(1, current - 2);
  let end = Math.min(count, start + 4);
  start = Math.max(1, end - 4);
  for (let i = start; i <= end; i++) result.push(i);
  return result;
});

function go(page: number) {
  if (page < 1 || page > pageCount.value || page === props.page) return;
  emit("update:page", page);
}
</script>

<template>
  <div class="pagination-bar">
    <span>共 {{ total }} 条</span>
    <span>第 {{ page }} / {{ pageCount }} 页</span>
    <select
      class="select"
      style="width: 92px; min-height: 26px; padding: 2px 6px"
      :value="pageSize"
      @change="emit('update:pageSize', Number(($event.target as HTMLSelectElement).value))"
    >
      <option :value="50">50 条/页</option>
      <option :value="100">100 条/页</option>
      <option :value="200">200 条/页</option>
    </select>
    <div class="spacer"></div>
    <button class="page-btn" :disabled="page <= 1" title="上一页" @click="go(page - 1)">
      <BaseIcon name="chevron-left" :size="13" />
    </button>
    <button
      v-for="p in pages"
      :key="p"
      class="page-btn"
      :class="{ active: p === page }"
      @click="go(p)"
    >
      {{ p }}
    </button>
    <button class="page-btn" :disabled="page >= pageCount" title="下一页" @click="go(page + 1)">
      <BaseIcon name="chevron-right" :size="13" />
    </button>
  </div>
</template>
