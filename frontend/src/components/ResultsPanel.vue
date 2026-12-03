<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { Service, type Domain, type ExportResult, type Snapshot, type Stats } from "../api";
import type { SortKey, TabKey, TableQuery } from "../types/ui";
import BatchBar from "./BatchBar.vue";
import BaseIcon from "./BaseIcon.vue";
import DomainTable from "./DomainTable.vue";
import FilterBar from "./FilterBar.vue";
import LiveActivity from "./LiveActivity.vue";
import PaginationBar from "./PaginationBar.vue";
import ResultsTabs from "./ResultsTabs.vue";

const props = defineProps<{
  stats: Stats | null;
  state: Snapshot | null;
  refreshKey: string;
}>();
const emit = defineEmits<{
  toast: [message: string, kind: "success" | "error" | "warning" | "info"];
}>();

const items = ref<Domain[]>([]);
const total = ref(0);
const loading = ref(false);
const actionBusy = ref(false);
const selectedMap = ref(new Map<number, Domain>());
const selectedIds = computed(() => Array.from(selectedMap.value.keys()));
const selectedItems = computed(() => Array.from(selectedMap.value.values()));

const query = ref<TableQuery>({
  tab: "available",
  search: "",
  status: "all",
  minScore: null,
  maxScore: null,
  minLen: null,
  maxLen: null,
  sortBy: "score",
  sortDesc: true,
  page: 1,
  pageSize: 100,
});

let loadTimer: ReturnType<typeof setTimeout> | undefined;
let refreshTimer: ReturnType<typeof setTimeout> | undefined;
let requestID = 0;

function toDomainQuery() {
  return {
    tab: query.value.tab,
    search: query.value.search.trim(),
    status: query.value.status,
    minScore: query.value.minScore,
    maxScore: query.value.maxScore,
    minLen: query.value.minLen ?? 0,
    maxLen: query.value.maxLen ?? 0,
    sortBy: query.value.sortBy,
    sortDesc: query.value.sortDesc,
    page: query.value.page,
    pageSize: query.value.pageSize,
  };
}

async function load() {
  const id = ++requestID;
  loading.value = true;
  try {
    const page = await Service.ListDomains(toDomainQuery());
    if (id !== requestID) return;
    items.value = page.items ?? [];
    total.value = page.total;
  } catch (error) {
    if (id !== requestID) return;
    emit("toast", errorText(error), "error");
  } finally {
    if (id === requestID) loading.value = false;
  }
}

function scheduleLoad(delay = 220) {
  if (loadTimer) clearTimeout(loadTimer);
  loadTimer = setTimeout(load, delay);
}

watch(
  () => query.value,
  () => scheduleLoad(),
  { deep: true },
);

watch(
  () => [query.value.search, query.value.status, query.value.minScore, query.value.maxScore, query.value.minLen, query.value.maxLen, query.value.tab],
  () => {
    query.value.page = 1;
  },
);

watch(
  () => props.refreshKey,
  () => {
    if (refreshTimer) clearTimeout(refreshTimer);
    refreshTimer = setTimeout(load, 650);
  },
);

watch(
  () => props.stats?.generated ?? 0,
  (generated, previous) => {
    if (generated > previous && query.value.tab !== "all") {
      query.value.tab = "all";
      query.value.page = 1;
    }
  },
);

onMounted(load);
onBeforeUnmount(() => {
  if (loadTimer) clearTimeout(loadTimer);
  if (refreshTimer) clearTimeout(refreshTimer);
});

function selectTab(tab: TabKey) {
  query.value.tab = tab;
  query.value.page = 1;
  selectedMap.value.clear();
  selectedMap.value = new Map();
}

function updateQuery(patch: Partial<TableQuery>) {
  query.value = { ...query.value, ...patch };
}

function resetFilters() {
  query.value = {
    ...query.value,
    search: "",
    status: "all",
    minScore: null,
    maxScore: null,
    minLen: null,
    maxLen: null,
    page: 1,
  };
}

function sortBy(key: SortKey) {
  if (query.value.sortBy === key) {
    query.value.sortDesc = !query.value.sortDesc;
    return;
  }
  query.value.sortBy = key;
  query.value.sortDesc = key === "score" || key === "generatedAt" || key === "checkedAt";
}

function toggle(id: number) {
  const item = items.value.find((entry) => entry.id === id);
  if (!item) return;
  const next = new Map(selectedMap.value);
  if (next.has(id)) next.delete(id);
  else next.set(id, item);
  selectedMap.value = next;
}

function toggleAll() {
  const next = new Map(selectedMap.value);
  const allSelected = items.value.every((item) => next.has(item.id));
  for (const item of items.value) {
    if (allSelected) next.delete(item.id);
    else next.set(item.id, item);
  }
  selectedMap.value = next;
}

