<template>
  <div class="min-h-screen bg-background pt-[76px] pb-12 text-foreground md:pt-24 md:pb-16">
    <div class="theme-container">
      <header class="mb-6 flex flex-wrap items-start justify-between gap-4">
        <div class="min-w-0">
          <h1 class="text-2xl font-bold tracking-[-0.015em] leading-[1.3] text-foreground text-balance [overflow-wrap:anywhere] md:text-[2rem]">
            {{ t('rechargeOrder.title') }}
          </h1>
          <p class="mt-1.5 text-sm text-ink-secondary text-pretty">{{ t('rechargeOrder.subtitle') }}</p>
        </div>
        <router-link
          to="/me/orders"
          class="theme-link inline-flex min-h-11 shrink-0 items-center text-sm font-medium"
        >
          {{ t('rechargeOrder.backList') }}
        </router-link>
      </header>

      <!-- Loading Skeleton -->
      <div v-if="loading" aria-busy="true" class="space-y-6">
        <div class="space-y-4 rounded-lg border border-border bg-card p-5 shadow-[var(--ui-shadow-1)] md:p-6">
          <div class="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
            <div class="space-y-2">
              <div class="h-3.5 w-24 rounded-sm theme-skeleton" aria-hidden="true"></div>
              <div class="h-5 w-52 rounded-sm theme-skeleton" aria-hidden="true"></div>
            </div>
            <div class="h-7 w-28 rounded-sm theme-skeleton" aria-hidden="true"></div>
          </div>
        </div>
        <div class="grid grid-cols-1 gap-6 lg:grid-cols-[minmax(0,1fr)_320px] xl:grid-cols-[minmax(0,1fr)_384px]">
          <div class="h-44 rounded-lg border border-border bg-card p-5 shadow-[var(--ui-shadow-1)]">
            <div class="h-5 w-32 rounded-sm theme-skeleton" aria-hidden="true"></div>
            <div class="mt-4 h-24 w-full rounded-md theme-skeleton" aria-hidden="true"></div>
          </div>
          <div class="h-44 rounded-lg border border-border bg-card p-5 shadow-[var(--ui-shadow-1)]">
            <div class="h-5 w-28 rounded-sm theme-skeleton" aria-hidden="true"></div>
            <div class="mt-4 space-y-2.5">
              <div class="h-4 w-full rounded-sm theme-skeleton" aria-hidden="true"></div>
              <div class="h-4 w-full rounded-sm theme-skeleton" aria-hidden="true"></div>
            </div>
          </div>
        </div>
      </div>

      <EmptyState
        v-else-if="!recharge"
        icon="alert"
        :title="t('rechargeOrder.notFound')"
        :action-label="t('errorBoundary.retry')"
        @action="loadDetail()"
      />

      <div v-else class="space-y-6">
        <!-- Header Info -->
        <section class="rounded-lg border border-border bg-card p-5 text-card-foreground shadow-[var(--ui-shadow-1)] md:p-6">
          <div class="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
            <div class="min-w-0">
              <div class="flex flex-wrap items-center gap-2.5">
                <Badge :variant="rechargeStatusVariant(recharge.status)" size="sm">
                  {{ rechargeStatusText(recharge.status) }}
                </Badge>
                <span class="text-xs font-medium text-muted-foreground">{{ t('personalCenter.wallet.rechargeNoLabel') }}</span>
              </div>
              <div class="mt-2 font-mono text-base font-bold text-foreground min-w-0 max-w-full [overflow-wrap:anywhere] md:text-lg">
                <bdi>{{ recharge.recharge_no }}</bdi>
              </div>
              <div class="mt-1.5 text-xs text-ink-secondary">
                {{ t('rechargeOrder.createdAtLabel') }}：<span class="font-mono tabular-nums whitespace-nowrap">{{ formatDate(recharge.created_at) }}</span>
              </div>
            </div>
            <div class="flex flex-col items-start border-t border-border pt-4 md:items-end md:border-t-0 md:pt-0">
              <span class="text-xs font-medium text-muted-foreground">{{ t('rechargeOrder.rechargeAmount') }}</span>
              <span class="mt-0.5 font-mono text-2xl font-bold tabular-nums whitespace-nowrap text-foreground">
                {{ formatMoney(recharge.amount, recharge.currency) }}
              </span>
            </div>
          </div>
        </section>

        <!-- Main Two-Column Content -->
        <div class="grid grid-cols-1 gap-6 lg:grid-cols-[minmax(0,1fr)_320px] xl:grid-cols-[minmax(0,1fr)_384px] lg:items-start">
          <div class="min-w-0 space-y-6">
            <!-- Payment Section (pending only) -->
            <section
              v-if="isPending"
              class="rounded-lg border border-border bg-card p-5 text-card-foreground shadow-[var(--ui-shadow-1)] md:p-6"
            >
              <h2 class="text-lg font-bold text-foreground">{{ t('rechargeOrder.paymentTitle') }}</h2>
              <p class="mt-1.5 text-sm text-ink-secondary text-pretty">
                {{ t('personalCenter.wallet.pendingHint') }}
              </p>

              <div
                v-if="showQRCode && hasCryptoPaymentDetails"
                class="mt-5 flex flex-col items-center rounded-lg border border-border bg-secondary p-4 text-center sm:p-6"
              >
                <CryptoPaymentDetailsCard
                  class="mb-5"
                  :details="cryptoPaymentDetails"
                  :wallet-address="cryptoWalletAddress"
                  :copied="walletAddressCopied"
                  button-variant="outline"
                  button-class="font-semibold"
                  @copy="handleCopyWalletAddress"
                />
                <div class="mb-3 text-sm font-semibold text-foreground">{{ t('payment.qrTitle') }}</div>
                <div class="flex h-[200px] w-[200px] items-center justify-center rounded-md border border-border bg-white p-3 sm:h-[224px] sm:w-[224px]">
                  <img :src="qrImageUrl" :alt="t('classic.rechargeQr')" class="h-full w-full object-contain" />
                </div>
                <div v-if="qrUsingPayLinkFallback" class="mt-3 text-xs text-ink-secondary">
                  {{ t('payment.qrFallbackHint') }}
                </div>
                <CryptoPaymentNotice />
                <div class="mt-5 flex w-full flex-col gap-3 sm:w-auto sm:flex-row sm:flex-wrap sm:items-center sm:justify-center">
                  <Button
                    v-if="payLink"
                    type="button"
                    variant="default"
                    class="w-full font-semibold sm:w-auto"
                    @click="handleOpenPayLink"
                  >
                    <ExternalLink class="h-4 w-4" aria-hidden="true" />
                    {{ t('payment.openPayLink') }}
                  </Button>
                  <Button
                    type="button"
                    variant="outline"
                    class="w-full font-semibold sm:w-auto"
                    :disabled="checkingPayment"
                    @click="checkPayment"
                  >
                    {{ checkingPayment ? t('personalCenter.wallet.checkingPayStatus') : t('personalCenter.wallet.checkPayStatus') }}
                  </Button>
                </div>
                <div v-if="showTelegramPayHint" class="mt-3 text-xs text-ink-secondary">
                  {{ t('payment.telegramExternalHint') }}
                </div>
              </div>

              <div v-else class="mt-5 grid grid-cols-1 gap-5 md:grid-cols-2 md:items-start">
                <div
                  v-if="showQRCode"
                  class="flex flex-col items-center rounded-md border border-border bg-secondary p-4 text-center"
                >
                  <div class="mb-3 text-sm font-semibold text-foreground">{{ t('payment.qrTitle') }}</div>
                  <div class="flex h-[200px] w-[200px] items-center justify-center rounded-md border border-border bg-white p-3 sm:h-[224px] sm:w-[224px]">
                    <img :src="qrImageUrl" :alt="t('classic.rechargeQr')" class="h-full w-full object-contain" />
                  </div>
                  <div v-if="qrUsingPayLinkFallback" class="mt-3 text-xs text-ink-secondary">
                    {{ t('payment.qrFallbackHint') }}
                  </div>
                </div>
                <div class="rounded-md border border-border bg-secondary p-4" :class="!showQRCode ? 'md:col-span-2' : ''">
                  <CryptoPaymentDetailsCard
                    v-if="hasCryptoPaymentDetails"
                    class="mb-4"
                    :details="cryptoPaymentDetails"
                    :wallet-address="cryptoWalletAddress"
                    :copied="walletAddressCopied"
                    button-variant="outline"
                    button-class="font-semibold"
                    @copy="handleCopyWalletAddress"
                  />
                  <div class="flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-center">
                    <Button
                      v-if="payLink"
                      type="button"
                      variant="default"
                      class="w-full font-semibold sm:w-auto"
                      @click="handleOpenPayLink"
                    >
                      <ExternalLink class="h-4 w-4" aria-hidden="true" />
                      {{ t('payment.openPayLink') }}
                    </Button>
                    <Button
                      type="button"
                      variant="outline"
                      class="w-full font-semibold sm:w-auto"
                      :disabled="checkingPayment"
                      @click="checkPayment"
                    >
                      {{ checkingPayment ? t('personalCenter.wallet.checkingPayStatus') : t('personalCenter.wallet.checkPayStatus') }}
                    </Button>
                  </div>
                  <div v-if="showTelegramPayHint" class="mt-3 text-xs text-ink-secondary">
                    {{ t('payment.telegramExternalHint') }}
                  </div>
                </div>
              </div>
            </section>

            <!-- Success Banner -->
            <section
              v-if="recharge.status === 'success'"
              role="status"
              class="flex items-start gap-3 rounded-lg border border-success/35 bg-success-soft p-5 text-foreground"
            >
              <CheckCircle2 class="mt-0.5 h-5 w-5 shrink-0 text-success" :stroke-width="2" aria-hidden="true" />
              <p class="text-sm font-semibold text-foreground">{{ t('personalCenter.wallet.rechargeSuccess') }}</p>
            </section>

            <!-- Remark -->
            <section
              v-if="recharge.remark"
              class="rounded-lg border border-border bg-card p-5 text-card-foreground shadow-[var(--ui-shadow-1)] md:p-6"
            >
              <h2 class="mb-2 text-lg font-bold text-foreground">{{ t('rechargeOrder.remarkLabel') }}</h2>
              <p class="text-sm text-ink-secondary [overflow-wrap:anywhere] text-pretty">{{ recharge.remark }}</p>
            </section>
          </div>

          <!-- Right Sidebar: Amount Breakdown & Timestamps -->
          <aside
            ref="summaryRef"
            class="min-w-0 space-y-6"
            :class="isSummarySticky ? 'lg:sticky lg:top-24' : ''"
          >
            <section class="rounded-lg border border-border bg-card p-5 text-card-foreground shadow-[var(--ui-shadow-1)] md:p-6">
              <h2 class="mb-4 text-lg font-bold text-foreground">{{ t('rechargeOrder.amountTitle') }}</h2>
              <div
                tabindex="0"
                role="region"
                :aria-label="t('rechargeOrder.amountTitle')"
                class="max-w-full overflow-x-auto rounded-sm focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
              >
                <dl class="space-y-3 text-sm">
                  <div class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
                    <dt class="text-ink-secondary">{{ t('rechargeOrder.rechargeAmount') }}</dt>
                    <dd class="shrink-0 text-end font-mono font-medium tabular-nums whitespace-nowrap text-foreground">
                      {{ formatMoney(recharge.amount, recharge.currency) }}
                    </dd>
                  </div>
                  <div v-if="customerFeeApplied" class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1 text-warning">
                    <dt class="font-medium">{{ t('payment.feeAmountLabel') }}</dt>
                    <dd class="shrink-0 text-end font-mono font-semibold tabular-nums whitespace-nowrap">
                      {{ formatMoney(recharge.fee_amount, recharge.currency) }}
                    </dd>
                  </div>
                  <div class="theme-dashed-divider my-3" aria-hidden="true"></div>
                  <div class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
                    <dt class="font-semibold text-foreground">{{ t('personalCenter.wallet.payAmountLabel') }}</dt>
                    <dd class="shrink-0 text-end font-mono text-base font-bold tabular-nums whitespace-nowrap text-foreground">
                      {{ formatMoney(recharge.payable_amount, recharge.currency) }}
                    </dd>
                  </div>
                </dl>
              </div>
            </section>

            <section class="rounded-lg border border-border bg-card p-5 text-card-foreground shadow-[var(--ui-shadow-1)] md:p-6">
              <h2 class="mb-4 text-lg font-bold text-foreground">{{ t('rechargeOrder.timeTitle') }}</h2>
              <dl class="space-y-3 text-sm">
                <div class="flex items-baseline justify-between gap-4">
                  <dt class="text-ink-secondary">{{ t('rechargeOrder.createdAtLabel') }}</dt>
                  <dd class="shrink-0 text-end font-mono text-xs tabular-nums whitespace-nowrap text-foreground">
                    {{ formatDate(recharge.created_at) }}
                  </dd>
                </div>
                <div v-if="recharge.paid_at" class="flex items-baseline justify-between gap-4">
                  <dt class="text-ink-secondary">{{ t('rechargeOrder.paidAtLabel') }}</dt>
                  <dd class="shrink-0 text-end font-mono text-xs tabular-nums whitespace-nowrap text-foreground">
                    {{ formatDate(recharge.paid_at) }}
                  </dd>
                </div>
                <div v-if="payment?.expires_at" class="flex items-baseline justify-between gap-4">
                  <dt class="text-ink-secondary">{{ t('payment.expiresAt') }}</dt>
                  <dd class="shrink-0 text-end font-mono text-xs tabular-nums whitespace-nowrap text-foreground">
                    {{ formatDate(payment.expires_at) }}
                  </dd>
                </div>
              </dl>
            </section>
          </aside>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from 'vue'
