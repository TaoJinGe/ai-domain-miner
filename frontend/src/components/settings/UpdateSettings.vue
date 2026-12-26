<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { Events } from "@wailsio/runtime";
import {
  Service,
  UpdateState,
  type Bootstrap,
  type SettingsInput,
} from "../../api";
import { formatBytes, formatDateTime } from "../../utils/format";
import BaseIcon from "../BaseIcon.vue";

interface UpdateStatusView {
  currentVersion: string;
  latestVersion: string;
  state: string;
  updateAvailable: boolean;
  ready: boolean;
  autoCheck: boolean;
  notes: string;
  publishedAt: string;
  artifact: string;
  releaseUrl: string;
  error: string;
  bytesWritten: number;
  totalBytes: number;
  percent: number;
  provider: string;
}

const props = defineProps<{ bootstrap: Bootstrap | null }>();
const input = defineModel<SettingsInput>({ required: true });
const emit = defineEmits<{ toast: [message: string, kind: "success" | "error" | "warning" | "info"] }>();

const status = ref<UpdateStatusView>({
  currentVersion: props.bootstrap?.version ?? "",
  latestVersion: "",
  state: "idle",
  updateAvailable: false,
  ready: false,
  autoCheck: true,
  notes: "",
  publishedAt: "",
  artifact: "",
  releaseUrl: "https://github.com/TaoJinGe/ai-domain-miner-releases/releases/latest",
  error: "",
  bytesWritten: 0,
  totalBytes: 0,
  percent: 0,
  provider: "",
});
const checking = ref(false);
const installing = ref(false);
let off: (() => void) | undefined;

const currentVersion = computed(() => status.value.currentVersion || props.bootstrap?.version || "");
const latestVersion = computed(() => status.value.latestVersion || "—");
const stateText = computed(() => {
  if (status.value.error) return status.value.error;
  switch (status.value.state) {
    case "checking":
      return "正在检查正式版本…";
    case "available":
      return `发现新版本 v${status.value.latestVersion}`;
    case "downloading":
      return "正在下载更新包…";
    case "verifying":
      return "正在校验 SHA-256 与 Ed25519 签名…";
    case "installing":
      return "正在准备安全替换…";
    case "ready":
      return "安装程序已下载并校验完成，点击「运行安装程序」启动安装向导";
    case "up-to-date":
      return "当前已是最新正式版本";
    case "error":
      return status.value.error || "更新检查或安装失败";
    default:
      return "尚未检查更新";
  }
});

async function refresh() {
  try {
    status.value = await Service.GetUpdateStatus();
  } catch (error) {
    emit("toast", errText(error), "error");
  }
}

async function check() {
  checking.value = true;
  try {
    status.value = await Service.CheckForUpdates();
    if (status.value.updateAvailable) {
      emit("toast", `发现新版本 v${status.value.latestVersion}`, "info");
    } else {
      emit("toast", "当前已是最新正式版本", "success");
    }
  } catch (error) {
    emit("toast", errText(error), "error");
    await refresh();
  } finally {
    checking.value = false;
  }
}

async function install() {
  installing.value = true;
  try {
    status.value = await Service.DownloadAndInstallUpdate();
    if (status.value.ready) {
      emit("toast", "更新包已校验完成，请重启应用完成更新", "success");
    }
  } catch (error) {
    emit("toast", errText(error), "error");
    await refresh();
  } finally {
    installing.value = false;
  }
}

async function restart() {
  try {
    await Service.RestartToUpdate();
    emit("toast", "安装程序已启动，安装向导中可直接关闭本软件", "success");
  } catch (error) {
    emit("toast", errText(error), "error");
  }
}

async function openRelease() {
  try {
    await Service.OpenReleasePage();
  } catch (error) {
    emit("toast", errText(error), "error");
  }
}

function errText(error: unknown): string {
  if (error instanceof Error) return error.message;
  if (typeof error === "string") return error;
  return "操作失败";
}

onMounted(() => {
  refresh();
  off = Events.On(UpdateState, (event) => {
    status.value = event.data as UpdateStatusView;
  });
});

onBeforeUnmount(() => off?.());
</script>

