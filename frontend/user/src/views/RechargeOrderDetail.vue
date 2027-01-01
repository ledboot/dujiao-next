<template>
  <div class="min-h-screen bg-background pt-[76px] pb-12 text-foreground md:pt-24 md:pb-16">
    <div class="theme-container">
      <div class="mb-4 flex items-center justify-between gap-3 md:mb-6">
        <router-link
          to="/me/orders"
          data-yy-action="soft"
          class="inline-flex min-h-11 items-center gap-1.5 rounded-[10px] px-2.5 text-sm font-semibold text-leaf"
        >
          <ArrowLeft class="size-4 shrink-0" :stroke-width="2" aria-hidden="true" />
          <span>{{ t('rechargeOrder.backList') }}</span>
        </router-link>
      </div>

      <!-- Standalone Page Header (loading / not-found states only) -->
      <header v-if="loading || !recharge" class="yunyou-ticket-panel mb-[var(--yy-space)]">
        <div class="yunyou-header-band">
          <h1 class="text-[24px] font-extrabold leading-[31px] tracking-[-0.02em] text-foreground text-balance [overflow-wrap:anywhere] md:text-[32px] md:leading-[40px]">
            <span class="yunyou-kicker" data-heading>{{ t('rechargeOrder.title') }}</span>
          </h1>
          <p class="mt-1.5 text-sm leading-[22px] text-ink-secondary text-pretty">{{ t('rechargeOrder.subtitle') }}</p>
        </div>
        <span class="yunyou-tape" aria-hidden="true" />
      </header>

      <!-- Loading Skeleton -->
      <div v-if="loading" aria-busy="true" class="space-y-[var(--yy-space)]">
        <div class="yunyou-ticket-panel">
          <div class="yunyou-segment space-y-4">
            <div class="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
              <div class="space-y-2">
                <div class="h-3.5 w-24 rounded-sm theme-skeleton" aria-hidden="true"></div>
                <div class="h-5 w-52 rounded-sm theme-skeleton" aria-hidden="true"></div>
              </div>
              <div class="h-8 w-28 rounded-sm theme-skeleton" aria-hidden="true"></div>
            </div>
          </div>
        </div>
        <div class="grid grid-cols-1 gap-[var(--yy-space)] lg:grid-cols-[minmax(0,1fr)_320px] xl:grid-cols-[minmax(0,1fr)_384px] lg:gap-6">
          <div class="yunyou-ticket-panel">
            <div class="yunyou-segment">
              <div class="h-5 w-32 rounded-sm theme-skeleton" aria-hidden="true"></div>
              <div class="mt-4 h-24 w-full rounded-[10px] theme-skeleton" aria-hidden="true"></div>
            </div>
          </div>
          <div class="yunyou-ticket-panel">
            <div class="yunyou-segment space-y-2.5">
              <div class="h-5 w-28 rounded-sm theme-skeleton" aria-hidden="true"></div>
              <div class="mt-4 h-4 w-full rounded-sm theme-skeleton" aria-hidden="true"></div>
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

      <div v-else class="space-y-[var(--yy-space)]">
        <!-- Unified Receipt Header -->
        <header class="yunyou-ticket-panel">
          <div class="yunyou-header-band">
            <div class="grid grid-cols-1 gap-4 md:grid-cols-[minmax(0,1fr)_auto] md:items-end md:gap-4">
              <div class="min-w-0">
                <div class="flex flex-wrap items-center gap-2.5">
                  <h1 class="text-[24px] font-extrabold leading-[31px] tracking-[-0.02em] text-foreground text-balance [overflow-wrap:anywhere] md:text-[32px] md:leading-[40px]">
                    <span class="yunyou-kicker" data-heading>{{ t('rechargeOrder.title') }}</span>
                  </h1>
                  <Badge :variant="rechargeStatusVariant(recharge.status)" size="sm" class="classic:min-h-[26px] classic:rounded-full classic:px-2.5">
                    {{ rechargeStatusText(recharge.status) }}
                  </Badge>
                </div>
                <p class="mt-1.5 text-sm leading-[22px] text-ink-secondary text-pretty">{{ t('rechargeOrder.subtitle') }}</p>
                <div class="mt-3 flex flex-wrap items-center gap-2">
                  <span class="text-xs font-semibold text-ink-secondary">{{ t('personalCenter.wallet.rechargeNoLabel') }}</span>
                  <bdi class="min-w-0 max-w-full font-mono text-base font-bold tabular-nums text-foreground [overflow-wrap:anywhere] md:text-lg">{{ recharge.recharge_no }}</bdi>
                  <button
                    v-if="hasRechargeNo(recharge.recharge_no)"
                    type="button"
                    data-yy-action="soft"
                    class="inline-flex h-11 w-11 shrink-0 items-center justify-center rounded-[10px] border border-border bg-card text-ink-secondary"
                    :aria-label="t('footer.copyValueAria', { label: t('personalCenter.wallet.rechargeNoLabel') })"
                    @click="handleCopyRechargeNo(recharge.recharge_no)"
                  >
                    <Check v-if="rechargeNoCopied" class="size-[18px] text-success" :stroke-width="2" aria-hidden="true" />
                    <Copy v-else class="size-[18px]" :stroke-width="1.75" aria-hidden="true" />
                  </button>
                  <span role="status" :class="rechargeCopyFeedbackClass">
                    {{ rechargeCopyFeedbackText }}
                  </span>
                </div>
                <div class="mt-1.5 text-xs leading-[19px] text-ink-secondary">
                  {{ t('rechargeOrder.createdAtLabel') }}：<span class="font-mono tabular-nums whitespace-nowrap">{{ formatDate(recharge.created_at) }}</span>
                </div>
              </div>

              <div class="flex min-w-0 max-w-full flex-col items-start border-t border-dashed border-[var(--yy-rule)] pt-3 md:items-end md:border-t-0 md:pt-0">
                <span class="text-xs font-semibold text-ink-secondary">{{ t('rechargeOrder.rechargeAmount') }}</span>
                <div
                  tabindex="0"
                  role="region"
                  :aria-label="t('rechargeOrder.rechargeAmount')"
                  class="mt-1 max-w-full overflow-x-auto rounded-sm"
                >
                  <span class="font-mono text-[28px] font-[750] leading-[1.2] tabular-nums whitespace-nowrap text-foreground md:text-[36px]">
                    {{ formatMoney(recharge.amount, recharge.currency) }}
                  </span>
                </div>
              </div>
            </div>
          </div>
          <span class="yunyou-tape" aria-hidden="true" />
        </header>

        <!-- Main Two-Column Content -->
        <div
          class="grid grid-cols-1 gap-[var(--yy-space)] lg:items-start lg:gap-6"
          :class="hasLeftMainContent ? 'lg:grid-cols-[minmax(0,1fr)_320px] xl:grid-cols-[minmax(0,1fr)_384px]' : 'max-w-[520px]'"
        >
          <div v-if="hasLeftMainContent" class="min-w-0 space-y-[var(--yy-space)]">
            <!-- Payment Section (pending only; QR / crypto details stay on light surfaces) -->
            <section v-if="isPending" class="yunyou-ticket-panel">
              <div class="yunyou-segment">
                <h2 class="text-[16px] font-bold leading-[22px] text-foreground md:text-[18px] md:leading-[25px]">
                  <span class="yunyou-kicker" data-heading>{{ t('rechargeOrder.paymentTitle') }}</span>
                </h2>
                <p class="mt-1.5 text-sm leading-[22px] text-ink-secondary text-pretty">
                  {{ t('personalCenter.wallet.pendingHint') }}
                </p>

                <!-- QR Branch 1: QR + Crypto payment details -->
                <div
                  v-if="showQRCode && hasCryptoPaymentDetails"
                  class="mt-5 flex flex-col items-center space-y-5"
                >
                  <CryptoPaymentDetailsCard
                    :details="cryptoPaymentDetails"
                    :wallet-address="cryptoWalletAddress"
                    :copied="walletAddressCopied"
                    button-variant="outline"
                    button-class="font-semibold"
                    @copy="handleCopyWalletAddress"
                  />
                  <div class="w-full rounded-[12px] border border-dashed border-[var(--yy-rule)] bg-secondary p-4 text-center sm:p-5">
                    <div class="mb-3 text-sm font-semibold text-foreground">{{ t('payment.qrTitle') }}</div>
                    <div class="mx-auto flex aspect-square w-[min(100%,200px)] items-center justify-center rounded-[12px] border border-border bg-white p-3 ring-4 ring-[var(--yy-mint)] sm:w-[min(100%,224px)]">
                      <img :src="qrImageUrl" :alt="t('classic.rechargeQr')" class="h-full w-full object-contain" />
                    </div>
                    <div v-if="qrUsingPayLinkFallback" class="mt-3 text-xs leading-[19px] text-ink-secondary">
                      {{ t('payment.qrFallbackHint') }}
                    </div>
                  </div>
                  <CryptoPaymentNotice />
                </div>

                <!-- QR Branch 2: QR only or Crypto details only -->
                <div
                  v-else-if="showQRCode || hasCryptoPaymentDetails"
                  class="mt-5 space-y-5"
                >
                  <div
                    v-if="showQRCode"
                    class="flex flex-col items-center rounded-[12px] border border-dashed border-[var(--yy-rule)] bg-secondary p-4 text-center sm:p-5"
                  >
                    <div class="mb-3 text-sm font-semibold text-foreground">{{ t('payment.qrTitle') }}</div>
                    <div class="mx-auto flex aspect-square w-[min(100%,200px)] items-center justify-center rounded-[12px] border border-border bg-white p-3 ring-4 ring-[var(--yy-mint)] sm:w-[min(100%,224px)]">
                      <img :src="qrImageUrl" :alt="t('classic.rechargeQr')" class="h-full w-full object-contain" />
                    </div>
                    <div v-if="qrUsingPayLinkFallback" class="mt-3 text-xs leading-[19px] text-ink-secondary">
                      {{ t('payment.qrFallbackHint') }}
                    </div>
                  </div>
                  <div v-if="hasCryptoPaymentDetails">
                    <CryptoPaymentDetailsCard
                      :details="cryptoPaymentDetails"
                      :wallet-address="cryptoWalletAddress"
                      :copied="walletAddressCopied"
                      button-variant="outline"
                      button-class="font-semibold"
                      @copy="handleCopyWalletAddress"
                    />
                  </div>
                </div>
              </div>
            </section>

            <!-- Success Banner -->
            <section
              v-if="recharge.status === 'success'"
              role="status"
              class="flex items-start gap-3 rounded-[14px] border border-success/35 bg-success-soft p-5 text-foreground"
            >
              <CheckCircle2 class="mt-0.5 h-5 w-5 shrink-0 text-success" :stroke-width="2" aria-hidden="true" />
              <p class="text-sm font-semibold leading-[22px] text-foreground">{{ t('personalCenter.wallet.rechargeSuccess') }}</p>
            </section>

            <!-- Remark -->
            <section v-if="recharge.remark" class="yunyou-ticket-panel">
              <div class="yunyou-segment">
                <h2 class="mb-2 text-[16px] font-bold leading-[22px] text-foreground md:text-[18px] md:leading-[25px]">
                  <span class="yunyou-kicker" data-heading>{{ t('rechargeOrder.remarkLabel') }}</span>
                </h2>
                <p class="text-sm leading-[22px] text-ink-secondary [overflow-wrap:anywhere] text-pretty">{{ recharge.remark }}</p>
              </div>
            </section>
          </div>

          <!-- Right Sidebar: Deep-Pine Amount Stub (+ single pending action group), Telegram Hint & Timestamps -->
          <aside
            ref="summaryRef"
            class="min-w-0 space-y-[var(--yy-space)]"
            :class="isSummarySticky ? 'lg:sticky lg:top-24' : ''"
          >
            <section class="yunyou-stub">
              <h2 class="mb-4 text-[16px] font-bold leading-[22px] md:text-[18px] md:leading-[25px]">
                <span class="yunyou-kicker" data-heading>{{ t('rechargeOrder.amountTitle') }}</span>
              </h2>
              <div
                tabindex="0"
                role="region"
                :aria-label="t('rechargeOrder.amountTitle')"
                class="max-w-full overflow-x-auto rounded-sm"
              >
                <dl class="space-y-[11px] text-sm">
                  <div class="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1">
                    <dt data-yy-label class="min-w-0 text-[13px] leading-[19px]">{{ t('rechargeOrder.rechargeAmount') }}</dt>
                    <dd class="shrink-0 text-end font-mono text-sm font-medium tabular-nums whitespace-nowrap text-[color:var(--yy-light)]">
                      {{ formatMoney(recharge.amount, recharge.currency) }}
                    </dd>
                  </div>
                  <div v-if="customerFeeApplied" class="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1">
                    <dt data-yy-label class="min-w-0 text-[13px] font-medium leading-[19px]">{{ t('payment.feeAmountLabel') }}</dt>
                    <dd class="shrink-0 text-end font-mono text-sm font-semibold tabular-nums whitespace-nowrap text-[color:var(--yy-light)]">
                      {{ formatMoney(recharge.fee_amount, recharge.currency) }}
                    </dd>
                  </div>
                  <div class="my-3 border-t border-dashed border-[var(--yy-seam)]" aria-hidden="true"></div>
                  <div class="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1">
                    <dt data-yy-label class="min-w-0 text-[13px] font-semibold leading-[19px]">{{ t('personalCenter.wallet.payAmountLabel') }}</dt>
                    <dd data-yy-total class="shrink-0 text-end whitespace-nowrap">
                      {{ formatMoney(recharge.payable_amount, recharge.currency) }}
                    </dd>
                  </div>
                </dl>
              </div>

              <!-- Consolidated Open + Check Action Group (pending only; preserves paymentLinkPresentation.test.ts invariants) -->
              <div v-if="isPending" class="yunyou-cut space-y-2.5 pt-0" data-notch>
                <Button
                  v-if="payLink"
                  type="button"
                  variant="default"
                  data-yy-action="gold"
                  class="yy-submit"
                  @click="handleOpenPayLink"
                >
                  <ExternalLink class="h-4 w-4 shrink-0" :stroke-width="2" aria-hidden="true" />
                  <span>{{ t('payment.openPayLink') }}</span>
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  data-yy-action="inverse"
                  class="w-full font-semibold"
                  :class="!payLink ? 'mt-[17px]' : ''"
                  :disabled="checkingPayment"
                  @click="checkPayment"
                >
                  {{ checkingPayment ? t('personalCenter.wallet.checkingPayStatus') : t('personalCenter.wallet.checkPayStatus') }}
                </Button>
              </div>
            </section>

            <!-- Telegram External Hint below the amount stub on light surface -->
            <div
              v-if="isPending && showTelegramPayHint"
              class="yunyou-ticket-panel px-4 py-3 text-xs leading-[19px] text-ink-secondary"
            >
              {{ t('payment.telegramExternalHint') }}
            </div>

            <section class="yunyou-ticket-panel">
              <div class="yunyou-segment">
                <h2 class="mb-4 text-[16px] font-bold leading-[22px] text-foreground md:text-[18px] md:leading-[25px]">
                  <span class="yunyou-kicker" data-heading>{{ t('rechargeOrder.timeTitle') }}</span>
                </h2>
                <dl class="space-y-[11px] text-sm">
                  <div class="flex items-baseline justify-between gap-3">
                    <dt class="min-w-0 text-[13px] leading-[19px] text-ink-secondary">{{ t('rechargeOrder.createdAtLabel') }}</dt>
                    <dd class="shrink-0 text-end font-mono text-xs tabular-nums whitespace-nowrap text-foreground">
                      {{ formatDate(recharge.created_at) }}
                    </dd>
                  </div>
                  <div v-if="recharge.paid_at" class="flex items-baseline justify-between gap-3">
                    <dt class="min-w-0 text-[13px] leading-[19px] text-ink-secondary">{{ t('rechargeOrder.paidAtLabel') }}</dt>
                    <dd class="shrink-0 text-end font-mono text-xs tabular-nums whitespace-nowrap text-foreground">
                      {{ formatDate(recharge.paid_at) }}
                    </dd>
                  </div>
                  <div v-if="payment?.expires_at" class="flex items-baseline justify-between gap-3">
                    <dt class="min-w-0 text-[13px] leading-[19px] text-ink-secondary">{{ t('payment.expiresAt') }}</dt>
                    <dd class="shrink-0 text-end font-mono text-xs tabular-nums whitespace-nowrap text-foreground">
                      {{ formatDate(payment.expires_at) }}
                    </dd>
                  </div>
                </dl>
              </div>
            </section>
          </aside>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import CryptoPaymentDetailsCard from '@/components/payment/CryptoPaymentDetailsCard.vue'
