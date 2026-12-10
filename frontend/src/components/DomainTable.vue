<script setup lang="ts">
import { computed } from "vue";
import type { Domain } from "../api";
import type { SortKey } from "../types/ui";
import { formatDateTime, scoreClass } from "../utils/format";
import { statusClass, statusLabel } from "../utils/status";
import BaseIcon from "./BaseIcon.vue";

const props = defineProps<{
  items: Domain[];
  selected: number[];
  sortBy: SortKey;
  sortDesc: boolean;
  loading: boolean;
}>();

const emit = defineEmits<{
  toggle: [id: number];
  toggleAll: [];
  sort: [key: SortKey];
  copy: [domains: Domain[]];
  open: [domain: string];
  requery: [id: number];
  rescore: [id: number];
  copyColumn: [];
}>();

const allSelected = computed(
  () => props.items.length > 0 && props.items.every((item) => props.selected.includes(item.id)),
);

const columns: { key: SortKey | null; label: string; cls: string }[] = [
  { key: null, label: "", cls: "col-check" },
  { key: "domain", label: "域名", cls: "col-domain" },
  { key: "score", label: "AI评分", cls: "col-score" },
  { key: "labelLen", label: "字母数", cls: "col-len" },
  { key: "status", label: "注册状态", cls: "col-status" },
  { key: null, label: "中文含义", cls: "col-meaning" },
  { key: null, label: "推荐理由", cls: "col-reason" },
  { key: null, label: "潜在缺点", cls: "col-weak" },
  { key: "generatedAt", label: "生成时间", cls: "col-time" },
  { key: "checkedAt", label: "查询时间", cls: "col-time" },
  { key: null, label: "", cls: "col-action" },
];

function sort(key: SortKey | null) {
  if (key) emit("sort", key);
}

function scoreLevel(score: number): string {
  if (score >= 9.5) return "顶级";
  if (score >= 9) return "优秀";
  if (score >= 8) return "良好";
  if (score >= 7) return "普通";
  if (score >= 6) return "一般";
  if (score >= 5) return "较差";
  return "不建议";
}
</script>

<template>
  <div class="table-wrap">
    <div v-if="loading" class="table-loading">
      <BaseIcon name="refresh" :size="12" class="spin" />加载中…
    </div>
    <table class="domain-table">
      <colgroup>
        <col v-for="col in columns" :key="col.label + col.cls" :class="col.cls" />
      </colgroup>
      <thead>
        <tr>
          <th
            v-for="col in columns"
            :key="col.label + col.cls"
            :class="[col.cls, { sortable: col.key }]"
            :title="col.label === 'AI评分' ? 'AI 主观品牌评价，不代表真实市场价值、搜索量或商业成功概率' : undefined"
          >
            <input
              v-if="col.cls === 'col-check'"
              class="checkbox"
              type="checkbox"
              :checked="allSelected"
              title="选择本页"
              @change="emit('toggleAll')"
            />
            <template v-else>
              <span v-if="col.key" @click="sort(col.key)">{{ col.label }}</span>
              <span v-else>{{ col.label }}</span>
              <span v-if="col.key && sortBy === col.key" class="sort-ind">
                {{ sortDesc ? "↓" : "↑" }}
              </span>
              <button
                v-if="col.cls === 'col-domain'"
                class="col-copy"
                type="button"
                title="复制当前分类的全部域名，每行一个，不含其它列"
                @click.stop="emit('copyColumn')"
              >
                <BaseIcon name="copy" :size="11" />
              </button>
            </template>
          </th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="item in items"
          :key="item.id"
          :class="{ selected: selected.includes(item.id) }"
          @dblclick="emit('copy', [item])"
        >
          <td class="col-check">
            <input
              class="checkbox"
              type="checkbox"
              :checked="selected.includes(item.id)"
              @change="emit('toggle', item.id)"
            />
          </td>
          <td class="col-domain">
            <span class="domain-name" :title="item.domain">{{ item.domain }}</span>
            <button class="domain-copy" title="复制域名" @click.stop="emit('copy', [item])">
              <BaseIcon name="copy" :size="12" />
            </button>
          </td>
          <td class="col-score">
            <span v-if="item.score !== null && item.score > 0" class="score-cell">
              <span class="score-value" :class="scoreClass(item.score)">{{ item.score.toFixed(1) }}</span>
              <span class="score-level">{{ scoreLevel(item.score) }}</span>
              <span v-if="item.scoreStale" class="score-stale" title="该评分基于历史提示词">旧</span>
              <span v-if="item.secondScore !== null" class="second-score" :title="`二次复核分：${item.secondScore.toFixed(1)}`">
                复核 {{ item.secondScore.toFixed(1) }}
              </span>
            </span>
            <span v-else class="score-none">—</span>
          </td>
          <td class="col-len">{{ item.labelLen }}</td>
          <td class="col-status">
            <span class="status-pill" :class="statusClass(item.status)" :title="item.checkMessage || item.lastError">
              {{ statusLabel(item.status) }}
            </span>
          </td>
          <td class="col-meaning" :title="item.meaning"><span class="cell-clip">{{ item.meaning || "—" }}</span></td>
          <td class="col-reason" :title="item.reason"><span class="cell-clip">{{ item.reason || "—" }}</span></td>
          <td class="col-weak" :title="item.weakness"><span class="cell-clip">{{ item.weakness || "—" }}</span></td>
          <td class="col-time" :title="item.generatedAt">{{ formatDateTime(item.generatedAt) }}</td>
          <td class="col-time" :title="item.checkedAt ?? ''">{{ formatDateTime(item.checkedAt) }}</td>
          <td class="col-action">
            <button class="row-action" title="打开阿里云注册查询页" @click.stop="emit('open', item.domain)">
              <BaseIcon name="external" :size="13" />
            </button>
          </td>
        </tr>
      </tbody>
    </table>
    <div v-if="!loading && items.length === 0" class="empty-state">
      <BaseIcon name="globe" :size="38" class="empty-icon" />
      <div class="empty-title">暂无符合条件的数据</div>
      <div class="empty-desc">输入业务要求并开始挖掘，结果会自动出现在这里。</div>
    </div>
  </div>
</template>
