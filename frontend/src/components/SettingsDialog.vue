<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from "vue";
import { Service, type Bootstrap, type SettingsInput } from "../api";
import BaseIcon from "./BaseIcon.vue";
import AISettings from "./settings/AISettings.vue";
import AliyunSettings from "./settings/AliyunSettings.vue";
import DataSettings from "./settings/DataSettings.vue";
import GeneralSettings from "./settings/GeneralSettings.vue";
import GenerationSettings from "./settings/GenerationSettings.vue";
import LimitsSettings from "./settings/LimitsSettings.vue";
import UpdateSettings from "./settings/UpdateSettings.vue";

const props = defineProps<{
  open: boolean;
  bootstrap: Bootstrap | null;
}>();
const emit = defineEmits<{
  close: [];
  saved: [];
  toast: [message: string, kind: "success" | "error" | "warning" | "info"];
  restored: [];
  "data-changed": [];
}>();

type Category = "general" | "aliyun" | "ai" | "generation" | "limits" | "update" | "data";
const category = ref<Category>("general");
const draft = ref<SettingsInput | null>(null);
const saving = ref(false);
const testingAI = ref(false);
const testingAliyun = ref(false);
const fetchingModels = ref(false);
const detectedModels = ref<string[]>([]);

const categories: { key: Category; label: string }[] = [
  { key: "general", label: "常规" },
  { key: "aliyun", label: "阿里云 API" },
  { key: "ai", label: "AI 接口" },
  { key: "generation", label: "生成规则" },
  { key: "limits", label: "运行限制" },
  { key: "update", label: "软件更新" },
  { key: "data", label: "数据管理" },
];

watch(
  () => props.open,
  (open) => {
    if (!open || !props.bootstrap) return;
    draft.value = {
      settings: JSON.parse(JSON.stringify(props.bootstrap.settings)),
      aiApiKey: "",
      aliyunAccessSecret: "",
      clearAiKey: false,
      clearAliyunSecret: false,
    };
    category.value = "general";
    detectedModels.value = [];
  },
  { immediate: true },
);

async function save() {
  if (!draft.value) return;
  saving.value = true;
  try {
    await Service.SaveSettings(draft.value);
    emit("toast", "设置已保存", "success");
    emit("saved");
    emit("close");
  } catch (error) {
    emit("toast", errorText(error), "error");
  } finally {
    saving.value = false;
  }
}

async function testAI() {
  if (!draft.value) return;
  testingAI.value = true;
  try {
    await Service.TestAI(draft.value);
    emit("toast", "AI 连接成功", "success");
  } catch (error) {
    emit("toast", errorText(error), "error");
  } finally {
    testingAI.value = false;
  }
}

async function fetchModels() {
  if (!draft.value) return;
  fetchingModels.value = true;
  try {
    const models = usableModels((await Service.ListAIModels(draft.value)) ?? []);
    detectedModels.value = models;
    if (models.length === 0) {
      emit("toast", "服务商没有返回可用模型，请检查 Base URL 或手动填写模型名", "warning");
      return;
    }
    const ai = draft.value.settings.ai;
    let changed = false;
    if (!ai.model.trim() || (isMiniMaxURL(ai.baseUrl) && isRetiredMiniMaxModel(ai.model))) {
      ai.model = models[0];
      changed = true;
    }
    if (ai.generateModel && isRetiredMiniMaxModel(ai.generateModel)) {
      ai.generateModel = "";
      changed = true;
    }
    if (ai.scoreModel && isRetiredMiniMaxModel(ai.scoreModel)) {
      ai.scoreModel = "";
      changed = true;
    }
    if (changed) {
      emit("toast", `已获取 ${models.length} 个模型，自动选择 ${ai.model}；请保存设置`, "success");
    } else {
      emit("toast", `已获取 ${models.length} 个模型，请在列表中选择并保存`, "success");
    }
  } catch (error) {
    const ai = draft.value.settings.ai;
    if (isMiniMaxURL(ai.baseUrl)) {
      const fallback = ["MiniMax-M3.1-Flash", "MiniMax-M3"];
      detectedModels.value = fallback;
      if (!ai.model.trim() || isRetiredMiniMaxModel(ai.model)) {
        ai.model = fallback[0];
      }
      emit("toast", `读取在线模型列表失败，已显示内置 MiniMax 模型：${errorText(error)}`, "warning");
    } else {
      emit("toast", errorText(error), "error");
    }
  } finally {
    fetchingModels.value = false;
  }
}

