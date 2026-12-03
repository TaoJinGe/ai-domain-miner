<script setup lang="ts">
import { ref } from "vue";
import { Service, type Snapshot } from "../api";
import BaseIcon from "./BaseIcon.vue";
import ClearTableButton from "./ClearTableButton.vue";
import LiveActivity from "./LiveActivity.vue";

const props = defineProps<{
  state: Snapshot | null;
  busy: boolean;
}>();
const emit = defineEmits<{
  toast: [message: string, kind: "success" | "error" | "warning" | "info"];
}>();
const working = ref(false);

function errorText(error: unknown): string {
  if (error instanceof Error) return error.message;
  if (typeof error === "string") return error;
  return "操作失败，请稍后重试";
}

async function scoreAllAvailable() {
  working.value = true;
  try {
    const count = await Service.RescoreAllAvailable();
    emit("toast", `已加入批量打分：${count} 个可注册且未评分的域名`, "success");
  } catch (error) {
    emit("toast", errorText(error), "error");
  } finally {
    working.value = false;
  }
}

async function requeryAll() {
  working.value = true;
  try {
    const count = await Service.RequeryAllDomains();
    emit("toast", `已加入重复检测：${count} 个域名`, "success");
  } catch (error) {
    emit("toast", errorText(error), "error");
  } finally {
    working.value = false;
  }
}
</script>

<template>
  <div class="table-toolbar">
    <button class="btn small" :disabled="busy || working" @click="scoreAllAvailable">
      <BaseIcon name="sparkles" :size="13" />一键批量打分
    </button>
    <button class="btn small" :disabled="busy || working" @click="requeryAll">
      <BaseIcon name="refresh" :size="13" />重复检测全部
    </button>
    <ClearTableButton :disabled="state?.status === 'running' || working" />
    <LiveActivity :state="state" :busy="busy || working" />
  </div>
</template>

<style scoped>
.table-toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  border-bottom: 1px solid var(--line);
  background: var(--surface);
}
</style>
