<script setup lang="ts">
import { onBeforeUnmount, ref } from "vue";
import { Service } from "../api";
import BaseIcon from "./BaseIcon.vue";

const props = defineProps<{ disabled: boolean }>();
const armed = ref(false);
const busy = ref(false);
const done = ref(false);
let timer: ReturnType<typeof setTimeout> | undefined;

function reset() {
  armed.value = false;
  if (timer) clearTimeout(timer);
}

async function click() {
  if (props.disabled || busy.value) return;
  if (!armed.value) {
    armed.value = true;
    timer = setTimeout(reset, 3000);
    return;
  }
  reset();
  busy.value = true;
  try {
    await Service.ClearData("all");
    done.value = true;
    setTimeout(() => (done.value = false), 2500);
  } catch {
    // The table stays untouched; the backend error is surfaced by the caller's
    // regular event refresh/toast path.
  } finally {
    busy.value = false;
  }
}

onBeforeUnmount(reset);
</script>

<template>
  <button
    class="btn small"
    :class="{ danger: armed }"
    :disabled="disabled || busy"
    :title="armed ? '再次点击确认清空全部域名' : '清空全部域名历史'"
    @click="click"
  >
    <BaseIcon name="trash" :size="12" />
    {{ done ? "已清空" : armed ? "确认清空？" : "清空表格" }}
  </button>
</template>
