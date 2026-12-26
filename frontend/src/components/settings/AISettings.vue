<script setup lang="ts">
import { computed, ref, watch } from "vue";
import type { SettingsInput } from "../../api";
import BaseIcon from "../BaseIcon.vue";

interface ProviderPreset {
  id: string;
  label: string;
  baseUrl: string;
  models: string[];
}

const presets: ProviderPreset[] = [
  {
    id: "minimax",
    label: "MiniMax",
    baseUrl: "https://api.minimaxi.com/v1",
    models: ["MiniMax-M3.1-Flash", "MiniMax-M3"],
  },
  {
    id: "openai",
    label: "OpenAI",
    baseUrl: "https://api.openai.com/v1",
    models: ["gpt-4o-mini", "gpt-4o"],
  },
  {
    id: "deepseek",
    label: "DeepSeek",
    baseUrl: "https://api.deepseek.com/v1",
    models: ["deepseek-chat", "deepseek-reasoner"],
  },
  {
    id: "qwen",
    label: "通义千问（Qwen）",
    baseUrl: "https://dashscope.aliyuncs.com/compatible-mode/v1",
    models: ["qwen-plus", "qwen-max", "qwen-turbo"],
  },
  {
    id: "moonshot",
    label: "Moonshot（Kimi）",
    baseUrl: "https://api.moonshot.cn/v1",
    models: ["moonshot-v1-8k", "moonshot-v1-32k"],
  },
  {
    id: "custom",
    label: "自定义 OpenAI 兼容",
    baseUrl: "",
    models: [],
  },
];

const input = defineModel<SettingsInput>({ required: true });
const props = defineProps<{
  keyConfigured: boolean;
  testing: boolean;
  fetchingModels: boolean;
  detectedModels: string[];
}>();
const emit = defineEmits<{ test: []; fetchModels: [] }>();

const selectedProvider = ref(detectProvider(input.value.settings.ai.baseUrl));
const modelOptions = computed(() => {
  const presetModels = presets.find((preset) => preset.id === selectedProvider.value)?.models ?? [];
  return [...new Set([...presetModels, ...props.detectedModels])];
});

function normalizeBaseURL(value: string): string {
  return value.trim().replace(/\/+$/, "").toLowerCase();
}

function detectProvider(baseUrl: string): string {
  const normalized = normalizeBaseURL(baseUrl);
  if (!normalized) return "custom";
  const matched = presets.find((preset) => {
    if (!preset.baseUrl) return false;
    const presetURL = normalizeBaseURL(preset.baseUrl);
    return normalized === presetURL || normalized.startsWith(`${presetURL}/`);
  });
  return matched?.id ?? "custom";
}

function applyProvider() {
  const preset = presets.find((item) => item.id === selectedProvider.value);
  if (!preset || preset.id === "custom") return;
  input.value.settings.ai.baseUrl = preset.baseUrl;
  input.value.settings.ai.model = preset.models[0] ?? "";
  input.value.settings.ai.generateModel = "";
  input.value.settings.ai.scoreModel = "";
}

function selectDetectedModel(event: Event) {
  const value = (event.target as HTMLSelectElement).value;
  if (!value) return;
  input.value.settings.ai.model = value;
}

watch(
  () => input.value.settings.ai.baseUrl,
  (baseUrl) => {
    const detected = detectProvider(baseUrl);
    if (detected !== selectedProvider.value) selectedProvider.value = detected;
  },
);
</script>

<template>
  <div>
    <h3 class="settings-section-title">AI 接口（OpenAI Compatible）</h3>
    <p class="settings-section-desc">生成与评分可以使用同一个模型，也可以分别指定不同模型。API Key 保存在系统凭据管理器，不写入日志、备份或前端代码。AI 评分为主观品牌评价，不代表真实市场价值、搜索量或商业成功概率。</p>
    <div class="form-grid">
      <div class="field">
        <label>模型公司</label>
        <select v-model="selectedProvider" class="select" @change="applyProvider">
          <option v-for="preset in presets" :key="preset.id" :value="preset.id">{{ preset.label }}</option>
        </select>
        <span class="form-hint">选择后自动填入 Base URL 和默认模型，仍可手动修改。</span>
      </div>
      <div class="field">
        <label>默认模型</label>
        <div style="display: flex; gap: 8px">
          <input
            v-model.trim="input.settings.ai.model"
            class="input"
            list="ai-model-options"
            placeholder="gpt-4o-mini"
            autocomplete="off"
            style="flex: 1; min-width: 0"
          />
          <button type="button" class="btn" :disabled="fetchingModels" @click="emit('fetchModels')">
            <BaseIcon name="refresh" :size="14" :class="{ spin: fetchingModels }" />
            {{ fetchingModels ? "获取中…" : "获取模型" }}
          </button>
        </div>
        <datalist id="ai-model-options">
          <option v-for="model in modelOptions" :key="model" :value="model"></option>
        </datalist>
        <span class="form-hint">生成/评分模型留空时使用此模型；填写 API Key 后可点「获取模型」读取服务商当前可用列表。</span>
      </div>
      <div v-if="detectedModels.length" class="field span-2">
        <label>检测到的可用模型</label>
        <select class="select" :value="input.settings.ai.model" @change="selectDetectedModel">
          <option v-for="model in detectedModels" :key="model" :value="model">{{ model }}</option>
        </select>
        <span class="form-hint">从服务商 /models 接口读取，不消耗 Token；选择后请保存设置。</span>
      </div>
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
        <label>生成模型</label>
        <input
          v-model.trim="input.settings.ai.generateModel"
          class="input"
          list="ai-model-options"
          placeholder="可留空"
          autocomplete="off"
        />
      </div>
      <div class="field">
        <label>评分模型</label>
        <input
          v-model.trim="input.settings.ai.scoreModel"
          class="input"
          list="ai-model-options"
          placeholder="可留空"
          autocomplete="off"
        />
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
        <input v-model.number="input.settings.ai.generatePerRound" class="input" type="number" min="10" max="40" />
        <span class="form-hint">单次 AI 请求上限 40 个，避免思考模型长时间无返回。</span>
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
      <button type="button" class="btn" :disabled="testing" @click="emit('test')">
        <BaseIcon name="refresh" :size="14" :class="{ spin: testing }" />
        {{ testing ? "测试中…" : "测试连接" }}
      </button>
      <span class="form-hint" style="margin-left: 8px">测试会先读取服务商可用模型，再向所选生成模型发送一条极短消息，可能产生少量 Token。失效模型会自动切换。</span>
    </div>
  </div>
</template>
