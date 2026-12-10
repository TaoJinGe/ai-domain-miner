<script setup lang="ts">
import { ref } from "vue";
import { Service, type Snapshot } from "../api";
import type { TableQuery } from "../types/ui";
import BaseIcon from "./BaseIcon.vue";
import ClearTableButton from "./ClearTableButton.vue";
import LiveActivity from "./LiveActivity.vue";

const props = defineProps<{
  state: Snapshot | null;
  busy: boolean;
  pageIds: number[];
  qualityScore: number;
  query: TableQuery;
}>();
const emit = defineEmits<{
  toast: [message: string, kind: "success" | "error" | "warning" | "info"];
  qualityChange: [value: number];
}>();
const working = ref(false);
const batchLoop = ref(false);

function errorText(error: unknown): string {
  if (error instanceof Error) return error.message;
  if (typeof error === "string") return error;
  return "操作失败，请稍后重试";
}

function sleep(ms: number) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

async function waitForScoring() {
  for (let i = 0; i < 600; i++) {
    const state = await Service.GetMinerState();
    if (state.phase !== "scoring") return;
    await sleep(1000);
  }
}

async function scoreCategory() {
  if (working.value) return;
  working.value = true;
  batchLoop.value = true;
  let done = 0;
  try {
    const ids = (await Service.ScoreCategoryIDs(props.query.tab, props.qualityScore)) ?? [];
    if (ids.length === 0) {
      emit("toast", "当前分类没有需要打分的域名", "warning");
      return;
    }
    for (let i = 0; i < ids.length; i += 100) {
      if (!batchLoop.value) break;
      const chunk = ids.slice(i, i + 100);
      await Service.RescoreDomains(chunk);
      await waitForScoring();
      done += chunk.length;
      emit("toast", `当前分类打分进度：${done}/${ids.length}`, "info");
    }
    if (batchLoop.value) emit("toast", `当前分类 ${done} 个域名打分完成，已自动分类`, "success");
  } catch (error) {
    emit("toast", errorText(error), "error");
  } finally {
    batchLoop.value = false;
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

function adjustQuality(delta: number) {
  setQuality(props.qualityScore + delta);
}

function setQuality(value: number) {
  const next = Math.max(5, Math.min(10, Math.round((Number(value) || 0) * 10) / 10));
  localStorage.setItem("qualityScore", String(next));
  emit("qualityChange", next);
  // Keep the backend threshold in sync so mining only pays for high scores.
  Service.SetQualityScore(next).catch(() => undefined);
}

async function detectPage() {
  working.value = true;
  try {
    const count = await Service.StartScanningCategory({
      ...props.query,
      minLen: props.query.minLen ?? 0,
      maxLen: props.query.maxLen ?? 0,
    });
    emit("toast", `已开始检测当前分类全部 ${count} 个域名，完成后自动停止`, "success");
  } catch (error) {
    emit("toast", errorText(error), "error");
  } finally {
    working.value = false;
  }
}

async function exportAll() {
  working.value = true;
  try {
    const result = await Service.ExportDomains({
      query: {
        ...props.query,
        tab: "all" as any,
        search: "",
        status: "all",
        minScore: null,
        maxScore: null,
        minLen: 0,
        maxLen: 0,
        page: 1,
        pageSize: 1000000,
      },
      ids: null,
      prefixOnly: false,
    });
    if (!result.cancelled) emit("toast", `已导出全部 ${result.count} 个域名到 ${result.path}`, "success");
  } catch (error) {
    emit("toast", errorText(error), "error");
  } finally {
    working.value = false;
  }
}

async function exportPage() {
  working.value = true;
  try {
    const result = await Service.ExportDomains({
      query: { ...props.query, minLen: props.query.minLen ?? 0, maxLen: props.query.maxLen ?? 0 },
      ids: props.pageIds,
      prefixOnly: false,
    });
    if (!result.cancelled) emit("toast", `已导出本页 ${result.count} 个域名到 ${result.path}`, "success");
  } catch (error) {
    emit("toast", errorText(error), "error");
  } finally {
    working.value = false;
  }
}

async function stopScoring() {
  batchLoop.value = false;
  try {
    if (props.state?.phase === "scoring") {
      await Service.StopScoring();
    }
    emit("toast", "已停止打分", "success");
  } catch (error) {
    emit("toast", errorText(error), "error");
  }
}
</script>

<template>
  <div class="table-toolbar">
    <button class="btn small" :disabled="busy || working" title="给当前分类的全部域名打分，完成后自动分类并停止" @click="scoreCategory">
      <BaseIcon name="sparkles" :size="13" />域名AI打分
    </button>
    <button class="btn danger small" :disabled="!working && state?.phase !== 'scoring'" @click="stopScoring">
      <BaseIcon name="stop" :size="11" />停止打分
    </button>
    <button class="btn small" :disabled="busy || working" title="检测当前分类的全部域名，完成后自动停止" @click="detectPage">
      <BaseIcon name="play" :size="12" />域名注册检测
    </button>
    <button class="btn small" :disabled="busy || working" @click="requeryAll">
      <BaseIcon name="refresh" :size="13" />重复检测全部
    </button>
    <span class="score-filter">
      质量分界
      <button class="step-btn" title="降低 0.5 分" @click="adjustQuality(-0.5)">−</button>
      <input
        :value="qualityScore"
        type="number"
        min="0"
        max="10"
        step="0.1"
        @change="setQuality(Number(($event.target as HTMLInputElement).value))"
      />
      <button class="step-btn" title="提高 0.5 分" @click="adjustQuality(0.5)">＋</button>
    </span>
    <button class="btn small" :disabled="busy || working" @click="exportAll">
      <BaseIcon name="download" :size="13" />导出全部
    </button>
    <button class="btn small" :disabled="busy || working || pageIds.length === 0" @click="exportPage">
      <BaseIcon name="download" :size="12" />导出本页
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
.score-filter {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--muted);
  font-size: 12px;
  white-space: nowrap;
}
.score-filter input {
  width: 52px;
  padding: 4px 5px;
  border: 1px solid var(--line);
  border-radius: 5px;
  background: var(--surface);
  color: var(--text);
  font-size: 12px;
}
.step-btn {
  width: 22px;
  height: 24px;
  border: 1px solid var(--line);
  border-radius: 4px;
  background: var(--surface);
  color: var(--text);
  font-size: 13px;
  line-height: 1;
  cursor: pointer;
}
</style>