const modelExcludePattern = /embedding|whisper|tts|dall-e|image|audio|speech|music|rerank|moderation/i;

function usableModels(models: string[]): string[] {
  return models.filter((model) => model && !modelExcludePattern.test(model));
}

function isMiniMaxURL(baseUrl: string): boolean {
  return baseUrl.toLowerCase().includes("minimax");
}

function isRetiredMiniMaxModel(model: string): boolean {
  return /^minimax-m2(?:$|[.\-])/i.test(model.trim());
}

async function testAliyun() {
  if (!draft.value) return;
  testingAliyun.value = true;
  try {
    await Service.TestAliyun(draft.value);
    emit("toast", "阿里云连接成功", "success");
  } catch (error) {
    emit("toast", errorText(error), "error");
  } finally {
    testingAliyun.value = false;
  }
}

async function openAliyunAPI() {
  try {
    await Service.OpenAliyunAPI();
  } catch (error) {
    emit("toast", errorText(error), "error");
  }
}

async function openAliyunDocs() {
  try {
    await Service.OpenAliyunAPIDocs();
  } catch (error) {
    emit("toast", errorText(error), "error");
  }
}

function errorText(error: unknown): string {
  if (error instanceof Error) return error.message;
  if (typeof error === "string") return error;
  return "操作失败";
}

function onKeydown(event: KeyboardEvent) {
  if (event.key === "Escape" && props.open && !saving.value) emit("close");
}

onMounted(() => window.addEventListener("keydown", onKeydown));
onBeforeUnmount(() => window.removeEventListener("keydown", onKeydown));
</script>

<template>
  <Teleport to="body">
    <div v-if="open && draft" class="modal-mask" @mousedown.self="emit('close')">
      <div class="settings-dialog" role="dialog" aria-modal="true">
        <div class="dialog-head">
          <BaseIcon name="settings" :size="17" />
          <div>
            <div class="title">设置</div>
            <div class="sub">修改后点击保存；API 密钥仅保存在系统凭据管理器</div>
          </div>
          <div class="spacer"></div>
          <button class="icon-btn" title="关闭" @click="emit('close')"><BaseIcon name="x" :size="17" /></button>
        </div>
        <div class="settings-body">
          <nav class="settings-nav">
            <button
              v-for="item in categories"
              :key="item.key"
              class="nav-item"
              :class="{ active: category === item.key }"
              @click="category = item.key"
            >
              {{ item.label }}
            </button>
          </nav>
          <div class="settings-content">
            <GeneralSettings v-if="category === 'general'" v-model="draft" />
            <AliyunSettings
              v-else-if="category === 'aliyun'"
              v-model="draft"
              :secret-configured="bootstrap?.aliyunSecretConfigured ?? false"
              :testing="testingAliyun"
              @test="testAliyun"
              @open-api="openAliyunAPI"
              @open-docs="openAliyunDocs"
            />
            <AISettings
              v-else-if="category === 'ai'"
              v-model="draft"
              :key-configured="bootstrap?.aiKeyConfigured ?? false"
              :testing="testingAI"
              :fetching-models="fetchingModels"
              :detected-models="detectedModels"
              @fetch-models="fetchModels"
              @test="testAI"
            />
            <GenerationSettings v-else-if="category === 'generation'" v-model="draft" />
            <LimitsSettings v-else-if="category === 'limits'" v-model="draft" />
            <UpdateSettings
              v-else-if="category === 'update'"
              v-model="draft"
              :bootstrap="bootstrap"
              @toast="(message, kind) => emit('toast', message, kind)"
            />
            <DataSettings
              v-else
              :bootstrap="bootstrap"
              @toast="(message, kind) => emit('toast', message, kind)"
              @restored="emit('restored'); emit('close')"
              @data-changed="emit('data-changed')"
            />
          </div>
        </div>
        <div class="dialog-foot">
          <span class="hint">部分 API 设置变更会暂停当前任务，继续后使用新配置运行。</span>
          <div class="spacer"></div>
          <button class="btn" :disabled="saving" @click="emit('close')">取消</button>
          <button class="btn primary" :disabled="saving" @click="save">
            {{ saving ? "保存中…" : "保存设置" }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
