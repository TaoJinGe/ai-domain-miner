<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import type { Snapshot } from "../api";

const props = defineProps<{
  state: Snapshot | null;
  busy: boolean;
}>();

const now = ref(Date.now());
const activeStart = ref(0);
let timer: ReturnType<typeof setInterval> | undefined;

const active = computed(() => {
  if (props.busy) return true;
  const phase = props.state?.phase ?? "";
  return (
    props.state?.status === "running" ||
    ["generating", "querying", "scoring"].includes(phase)
  );
});

const elapsed = computed(() => {
  if (!active.value || !activeStart.value) return 0;
  return Math.max(0, Math.floor((now.value - activeStart.value) / 1000));
});

const text = computed(() => {
  return (
    props.state?.reasoning?.trim() ||
    props.state?.lastMessage?.trim() ||
    "AI 正在思考，请稍候…"
  );
});

watch(
  active,
  (value) => {
    if (value) activeStart.value = Date.now();
  },
  { immediate: true },
);

onMounted(() => {
  timer = setInterval(() => {
    now.value = Date.now();
  }, 500);
});
onBeforeUnmount(() => {
  if (timer) clearInterval(timer);
});
</script>

<template>
  <div class="live-activity" :class="{ idle: !active }" title="AI 思考与进度">
    <span class="live-dot"></span>
    <span class="live-label">{{ active ? "AI 思考" : "AI 思考区" }}</span>
    <span class="live-text">{{ active ? text : "等待任务…" }}</span>
    <span v-if="active" class="live-time">{{ elapsed }}s</span>
  </div>
</template>

<style scoped>
.live-activity {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  width: min(48%, 620px);
  height: 50px;
  margin-left: auto;
  padding: 5px 8px;
  border: 1px solid var(--line);
  border-radius: 6px;
  background: var(--surface-alt, var(--surface));
  overflow: hidden;
}
.live-activity.idle {
  opacity: 0.55;
}
.live-activity.idle .live-dot {
  animation: none;
}
.live-dot {
  width: 7px;
  height: 7px;
  margin-top: 4px;
  flex: 0 0 auto;
  border-radius: 50%;
  background: var(--green);
  animation: live-pulse 1s ease-in-out infinite;
}
.live-label {
  flex: 0 0 auto;
  color: var(--muted);
  font-size: 11px;
  line-height: 16px;
}
.live-text {
  flex: 1;
  min-width: 0;
  max-height: 48px;
  color: var(--text);
  font-size: 12px;
  line-height: 16px;
  white-space: pre-wrap;
  overflow: hidden;
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
}
.live-time {
  flex: 0 0 auto;
  color: var(--muted);
  font-size: 11px;
  line-height: 16px;
  font-variant-numeric: tabular-nums;
}
@keyframes live-pulse {
  0%, 100% { opacity: 0.35; transform: scale(0.8); }
  50% { opacity: 1; transform: scale(1.2); }
}
</style>
