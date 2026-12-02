<script setup lang="ts">
defineProps<{
  open: boolean;
  title: string;
  message: string;
  confirmText?: string;
  cancelText?: string;
  danger?: boolean;
  busy?: boolean;
}>();
const emit = defineEmits<{
  confirm: [];
  cancel: [];
}>();
</script>

<template>
  <Teleport to="body">
    <div v-if="open" class="modal-mask" @mousedown.self="emit('cancel')">
      <div class="confirm-dialog" role="dialog" aria-modal="true">
        <h3>{{ title }}</h3>
        <p>{{ message }}</p>
        <div class="actions">
          <button class="btn" :disabled="busy" @click="emit('cancel')">{{ cancelText ?? "取消" }}</button>
          <button class="btn" :class="danger ? 'danger' : 'primary'" :disabled="busy" @click="emit('confirm')">
            {{ busy ? "处理中…" : (confirmText ?? "确认") }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
