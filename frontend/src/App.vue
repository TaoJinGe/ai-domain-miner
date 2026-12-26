<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { Events } from "@wailsio/runtime";
import {
  MinerUpdate,
  Service,
  ToastEvent,
  type Bootstrap,
  type MinerEvent,
  type Snapshot,
  type Stats,
  type ToastPayload,
} from "./api";
import type { ToastItem } from "./types/ui";
import AppTitleBar from "./components/AppTitleBar.vue";
import PromptPanel from "./components/PromptPanel.vue";
import ResultsPanel from "./components/ResultsPanel.vue";
import SettingsDialog from "./components/SettingsDialog.vue";
import StatusBar from "./components/StatusBar.vue";
import ToastHost from "./components/ToastHost.vue";
import BaseIcon from "./components/BaseIcon.vue";

const bootstrap = ref<Bootstrap | null>(null);
const state = ref<Snapshot | null>(null);
const stats = ref<Stats | null>(null);
const prompt = ref("");
const settingsOpen = ref(false);
const fatalError = ref("");
const autosave = ref<"idle" | "saving" | "saved" | "error">("idle");
const toasts = ref<ToastItem[]>([]);
const statsKey = ref(new Date().toISOString());
let promptReady = false;
let saveTimer: ReturnType<typeof setTimeout> | undefined;
let idleTimer: ReturnType<typeof setTimeout> | undefined;
let toastID = 0;
let lastErrorShown = "";
let offMiner: (() => void) | undefined;
let offToast: (() => void) | undefined;

const media = window.matchMedia("(prefers-color-scheme: dark)");
const themeMode = computed(() => bootstrap.value?.settings.theme ?? "system");

function applyTheme() {
  const mode = themeMode.value;
  const resolved = mode === "system" ? (media.matches ? "dark" : "light") : mode;
  document.documentElement.dataset.theme = resolved;
}

function onSystemTheme() {
  if (themeMode.value === "system") applyTheme();
}

async function loadBootstrap(applyPrompt = false) {
  try {
    const data = await Service.GetBootstrap();
    bootstrap.value = data;
    const quality = data.settings.ai?.qualityScore;
    if (typeof quality === "number" && quality > 0) {
      window.localStorage.setItem("qualityScore", String(quality));
    }
    state.value = data.state;
    stats.value = data.stats;
    statsKey.value = new Date().toISOString();
    if (applyPrompt || !promptReady) {
      prompt.value = data.settings.lastPrompt ?? "";
      promptReady = true;
    }
    fatalError.value = "";
  } catch (error) {
    fatalError.value = errorText(error);
  }
}

async function syncState() {
  try {
    state.value = await Service.GetMinerState();
  } catch {
    // ignored: the event stream will update again
  }
}

async function refreshAfterDataChange() {
  await loadBootstrap(false);
  statsKey.value = new Date().toISOString();
}

watch(themeMode, applyTheme, { immediate: true });

watch(prompt, (value) => {
  if (!promptReady) return;
  autosave.value = "saving";
  if (saveTimer) clearTimeout(saveTimer);
  if (idleTimer) clearTimeout(idleTimer);
  saveTimer = setTimeout(async () => {
    try {
      await Service.SavePrompt(value);
      autosave.value = "saved";
      idleTimer = setTimeout(() => (autosave.value = "idle"), 1600);
    } catch {
      autosave.value = "error";
    }
  }, 550);
});

onMounted(async () => {
  media.addEventListener("change", onSystemTheme);
  offMiner = Events.On(MinerUpdate, (event) => {
    const payload = event.data as MinerEvent;
    state.value = payload.state;
    stats.value = payload.stats;
    statsKey.value = payload.statsAt;
    inspectState(payload.state);
  });
  offToast = Events.On(ToastEvent, (event) => {
    const payload = event.data as ToastPayload;
    pushToast(payload.message, normalizeKind(payload.kind));
  });
  await loadBootstrap(true);
  inspectState(state.value);
});

onBeforeUnmount(() => {
  media.removeEventListener("change", onSystemTheme);
  offMiner?.();
  offToast?.();
  if (saveTimer) clearTimeout(saveTimer);
  if (idleTimer) clearTimeout(idleTimer);
});

function inspectState(snapshot: Snapshot | null) {
  if (!snapshot) return;
  const error = snapshot.lastError;
  if (error && error !== lastErrorShown && ["paused", "error"].includes(snapshot.status)) {
    lastErrorShown = error;
    pushToast(error, "error");
  }
}