import CryptoPaymentNotice from '@/components/payment/CryptoPaymentNotice.vue'
import { copyText } from '@/utils/clipboard'
import { useI18n } from 'vue-i18n'
import { ArrowLeft, Check, CheckCircle2, Copy, ExternalLink } from 'lucide-vue-next'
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

const hasLeftMainContent = computed(() =>
  Boolean(isPending.value || recharge.value?.status === 'success' || recharge.value?.remark),
)

const rechargeNoCopied = ref(false)
const rechargeNoCopyError = ref(false)
let rechargeNoCopyTimer: ReturnType<typeof setTimeout> | null = null
let rechargeNoCopySeq = 0

const hasRechargeNo = (value: unknown) => String(value ?? '').trim().length > 0

const resetRechargeNoCopyState = () => {
  rechargeNoCopySeq += 1
  if (rechargeNoCopyTimer) {
    clearTimeout(rechargeNoCopyTimer)
    rechargeNoCopyTimer = null
  }
  rechargeNoCopied.value = false
  rechargeNoCopyError.value = false
}

const handleCopyRechargeNo = async (rawValue: unknown) => {
  const value = String(rawValue ?? '').trim()
  if (!value) return
  const seq = ++rechargeNoCopySeq
  if (rechargeNoCopyTimer) {
    clearTimeout(rechargeNoCopyTimer)
    rechargeNoCopyTimer = null
  }
  rechargeNoCopied.value = false
  rechargeNoCopyError.value = false
  try {
    await copyText(value)
    if (seq !== rechargeNoCopySeq) return
    rechargeNoCopied.value = true
    rechargeNoCopyTimer = setTimeout(() => {
      if (seq !== rechargeNoCopySeq) return
      rechargeNoCopied.value = false
      rechargeNoCopyTimer = null
    }, 1500)
  } catch {
    if (seq !== rechargeNoCopySeq) return
    rechargeNoCopyError.value = true
  }
}

const rechargeCopyFeedbackText = computed(() => {
  if (rechargeNoCopied.value) return t('payment.copied')
  if (rechargeNoCopyError.value) return t('payment.copyFailed')
  return ''
})

const rechargeCopyFeedbackClass = computed(() => {
  if (rechargeNoCopied.value) {
    return 'inline-flex items-center rounded-sm bg-success-soft px-2 py-0.5 text-xs font-semibold text-success'
  }
  if (rechargeNoCopyError.value) {
    return 'inline-flex items-center rounded-sm border border-danger/30 bg-danger-soft px-2 py-0.5 text-xs font-semibold text-danger'
  }
  return 'sr-only'
})

watch(
  () => recharge.value?.recharge_no,
  () => {
    resetRechargeNoCopyState()
  },
)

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
  resetRechargeNoCopyState()
  summaryResizeObserver?.disconnect()
  summaryResizeObserver = null
  window.removeEventListener('resize', updateSummarySticky)
})
</script>
