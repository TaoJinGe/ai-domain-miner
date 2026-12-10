<script setup lang="ts">
import { reactive, ref } from "vue";
import { Service, type BackupInfo, type Bootstrap } from "../../api";
import { formatBytes, formatDateTime, formatNumber } from "../../utils/format";
import BaseIcon from "../BaseIcon.vue";
import ConfirmDialog from "../ConfirmDialog.vue";

const props = defineProps<{ bootstrap: Bootstrap | null }>();
const emit = defineEmits<{
  toast: [message: string, kind: "success" | "error" | "warning" | "info"];
  restored: [];
  "data-changed": [];
}>();

const busy = ref(false);
const backupInfo = ref<BackupInfo | null>(null);
const restoreMode = ref<"merge" | "replace">("merge");
const clearScope = ref("failed");

const confirm = reactive({
  open: false,
  title: "",
  message: "",
  confirmText: "确认",
  danger: false,
  action: null as null | (() => Promise<void>),
});

function ask(options: { title: string; message: string; confirmText?: string; danger?: boolean }, action: () => Promise<void>) {
  confirm.title = options.title;
  confirm.message = options.message;
  confirm.confirmText = options.confirmText ?? "确认";
  confirm.danger = options.danger ?? false;
  confirm.action = action;
  confirm.open = true;
}

async function runConfirm() {
  const action = confirm.action;
  if (!action) return;
  busy.value = true;
  try {
    await action();
    confirm.open = false;
  } catch (error) {
    emit("toast", errorText(error), "error");
  } finally {
    busy.value = false;
  }
}

async function openFolder() {
  try {
    await Service.OpenDataFolder();
  } catch (error) {
    emit("toast", errorText(error), "error");
  }
}

async function importDomains() {
  busy.value = true;
  try {
    const result = await Service.ImportDomains();
    if (!result.cancelled) {
      emit(
        "toast",
        `导入完成：新增 ${result.inserted}，重复 ${result.duplicates}，格式无效 ${result.invalid}`,
        "success",
      );
      emit("data-changed");
    }
  } catch (error) {
    emit("toast", errorText(error), "error");
  } finally {
    busy.value = false;
  }
}

async function exportAll() {
  busy.value = true;
  try {
    const result = await Service.ExportDomains({
      query: {
        tab: "all", search: "", status: "all", qualityScore: 8, minScore: null, maxScore: null,
        minLen: 0, maxLen: 0, sortBy: "generatedAt", sortDesc: true, page: 1, pageSize: 100,
      },
      ids: null,
      prefixOnly: false,
    });
    if (!result.cancelled) emit("toast", `已导出 ${result.count} 个域名`, "success");
  } catch (error) {
    emit("toast", errorText(error), "error");
  } finally {
    busy.value = false;
  }
}

async function backupNow() {
  busy.value = true;
  try {
    const info = await Service.BackupData();
    if (info.path) emit("toast", `完整备份已保存：${info.path}`, "success");
  } catch (error) {
    emit("toast", errorText(error), "error");
  } finally {
    busy.value = false;
  }
}

async function exportLogs() {
  busy.value = true;
  try {
    const path = await Service.ExportLogs();
    if (path) emit("toast", `诊断日志已导出：${path}`, "success");
  } catch (error) {
    emit("toast", errorText(error), "error");
  } finally {
    busy.value = false;
  }
}

async function chooseBackup() {
  busy.value = true;
  try {
    const info = await Service.ChooseBackup();
    if (info.path) backupInfo.value = info;
  } catch (error) {
    emit("toast", errorText(error), "error");
  } finally {
    busy.value = false;
  }
}

function restoreBackup() {
  const info = backupInfo.value;
  if (!info) return;
  const replace = restoreMode.value === "replace";
  ask(
    {
      title: replace ? "覆盖恢复完整数据" : "合并恢复完整数据",
      message: replace
        ? `将把当前数据库完整替换为备份状态：\n${info.path}\n\n覆盖前会自动备份当前数据。此操作不可撤销，是否继续？`
        : `将把备份数据合并到当前数据库，并按域名去重：\n${info.path}\n\n当前数据会保留。是否继续？`,
      confirmText: replace ? "覆盖恢复" : "合并恢复",
      danger: replace,
    },
    async () => {
      const result = await Service.RestoreBackup(info.path, restoreMode.value);
      emit("toast", `恢复完成${result.safetyBackup ? `，恢复前备份：${result.safetyBackup}` : ""}`, "success");
      backupInfo.value = null;
      emit("restored");
    },
  );
}

function clearData() {
  const labels: Record<string, string> = {
    failed: "查询失败与状态未知的记录",
    unavailable: "不可注册域名",
    pending: "待扫描域名",
    all: "全部域名历史",
  };
  ask(
    {
      title: "确认清理历史数据",
      message: `将永久删除${labels[clearScope.value] ?? clearScope.value}，此操作不可撤销。执行前请确认已备份。`,
      confirmText: "永久删除",
      danger: true,
    },
    async () => {
      const count = await Service.ClearData(clearScope.value);
      emit("toast", `已清理 ${count} 条记录`, "success");
      emit("data-changed");
    },
  );
}