function clearSelection() {
  selectedMap.value = new Map();
}

async function copyText(text: string, label: string) {
  try {
    await Service.CopyText(text);
    emit("toast", `${label}已复制`, "success");
  } catch (error) {
    emit("toast", errorText(error), "error");
  }
}

function copySelected(full: boolean) {
  const values = selectedItems.value.map((item) => (full ? item.domain : item.prefix));
  if (values.length === 0) return;
  copyText(values.join("\n"), `${values.length} 个${full ? "域名" : "前缀"}`);
}

async function exportRows(ids: number[]) {
  actionBusy.value = true;
  try {
    const result: ExportResult = await Service.ExportDomains({
      query: toDomainQuery(),
      ids: ids.length > 0 ? ids : null,
      prefixOnly: false,
    });
    if (!result.cancelled) {
      emit("toast", `已导出 ${result.count} 个域名到 ${result.path}`, "success");
    }
  } catch (error) {
    emit("toast", errorText(error), "error");
  } finally {
    actionBusy.value = false;
  }
}

async function requerySelected() {
  actionBusy.value = true;
  try {
    await Service.RequeryDomains(selectedIds.value);
    emit("toast", `已将 ${selectedIds.value.length} 个域名加入重新查询队列`, "success");
    clearSelection();
    scheduleLoad(400);
  } catch (error) {
    emit("toast", errorText(error), "error");
  } finally {
    actionBusy.value = false;
  }
}

async function rescoreSelected() {
  actionBusy.value = true;
  try {
    await Service.RescoreDomains(selectedIds.value);
    emit("toast", `正在重新评分 ${selectedIds.value.length} 个域名`, "info");
    clearSelection();
    scheduleLoad(600);
  } catch (error) {
    emit("toast", errorText(error), "error");
  } finally {
    actionBusy.value = false;
  }
}

async function scoreAllAvailable() {
  actionBusy.value = true;
  try {
    const count = await Service.RescoreAllAvailable();
    emit("toast", `已加入批量打分：${count} 个可注册且未评分的域名`, "success");
    scheduleLoad(600);
  } catch (error) {
    emit("toast", errorText(error), "error");
  } finally {
    actionBusy.value = false;
  }
}

async function requeryAll() {
  actionBusy.value = true;
  try {
    const count = await Service.RequeryAllDomains();
    emit("toast", `已加入重复检测：${count} 个域名`, "success");
    scheduleLoad(600);
  } catch (error) {
    emit("toast", errorText(error), "error");
  } finally {
    actionBusy.value = false;
  }
}

async function openRegistration(domain: string) {
  try {
    await Service.OpenRegistration(domain);
  } catch (error) {
    emit("toast", errorText(error), "error");
  }
}

function errorText(error: unknown): string {
  if (error instanceof Error) return error.message;
  if (typeof error === "string") return error;
  return "操作失败，请稍后重试";
}
</script>

<template>
  <section class="results-panel">
    <ResultsTabs
      :active="query.tab"
      :stats="props.stats"
      :busy="actionBusy"
      @change="selectTab"
      @export="exportRows([])"
    />
    <div class="result-tools" style="display: flex; align-items: center; gap: 8px; padding: 8px 10px; border-bottom: 1px solid var(--line); background: var(--surface)">
      <button class="btn small" :disabled="actionBusy" @click="scoreAllAvailable">
        <BaseIcon name="sparkles" :size="13" />一键批量打分
      </button>
      <button class="btn small" :disabled="actionBusy" @click="requeryAll">
        <BaseIcon name="refresh" :size="13" />重复检测全部
      </button>
      <span class="hint" style="color: var(--muted); font-size: 12px">打分只针对可注册且未评分的域名</span>
      <LiveActivity :state="state" :busy="actionBusy" />
    </div>
    <FilterBar :query="query" @update="updateQuery" @reset="resetFilters" />
    <BatchBar
      v-if="selectedIds.length > 0"
      :count="selectedIds.length"
      :busy="actionBusy"
      @copy-full="copySelected(true)"
      @copy-prefix="copySelected(false)"
      @export-selected="exportRows(selectedIds)"
      @requery="requerySelected"
      @rescore="rescoreSelected"
      @clear="clearSelection"
    />
    <DomainTable
      :items="items"
      :selected="selectedIds"
      :sort-by="query.sortBy"
      :sort-desc="query.sortDesc"
      :loading="loading"
      @toggle="toggle"
      @toggle-all="toggleAll"
      @sort="sortBy"
      @copy="(domains: Domain[]) => copyText(domains.map((d) => d.domain).join('\n'), '域名')"
      @open="openRegistration"
    />
    <PaginationBar
      :total="total"
      :page="query.page"
      :page-size="query.pageSize"
      @update:page="query.page = $event"
      @update:page-size="query.pageSize = $event; query.page = 1"
    />
  </section>
</template>
