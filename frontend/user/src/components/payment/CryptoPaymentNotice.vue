<template>
  <div role="note" class="mt-4 w-full overflow-hidden rounded-xl border border-warning/40 bg-warning-soft text-left text-sm leading-relaxed text-foreground classic:rounded-[10px] classic:border-warning/35 classic:border-l-[3px] classic:border-l-warning classic:bg-warning-soft">
    <div class="flex items-start gap-3 border-b border-warning/25 px-4 py-3.5 classic:border-dashed classic:border-warning/40 classic:px-[14px] classic:py-[12px]">
      <TriangleAlert class="mt-0.5 h-5 w-5 shrink-0 text-warning" :stroke-width="1.75" aria-hidden="true" />
      <div class="min-w-0">
        <p class="text-sm font-bold text-warning sm:text-base classic:text-[14px] classic:leading-[21px] classic:sm:text-[14px] classic:sm:leading-[21px]">{{ t('payment.cryptoNoticeTitle') }}</p>
        <p class="mt-1 font-semibold text-foreground text-pretty classic:text-[14px] classic:leading-[22px]">{{ t('payment.cryptoArrivalNotice') }}</p>
      </div>
    </div>
    <div class="space-y-3 p-4 classic:space-y-2.5 classic:px-[14px] classic:py-[12px]">
      <p class="font-medium text-foreground text-pretty classic:text-[14px] classic:leading-[22px]">{{ t('payment.cryptoGasNotice') }}</p>
      <p class="rounded-md border border-warning/25 bg-card p-3 text-xs leading-relaxed text-ink-secondary sm:text-sm text-pretty classic:rounded-[8px] classic:border-warning/30 classic:bg-[var(--yy-panel)] classic:px-3 classic:py-2.5 classic:text-[13px] classic:leading-[21px] classic:sm:text-[13px] classic:sm:leading-[21px] classic:text-[var(--yy-ink)]">
        {{ t('payment.cryptoGasExample') }}
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { TriangleAlert } from 'lucide-vue-next'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
</script>