function errorText(error: unknown): string {
  if (error instanceof Error) return error.message;
  if (typeof error === "string") return error;
  return "操作失败";
}
</script>

<template>
  <div>
    <h3 class="settings-section-title">数据管理</h3>
    <p class="settings-section-desc">所有数据自动保存在本地 SQLite。备份与恢复用于迁移、容灾和手动存档。</p>

    <div class="data-list">
      <div class="data-row">
        <div>
          <div class="data-title">本地数据库</div>
          <div class="data-desc">{{ props.bootstrap?.dbPath }}（{{ formatBytes(props.bootstrap?.databaseSizeBytes) }}）</div>
        </div>
        <div class="data-actions">
          <button class="btn small" @click="openFolder"><BaseIcon name="folder" :size="13" />打开目录</button>
        </div>
      </div>
      <div class="data-row">
        <div>
          <div class="data-title">导入历史域名</div>
          <div class="data-desc">支持 TXT / CSV / Excel（.xlsx）。只读取每行第一个非空单元格，导入后自动进入待查询队列并去重。</div>
        </div>
        <div class="data-actions">
          <button class="btn small" :disabled="busy" @click="importDomains"><BaseIcon name="upload" :size="13" />导入</button>
        </div>
      </div>
      <div class="data-row">
        <div>
          <div class="data-title">导出域名表格</div>
          <div class="data-desc">导出全部历史域名（CSV 含评分与查询信息，TXT 仅域名）。</div>
        </div>
        <div class="data-actions">
          <button class="btn small" :disabled="busy" @click="exportAll"><BaseIcon name="download" :size="13" />导出全部</button>
        </div>
      </div>
      <div class="data-row">
        <div>
          <div class="data-title">完整数据备份</div>
          <div class="data-desc">ZIP 封装一致性数据库快照、提示词历史、统计与未完成队列；不包含 API 密钥。</div>
        </div>
        <div class="data-actions">
          <button class="btn small" :disabled="busy" @click="backupNow"><BaseIcon name="database" :size="13" />立即备份</button>
        </div>
      </div>
      <div class="data-row">
        <div>
          <div class="data-title">完整数据恢复</div>
          <div class="data-desc">选择备份文件后可合并或覆盖恢复。覆盖前自动备份当前数据。</div>
        </div>
        <div class="data-actions">
          <button class="btn small" :disabled="busy" @click="chooseBackup"><BaseIcon name="refresh" :size="13" />选择备份</button>
        </div>
      </div>
      <div class="data-row">
        <div>
          <div class="data-title">诊断日志</div>
          <div class="data-desc">导出运行日志、AI 请求耗时、错误和引擎状态，便于排查卡住、超时或接口失败；不包含 API Key。</div>
        </div>
        <div class="data-actions">
          <button class="btn small" :disabled="busy" @click="exportLogs"><BaseIcon name="download" :size="13" />导出日志</button>
        </div>
      </div>
    </div>

    <div v-if="backupInfo" class="restore-box">
      <div class="restore-meta">
        <strong>{{ backupInfo.path }}</strong><br />
        创建：{{ formatDateTime(backupInfo.createdAt) }} · 版本 {{ backupInfo.appVersion }} · 域名
        {{ formatNumber(backupInfo.domains) }} · Token {{ formatNumber(backupInfo.tokens) }} · {{ formatBytes(backupInfo.sizeBytes) }}
      </div>
      <div class="inline-row">
        <select v-model="restoreMode" class="select" style="width: 190px">
          <option value="merge">合并数据（保留当前）</option>
          <option value="replace">覆盖恢复（完全替换）</option>
        </select>
        <button class="btn" :class="restoreMode === 'replace' ? 'danger' : 'primary'" :disabled="busy" @click="restoreBackup">
          执行恢复
        </button>
        <button class="btn ghost" @click="backupInfo = null">取消</button>
      </div>
    </div>

    <div class="settings-group">
      <div class="group-title">清理历史数据</div>
      <div class="inline-row">
        <select v-model="clearScope" class="select" style="width: 200px">
          <option value="failed">查询失败 / 未知</option>
          <option value="unavailable">不可注册域名</option>
          <option value="pending">待扫描域名</option>
          <option value="all">全部域名历史</option>
        </select>
        <button class="btn danger" :disabled="busy" @click="clearData"><BaseIcon name="trash" :size="13" />清理</button>
      </div>
      <p class="form-hint warn">删除操作需要二次确认。建议先执行完整备份。</p>
    </div>

    <ConfirmDialog
      :open="confirm.open"
      :title="confirm.title"
      :message="confirm.message"
      :confirm-text="confirm.confirmText"
      :danger="confirm.danger"
      :busy="busy"
      @confirm="runConfirm"
      @cancel="confirm.open = false"
    />
  </div>
</template>
