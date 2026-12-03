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

const message = computed(() => {
  return props.state?.lastMessage?.trim() || "AI 正在思考，请稍候…";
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
  <div v-if="active" class="live-activity">
    <span class="live-dot"></span>
    <span class="live-text">{{ message }}</span>
    <span class="live-time">{{ elapsed }}s</span>
  </div>
</template>

<style scoped>
.live-activity {
  display: flex;
  align-items: center;
  gap: 7px;
  min-width: 260px;
  max-width: 46%;
  margin-left: auto;
  padding: 5px 9px;
  border: 1px solid var(--line);
  border-radius: 6px;
  background: var(--surface-alt, var(--surface));
  overflow: hidden;
}
.live-dot {
  width: 7px;
  height: 7px;
  flex: 0 0 auto;
  border-radius: 50%;
  background: var(--green);
  animation: live-pulse 1s ease-in-out infinite;
}
.live-text {
  flex: 1;
  min-width: 0;
  color: var(--text);
  font-size: 12px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.live-time {
  flex: 0 0 auto;
  color: var(--muted);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}
@keyframes live-pulse {
  0%, 100% { opacity: 0.35; transform: scale(0.8); }
  50% { opacity: 1; transform: scale(1.2); }
}
</style>
