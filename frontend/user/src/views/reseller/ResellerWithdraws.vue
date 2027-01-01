<template>
  <div class="space-y-5">
    <ResellerSectionHeader :title="t('resellerConsole.withdraws.title')" :description="t('resellerConsole.withdraws.description')" />

    <Alert
      v-if="alert"
      :variant="pageAlertVariant(alert.level)"
      :class="pageAlertToneClass(alert.level)"
    >
      <AlertDescription>{{ alert.message }}</AlertDescription>
    </Alert>

    <Card class="p-4 sm:p-5">
      <Alert v-if="!withdrawEnabled" class="mb-4 border-warning/30 bg-warning-soft text-warning">
        <AlertDescription>{{ withdrawDisabledReasonText }}</AlertDescription>
      </Alert>

      <div v-if="selectedAvailable !== null" class="mb-4 flex flex-wrap items-center justify-between gap-2 rounded-md border border-border bg-secondary px-4 py-3">
        <span class="text-xs font-medium text-ink-secondary">{{ t('resellerConsole.withdraws.available') }}</span>
        <span class="font-mono text-base font-bold tabular-nums whitespace-nowrap text-foreground">{{ formatResellerConsoleAmount(selectedAvailable, form.currency) }}</span>
      </div>

      <form class="space-y-4" @submit.prevent="onSubmit">
        <!-- Row 1: Amount + Readonly Currency + Readonly Channel -->
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
          <div class="flex min-w-0 flex-col gap-1.5">
            <label for="reseller-withdraw-amount" class="text-sm font-semibold text-foreground">
              {{ t('personalCenter.reseller.withdrawAmountLabel') }}
            </label>
            <Input
              id="reseller-withdraw-amount"
              v-model.trim="form.amount"
              inputmode="decimal"
              class="min-h-11 font-mono tabular-nums text-base sm:text-sm"
              :aria-invalid="amountError || belowMinimum || undefined"
              :aria-describedby="amountDescribedBy"
              :class="amountError || belowMinimum ? 'border-danger' : ''"
              :placeholder="t('personalCenter.reseller.withdrawAmountPlaceholder')"
              :disabled="!withdrawEnabled || submittingWithdraw"
            />
            <span
              v-if="amountError"
              id="reseller-withdraw-amount-error"
              role="alert"
              class="text-xs font-medium text-danger"
            >
              {{ t('resellerConsole.withdraws.exceedAvailable') }}
            </span>
          </div>
          <div class="flex min-w-0 flex-col gap-1.5">
            <label for="reseller-withdraw-currency" class="text-sm font-semibold text-foreground">
              {{ t('personalCenter.reseller.withdrawCurrencyLabel') }}
            </label>
            <Input
              id="reseller-withdraw-currency"
              model-value="CNY"
              readonly
              class="min-h-11 bg-secondary font-mono text-base text-ink-secondary sm:text-sm"
            />
          </div>
          <div class="flex min-w-0 flex-col gap-1.5">
            <label for="reseller-withdraw-channel" class="text-sm font-semibold text-foreground">
              {{ t('personalCenter.reseller.withdrawChannelLabel') }}
            </label>
            <Input
              id="reseller-withdraw-channel"
              model-value="BSC USDT (BEP20)"
              readonly
              class="min-h-11 bg-secondary text-base text-ink-secondary sm:text-sm"
            />
          </div>
        </div>

        <!-- Row 2: Full-width BSC Address -->
        <div class="flex flex-col gap-1.5">
          <label for="reseller-withdraw-account" class="text-sm font-semibold text-foreground">
            {{ t('personalCenter.reseller.withdrawAccountLabel') }}
          </label>
          <Input
            id="reseller-withdraw-account"
            v-model.trim="form.account"
            class="min-h-11 font-mono text-base sm:text-sm"
            :aria-invalid="addressError || undefined"
            :aria-describedby="addressError ? 'reseller-withdraw-account-error' : undefined"
            :class="addressError ? 'border-danger' : ''"
            :placeholder="t('resellerConsole.withdraws.bscAddress')"
            :disabled="!withdrawEnabled || submittingWithdraw"
            required
          />
          <span
            v-if="addressError"
            id="reseller-withdraw-account-error"
            role="alert"
            class="text-xs font-medium text-danger"
          >
            {{ t('resellerConsole.withdraws.addressInvalid') }}
          </span>
        </div>

        <!-- Quote, errors, and estimated USDT before submit -->
        <div class="space-y-2 rounded-md border border-border bg-secondary/50 px-4 py-3 text-sm">
          <p v-if="quote" class="text-ink-secondary">{{ t('resellerConsole.withdraws.rateTip', { markup: quote.markup_amount, percent: Number(quote.markup_percent) > 0 ? ` × (1 + ${quote.markup_percent}%)` : '', rate: quote.rate, minimum: quote.minimum_cny }) }}</p>
          <p v-else role="alert" class="font-medium text-danger">{{ t('resellerConsole.withdraws.rateUnavailable') }}</p>
          <p v-if="belowMinimum" id="reseller-withdraw-minimum-error" role="alert" class="font-medium text-danger">{{ t('resellerConsole.withdraws.minimumTip', { amount: quote?.minimum_cny }) }}</p>
          <p v-if="validAmount && quote" class="font-mono font-semibold tabular-nums text-foreground">{{ t('resellerConsole.withdraws.estimatedUSDT', { amount: estimatedUSDT }) }}</p>
        </div>

        <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <Button
            type="submit"
            class="min-h-11 w-full font-semibold sm:w-auto sm:min-w-40"
            :disabled="submittingWithdraw || !withdrawEnabled || amountError || belowMinimum || addressError || !validAmount || !quote || balanceCurrencies.length === 0"
          >
            {{ submittingWithdraw ? t('personalCenter.reseller.withdrawing') : t('personalCenter.reseller.withdrawSubmit') }}
          </Button>
          <a href="https://www.exchangerate-api.com" target="_blank" rel="noopener noreferrer" class="theme-link text-xs">
            {{ t('classic.rateSource') }}
          </a>
        </div>
      </form>
    </Card>

    <ResellerPageState v-if="withdrawsLoading" loading :title="t('resellerConsole.common.loading')" />
    <ResellerPageState v-else-if="withdraws.length === 0" :title="t('personalCenter.reseller.withdrawEmpty')" :icon="Upload" />

    <template v-else>
      <!-- 桌面表 -->
      <ResellerDataTable class="hidden lg:block">
        <TableHeader>
          <TableRow class="bg-secondary/60">
            <TableHead class="px-4 text-end">{{ t('personalCenter.reseller.withdrawTable.amount') }}</TableHead>
            <TableHead class="px-4">{{ t('personalCenter.reseller.withdrawTable.channel') }}</TableHead>
            <TableHead class="px-4">{{ t('personalCenter.reseller.withdrawTable.status') }}</TableHead>
            <TableHead class="px-4">{{ t('personalCenter.reseller.withdrawTable.createdAt') }}</TableHead>
            <TableHead class="px-4">{{ t('personalCenter.reseller.withdrawTable.processedAt') }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="item in withdraws" :key="item.id">
            <TableCell class="px-4 py-3 text-end font-mono text-sm font-semibold tabular-nums whitespace-nowrap text-foreground">{{ formatResellerConsoleAmount(item.amount, item.currency) }}</TableCell>
            <TableCell class="px-4 py-3 text-xs text-foreground">
              <div class="font-medium">{{ item.channel }}</div>
              <div v-if="item.channel === 'BSC_USDT'" class="mt-1 space-y-0.5 text-xs text-ink-secondary">
                <div class="font-mono tabular-nums">{{ t('resellerConsole.withdraws.estimatedUSDT', { amount: item.estimated_usdt_amount }) }}</div>
                <div class="select-all font-mono [overflow-wrap:anywhere]">{{ item.account }}</div>
              </div>
              <div v-if="Number(item.payout_usdt_amount) > 0" class="mt-1 font-mono font-medium tabular-nums text-success">{{ t('resellerConsole.withdraws.paidUSDT', { amount: item.payout_usdt_amount, rate: item.payout_rate }) }}</div>
            </TableCell>
            <TableCell class="px-4 py-3">
              <ResellerStatusBadge :label="withdrawStatusLabel(item.status)" :tone="withdrawTone(item.status)" />
              <span
                v-if="item.status === RESELLER_WITHDRAW_STATUS_REJECTED && item.reject_reason"
                class="mt-1 block max-w-[16rem] text-xs font-medium text-danger [overflow-wrap:anywhere]"
              >
                {{ t('personalCenter.reseller.withdrawTable.rejectReason') }}：{{ item.reject_reason }}
              </span>
            </TableCell>
            <TableCell class="px-4 py-3 font-mono text-xs tabular-nums whitespace-nowrap text-muted-foreground">{{ formatResellerConsoleDate(item.created_at) }}</TableCell>
            <TableCell class="px-4 py-3 font-mono text-xs tabular-nums whitespace-nowrap text-muted-foreground">{{ formatResellerConsoleDate(item.processed_at) }}</TableCell>
          </TableRow>
        </TableBody>
      </ResellerDataTable>

      <!-- 移动卡片 -->
      <div class="space-y-3 lg:hidden">
        <ResellerRecordCard v-for="item in withdraws" :key="item.id">
          <template #header>
            <span class="font-mono text-sm font-bold tabular-nums whitespace-nowrap text-foreground">{{ formatResellerConsoleAmount(item.amount, item.currency) }}</span>
            <ResellerStatusBadge :label="withdrawStatusLabel(item.status)" :tone="withdrawTone(item.status)" />
          </template>
          <div class="col-span-2">
            <dt class="text-muted-foreground">{{ t('personalCenter.reseller.withdrawTable.channel') }}</dt>
            <dd class="mt-0.5 text-foreground">
              <div class="font-medium">{{ item.channel }}</div>
              <div v-if="item.channel === 'BSC_USDT'" class="mt-1 space-y-0.5 text-xs text-ink-secondary">
                <div class="font-mono tabular-nums">{{ t('resellerConsole.withdraws.estimatedUSDT', { amount: item.estimated_usdt_amount }) }}</div>
                <div class="select-all font-mono [overflow-wrap:anywhere]">{{ item.account }}</div>
              </div>
              <div v-if="Number(item.payout_usdt_amount) > 0" class="mt-1 font-mono font-medium tabular-nums text-success">{{ t('resellerConsole.withdraws.paidUSDT', { amount: item.payout_usdt_amount, rate: item.payout_rate }) }}</div>
            </dd>
          </div>
          <div v-if="item.status === RESELLER_WITHDRAW_STATUS_REJECTED && item.reject_reason" class="col-span-2">
            <dt class="text-muted-foreground">{{ t('personalCenter.reseller.withdrawTable.rejectReason') }}</dt>
            <dd class="mt-0.5 font-medium text-danger [overflow-wrap:anywhere]">{{ item.reject_reason }}</dd>
          </div>
          <div>
            <dt class="text-muted-foreground">{{ t('personalCenter.reseller.withdrawTable.createdAt') }}</dt>
            <dd class="mt-0.5 font-mono tabular-nums text-foreground">{{ formatResellerConsoleDate(item.created_at) }}</dd>
          </div>
          <div>
            <dt class="text-muted-foreground">{{ t('personalCenter.reseller.withdrawTable.processedAt') }}</dt>
            <dd class="mt-0.5 font-mono tabular-nums text-foreground">{{ formatResellerConsoleDate(item.processed_at) }}</dd>
          </div>
        </ResellerRecordCard>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { resellerAPI } from '../../api/reseller'
import { useI18n } from 'vue-i18n'
import { Upload } from 'lucide-vue-next'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import ResellerDataTable from '../../components/reseller-console/ResellerDataTable.vue'
import ResellerPageState from '../../components/reseller-console/ResellerPageState.vue'
import ResellerRecordCard from '../../components/reseller-console/ResellerRecordCard.vue'
import ResellerSectionHeader from '../../components/reseller-console/ResellerSectionHeader.vue'
import ResellerStatusBadge, { type ResellerBadgeTone } from '../../components/reseller-console/ResellerStatusBadge.vue'
import { useResellerFinance } from '../../composables/reseller/useResellerFinance'
import { useConfirmDialog } from '../../composables/useConfirmDialog'
import { RESELLER_WITHDRAW_STATUS_PAID, RESELLER_WITHDRAW_STATUS_PENDING, RESELLER_WITHDRAW_STATUS_REJECTED } from '../../constants/reseller'
import { pageAlertToneClass, pageAlertVariant, type PageAlert } from '../../utils/alerts'
import { formatResellerConsoleAmount, formatResellerConsoleDate } from '../../utils/resellerConsole'
import { getResellerWithdrawDisabledReasonKey, isResellerWithdrawEnabled } from '../../utils/resellerFinance'

const { t } = useI18n()
const { confirm } = useConfirmDialog()
const finance = useResellerFinance()
const { dashboard, balances, withdraws, withdrawsLoading, submittingWithdraw, loadDashboard, loadBalances, loadWithdraws, applyWithdraw } = finance
const alert = ref<PageAlert | null>(null)
const form = reactive({ amount: '', currency: 'CNY', channel: 'BSC_USDT', account: '' })
const quote = ref<{ rate: string; markup_amount: string; markup_percent: string; minimum_cny: string } | null>(null)
const loadQuote = async () => {
  try { const response = await resellerAPI.withdrawExchangeRate(); quote.value = response.data.data }
  catch { quote.value = null }
}
let quoteTimer: ReturnType<typeof setInterval> | undefined
const validAmount = computed(() => /^\d+(\.\d{1,2})?$/.test(form.amount) && Number(form.amount) > 0)
const belowMinimum = computed(() => !!form.amount && !!quote.value && Number(form.amount) < Number(quote.value.minimum_cny))
const addressError = computed(() => !!form.account && (!/^0x[0-9a-fA-F]{40}$/.test(form.account) || /^0x0{40}$/.test(form.account)))
const estimatedUSDT = computed(() => quote.value ? (Math.floor(Number(form.amount) / Number(quote.value.rate) * 100 + 1e-8) / 100).toFixed(2) : '-')

const balanceCurrencies = computed(() => Array.from(new Set(balances.value.map((item) => item.currency).filter((currency) => currency === 'CNY'))))
const withdrawEnabled = computed(() => isResellerWithdrawEnabled(dashboard.value))
const withdrawDisabledReasonText = computed(() => {
  const key = getResellerWithdrawDisabledReasonKey(dashboard.value?.withdraw_disabled_reason)
  return t(`personalCenter.reseller.withdrawDisabledReason.${key}`)
})

const selectedAvailable = computed<number | null>(() => {
  if (!form.currency) return null
  const match = balances.value.find((b) => b.currency === form.currency)
  return match ? Number(match.available_amount) || 0 : null
})

const amountError = computed(() => {
  const amount = Number(form.amount)
  if (!form.amount || Number.isNaN(amount)) return false
  if (selectedAvailable.value === null) return false
  return amount > selectedAvailable.value
})

const amountDescribedBy = computed(() => {
  const ids: string[] = []
  if (amountError.value) ids.push('reseller-withdraw-amount-error')
  if (belowMinimum.value) ids.push('reseller-withdraw-minimum-error')
  return ids.length > 0 ? ids.join(' ') : undefined
})

const onSubmit = async () => {
  await loadQuote()
  if (amountError.value || belowMinimum.value || addressError.value || !form.account || !validAmount.value || !quote.value) return
  const ok = await confirm({
    title: t('resellerConsole.withdraws.confirmTitle'),
    message: t('resellerConsole.withdraws.confirmMessage', { amount: form.amount, currency: form.currency, usdt: estimatedUSDT.value, address: form.account }),
    variant: 'default',
  })
  if (!ok) return
  alert.value = null
  try {
    await applyWithdraw({ ...form })
    form.amount = ''
    form.account = ''
    alert.value = { level: 'success', message: t('personalCenter.common.saveSuccess') }
  } catch (err) {
    // 透传后端细分错误（余额不足/币种不可用/账户冻结等），失败兜底通用文案。
    const message = err instanceof Error && err.message ? err.message : t('personalCenter.common.saveFailed')
    alert.value = { level: 'error', message }
  }
}

const withdrawStatusLabel = (status?: string) => {
  if (status === RESELLER_WITHDRAW_STATUS_PENDING) return t('personalCenter.reseller.withdrawStatus.pending')
  if (status === RESELLER_WITHDRAW_STATUS_REJECTED) return t('personalCenter.reseller.withdrawStatus.rejected')
  if (status === RESELLER_WITHDRAW_STATUS_PAID) return t('personalCenter.reseller.withdrawStatus.paid')
  return status || '-'
}

const withdrawTone = (status?: string): ResellerBadgeTone => {
  if (status === RESELLER_WITHDRAW_STATUS_PAID) return 'success'
  if (status === RESELLER_WITHDRAW_STATUS_PENDING) return 'warning'
  return 'neutral'
}

onMounted(() => {
  void Promise.all([loadDashboard(), loadBalances(), loadWithdraws({ page: 1 }), loadQuote()])
  quoteTimer = setInterval(() => { void loadQuote() }, 60_000)
})
onUnmounted(() => { if (quoteTimer) clearInterval(quoteTimer) })
</script>
