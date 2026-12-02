<script setup lang="ts">
import type { ToastItem } from "../types/ui";

defineProps<{ toasts: ToastItem[] }>();
const emit = defineEmits<{ dismiss: [id: number] }>();
</script>

<template>
  <div class="toast-host">
    <div
      v-for="toast in toasts"
      :key="toast.id"
      class="toast"
      :class="toast.kind"
      @click="emit('dismiss', toast.id)"
    >
      <span>{{ toast.message }}</span>
    </div>
  </div>
</template>
