<template>
  <div role="note" class="mt-4 w-full max-w-xl rounded-xl border border-warning/45 bg-warning-soft p-4 text-center text-foreground classic:rounded-[10px] classic:border-warning/40 classic:p-4">
    <div class="flex items-center justify-center gap-2 text-sm font-bold text-warning classic:leading-[21px]">
      <TriangleAlert class="h-5 w-5 shrink-0" :stroke-width="1.75" aria-hidden="true" />
      <p>{{ t('payment.pay502AmountNoticeTitle') }}</p>
    </div>
    <p class="my-2 font-mono text-2xl font-bold tabular-nums text-foreground [overflow-wrap:anywhere] sm:text-3xl classic:my-2 classic:text-[24px] classic:leading-[1.25] classic:sm:text-[24px] classic:md:text-[30px]">{{ amount }}</p>
    <p class="mb-1.5 text-sm font-semibold text-foreground text-pretty classic:text-[14px] classic:leading-[22px]">{{ t('payment.pay502ValidityHint') }}</p>
    <p class="text-sm leading-relaxed text-ink-secondary text-pretty classic:text-[14px] classic:leading-[22px]">{{ t('payment.pay502AmountNoticeHint') }}</p>
  </div>
</template>

<script setup lang="ts">
import { TriangleAlert } from 'lucide-vue-next'
import { useI18n } from 'vue-i18n'

defineProps<{ amount: string }>()
const { t } = useI18n()
</script>
