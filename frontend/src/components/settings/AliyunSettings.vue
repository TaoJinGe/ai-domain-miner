<script setup lang="ts">
import type { SettingsInput } from "../../api";
import BaseIcon from "../BaseIcon.vue";

const input = defineModel<SettingsInput>({ required: true });
defineProps<{
  secretConfigured: boolean;
  testing: boolean;
}>();
const emit = defineEmits<{ test: []; "open-api": []; "open-docs": [] }>();
</script>

<template>
  <div>
    <h3 class="settings-section-title">阿里云域名 API</h3>
    <p class="settings-section-desc">仅调用 CheckDomain 查询接口，绝不会自动购买或注册域名。密钥保存在系统凭据管理器。</p>
    <div class="form-grid">
      <div class="field span-2">
        <label>查询通道</label>
        <select v-model="input.settings.aliyun.provider" class="select">
          <option value="aliyun">阿里云 CheckDomain（真实注册状态）</option>
          <option value="mock">模拟查询（仅测试，不反映真实注册状态）</option>
        </select>
        <span v-if="input.settings.aliyun.provider === 'mock'" class="form-hint warn">
          当前为明确标注的模拟模式，结果仅用于流程测试，不得当作真实域名注册状态。
        </span>
      </div>
      <div class="field">
        <label>AccessKey ID</label>
        <input v-model.trim="input.settings.aliyun.accessKeyId" class="input" autocomplete="off" placeholder="LTAI..." />
      </div>
      <div class="field">
        <label>AccessKey Secret</label>
        <input
          v-model="input.aliyunAccessSecret"
          class="input"
          type="password"
          autocomplete="new-password"
          :placeholder="secretConfigured ? '已保存在系统凭据中，留空保持不变' : '输入 AccessKey Secret'"
        />
        <label class="check-row" style="padding: 0">
          <input v-model="input.clearAliyunSecret" type="checkbox" />
          <span class="check-desc">清除已保存的阿里云 Secret</span>
        </label>
        <span class="form-hint">
          还没有 AccessKey？点击下方「获取 API（AccessKey）」，在阿里云控制台创建后只填 CheckDomain 所需的最小权限密钥。
        </span>      </div>
      <div class="field">
        <label>Endpoint</label>
        <input v-model.trim="input.settings.aliyun.endpoint" class="input" placeholder="domain.aliyuncs.com" />
      </div>
      <div class="field">
        <label>Region</label>
        <input v-model.trim="input.settings.aliyun.region" class="input" placeholder="cn-hangzhou" />
      </div>
      <div class="field">
        <label>每秒查询次数（QPS）</label>
        <input v-model.number="input.settings.aliyun.qps" class="input" type="number" min="0.2" max="100" step="0.5" />
        <span class="form-hint">默认 8 次/秒，请以阿里云当前官方限制为准。</span>
      </div>
      <div class="field">
        <label>查询并发数</label>
        <input v-model.number="input.settings.aliyun.concurrency" class="input" type="number" min="1" max="32" />
      </div>
      <div class="field">
        <label>请求超时（秒）</label>
        <input v-model.number="input.settings.aliyun.timeoutSec" class="input" type="number" min="5" max="120" />
      </div>
    </div>
    <div class="settings-group">
      <button type="button" class="btn" @click="emit('open-api')">
        <BaseIcon name="external" :size="14" />获取 API（AccessKey）
      </button>
      <button type="button" class="btn ghost" @click="emit('open-docs')">
        <BaseIcon name="external" :size="14" />查看 CheckDomain 文档
      </button>
      <button
        type="button"
        class="btn"
        :disabled="testing || input.settings.aliyun.provider === 'mock'"
        @click="emit('test')"
      >
        <BaseIcon name="refresh" :size="14" :class="{ spin: testing }" />
        {{ testing ? "测试中…" : "测试连接" }}
      </button>
      <span v-if="input.settings.aliyun.provider === 'mock'" class="form-hint" style="margin-left: 8px">
        模拟模式无需连接测试。
      </span>
    </div>
  </div>
</template>
