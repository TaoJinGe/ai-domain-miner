<script setup lang="ts">
import { computed } from "vue";
import BaseIcon from "./BaseIcon.vue";
import type { Snapshot } from "../api";

const props = defineProps<{
  modelValue: string;
  state: Snapshot | null;
  autosave: "idle" | "saving" | "saved" | "error";
}>();
const emit = defineEmits<{
  "update:modelValue": [value: string];
  start: [];
  pause: [];
  resume: [];
  stop: [];
}>();

const status = computed(() => props.state?.status ?? "idle");
const running = computed(() => status.value === "running");
const paused = computed(() => ["paused", "sleeping", "error"].includes(status.value));
const canStop = computed(() => ["running", "paused", "sleeping"].includes(status.value));

const statusText = computed(() => {
  if (!props.state) return "正在初始化";
  if (status.value === "running") {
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
        placeholder="例如：我要开发一个全球金融资讯聚合门户，域名必须是 .com，最多 10 个英文字母，不允许数字和连字符，全球用户容易理解，具有金融行业辨识度，适合长期品牌运营。"
        @input="emit('update:modelValue', ($event.target as HTMLTextAreaElement).value)"
        @keydown.ctrl.enter.prevent="running ? emit('pause') : paused ? emit('resume') : emit('start')"
      ></textarea>
    </div>
    <div class="prompt-actions">
      <button class="btn primary" :disabled="running || !modelValue.trim()" @click="emit('start')">
        <BaseIcon name="play" :size="14" />开始挖掘
      </button>
      <button class="btn" :disabled="!running" @click="emit('pause')">
        <BaseIcon name="pause" :size="13" />暂停挖掘
      </button>
      <button class="btn" :disabled="!paused" @click="emit('resume')">
        <BaseIcon name="play" :size="14" />继续挖掘
      </button>
      <button class="btn danger" :disabled="!canStop" @click="emit('stop')">
        <BaseIcon name="stop" :size="11" />停止挖掘
      </button>
    </div>
  </section>
</template>
