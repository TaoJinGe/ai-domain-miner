<script setup lang="ts">
import { computed } from "vue";
import BaseIcon from "./BaseIcon.vue";
import SuffixPicker from "./SuffixPicker.vue";
import type { Snapshot } from "../api";

const props = defineProps<{
  modelValue: string;
  suffixes: string[];
  state: Snapshot | null;
  autosave: "idle" | "saving" | "saved" | "error";
}>();
const emit = defineEmits<{
  "update:modelValue": [value: string];
  "update:suffixes": [value: string[]];
  start: [];
  "start-generating": [];
  "start-scanning": [];
  stop: [];
}>();

const status = computed(() => props.state?.status ?? "idle");
const mode = computed(() => props.state?.mode ?? "");
const running = computed(() => status.value === "running");
const paused = computed(() => ["paused", "sleeping", "error"].includes(status.value));
const miningRunning = computed(() => running.value && mode.value === "mining");
const generatingRunning = computed(() => running.value && mode.value === "generate");
const scanningRunning = computed(() => running.value && mode.value === "scan");

const statusText = computed(() => {
  if (!props.state) return "正在初始化";
  if (status.value === "running") {
    if (mode.value === "generate") return "正在持续生成域名";
    if (mode.value === "scan") return "正在检测注册状态";
    switch (props.state.phase) {
      case "generating":
        return "正在生成域名";
      case "querying":
        return "正在查询注册状态";
      case "scoring":
        return "正在 AI 评分";
      case "waiting":
        return "等待进入下一轮";
      default:
        return "正在运行";
    }
  }
  if (status.value === "paused") return "已暂停";
  if (status.value === "sleeping") return "托盘休眠（已暂停）";
  if (status.value === "stopped") return "已停止";
  if (status.value === "error") return "运行异常，已暂停";
  return "空闲";
});

const statusClass = computed(() => {
  if (running.value) return "running";
  if (paused.value) return "paused";
  return "idle";
});

const autosaveText = computed(() => {
  if (props.autosave === "saving") return "保存中…";
  if (props.autosave === "saved") return "已自动保存";
  if (props.autosave === "error") return "保存失败";
  return "";
});
</script>

<template>
  <section class="prompt-panel">
    <div class="prompt-main">
      <div class="prompt-head">
        <span class="label">挖掘要求</span>
        <SuffixPicker
          :model-value="props.suffixes"
          @update:model-value="emit('update:suffixes', $event)"
        />
        <span class="autosave" :class="autosave">{{ autosaveText }}</span>
        <span class="prompt-status">
          <span
            class="dot"
            :class="statusClass"
            :style="{
              color:
                statusClass === 'running'
                  ? 'var(--green)'
                  : statusClass === 'paused'
                    ? 'var(--amber)'
                    : 'var(--muted)',
            }"
          ></span>
          <span class="phase-text">{{ statusText }}</span>
          <span v-if="state?.provider === 'mock'" class="badge amber">模拟查询</span>
        </span>
      </div>
      <textarea
        class="prompt-textarea"
        :value="modelValue"
        spellcheck="false"
        placeholder="在这里填写挖掘要求：业务方向、目标用户、品牌风格、域名后缀、长度或字符限制都可以。默认由 AI 分析理解，也可以直接写提示词、关键词或一句描述，越具体越好。"
        @input="emit('update:modelValue', ($event.target as HTMLTextAreaElement).value)"
        @keydown.ctrl.enter.prevent="emit('start')"
      ></textarea>
    </div>
    <div class="prompt-actions mining-actions">
      <button class="btn primary compact" :disabled="running || !modelValue.trim()" @click="emit('start')">
        <BaseIcon name="play" :size="13" />开始挖掘
      </button>
      <button class="btn danger compact" :disabled="!miningRunning" @click="emit('stop')">
        <BaseIcon name="stop" :size="11" />关闭挖掘
      </button>
      <button class="btn primary compact" :disabled="running || !modelValue.trim()" @click="emit('start-generating')">
        <BaseIcon name="play" :size="13" />开始生成
      </button>
      <button class="btn danger compact" :disabled="!generatingRunning" @click="emit('stop')">
        <BaseIcon name="stop" :size="11" />关闭生成
      </button>
      <button class="btn primary compact" :disabled="running" title="检测所有待扫描域名" @click="emit('start-scanning')">
        <BaseIcon name="play" :size="13" />检测全部
      </button>
      <button class="btn danger compact" :disabled="!scanningRunning" @click="emit('stop')">
        <BaseIcon name="stop" :size="11" />关闭检测
      </button>
    </div>
  </section>
</template>

<style scoped>
.mining-actions {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 6px;
  width: 214px;
}
.compact {
  padding: 7px 8px;
  font-size: 12px;
  white-space: nowrap;
}
</style>
