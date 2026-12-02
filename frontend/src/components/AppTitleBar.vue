<script setup lang="ts">
import BaseIcon from "./BaseIcon.vue";

defineProps<{
  platform: string;
}>();
const emit = defineEmits<{
  settings: [];
  minimise: [];
  maximise: [];
  close: [];
}>();
</script>

<template>
  <header class="titlebar" :class="{ mac: platform === 'darwin' }">
    <img class="brand-logo" src="/logo.svg" alt="AI 域名挖掘器" />
    <span class="brand-name">AI 域名挖掘器</span>
    <span class="brand-sub">Domain Miner</span>
    <div class="titlebar-spacer"></div>
    <button class="icon-btn action" title="设置" aria-label="设置" @click="emit('settings')">
      <BaseIcon name="settings" :size="17" />
    </button>
    <div v-if="platform !== 'darwin'" class="window-controls">
      <button class="win-control" title="最小化" aria-label="最小化" @click="emit('minimise')">
        <BaseIcon name="minimise" :size="15" />
      </button>
      <button class="win-control" title="最大化 / 还原" aria-label="最大化或还原" @click="emit('maximise')">
        <BaseIcon name="maximise" :size="13" />
      </button>
      <button class="win-control close" title="关闭" aria-label="关闭" @click="emit('close')">
        <BaseIcon name="close" :size="15" />
      </button>
    </div>
  </header>
</template>