<template>
  <div>
    <h3 class="settings-section-title">软件更新</h3>
    <p class="settings-section-desc">
      默认只检查 GitHub Releases 的正式稳定版本，不推送测试版。检查与下载走发布页公开地址，不受 GitHub API 每小时限额影响；安装包使用 SHA-256 与 Ed25519 校验。
    </p>

    <div class="form-grid">
      <div class="field">
        <label>当前版本</label>
        <div class="update-version">{{ currentVersion ? `v${currentVersion}` : "—" }}</div>
      </div>
      <div class="field">
        <label>最新版本</label>
        <div class="update-version" :class="{ available: status.updateAvailable }">{{ latestVersion }}</div>
      </div>
      <div class="field span-2">
        <label class="check-row" style="padding: 0">
          <input v-model="input.settings.autoCheckUpdates" type="checkbox" />
          <span>
            <span class="check-label">启动时自动检查更新</span>
            <span class="check-desc">只检查，不自动下载；保存设置后生效。</span>
          </span>
        </label>
      </div>
    </div>

    <div class="update-status-box" :class="status.state">
      <div class="inline-row">
        <BaseIcon
          :name="status.state === 'error' ? 'alert' : status.ready ? 'check' : 'refresh'"
          :size="15"
          :class="{ spin: status.state === 'checking' || status.state === 'downloading' || installing }"
        />
        <span class="update-status-text">{{ stateText }}</span>
      </div>
      <div v-if="status.state === 'downloading' || status.state === 'verifying'" class="update-progress">
        <div class="update-progress-bar" :style="{ width: `${Math.min(100, Math.max(0, status.percent))}%` }"></div>
      </div>
      <div v-if="status.totalBytes > 0" class="form-hint">
        {{ formatBytes(status.bytesWritten) }} / {{ formatBytes(status.totalBytes) }}
        <span v-if="status.artifact"> · {{ status.artifact }}</span>
      </div>
    </div>

    <div class="inline-row update-actions">
      <button class="btn" :disabled="checking || installing || status.state === 'downloading'" @click="check">
        <BaseIcon name="refresh" :size="13" :class="{ spin: checking }" />
        {{ checking ? "检查中…" : "检查更新" }}
      </button>
      <button
        v-if="status.updateAvailable && !status.ready && !status.error"
        class="btn primary"
        :disabled="installing || status.state === 'downloading' || status.state === 'verifying'"
        @click="install"
      >
        <BaseIcon name="download" :size="13" />
        {{ installing || status.state === 'downloading' ? "下载中…" : "立即更新" }}
      </button>
      <button v-if="status.ready" class="btn primary" @click="restart">
        <BaseIcon name="play" :size="13" />运行安装程序
      </button>
      <button class="btn" @click="openRelease">
        <BaseIcon name="external" :size="13" />前往发布页面下载
      </button>
    </div>

    <div class="settings-group">
      <div class="group-title">新版本更新日志</div>
      <div v-if="status.notes" class="update-notes">{{ status.notes }}</div>
      <div v-else class="form-hint">检查更新后显示 GitHub Releases 的版本说明。</div>
      <p v-if="status.publishedAt" class="form-hint" style="margin-top: 8px">
        发布时间：{{ formatDateTime(status.publishedAt) }}
      </p>
      <p class="form-hint" style="margin-top: 8px">
        签名校验采用项目级 Ed25519 公钥；当前未配置 Windows Authenticode / Apple Developer
        代码签名证书，系统安装时仍可能出现 SmartScreen 或 Gatekeeper 提示。
      </p>
    </div>
  </div>
</template>

<style scoped>
.update-version {
  min-height: 34px;
  display: flex;
  align-items: center;
  padding: 0 10px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--surface-2);
  font-family: var(--mono);
  font-size: 13px;
}
.update-version.available {
  border-color: color-mix(in srgb, var(--green) 45%, var(--border));
  background: var(--green-weak);
  color: var(--green);
  font-weight: 650;
}
.update-status-box {
  margin-top: 14px;
  padding: 10px 11px;
  border: 1px solid var(--border);
  border-radius: 7px;
  background: var(--surface-2);
}
.update-status-box.available,
.update-status-box.ready {
  border-color: color-mix(in srgb, var(--green) 35%, var(--border));
  background: var(--green-weak);
}
.update-status-box.error {
  border-color: color-mix(in srgb, var(--red) 35%, var(--border));
  background: var(--red-weak);
}
.update-status-text {
  font-size: 12px;
  line-height: 1.5;
  color: var(--text-2);
}
.update-progress {
  height: 5px;
  margin-top: 9px;
  border-radius: 4px;
  background: var(--surface-3);
  overflow: hidden;
}
.update-progress-bar {
  height: 100%;
  background: var(--accent);
  transition: width 0.18s linear;
}
.update-actions {
  margin-top: 11px;
}
.update-notes {
  max-height: 180px;
  overflow-y: auto;
  white-space: pre-wrap;
  line-height: 1.6;
  font-size: 12px;
  color: var(--text-2);
  padding: 9px 10px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--surface-2);
}
</style>
