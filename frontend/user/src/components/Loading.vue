<template>
  <transition name="fade">
    <div
      v-if="loading"
      role="status"
      aria-live="polite"
      aria-busy="true"
      class="fixed inset-0 z-[100] flex items-center justify-center theme-overlay"
    >
      <div class="flex flex-col items-center gap-3 rounded-lg border border-border bg-card px-6 py-5 shadow-[var(--ui-shadow-2)]">
        <div class="relative size-8" aria-hidden="true">
          <div class="absolute inset-0 rounded-full border-2 border-border" />
          <div class="absolute inset-0 rounded-full border-2 border-transparent border-t-primary animate-[spin_960ms_linear_infinite]" />
        </div>
        <span class="text-sm font-medium text-foreground">{{ t('common.loading') }}</span>
      </div>
    </div>
  </transition>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

defineProps<{
  loading: boolean
}>()

const { t } = useI18n()
</script>

<style scoped>
.fade-enter-active,
.fade-leave-active {
  transition: opacity var(--ui-duration-normal, 160ms) var(--ui-ease-out, ease);
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
