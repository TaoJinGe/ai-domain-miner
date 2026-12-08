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
  for (let i = 0; i < 180; i++) {
    const state = await Service.GetMinerState();
    if (state.phase !== "scoring") return;
    await sleep(1000);
  }
}

async function scoreAllAvailable() {
  if (working.value) return;
  working.value = true;
  batchLoop.value = true;
  let lastScored = (await Service.GetStats()).scored;
  let stale = 0;
  let batches = 0;
  try {
    while (batchLoop.value) {
      let count = 0;
      try {
        count = await Service.RescoreAllAvailable();
      } catch (error) {
        const message = errorText(error);
        if (message.includes("没有未评分") || message.includes("没有待评分")) break;
        throw error;
      }
      if (count === 0) break;
      batches++;
      emit("toast", `第 ${batches} 批：正在给 ${count} 个未评分域名打分…`, "info");
      await waitForScoring();
      if (!batchLoop.value) break;
      const stats = await Service.GetStats();
      if (stats.scored <= lastScored) {
        stale++;
        if (stale >= 2) {
          emit("toast", "连续两批没有新增评分，已停止以避免重复消耗 Token", "warning");
          break;
        }
      } else {
        stale = 0;
      }
      lastScored = stats.scored;
    }
    if (batchLoop.value) emit("toast", "全部未评分域名已处理完成", "success");
  } catch (error) {
    emit("toast", errorText(error), "error");
  } finally {
    batchLoop.value = false;
    working.value = false;
  }
}

async function rescoreZeros() {
  working.value = true;
  try {
    const count = await Service.RescoreZeroScores();
    emit("toast", `已提交 ${count} 个 0 分域名重新评分`, "success");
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

async function startScanAbove() {
  working.value = true;
  try {
    const value = Math.max(0, Math.min(10, Number(props.qualityScore) || 0));
    await Service.StartScanningAbove(value);
    emit("toast", `开始检测分数 ≥ ${value.toFixed(1)} 的待测域名`, "success");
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
  if (props.pageIds.length === 0) {
    emit("toast", "当前页没有可检测的域名", "warning");
    return;
  }
  working.value = true;
  try {
    await Service.RequeryDomains(props.pageIds);
    emit("toast", `已提交当前页 ${props.pageIds.length} 个域名检测`, "success");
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
    emit("toast", "已停止批量打分", "success");
  } catch (error) {
    emit("toast", errorText(error), "error");
  }
}
</script>

<template>
  <div class="table-toolbar">
    <button class="btn small" :disabled="busy || working" title="给所有未评分域名打分，直到全部完成并分类" @click="scoreAllAvailable">
      <BaseIcon name="sparkles" :size="13" />域名AI打分
    </button>
    <button class="btn ghost small" :disabled="busy || working" title="把已存为 0 分的历史域名重新提交评分" @click="rescoreZeros">
      重评0分
    </button>
    <button class="btn danger small" :disabled="!working && state?.phase !== 'scoring'" @click="stopScoring">
      <BaseIcon name="stop" :size="11" />停止打分
    </button>
    <button class="btn small" :disabled="busy || working || pageIds.length === 0" title="只检测当前页域名" @click="detectPage">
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
    <button class="btn small" :disabled="busy || working" @click="startScanAbove">
      <BaseIcon name="play" :size="12" />按分数检测
    </button>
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
