<template>
  <div class="w-full rounded-xl border border-border bg-card p-4 sm:p-5 text-left shadow-sm">
    <div>
      <div
        v-for="(item, index) in details"
        :key="item.key"
        :class="
          item.key === 'amount'
            ? 'my-2.5 flex flex-col gap-1.5 rounded-xl border border-primary/30 bg-primary-soft px-3.5 py-3 sm:flex-row sm:items-center sm:justify-between sm:gap-4'
            : [
                'flex flex-col gap-1 py-2.5 first:pt-0 last:pb-0 sm:flex-row sm:items-center sm:justify-between sm:gap-4',
                !isNextAmount(index) && index < details.length - 1 ? 'border-b border-border' : '',
              ]
        "
      >
        <span
          :class="
            item.key === 'amount'
              ? 'shrink-0 text-base sm:text-lg font-extrabold text-foreground'
              : 'shrink-0 text-sm sm:text-base font-bold text-foreground/80'
          "
        >
          {{ item.label }}
        </span>
        <span
          :class="
            item.key === 'amount'
              ? 'min-w-0 text-2xl sm:text-3xl font-black tracking-tight tabular-nums text-primary break-all sm:text-right'
              : item.key === 'wallet_address'
                ? 'min-w-0 font-mono text-sm sm:text-base font-bold text-foreground break-all sm:text-right'
                : 'min-w-0 text-base sm:text-lg font-extrabold text-foreground break-all sm:text-right'
          "
        >
          {{ item.value }}
          <span v-if="item.detail" class="ml-1.5 text-sm sm:text-base font-semibold text-muted-foreground">({{ item.detail }})</span>
        </span>
      </div>
    </div>
    <div v-if="walletAddress" class="mt-3 flex flex-wrap items-center justify-end gap-2 border-t border-border pt-3">
      <Button type="button" :variant="buttonVariant" size="sm" :class="buttonClass" @click="emit('copy')">
        {{ t('payment.copyWalletAddress') }}
      </Button>
      <span v-if="copied" class="text-xs font-semibold text-success">{{ t('payment.copied') }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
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
