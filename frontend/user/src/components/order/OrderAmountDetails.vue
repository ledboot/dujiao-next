<template>
  <dl class="space-y-3 text-sm">
    <template v-for="row in rows" :key="row.key">
      <div v-if="row.key === 'payable'" class="theme-dashed-divider my-3" aria-hidden="true"></div>
      <div class="flex items-baseline justify-between gap-4">
        <dt
          class="min-w-0"
          :class="isEmphasizedRow(row.key) ? 'font-semibold text-foreground' : 'text-ink-secondary'"
        >
          {{ row.label }}
        </dt>
        <dd
          v-if="row.text"
          class="min-w-0 text-end font-semibold text-foreground [overflow-wrap:anywhere]"
        >
          {{ row.text }}
        </dd>
        <dd
          v-else
          class="shrink-0 text-end font-mono tabular-nums whitespace-nowrap"
          :class="rowValueClass(row)"
        >
          {{ row.discount ? formatDiscountMoney(row.amount, currency) : formatMoney(row.amount, currency) }}
        </dd>
      </div>
    </template>
  </dl>
</template>

<script setup lang="ts">
import { computed, toRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useOrderDisplayHelpers } from '../../composables/useOrderDisplayHelpers'
import { orderPaidAmount, orderPayableAmount, orderSubtotalAmount } from '../../utils/orderAmounts'

const props = defineProps<{ order: any; fallbackCurrency?: string }>()
const { t } = useI18n()
const { formatMoney, formatDiscountMoney, hasAmount } = useOrderDisplayHelpers(toRef(props, 'order'))
const currency = computed(() => props.order.currency || props.fallbackCurrency)
type AmountRow = { key: string; label: string; amount?: string; discount?: boolean; text?: string }
const isEmphasizedRow = (key: string) => (props.order?.paid_at ? key === 'paid' : key === 'payable')
const rowValueClass = (row: AmountRow) => {
  if (isEmphasizedRow(row.key)) return 'text-base font-bold text-foreground'
  if (row.key === 'wholesale_discount_amount') return 'font-medium text-success'
  if (row.key === 'member_discount_amount') return 'font-medium text-warning'
  if (row.discount) return 'font-medium text-danger'
  if (row.key === 'fee' && hasAmount(row.amount)) return 'font-medium text-warning'
  return 'font-medium text-foreground'
}
const rows = computed<AmountRow[]>(() => {
  const order = props.order
  const result: AmountRow[] = [{ key: 'original', label: t('orderDetail.amountOriginal'), amount: order.original_amount || '0', discount: false }]
  for (const [key, label] of [
    ['discount_amount', 'orderDetail.amountDiscount'],
    ['promotion_discount_amount', 'orderDetail.promotionDiscountLabel'],
    ['wholesale_discount_amount', 'orderDetail.amountWholesaleDiscount'],
    ['member_discount_amount', 'orderDetail.amountMemberDiscount'],
  ]) {
    if (hasAmount(order[key!])) result.push({ key: key!, label: t(label!), amount: order[key!], discount: true })
  }
  if (order.invoice_requested) {
    result.push({
      key: 'invoice',
      label: t('orderDetail.invoiceType'),
      text: order.invoice_type === 'special' ? t('checkout.invoiceSpecial') : t('checkout.invoiceGeneral'),
    })
  }
  result.push(
    { key: 'subtotal', label: t('orderDetail.amountSubtotal'), amount: orderSubtotalAmount(order), discount: false },
    { key: 'fee', label: t('payment.feeAmountLabel'), amount: order.fee_amount || '0', discount: false },
    { key: 'tax', label: t('checkout.invoiceFeeAmount'), amount: order.invoice_tax_amount ?? order.tax_amount ?? '0', discount: false },
    { key: 'payable', label: t('orderDetail.amountPayable'), amount: orderPayableAmount(order), discount: false },
    { key: 'paid', label: t('orderDetail.amountTotal'), amount: orderPaidAmount(order), discount: false },
  )
  for (const [key, label, amount] of [
    ['wallet', 'orderDetail.amountWalletPaid', order.wallet_paid_amount],
    ['online', 'orderDetail.amountOnlinePaid', order.online_payable_amount ?? order.online_paid_amount],
    ['refunded', 'orderDetail.amountRefunded', order.refunded_amount],
  ]) {
    if (hasAmount(amount)) result.push({ key, label: t(label), amount, discount: false })
  }
  return result
})
</script>
