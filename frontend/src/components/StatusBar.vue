<script setup lang="ts">
import { computed } from "vue";
import type { Bootstrap, Snapshot, Stats } from "../api";
import { formatNumber } from "../utils/format";

const props = defineProps<{
  bootstrap: Bootstrap | null;
  state: Snapshot | null;
  stats: Stats | null;
}>();

const statusLabel = computed(() => {
  switch (props.state?.status) {
    case "running":
      return "正在挖掘";
    case "paused":
      return "已暂停";
    case "sleeping":
      return "托盘休眠";
    case "stopped":
      return "已停止";
    case "error":
      return "运行异常";
    default:
      return "空闲";
  }
});

const statusClass = computed(() => {
  switch (props.state?.status) {
    case "running":
      return "status-running";
    case "paused":
    case "sleeping":
      return "status-paused";
    case "error":
      return "status-error";
    default:
      return "status-idle";
  }
});

const provider = computed(() => props.bootstrap?.providerLabel ?? "未配置");
const qps = computed(() => props.state?.qps ?? props.bootstrap?.settings.aliyun.qps ?? 0);
</script>

<template>
  <footer class="statusbar">
    <img src="/logo.svg" alt="" />
    <span class="status-item">
      <span class="dot" :class="statusClass"></span>
      <span :class="statusClass">{{ statusLabel }}</span>
    </span>
    <span class="status-item" :title="bootstrap?.aiKeyConfigured ? 'AI API Key 已保存' : '尚未配置 AI API Key'">
      <span class="dot" :style="{ color: bootstrap?.aiKeyConfigured ? 'var(--green)' : 'var(--red)' }"></span>
      AI {{ bootstrap?.aiKeyConfigured ? "已配置" : "未配置" }}
    </span>
    <span class="status-item" :title="provider">
      <span
        class="dot"
        :style="{
          color: bootstrap?.mockMode ? 'var(--amber)' : bootstrap?.aliyunSecretConfigured ? 'var(--green)' : 'var(--red)',
        }"
      ></span>
      {{ provider }}
    </span>
    <span class="status-item">查询速度 <span class="value">{{ qps.toFixed(0) }}/秒</span></span>
    <div class="spacer"></div>
    <span class="status-item">数据库 <span class="value">{{ formatNumber(stats?.records) }}</span> 条</span>
    <span class="status-item mono">v{{ bootstrap?.version ?? "0.1.0" }}</span>
  </footer>
</template>