import CryptoPaymentDetailsCard from '@/components/payment/CryptoPaymentDetailsCard.vue'
import CryptoPaymentNotice from '@/components/payment/CryptoPaymentNotice.vue'
import { useI18n } from 'vue-i18n'
import { CheckCircle2, ExternalLink } from 'lucide-vue-next'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import EmptyState from '../components/EmptyState.vue'
import { useRechargeOrderDetail } from '../composables/useRechargeOrderDetail'

const { t } = useI18n()

const {
  loading, checkingPayment, recharge, payment, walletAddressCopied, qrImageUrl,
  isPending, payLink, showTelegramPayHint, qrUsingPayLinkFallback, showQRCode,
  cryptoWalletAddress, cryptoPaymentDetails, hasCryptoPaymentDetails, customerFeeApplied,
  rechargeStatusText, rechargeStatusVariant, formatMoney, formatDate,
  loadDetail, checkPayment, handleOpenPayLink, handleCopyWalletAddress,
} = useRechargeOrderDetail()

const summaryRef = ref<HTMLElement | null>(null)
const isSummarySticky = ref(false)
let summaryResizeObserver: ResizeObserver | null = null

const updateSummarySticky = () => {
  if (typeof window === 'undefined' || !summaryRef.value) {
    isSummarySticky.value = false
    return
  }
  const height = summaryRef.value.getBoundingClientRect().height
  isSummarySticky.value = height > 0 && height + 96 + 24 <= window.innerHeight
}

watch(
  summaryRef,
  (el) => {
    summaryResizeObserver?.disconnect()
    summaryResizeObserver = null
    if (el && typeof ResizeObserver !== 'undefined') {
      summaryResizeObserver = new ResizeObserver(updateSummarySticky)
      summaryResizeObserver.observe(el)
    }
    updateSummarySticky()
  },
  { flush: 'post' },
)

onMounted(() => {
  window.addEventListener('resize', updateSummarySticky, { passive: true })
  updateSummarySticky()
})

onUnmounted(() => {
  summaryResizeObserver?.disconnect()
  summaryResizeObserver = null
  window.removeEventListener('resize', updateSummarySticky)
})
</script>
