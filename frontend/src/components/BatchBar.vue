<script setup lang="ts">
import BaseIcon from "./BaseIcon.vue";

defineProps<{
  count: number;
  busy: boolean;
}>();
const emit = defineEmits<{
  copyFull: [];
  copyPrefix: [];
  exportSelected: [];
  requery: [];
  rescore: [];
  clear: [];
}>();
</script>

<template>
  <div class="batch-bar">
    <span>已选择 <strong>{{ count }}</strong> 个域名</span>
    <button class="btn small" :disabled="busy" @click="emit('copyFull')">
      <BaseIcon name="copy" :size="13" />复制完整域名
    </button>
    <button class="btn small" :disabled="busy" @click="emit('copyPrefix')">
      <BaseIcon name="copy" :size="13" />复制前缀
    </button>
    <button class="btn small" :disabled="busy" @click="emit('exportSelected')">
      <BaseIcon name="download" :size="13" />导出选中
    </button>
    <button class="btn small" :disabled="busy" @click="emit('requery')">
      <BaseIcon name="refresh" :size="13" />重复检测选中
    </button>
    <button class="btn small" :disabled="busy" @click="emit('rescore')">
      <BaseIcon name="sparkles" :size="13" />重新评分
    </button>
    <button class="btn ghost small" @click="emit('clear')">取消选择</button>
  </div>
</template>
