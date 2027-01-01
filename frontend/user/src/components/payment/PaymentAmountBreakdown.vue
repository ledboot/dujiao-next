<template>
  <div class="rounded-2xl border border-border bg-secondary p-4 sm:p-5 classic:rounded-lg classic:bg-card classic:shadow-[var(--ui-shadow-1)]">
    <div class="text-[13px] font-medium text-muted-foreground">{{ t('payment.payableAmountLabel') }}</div>
    <div class="mt-1 font-mono text-2xl font-bold tabular-nums whitespace-nowrap text-foreground">
      {{ payableAmountDisplay }}
    </div>
    <div class="theme-dashed-divider my-4" aria-hidden="true"></div>
    <dl class="space-y-3 text-sm">
      <div class="flex items-baseline justify-between gap-4">
        <dt class="min-w-0 text-ink-secondary">{{ t('orderDetail.amountSubtotal') }}</dt>
        <dd class="shrink-0 text-end font-mono font-semibold tabular-nums whitespace-nowrap text-foreground">
          {{ formatMoney(orderSubtotalAmount(order), order.currency) }}
        </dd>
      </div>
      <div v-if="hasDiscountAmount(order.discount_amount)" class="flex items-baseline justify-between gap-4">
        <dt class="min-w-0 text-ink-secondary">{{ t('orderDetail.amountDiscount') }}</dt>
        <dd class="shrink-0 text-end font-mono font-medium tabular-nums whitespace-nowrap text-danger">
          {{ formatDiscountMoney(order.discount_amount, order.currency) }}
        </dd>
      </div>
      <div v-if="hasDiscountAmount(order.promotion_discount_amount)" class="flex items-baseline justify-between gap-4">
        <dt class="min-w-0 text-ink-secondary">{{ t('orderDetail.promotionDiscountLabel') }}</dt>
        <dd class="shrink-0 text-end font-mono font-medium tabular-nums whitespace-nowrap text-danger">
          {{ formatDiscountMoney(order.promotion_discount_amount, order.currency) }}
        </dd>
      </div>
      <div v-if="hasDiscountAmount(order.wholesale_discount_amount)" class="flex items-baseline justify-between gap-4">
        <dt class="min-w-0 text-ink-secondary">{{ t('orderDetail.amountWholesaleDiscount') }}</dt>
        <dd class="shrink-0 text-end font-mono font-medium tabular-nums whitespace-nowrap text-success">
          {{ formatDiscountMoney(order.wholesale_discount_amount, order.currency) }}
        </dd>
      </div>
      <div v-if="hasDiscountAmount(order.member_discount_amount)" class="flex items-baseline justify-between gap-4">
        <dt class="min-w-0 text-ink-secondary">{{ t('orderDetail.amountMemberDiscount') }}</dt>
        <dd class="shrink-0 text-end font-mono font-medium tabular-nums whitespace-nowrap text-warning">
          {{ formatDiscountMoney(order.member_discount_amount, order.currency) }}
        </dd>
      </div>
      <div v-if="order.invoice_requested" class="flex items-baseline justify-between gap-4">
        <dt class="min-w-0 text-ink-secondary">{{ t('checkout.invoiceFeeAmount') }}</dt>
        <dd class="shrink-0 text-end font-mono font-semibold tabular-nums whitespace-nowrap text-foreground">
          {{ formatMoney(centsToAmount((amountToCents(order.tax_amount) || 0) + (amountToCents(paymentResult.tax_amount) || 0)), order.currency) }}
        </dd>
      </div>
      <div v-if="customerFeeApplied" class="flex items-baseline justify-between gap-4 text-warning">
        <dt class="min-w-0 font-medium">{{ t('payment.feeAmountLabel') }}</dt>
        <dd class="shrink-0 text-end font-mono font-semibold tabular-nums whitespace-nowrap">
          {{ customerFeeAmountDisplay }}
        </dd>
      </div>
      <div v-if="paymentResult.wallet_paid_amount !== undefined" class="flex items-baseline justify-between gap-4">
        <dt class="min-w-0 text-ink-secondary">{{ t('payment.walletDeductLabel') }}</dt>
        <dd class="shrink-0 text-end font-mono font-medium tabular-nums whitespace-nowrap text-foreground">
          {{ walletPaidDisplay }}
        </dd>
      </div>
      <div v-if="paymentResult.online_pay_amount !== undefined" class="flex items-baseline justify-between gap-4">
        <dt class="min-w-0 text-ink-secondary">{{ t('payment.onlinePayLabel') }}</dt>
        <dd class="shrink-0 text-end font-mono font-semibold tabular-nums whitespace-nowrap text-foreground">
          {{ onlinePayDisplay }}
        </dd>
      </div>
    </dl>
    <div v-if="pollingActive" role="status" class="mt-4 border-t border-border pt-3 text-xs text-ink-secondary">
      {{ t('payment.pollingHint') }}
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { amountToCents, centsToAmount } from '../../utils/money'
import { orderSubtotalAmount } from '../../utils/orderAmounts'

defineProps<{
  order: any
  paymentResult: any
  customerFeeApplied: boolean
  customerFeeAmountDisplay: string
  payableAmountDisplay: string
  walletPaidDisplay: string
  onlinePayDisplay: string
  pollingActive: boolean
  formatMoney: (amount?: string, currency?: string) => string
  formatDiscountMoney: (amount?: string, currency?: string) => string
  hasDiscountAmount: (amount?: string) => boolean
}>()

const { t } = useI18n()
</script>
