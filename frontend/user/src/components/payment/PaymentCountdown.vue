<template>
  <div
    role="timer"
    class="flex flex-wrap items-center justify-between gap-3 rounded-2xl border px-4 py-3.5 sm:px-5 sm:py-4 classic:rounded-lg classic:shadow-[var(--ui-shadow-1)]"
    :class="expired
      ? 'border-danger/40 bg-danger-soft text-danger'
      : 'border-border bg-card text-foreground'"
  >
    <div class="flex min-w-0 items-center gap-2.5 sm:gap-3">
      <span
        class="flex h-9 w-9 shrink-0 items-center justify-center rounded-md"
        :class="expired ? 'bg-card text-danger' : 'bg-primary-soft text-leaf'"
      >
        <Clock class="h-5 w-5" :stroke-width="1.75" aria-hidden="true" />
      </span>
      <span
        class="text-sm font-semibold sm:text-base"
        :class="expired ? 'text-danger' : 'text-foreground'"
      >
        {{ t('payment.countdownLabel') }}
      </span>
    </div>
    <div
      class="shrink-0 whitespace-nowrap font-mono text-2xl font-bold leading-none tabular-nums sm:text-[1.75rem]"
      :class="expired ? 'text-danger' : 'text-foreground'"
    >
      {{ text }}
    </div>
  </div>
</template>

<script setup lang="ts">
import { Clock } from 'lucide-vue-next'
import { useI18n } from 'vue-i18n'

defineProps<{
  text: string
  expired: boolean
}>()

const { t } = useI18n()
</script>
