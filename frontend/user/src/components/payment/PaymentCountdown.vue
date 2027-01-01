<template>
  <div
    role="timer"
    class="flex flex-wrap items-center justify-between gap-3 rounded-2xl border px-4 py-3.5 sm:px-5 sm:py-4 classic:min-h-[60px] classic:rounded-[12px] classic:px-4 classic:py-3 classic:sm:px-4 classic:sm:py-3 classic:shadow-none"
    :class="expired
      ? 'border-danger/40 bg-danger-soft text-danger classic:border-danger/40 classic:bg-danger-soft classic:text-danger'
      : 'border-border bg-card text-foreground classic:border-[var(--yy-edge)] classic:bg-[var(--yy-mint)] classic:text-[var(--yy-ink)]'"
  >
    <div class="flex min-w-0 items-center gap-2.5 sm:gap-3">
      <span
        class="flex h-9 w-9 shrink-0 items-center justify-center rounded-md classic:size-8 classic:rounded-[8px]"
        :class="expired
          ? 'bg-card text-danger classic:bg-[var(--yy-panel)] classic:text-danger'
          : 'bg-primary-soft text-leaf classic:bg-[var(--yy-panel)] classic:text-[var(--yy-leaf)]'"
      >
        <Clock class="h-5 w-5 classic:size-[18px]" :stroke-width="1.75" aria-hidden="true" />
      </span>
      <span
        class="text-sm font-semibold sm:text-base classic:text-[14px] classic:leading-[20px] classic:sm:text-[14px]"
        :class="expired ? 'text-danger' : 'text-foreground classic:text-[var(--yy-ink)]'"
      >
        {{ t('payment.countdownLabel') }}
      </span>
    </div>
    <div
      class="shrink-0 whitespace-nowrap font-mono text-2xl font-bold leading-none tabular-nums sm:text-[1.75rem] classic:text-[24px] classic:sm:text-[24px] classic:md:text-[28px]"
      :class="expired ? 'text-danger' : 'text-foreground classic:text-[var(--yy-ink)]'"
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