function normalizeKind(kind: string): ToastItem["kind"] {
  return ["success", "error", "warning", "info"].includes(kind)
    ? (kind as ToastItem["kind"])
    : "info";
}

function pushToast(message: string, kind: ToastItem["kind"] = "info") {
  if (!message) return;
  const id = ++toastID;
  toasts.value = [...toasts.value.slice(-4), { id, message, kind }];
  setTimeout(() => dismissToast(id), 4600);
}

function dismissToast(id: number) {
  toasts.value = toasts.value.filter((toast) => toast.id !== id);
}

const suffixes = computed<string[]>(() => {
  const list = bootstrap.value?.settings.ai?.suffixes ?? [];
  return list.length > 0 ? list : [".com"];
});

async function saveSuffixes(next: string[]) {
  try {
    const saved = await Service.SetSuffixes(next);
    const list = (saved ?? next) as string[];
    if (bootstrap.value) bootstrap.value.settings.ai.suffixes = list;
    pushToast(`后续只生成 ${list.join(" ")} 域名`, "success");
  } catch (error) {
    pushToast(errorText(error), "error");
  }
}

async function startMining() {
  if (!prompt.value.trim()) {
    pushToast("请先输入域名挖掘要求", "warning");
    return;
  }
  try {
    await Service.StartMining(prompt.value);
    lastErrorShown = "";
    await syncState();
  } catch (error) {
    pushToast(errorText(error), "error");
  }
}

async function startGenerating() {
  if (!prompt.value.trim()) {
    pushToast("请先输入生成要求", "warning");
    return;
  }
  try {
    await Service.StartGenerating(prompt.value);
    lastErrorShown = "";
    await syncState();
  } catch (error) {
    pushToast(errorText(error), "error");
  }
}

async function startScanning() {
  try {
    await Service.StartScanning();
    lastErrorShown = "";
    await syncState();
  } catch (error) {
    pushToast(errorText(error), "error");
  }
}

async function stopMining() {
  try {
    await Service.StopMining();
    await syncState();
  } catch (error) {
    pushToast(errorText(error), "error");
  }
}

async function windowAction(action: "minimise" | "maximise" | "close") {
  try {
    if (action === "minimise") await Service.MinimiseWindow();
    else if (action === "maximise") await Service.ToggleMaximiseWindow();
    else await Service.CloseWindow();
  } catch (error) {
    pushToast(errorText(error), "error");
  }
}

async function openSettings() {
  await loadBootstrap(false);
  settingsOpen.value = true;
}

async function onSaved() {
  await loadBootstrap(false);
}

async function onRestored() {
  promptReady = false;
  await loadBootstrap(true);
  statsKey.value = new Date().toISOString();
}

function errorText(error: unknown): string {
  if (error instanceof Error) return error.message;
  if (typeof error === "string") return error;
  return "操作失败，请稍后重试";
}
</script>

<template>
  <div class="app-shell">
    <AppTitleBar
      :platform="bootstrap?.platform ?? 'windows'"
      @settings="openSettings"
      @minimise="windowAction('minimise')"
      @maximise="windowAction('maximise')"
      @close="windowAction('close')"
    />
    <template v-if="bootstrap">
      <main class="main-area">
        <PromptPanel
          v-model="prompt"
          :suffixes="suffixes"
          :state="state"
          :autosave="autosave"
          @update:suffixes="saveSuffixes"
          @start="startMining"
          @start-generating="startGenerating"
          @start-scanning="startScanning"
          @stop="stopMining"
        />
        <ResultsPanel :stats="stats" :state="state" :refresh-key="statsKey" @toast="pushToast" />
      </main>
      <StatusBar :bootstrap="bootstrap" :state="state" :stats="stats" />
    </template>
    <div v-else class="empty-state" style="position: relative; flex: 1">
      <BaseIcon v-if="!fatalError" name="refresh" :size="28" class="spin" />
      <BaseIcon v-else name="alert" :size="34" style="color: var(--red)" />
      <div class="empty-title">{{ fatalError ? "初始化失败" : "正在加载本地数据…" }}</div>
      <div v-if="fatalError" class="empty-desc">{{ fatalError }}</div>
      <button v-if="fatalError" class="btn" @click="loadBootstrap(true)">重试</button>
    </div>

    <SettingsDialog
      :open="settingsOpen"
      :bootstrap="bootstrap"
      @close="settingsOpen = false"
      @saved="onSaved"
      @restored="onRestored"
      @data-changed="refreshAfterDataChange"
      @toast="pushToast"
    />
    <ToastHost :toasts="toasts" @dismiss="dismissToast" />
  </div>
</template>
