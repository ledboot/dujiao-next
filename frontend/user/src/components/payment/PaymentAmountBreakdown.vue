<template>
  <div class="yunyou-stub rounded-2xl border border-border bg-secondary p-4 sm:p-5 classic:rounded-[13px] classic:border-0 classic:bg-[var(--yy-pine)] classic:px-4 classic:py-[18px] classic:text-[var(--yy-light)] classic:shadow-none classic:sm:px-4 classic:sm:py-[18px] classic:md:px-6 classic:md:py-[22px]">
    <div data-yy-label class="text-[13px] font-medium text-muted-foreground classic:text-[var(--yy-sub)]">
      {{ t('payment.payableAmountLabel') }}
    </div>
    <div
      :tabindex="isClassicUi ? 0 : undefined"
      :role="isClassicUi ? 'region' : undefined"
      :aria-label="isClassicUi ? t('payment.payableAmountLabel') : undefined"
      class="mt-1 classic:max-w-full classic:overflow-x-auto classic:rounded-sm"
    >
      <span
        data-yy-total
        class="font-mono text-2xl font-bold tabular-nums whitespace-nowrap text-foreground classic:text-[24px] classic:font-[750] classic:leading-[1.25] classic:text-[var(--yy-total)] classic:md:text-[28px]"
      >
        {{ payableAmountDisplay }}
      </span>
    </div>
    <div class="theme-dashed-divider my-4 classic:hidden" aria-hidden="true"></div>
    <dl class="yunyou-cut space-y-3 text-sm classic:space-y-[11px]" data-notch>
      <div class="flex items-baseline justify-between gap-4 classic:flex-wrap classic:gap-x-4 classic:gap-y-1">
        <dt data-yy-label class="min-w-0 text-ink-secondary classic:text-[var(--yy-sub)]">{{ t('orderDetail.amountSubtotal') }}</dt>
        <dd class="shrink-0 classic:ms-auto classic:min-w-0 classic:max-w-full text-end font-mono font-semibold tabular-nums whitespace-nowrap text-foreground classic:text-[var(--yy-light)]">
          <div
            :tabindex="isClassicUi ? 0 : undefined"
            :role="isClassicUi ? 'region' : undefined"
            :aria-label="isClassicUi ? t('orderDetail.amountSubtotal') : undefined"
            class="contents classic:block classic:max-w-full classic:overflow-x-auto classic:rounded-sm"
          >
            {{ formatMoney(orderSubtotalAmount(order), order.currency) }}
          </div>
        </dd>
      </div>
      <div v-if="hasDiscountAmount(order.discount_amount)" class="flex items-baseline justify-between gap-4 classic:flex-wrap classic:gap-x-4 classic:gap-y-1">
        <dt data-yy-label class="min-w-0 text-ink-secondary classic:text-[var(--yy-sub)]">{{ t('orderDetail.amountDiscount') }}</dt>
        <dd class="shrink-0 classic:ms-auto classic:min-w-0 classic:max-w-full text-end font-mono font-medium tabular-nums whitespace-nowrap text-danger classic:text-[var(--yy-light)]">
          <div
            :tabindex="isClassicUi ? 0 : undefined"
            :role="isClassicUi ? 'region' : undefined"
            :aria-label="isClassicUi ? t('orderDetail.amountDiscount') : undefined"
            class="contents classic:block classic:max-w-full classic:overflow-x-auto classic:rounded-sm"
          >
            {{ formatDiscountMoney(order.discount_amount, order.currency) }}
          </div>
        </dd>
      </div>
      <div v-if="hasDiscountAmount(order.promotion_discount_amount)" class="flex items-baseline justify-between gap-4 classic:flex-wrap classic:gap-x-4 classic:gap-y-1">
        <dt data-yy-label class="min-w-0 text-ink-secondary classic:text-[var(--yy-sub)]">{{ t('orderDetail.promotionDiscountLabel') }}</dt>
        <dd class="shrink-0 classic:ms-auto classic:min-w-0 classic:max-w-full text-end font-mono font-medium tabular-nums whitespace-nowrap text-danger classic:text-[var(--yy-light)]">
          <div
            :tabindex="isClassicUi ? 0 : undefined"
            :role="isClassicUi ? 'region' : undefined"
            :aria-label="isClassicUi ? t('orderDetail.promotionDiscountLabel') : undefined"
            class="contents classic:block classic:max-w-full classic:overflow-x-auto classic:rounded-sm"
          >
            {{ formatDiscountMoney(order.promotion_discount_amount, order.currency) }}
          </div>
        </dd>
      </div>
      <div v-if="hasDiscountAmount(order.wholesale_discount_amount)" class="flex items-baseline justify-between gap-4 classic:flex-wrap classic:gap-x-4 classic:gap-y-1">
        <dt data-yy-label class="min-w-0 text-ink-secondary classic:text-[var(--yy-sub)]">{{ t('orderDetail.amountWholesaleDiscount') }}</dt>
        <dd class="shrink-0 classic:ms-auto classic:min-w-0 classic:max-w-full text-end font-mono font-medium tabular-nums whitespace-nowrap text-success classic:text-[var(--yy-light)]">
          <div
            :tabindex="isClassicUi ? 0 : undefined"
            :role="isClassicUi ? 'region' : undefined"
            :aria-label="isClassicUi ? t('orderDetail.amountWholesaleDiscount') : undefined"
            class="contents classic:block classic:max-w-full classic:overflow-x-auto classic:rounded-sm"
          >
            {{ formatDiscountMoney(order.wholesale_discount_amount, order.currency) }}
          </div>
        </dd>
      </div>
      <div v-if="hasDiscountAmount(order.member_discount_amount)" class="flex items-baseline justify-between gap-4 classic:flex-wrap classic:gap-x-4 classic:gap-y-1">
        <dt data-yy-label class="min-w-0 text-ink-secondary classic:text-[var(--yy-sub)]">{{ t('orderDetail.amountMemberDiscount') }}</dt>
        <dd class="shrink-0 classic:ms-auto classic:min-w-0 classic:max-w-full text-end font-mono font-medium tabular-nums whitespace-nowrap text-warning classic:text-[var(--yy-light)]">
          <div
            :tabindex="isClassicUi ? 0 : undefined"
            :role="isClassicUi ? 'region' : undefined"
            :aria-label="isClassicUi ? t('orderDetail.amountMemberDiscount') : undefined"
            class="contents classic:block classic:max-w-full classic:overflow-x-auto classic:rounded-sm"
          >
            {{ formatDiscountMoney(order.member_discount_amount, order.currency) }}
          </div>
        </dd>
      </div>
      <div v-if="order.invoice_requested" class="flex items-baseline justify-between gap-4 classic:flex-wrap classic:gap-x-4 classic:gap-y-1">
        <dt data-yy-label class="min-w-0 text-ink-secondary classic:text-[var(--yy-sub)]">{{ t('checkout.invoiceFeeAmount') }}</dt>
        <dd class="shrink-0 classic:ms-auto classic:min-w-0 classic:max-w-full text-end font-mono font-semibold tabular-nums whitespace-nowrap text-foreground classic:text-[var(--yy-light)]">
          <div
            :tabindex="isClassicUi ? 0 : undefined"
            :role="isClassicUi ? 'region' : undefined"
            :aria-label="isClassicUi ? t('checkout.invoiceFeeAmount') : undefined"
            class="contents classic:block classic:max-w-full classic:overflow-x-auto classic:rounded-sm"
          >
            {{ formatMoney(centsToAmount((amountToCents(order.tax_amount) || 0) + (amountToCents(paymentResult.tax_amount) || 0)), order.currency) }}
          </div>
        </dd>
      </div>
      <div v-if="customerFeeApplied" class="flex items-baseline justify-between gap-4 classic:flex-wrap classic:gap-x-4 classic:gap-y-1 text-warning classic:text-inherit">
        <dt data-yy-label class="min-w-0 font-medium classic:text-[var(--yy-sub)]">{{ t('payment.feeAmountLabel') }}</dt>
        <dd class="shrink-0 classic:ms-auto classic:min-w-0 classic:max-w-full text-end font-mono font-semibold tabular-nums whitespace-nowrap classic:text-[var(--yy-light)]">
          <div
            :tabindex="isClassicUi ? 0 : undefined"
            :role="isClassicUi ? 'region' : undefined"
            :aria-label="isClassicUi ? t('payment.feeAmountLabel') : undefined"
            class="contents classic:block classic:max-w-full classic:overflow-x-auto classic:rounded-sm"
          >
            {{ customerFeeAmountDisplay }}
          </div>
        </dd>
      </div>
      <div v-if="paymentResult.wallet_paid_amount !== undefined" class="flex items-baseline justify-between gap-4 classic:flex-wrap classic:gap-x-4 classic:gap-y-1">
        <dt data-yy-label class="min-w-0 text-ink-secondary classic:text-[var(--yy-sub)]">{{ t('payment.walletDeductLabel') }}</dt>
        <dd class="shrink-0 classic:ms-auto classic:min-w-0 classic:max-w-full text-end font-mono font-medium tabular-nums whitespace-nowrap text-foreground classic:text-[var(--yy-light)]">
          <div
            :tabindex="isClassicUi ? 0 : undefined"
            :role="isClassicUi ? 'region' : undefined"
            :aria-label="isClassicUi ? t('payment.walletDeductLabel') : undefined"
            class="contents classic:block classic:max-w-full classic:overflow-x-auto classic:rounded-sm"
          >
            {{ walletPaidDisplay }}
          </div>
        </dd>
      </div>
      <div v-if="paymentResult.online_pay_amount !== undefined" class="flex items-baseline justify-between gap-4 classic:flex-wrap classic:gap-x-4 classic:gap-y-1">
        <dt data-yy-label class="min-w-0 text-ink-secondary classic:text-[var(--yy-sub)]">{{ t('payment.onlinePayLabel') }}</dt>
        <dd class="shrink-0 classic:ms-auto classic:min-w-0 classic:max-w-full text-end font-mono font-semibold tabular-nums whitespace-nowrap text-foreground classic:text-[var(--yy-light)]">
          <div
            :tabindex="isClassicUi ? 0 : undefined"
            :role="isClassicUi ? 'region' : undefined"
            :aria-label="isClassicUi ? t('payment.onlinePayLabel') : undefined"
            class="contents classic:block classic:max-w-full classic:overflow-x-auto classic:rounded-sm"
          >
            {{ onlinePayDisplay }}
          </div>
        </dd>
      </div>
    </dl>
    <div v-if="pollingActive" role="status" class="mt-4 border-t border-border pt-3 text-xs text-ink-secondary classic:border-dashed classic:border-[var(--yy-seam)] classic:text-[var(--yy-sub)]">
      {{ t('payment.pollingHint') }}
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { getActiveTemplate } from '@/templates/registry'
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
const route = useRoute()
const isClassicUi = computed(() => getActiveTemplate() === 'classic' || route?.meta?.resellerConsole === true)
</script>
