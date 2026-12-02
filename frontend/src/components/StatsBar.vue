<script setup lang="ts">
import { computed } from "vue";
import type { Snapshot, Stats } from "../api";
import { formatCompact, formatDuration, formatNumber } from "../utils/format";

const props = defineProps<{
  stats: Stats | null;
  state: Snapshot | null;
}>();

const items = computed(() => [
  { label: "累计生成", value: formatNumber(props.stats?.generated), title: "数据库中的全部域名数量" },
  { label: "已扫描", value: formatNumber(props.stats?.scanned), title: "已获得注册状态（含失败）" },
  { label: "待扫描", value: formatNumber(props.stats?.pending), title: "尚未查询注册状态" },
  { label: "不可注册", value: formatNumber(props.stats?.unavailable), title: "已注册或保留" },
  {
    label: "可以注册",
    value: formatNumber(props.stats?.available),
    title: "可注册及溢价可注册",
    highlight: true,
  },
  { label: "待评分", value: formatNumber(props.stats?.unscored), title: "可注册但尚未评分" },
  { label: "已评分", value: formatNumber(props.stats?.scored), title: "已完成 AI 评分" },
  { label: "9分以上", value: formatNumber(props.stats?.highScore), title: "AI 评分 ≥ 9.0" },
  { label: "Token 消耗", value: formatCompact(props.stats?.tokens), title: "累计 AI Token 消耗" },
  { label: "本次运行", value: formatDuration(props.state?.elapsedSeconds), title: "本次运行时间" },
]);
</script>

<template>
  <section class="stats-bar" aria-label="实时统计">
    <div
      v-for="item in items"
      :key="item.label"
      class="stat-cell"
      :class="{ highlight: item.highlight }"
      :title="item.title"
    >
      <div class="stat-value">{{ item.value }}</div>
      <div class="stat-label">{{ item.label }}</div>
    </div>
  </section>
</template>
