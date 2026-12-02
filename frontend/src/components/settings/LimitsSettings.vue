<script setup lang="ts">
import type { SettingsInput } from "../../api";

const input = defineModel<SettingsInput>({ required: true });
</script>

<template>
  <div>
    <h3 class="settings-section-title">运行限制</h3>
    <p class="settings-section-desc">达到任一限制时任务会自动暂停，避免无限消耗 API 资源。填 0 表示不限制（连续错误阈值除外）。</p>
    <div class="form-grid">
      <div class="field">
        <label>最大扫描数量</label>
        <input v-model.number="input.settings.limits.maxScans" class="input" type="number" min="0" />
        <span class="form-hint">本次运行累计查询的域名数。</span>
      </div>
      <div class="field">
        <label>最大运行时间（分钟）</label>
        <input v-model.number="input.settings.limits.maxRuntimeMinutes" class="input" type="number" min="0" />
      </div>
      <div class="field">
        <label>目标高分域名数量（≥9 分）</label>
        <input v-model.number="input.settings.limits.targetHighScores" class="input" type="number" min="0" />
        <span class="form-hint">达到目标后自动暂停，方便人工筛选。</span>
      </div>
      <div class="field">
        <label>AI 最大 Token 预算</label>
        <input v-model.number="input.settings.limits.maxTokens" class="input" type="number" min="0" step="1000" />
        <span class="form-hint">按本次运行累计消耗计算，接口未返回用量时无法精确统计。</span>
      </div>
      <div class="field">
        <label>连续错误停止阈值</label>
        <input v-model.number="input.settings.limits.consecutiveErrors" class="input" type="number" min="1" max="100" />
        <span class="form-hint">连续 AI/网络错误达到阈值后自动暂停。认证、余额、权限异常会立即暂停。</span>
      </div>
    </div>
  </div>
</template>
