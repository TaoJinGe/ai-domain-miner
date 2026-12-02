<script setup lang="ts">
import type { SettingsInput } from "../../api";
import BaseIcon from "../BaseIcon.vue";

const input = defineModel<SettingsInput>({ required: true });
defineProps<{
  keyConfigured: boolean;
  testing: boolean;
}>();
const emit = defineEmits<{ test: [] }>();
</script>

<template>
  <div>
    <h3 class="settings-section-title">AI 接口（OpenAI Compatible）</h3>
    <p class="settings-section-desc">生成与评分可以使用同一个模型，也可以分别指定不同模型。API Key 保存在系统凭据管理器，不写入日志、备份或前端代码。AI 评分为主观品牌评价，不代表真实市场价值、搜索量或商业成功概率。</p>
    <div class="form-grid">
      <div class="field span-2">
        <label>API Base URL</label>
        <input v-model.trim="input.settings.ai.baseUrl" class="input" placeholder="https://api.openai.com/v1" />
      </div>
      <div class="field span-2">
        <label>API Key</label>
        <input
          v-model="input.aiApiKey"
          class="input"
          type="password"
          autocomplete="new-password"
          :placeholder="keyConfigured ? '已保存在系统凭据中，留空保持不变' : '输入 API Key'"
        />
        <label class="check-row" style="padding: 0">
          <input v-model="input.clearAiKey" type="checkbox" />
          <span class="check-desc">清除已保存的 AI API Key</span>
        </label>
      </div>
      <div class="field">
        <label>默认模型</label>
        <input v-model.trim="input.settings.ai.model" class="input" placeholder="gpt-4o-mini" />
        <span class="form-hint">生成/评分模型留空时使用此模型。</span>
      </div>
      <div class="field">
        <label>生成模型</label>
        <input v-model.trim="input.settings.ai.generateModel" class="input" placeholder="可留空" />
      </div>
      <div class="field">
        <label>评分模型</label>
        <input v-model.trim="input.settings.ai.scoreModel" class="input" placeholder="可留空" />
      </div>
      <div class="field">
        <label>Temperature</label>
        <input v-model.number="input.settings.ai.temperature" class="input" type="number" min="0" max="2" step="0.1" />
      </div>
      <div class="field">
        <label>Max Tokens</label>
        <input v-model.number="input.settings.ai.maxTokens" class="input" type="number" min="256" max="32000" step="256" />
      </div>
      <div class="field">
        <label>请求超时（秒）</label>
        <input v-model.number="input.settings.ai.timeoutSec" class="input" type="number" min="10" max="600" />
      </div>
      <div class="field">
        <label>每轮生成数量</label>
        <input v-model.number="input.settings.ai.generatePerRound" class="input" type="number" min="10" max="500" />
      </div>
      <div class="field">
        <label>每轮评分数量</label>
        <input v-model.number="input.settings.ai.scorePerRound" class="input" type="number" min="1" max="100" />
      </div>
      <div class="field">
        <label>AI 并发数</label>
        <input v-model.number="input.settings.ai.concurrency" class="input" type="number" min="1" max="16" />
      </div>
      <div class="field">
        <label>二次评分复核阈值</label>
        <input
          v-model.number="input.settings.ai.reviewThreshold"
          class="input"
          type="number"
          min="0"
          max="10"
          step="0.1"
          :disabled="!input.settings.ai.reviewHighScores"
        />
      </div>
      <div class="field span-2">
        <label class="check-row" style="padding: 0">
          <input v-model="input.settings.ai.reviewHighScores" type="checkbox" />
          <span>
            <span class="check-label">对高分域名进行独立二次评分复核</span>
            <span class="check-desc">复核采用独立提示词，最终分取两次中较低值，以减少虚高评分。</span>
          </span>
        </label>
      </div>
    </div>
    <div class="settings-group">
      <button class="btn" :disabled="testing" @click="emit('test')">
        <BaseIcon name="refresh" :size="14" :class="{ spin: testing }" />
        {{ testing ? "测试中…" : "测试连接" }}
      </button>
      <span class="form-hint" style="margin-left: 8px">测试会向所选生成模型发送一条极短消息，可能产生少量 Token。</span>
    </div>
  </div>
</template>
