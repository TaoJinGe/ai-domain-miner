<script setup lang="ts">
// 首页后缀选择器：勾选哪些后缀就只生成哪些，选项优先于提示词里写的后缀。
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import BaseIcon from "./BaseIcon.vue";

const props = defineProps<{ modelValue: string[] }>();
const emit = defineEmits<{ "update:modelValue": [value: string[]] }>();

const OPTIONS = [
  ".com", ".net", ".org", ".io", ".ai", ".co", ".us", ".cc",
  ".cn", ".top", ".xyz", ".shop", ".app", ".dev", ".info", ".vip",
  ".biz", ".me", ".tv", ".online", ".store", ".club",
];

const open = ref(false);
const wrap = ref<HTMLElement | null>(null);

const selected = computed(() => props.modelValue ?? []);
const summary = computed(() => (selected.value.length ? selected.value.join(" ") : "未选择"));

function has(suffix: string) {
  return selected.value.includes(suffix);
}

function toggle(suffix: string) {
  const next = has(suffix)
    ? selected.value.filter((item) => item !== suffix)
    : [...selected.value, suffix];
  if (next.length === 0) return;
  emit("update:modelValue", next);
}

function clearAll() {
  emit("update:modelValue", [".com"]);
}

function onDocClick(event: MouseEvent) {
  if (!open.value || !wrap.value) return;
  if (!wrap.value.contains(event.target as Node)) open.value = false;
}

onMounted(() => document.addEventListener("mousedown", onDocClick));
onBeforeUnmount(() => document.removeEventListener("mousedown", onDocClick));
</script>

<template>
  <div ref="wrap" class="suffix-picker">
    <button
      type="button"
      class="suffix-btn"
      :title="'选择要生成的后缀，当前：' + summary"
      @click="open = !open"
    >
      <BaseIcon name="filter" :size="11" />
      后缀 {{ summary }}
      <span class="caret" :class="{ open }">▾</span>
    </button>
    <div v-if="open" class="suffix-pop">
      <div class="pop-head">
        <span>只生成这些后缀</span>
        <button type="button" class="reset" @click="clearAll">重置为 .com</button>
      </div>
      <div class="pop-grid">
        <label v-for="item in OPTIONS" :key="item" class="opt" :class="{ active: has(item) }">
          <input type="checkbox" :checked="has(item)" @change="toggle(item)" />
          <span>{{ item }}</span>
        </label>
      </div>
      <p class="pop-tip">勾选项优先于提示词里的后缀；一个都不勾会保持上一次有效选择。</p>
    </div>
  </div>
</template>

<style scoped>
.suffix-picker {
  position: relative;
}
.suffix-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 22px;
  padding: 0 8px;
  border: 1px solid var(--line);
  border-radius: 6px;
  background: var(--surface);
  color: var(--muted);
  font-size: 12px;
  white-space: nowrap;
}
.suffix-btn:hover {
  border-color: var(--accent);
  color: var(--accent);
}
.caret {
  font-size: 9px;
  transition: transform 0.15s;
}
.caret.open {
  transform: rotate(180deg);
}
.suffix-pop {
  position: absolute;
  z-index: 30;
  top: 26px;
  left: 0;
  width: 268px;
  padding: 8px;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: var(--surface);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.14);
}
.pop-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12px;
  color: var(--muted);
  margin-bottom: 6px;
}
.reset {
  color: var(--accent);
  font-size: 11px;
}
.pop-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 2px 6px;
}
.opt {
  display: flex;
  align-items: center;
  gap: 3px;
  font-size: 12px;
  padding: 2px 3px;
  border-radius: 4px;
  cursor: pointer;
}
.opt.active {
  color: var(--accent);
}
.opt:hover {
  background: var(--surface-2, rgba(127, 127, 127, 0.1));
}
.pop-tip {
  margin-top: 6px;
  font-size: 11px;
  color: var(--muted);
  line-height: 1.4;
}
</style>
