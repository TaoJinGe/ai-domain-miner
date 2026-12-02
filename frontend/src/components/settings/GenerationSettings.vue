<script setup lang="ts">
import { computed } from "vue";
import type { SettingsInput } from "../../api";

const input = defineModel<SettingsInput>({ required: true });

const suffixText = computed({
  get: () => (input.value.settings.ai.suffixes ?? []).join(","),
  set: (value: string) => {
    input.value.settings.ai.suffixes = value
      .split(/[,，\s]+/)
      .map((part) => part.trim())
      .filter(Boolean);
  },
});
</script>

<template>
  <div>
    <h3 class="settings-section-title">生成规则</h3>
    <p class="settings-section-desc">这些限制由 Go 后端强制执行，不依赖模型是否遵守。国际化域名会转换为 Punycode 后再查询。</p>
    <div class="form-grid">
      <div class="field span-2">
        <label>允许的域名后缀（逗号分隔）</label>
        <input v-model="suffixText" class="input" placeholder=".com,.io,.ai" />
        <span class="form-hint">默认 .com。不在列表中的后缀会被直接过滤，不会进入查询队列。</span>
      </div>
      <div class="field">
        <label>前缀最短字符数</label>
        <input v-model.number="input.settings.ai.minPrefixLen" class="input" type="number" min="1" max="63" />
      </div>
      <div class="field">
        <label>前缀最长字符数</label>
        <input v-model.number="input.settings.ai.maxPrefixLen" class="input" type="number" min="1" max="63" />
      </div>
      <div class="field span-2">
        <label class="check-row" style="padding: 0">
          <input v-model="input.settings.ai.allowDigits" type="checkbox" />
          <span class="check-label">允许前缀包含数字</span>
        </label>
        <label class="check-row" style="padding: 2px 0 0">
          <input v-model="input.settings.ai.allowHyphens" type="checkbox" />
          <span class="check-label">允许前缀包含连字符（-）</span>
        </label>
      </div>
      <div class="field span-2">
        <label>自定义生成提示词（可选）</label>
        <textarea
          v-model="input.settings.ai.customGeneratePrompt"
          class="textarea"
          rows="4"
          placeholder="附加命名方向、品牌语气、必须避免的词根等。会追加到内置生成提示词之后。"
        ></textarea>
      </div>
      <div class="field span-2">
        <label>自定义评分提示词（可选）</label>
        <textarea
          v-model="input.settings.ai.customScorePrompt"
          class="textarea"
          rows="4"
          placeholder="附加评分侧重点或行业判断标准。生成与评分始终使用相互独立的系统提示词。"
        ></textarea>
      </div>
    </div>
    <p class="form-hint" style="margin-top: 13px">
      每轮生成数量、评分数量、二次复核与模型配置在「AI 接口」分类中设置。
    </p>
  </div>
</template>
