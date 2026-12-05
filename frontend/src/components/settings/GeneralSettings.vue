<script setup lang="ts">
import type { SettingsInput } from "../../api";

const input = defineModel<SettingsInput>({ required: true });
</script>

<template>
  <div>
    <h3 class="settings-section-title">常规设置</h3>
    <p class="settings-section-desc">界面主题、窗口行为和后台托盘策略。开机启动不会自动开始消耗 API。</p>
    <div class="form-grid">
      <div class="field">
        <label>主题</label>
        <select v-model="input.settings.theme" class="select">
          <option value="system">跟随系统</option>
          <option value="light">浅色</option>
          <option value="dark">深色</option>
        </select>
      </div>
      <div class="field">
        <label>启动窗口</label>
        <select v-model="input.settings.startupWindow" class="select">
          <option value="normal">默认打开</option>
          <option value="maximized">最大化</option>
          <option value="minimized">最小化</option>
          <option value="tray">启动后隐藏到托盘</option>
          <option value="last">上次窗口大小和位置</option>
        </select>
        <span class="form-hint">下次启动生效；选择「上次窗口大小和位置」后会记录当前窗口的位置与尺寸。</span>
      </div>
      <div class="field">
        <label>关闭主窗口时</label>
        <select v-model="input.settings.closeBehavior" class="select">
          <option value="tray">隐藏到系统托盘</option>
          <option value="quit">直接退出软件</option>
        </select>
      </div>
      <div class="field">
        <label>最小化时</label>
        <select v-model="input.settings.minimizeBehavior" class="select">
          <option value="taskbar">最小化到任务栏</option>
          <option value="tray">隐藏到系统托盘</option>
        </select>
      </div>
      <div class="field">
        <label>隐藏到托盘后</label>
        <select v-model="input.settings.trayMode" class="select">
          <option value="continue">继续后台挖掘</option>
          <option value="pause">立即暂停挖掘</option>
          <option value="delayed_sleep">指定时间后休眠</option>
        </select>
      </div>
      <div class="field">
        <label>自动休眠时间</label>
        <select
          v-model.number="input.settings.traySleepMinutes"
          class="select"
          :disabled="input.settings.trayMode !== 'delayed_sleep'"
        >
          <option :value="1">1 分钟</option>
          <option :value="5">5 分钟（默认）</option>
          <option :value="10">10 分钟</option>
          <option :value="30">30 分钟</option>
          <option :value="0">永不</option>
        </select>
        <span class="form-hint">休眠会暂停任务并关闭主窗口，仅保留轻量托盘进程。</span>
      </div>
    </div>

    <div class="settings-group">
      <div class="group-title">开机启动</div>
      <div class="check-row">
        <input id="startAtLogin" v-model="input.settings.startAtLogin" type="checkbox" />
        <div>
          <label class="check-label" for="startAtLogin">开机自动启动（当前用户，无需管理员权限）</label>
          <div class="check-desc">默认关闭。开机启动不等于自动开始挖掘，不会自动调用 API。</div>
        </div>
      </div>
      <div class="check-row">
        <input id="silentStartup" v-model="input.settings.silentStartup" type="checkbox" :disabled="!input.settings.startAtLogin" />
        <div>
          <label class="check-label" for="silentStartup">开机启动时静默进入系统托盘</label>
          <div class="check-desc">静默启动不创建主窗口，尽量不占用 WebView 资源；点击托盘图标后恢复界面并保持任务暂停。</div>
        </div>
      </div>
    </div>
  </div>
</template>
