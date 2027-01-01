<template>
  <div class="w-full rounded-xl border border-border bg-card p-4 text-left sm:p-5 classic:rounded-lg classic:shadow-[var(--ui-shadow-1)]">
    <dl>
      <div
        v-for="(item, index) in details"
        :key="item.key"
        :class="
          item.key === 'amount'
            ? 'my-2.5 flex flex-col gap-1.5 rounded-md border border-leaf/30 bg-primary-soft px-3.5 py-3 sm:flex-row sm:items-center sm:justify-between sm:gap-4'
            : [
                'flex flex-col gap-1 py-2.5 first:pt-0 last:pb-0 sm:flex-row sm:items-center sm:justify-between sm:gap-4',
                !isNextAmount(index) && index < details.length - 1 ? 'border-b border-border' : '',
              ]
        "
      >
        <dt
          :class="
            item.key === 'amount'
              ? 'shrink-0 text-sm font-semibold text-foreground sm:text-base'
              : 'shrink-0 text-sm font-medium text-ink-secondary'
          "
        >
          {{ item.label }}
        </dt>
        <dd
          :class="
            item.key === 'amount'
              ? 'min-w-0 max-w-full font-mono text-xl font-bold tabular-nums text-foreground [overflow-wrap:anywhere] sm:text-end sm:text-2xl'
              : item.key === 'wallet_address'
                ? 'min-w-0 max-w-full font-mono text-sm font-semibold text-foreground [overflow-wrap:anywhere] select-all sm:text-end'
                : 'min-w-0 max-w-full text-sm font-semibold text-foreground [overflow-wrap:anywhere] sm:text-end sm:text-base'
          "
        >
          <bdi v-if="item.key === 'wallet_address'">{{ item.value }}</bdi>
          <template v-else>{{ item.value }}</template>
          <span v-if="item.detail" class="ml-1.5 text-sm font-medium text-muted-foreground">({{ item.detail }})</span>
        </dd>
      </div>
    </dl>
    <div v-if="walletAddress" class="mt-3 flex flex-wrap items-center justify-end gap-2.5 border-t border-border pt-3">
      <Button type="button" :variant="buttonVariant" size="sm" :class="buttonClass" @click="emit('copy')">
        <Check v-if="copied" class="h-4 w-4 text-success" :stroke-width="2" aria-hidden="true" />
        <Copy v-else class="h-4 w-4" :stroke-width="1.75" aria-hidden="true" />
        <span>{{ copied ? t('payment.copied') : t('payment.copyWalletAddress') }}</span>
      </Button>
      <span v-if="copied" role="status" class="text-xs font-semibold text-success">{{ t('payment.copied') }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Check, Copy } from 'lucide-vue-next'
import { useI18n } from 'vue-i18n'
import { Button } from '@/components/ui/button'
import type { ButtonVariants } from '@/components/ui/button'

export interface CryptoPaymentDetailItem {
  key: string
  label: string
  value: string
  detail?: string
}

const props = withDefaults(defineProps<{
  details: CryptoPaymentDetailItem[]
  walletAddress?: string
  copied?: boolean
  buttonVariant?: ButtonVariants['variant']
  buttonClass?: string
}>(), {
  walletAddress: '',
  copied: false,
  buttonVariant: 'secondary',
  buttonClass: 'font-semibold',
})

const emit = defineEmits<{
  copy: []
}>()

const { t } = useI18n()

const isNextAmount = (index: number) => props.details[index + 1]?.key === 'amount'
</script>
