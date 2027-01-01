<template>
  <div class="space-y-6 classic:space-y-[var(--yy-space)]">
    <div
      class="yunyou-ticket-panel rounded-2xl border border-border bg-card p-5 shadow-sm sm:p-6 classic:rounded-[14px] classic:border-[var(--yy-edge)] classic:bg-[var(--yy-panel)] classic:p-[var(--yy-block)_var(--yy-pad)] classic:sm:p-[var(--yy-block)_var(--yy-pad)] classic:shadow-[var(--yy-lift)]"
    >
      <PanelHeading :title="t('personalCenter.affiliate.title')" :description="t('personalCenter.affiliate.subtitle')" :icon="Megaphone">
        <template #actions>
          <Badge variant="accent" size="sm">{{ t('personalCenter.tabs.affiliate') }}</Badge>
        </template>
      </PanelHeading>

      <Alert v-if="panelAlert" class="mb-5" :variant="pageAlertVariant(panelAlert.level)" :class="pageAlertToneClass(panelAlert.level)">
        <AlertDescription>{{ panelAlert.message }}</AlertDescription>
      </Alert>

      <div v-if="loading" class="space-y-3" aria-busy="true">
        <div v-for="idx in 3" :key="idx" aria-hidden="true" class="theme-skeleton h-16 rounded-md border border-border"></div>
      </div>

      <template v-else-if="dashboard?.opened">
        <!-- Classic: mint promotion ticket strip + 4 StatCard-isomorphic KPIs -->
        <div v-if="isClassicUi" class="space-y-4">
          <div class="flex flex-col gap-3 rounded-[12px] border border-dashed border-[var(--yy-control)] bg-[var(--yy-mint)] p-4 sm:flex-row sm:items-center sm:justify-between">
            <div class="min-w-0 flex-1">
              <div class="text-xs font-semibold text-[var(--yy-leaf)]">{{ t('personalCenter.affiliate.affiliateCode') }}</div>
              <div class="mt-1.5 flex flex-wrap items-center gap-2">
                <span class="rounded-[8px] border border-[var(--yy-edge)] bg-[var(--yy-panel)] px-2.5 py-1 font-mono text-sm font-bold text-foreground">
                  {{ dashboard?.affiliate_code || '-' }}
                </span>
              </div>
              <div class="mt-2 font-mono text-xs text-ink-secondary [overflow-wrap:anywhere]">{{ promotionUrl }}</div>
            </div>
            <Button
              type="button"
              variant="outline"
              size="sm"
              data-yy-action="soft"
              class="min-h-11 shrink-0 rounded-[10px] bg-[var(--yy-panel)]"
              @click="copyPromotionUrl"
            >
              {{ t('personalCenter.affiliate.copyPromotionUrl') }}
            </Button>
          </div>

          <div class="grid grid-cols-1 gap-3 min-[360px]:grid-cols-2 sm:gap-4 lg:grid-cols-4">
            <StatCard
              :label="t('personalCenter.affiliate.conversionRate')"
              :value="conversionRateText"
              :hint="t('personalCenter.affiliate.conversionDetail', { clicks: dashboard?.click_count || 0, orders: dashboard?.valid_order_count || 0 })"
              :icon="Percent"
              tone="info"
              mono
            />
            <StatCard
              :label="t('personalCenter.affiliate.pendingCommission')"
              :value="dashboard?.pending_commission || '0.00'"
              :icon="Clock"
              tone="warning"
              mono
            />
            <StatCard
              :label="t('personalCenter.affiliate.availableCommission')"
              :icon="Wallet"
              tone="success"
              mono
            >
              <template #value>
                <span class="text-[var(--yy-leaf)]">{{ dashboard?.available_commission || '0.00' }}</span>
              </template>
            </StatCard>
            <StatCard
              :label="t('personalCenter.affiliate.withdrawnCommission')"
              :value="dashboard?.withdrawn_commission || '0.00'"
              :icon="Banknote"
              tone="neutral"
              mono
            />
          </div>
        </div>

        <!-- Vault: original 3-column grid preserved untouched -->
        <div v-else class="grid grid-cols-1 gap-3 sm:gap-4 md:grid-cols-3">
          <div class="rounded-md border border-border bg-secondary/40 p-4 md:col-span-2">
            <div class="text-xs font-medium text-muted-foreground">{{ t('personalCenter.affiliate.affiliateCode') }}</div>
            <div class="mt-2 flex flex-wrap items-center gap-2">
              <span class="rounded-sm border border-border bg-card px-2.5 py-1.5 font-mono text-sm font-semibold text-foreground">{{ dashboard?.affiliate_code || '-' }}</span>
              <Button type="button" variant="outline" size="sm" @click="copyPromotionUrl">
                {{ t('personalCenter.affiliate.copyPromotionUrl') }}
              </Button>
            </div>
            <div class="mt-3 font-mono text-xs text-ink-secondary [overflow-wrap:anywhere]">{{ promotionUrl }}</div>
          </div>
          <div class="rounded-md border border-border bg-card p-4">
            <div class="text-xs font-medium text-muted-foreground">{{ t('personalCenter.affiliate.conversionRate') }}</div>
            <div class="mt-2 font-mono text-xl font-bold tabular-nums whitespace-nowrap text-foreground">{{ conversionRateText }}</div>
            <div class="mt-1.5 text-xs text-muted-foreground">
              {{ t('personalCenter.affiliate.conversionDetail', { clicks: dashboard?.click_count || 0, orders: dashboard?.valid_order_count || 0 }) }}
            </div>
          </div>
          <div class="rounded-md border border-border bg-card p-4">
            <div class="text-xs font-medium text-muted-foreground">{{ t('personalCenter.affiliate.pendingCommission') }}</div>
            <div class="mt-2 font-mono text-xl font-bold tabular-nums whitespace-nowrap text-foreground">{{ dashboard?.pending_commission || '0.00' }}</div>
          </div>
          <div class="rounded-md border border-border bg-card p-4">
            <div class="text-xs font-medium text-muted-foreground">{{ t('personalCenter.affiliate.availableCommission') }}</div>
            <div class="mt-2 font-mono text-xl font-bold tabular-nums whitespace-nowrap text-leaf">{{ dashboard?.available_commission || '0.00' }}</div>
          </div>
          <div class="rounded-md border border-border bg-card p-4">
            <div class="text-xs font-medium text-muted-foreground">{{ t('personalCenter.affiliate.withdrawnCommission') }}</div>
            <div class="mt-2 font-mono text-xl font-bold tabular-nums whitespace-nowrap text-foreground">{{ dashboard?.withdrawn_commission || '0.00' }}</div>
          </div>
        </div>
      </template>

      <div v-else class="rounded-md border border-dashed border-hairline-strong p-5 classic:rounded-[12px] classic:border-[var(--yy-rule)]">
        <p class="text-sm text-ink-secondary">{{ t('personalCenter.affiliate.notOpened') }}</p>
        <Button type="button" :disabled="opening" class="mt-4 min-h-11 font-semibold classic:min-h-[46px] classic:rounded-[10px]" @click="openAffiliate">
          {{ opening ? t('personalCenter.affiliate.opening') : t('personalCenter.affiliate.openButton') }}
        </Button>
      </div>
    </div>

    <div
      v-if="dashboard?.opened"
      class="yunyou-ticket-panel rounded-2xl border border-border bg-card p-5 shadow-sm sm:p-6 classic:rounded-[14px] classic:border-[var(--yy-edge)] classic:bg-[var(--yy-panel)] classic:p-[var(--yy-block)_var(--yy-pad)] classic:sm:p-[var(--yy-block)_var(--yy-pad)] classic:shadow-[var(--yy-lift)]"
    >
      <div class="classic:border-b classic:border-dashed classic:border-[var(--yy-rule)] classic:pb-3.5">
        <h3 class="text-lg font-bold text-foreground classic:text-[18px] classic:leading-[25px]">
          <span class="yunyou-kicker" data-heading>{{ t('personalCenter.affiliate.withdrawTitle') }}</span>
        </h3>
        <p class="mt-1 text-sm text-ink-secondary">{{ t('personalCenter.affiliate.withdrawSubtitle') }}</p>
      </div>
      <form
        class="mt-5 grid grid-cols-1 gap-4 md:grid-cols-4 classic:mt-4 classic:md:grid-cols-1 classic:lg:grid-cols-3"
        @submit.prevent="handleApplyWithdraw"
      >
        <div class="min-w-0">
          <Label class="mb-2 block text-sm font-semibold classic:mb-1.5 classic:text-[14px] classic:leading-[20px]">
            {{ t('personalCenter.affiliate.withdrawAmountLabel') }}
          </Label>
          <Input
            v-model="withdrawForm.amount"
            type="text"
            inputmode="decimal"
            class="min-h-11 font-mono tabular-nums text-base sm:text-sm classic:min-h-[46px] classic:rounded-[9px] classic:text-[16px]"
            :placeholder="t('personalCenter.affiliate.withdrawAmountPlaceholder')"
          />
        </div>
        <div class="min-w-0">
          <Label class="mb-2 block text-sm font-semibold classic:mb-1.5 classic:text-[14px] classic:leading-[20px]">
            {{ t('personalCenter.affiliate.withdrawChannelLabel') }}
          </Label>
          <Select v-if="channelOptions.length > 0" v-model="withdrawForm.channel">
            <SelectTrigger class="min-h-11 w-full classic:min-h-[46px] classic:rounded-[9px]">
              <SelectValue :placeholder="t('personalCenter.affiliate.withdrawChannelPlaceholder')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem v-for="channel in channelOptions" :key="channel" :value="channel">{{ channel }}</SelectItem>
            </SelectContent>
          </Select>
          <Input
            v-else
            v-model="withdrawForm.channel"
            type="text"
            class="min-h-11 text-base sm:text-sm classic:min-h-[46px] classic:rounded-[9px] classic:text-[16px] classic:md:text-[14px]"
            :placeholder="t('personalCenter.affiliate.withdrawChannelPlaceholder')"
          />
        </div>
        <div class="min-w-0">
          <Label class="mb-2 block text-sm font-semibold classic:mb-1.5 classic:text-[14px] classic:leading-[20px]">
            {{ t('personalCenter.affiliate.withdrawAccountLabel') }}
          </Label>
          <Input
            v-model="withdrawForm.account"
            type="text"
            class="min-h-11 text-base sm:text-sm classic:min-h-[46px] classic:rounded-[9px] classic:text-[16px] classic:md:text-[14px]"
            :placeholder="t('personalCenter.affiliate.withdrawAccountPlaceholder')"
          />
        </div>
        <div class="flex items-end classic:border-t classic:border-dashed classic:border-[var(--yy-rule)] classic:pt-4 classic:lg:col-span-3 classic:lg:justify-end">
          <Button
            type="submit"
            :disabled="submittingWithdraw"
            class="min-h-11 w-full px-5 font-semibold classic:min-h-[46px] classic:rounded-[10px] classic:lg:w-auto"
          >
            {{ submittingWithdraw ? t('personalCenter.affiliate.withdrawing') : t('personalCenter.affiliate.withdrawSubmit') }}
          </Button>
        </div>
      </form>
    </div>

    <div
      v-if="dashboard?.opened"
      class="yunyou-ticket-panel rounded-2xl border border-border bg-card p-5 shadow-sm sm:p-6 classic:rounded-[14px] classic:border-[var(--yy-edge)] classic:bg-[var(--yy-panel)] classic:p-[var(--yy-block)_var(--yy-pad)] classic:sm:p-[var(--yy-block)_var(--yy-pad)] classic:shadow-[var(--yy-lift)]"
    >
      <div class="mb-4 flex flex-wrap items-center justify-between gap-2 classic:border-b classic:border-dashed classic:border-[var(--yy-rule)] classic:pb-3">
        <h3 class="text-lg font-bold text-foreground classic:text-[18px] classic:leading-[25px]">
          <span class="yunyou-kicker" data-heading>{{ t('personalCenter.affiliate.commissionTitle') }}</span>
        </h3>
        <Button type="button" variant="outline" size="sm" data-yy-action="soft" @click="loadCommissions(commissionsPagination.page)">
          {{ t('orders.filters.refresh') }}
        </Button>
      </div>

      <div v-if="commissionsLoading" class="space-y-3" aria-busy="true">
        <div v-for="idx in 3" :key="idx" aria-hidden="true" class="theme-skeleton h-14 rounded-md border border-border"></div>
      </div>
      <div v-else-if="commissions.length === 0" class="rounded-md border border-dashed border-hairline-strong px-4 py-6 text-center text-sm text-ink-secondary classic:rounded-[10px] classic:border-[var(--yy-rule)]">
        {{ t('personalCenter.affiliate.commissionEmpty') }}
      </div>
      <template v-else>
        <div class="space-y-3 md:hidden">
          <article
            v-for="item in commissions"
            :key="item.id"
            class="rounded-md border border-border bg-card p-3.5 classic:rounded-[10px] classic:border-[var(--yy-edge)] classic:p-[14px]"
          >
            <div class="flex items-center justify-between gap-2">
              <Badge :variant="commissionStatusVariant(item.status)" size="sm">
                {{ commissionStatusLabel(item.status) }}
              </Badge>
              <span class="font-mono text-sm font-bold tabular-nums whitespace-nowrap text-foreground">{{ item.commission_amount }}</span>
            </div>
            <div class="mt-2 font-mono text-xs tabular-nums text-muted-foreground">{{ formatDate(item.created_at) }}</div>
          </article>
        </div>

        <div class="hidden overflow-x-auto rounded-md border border-border md:block classic:rounded-[10px] classic:border-[var(--yy-edge)]">
          <Table>
            <TableHeader>
              <TableRow class="bg-secondary/60 classic:min-h-10 classic:border-b classic:border-[var(--yy-edge)] classic:bg-secondary classic:hover:bg-secondary">
                <TableHead class="px-4 classic:h-10 classic:px-3.5 classic:py-2 classic:text-[12px] classic:leading-[18px] classic:font-semibold classic:text-ink-secondary">
                  {{ t('personalCenter.affiliate.table.orderNo') }}
                </TableHead>
                <TableHead class="px-4 text-end classic:h-10 classic:px-3.5 classic:py-2 classic:text-end classic:text-[12px] classic:leading-[18px] classic:font-semibold classic:text-ink-secondary">
                  {{ t('personalCenter.affiliate.table.amount') }}
                </TableHead>
                <TableHead class="px-4 classic:h-10 classic:px-3.5 classic:py-2 classic:text-[12px] classic:leading-[18px] classic:font-semibold classic:text-ink-secondary">
                  {{ t('personalCenter.affiliate.table.status') }}
                </TableHead>
                <TableHead class="px-4 classic:h-10 classic:px-3.5 classic:py-2 classic:text-[12px] classic:leading-[18px] classic:font-semibold classic:text-ink-secondary">
                  {{ t('personalCenter.affiliate.table.createdAt') }}
                </TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow
                v-for="item in commissions"
                :key="item.id"
                class="classic:min-h-[52px] classic:border-b classic:border-dashed classic:border-[var(--yy-rule)] classic:last:border-b-0 classic:hover:bg-secondary/40"
              >
                <TableCell class="px-4 font-mono text-xs text-foreground classic:px-3.5 classic:py-3 classic:text-[13px] classic:leading-[21px]">-</TableCell>
                <TableCell class="px-4 text-end font-mono text-sm font-semibold tabular-nums whitespace-nowrap text-foreground classic:px-3.5 classic:py-3 classic:text-[13px] classic:leading-[21px]">
                  {{ item.commission_amount }}
                </TableCell>
                <TableCell class="px-4 classic:px-3.5 classic:py-3">
                  <Badge :variant="commissionStatusVariant(item.status)" size="sm">
                    {{ commissionStatusLabel(item.status) }}
                  </Badge>
                </TableCell>
                <TableCell class="px-4 font-mono text-xs tabular-nums whitespace-nowrap text-muted-foreground classic:px-3.5 classic:py-3 classic:text-[13px] classic:leading-[21px]">
                  {{ formatDate(item.created_at) }}
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>
      </template>

      <PaginationNav
        :current-page="commissionsPagination.page"
        :total-pages="commissionsPagination.total_page"
        :loading="commissionsLoading"
        :scroll-top="false"
        @change-page="loadCommissions"
      />
    </div>

    <div
      v-if="dashboard?.opened"
      class="yunyou-ticket-panel rounded-2xl border border-border bg-card p-5 shadow-sm sm:p-6 classic:rounded-[14px] classic:border-[var(--yy-edge)] classic:bg-[var(--yy-panel)] classic:p-[var(--yy-block)_var(--yy-pad)] classic:sm:p-[var(--yy-block)_var(--yy-pad)] classic:shadow-[var(--yy-lift)]"
    >
      <div class="mb-4 flex flex-wrap items-center justify-between gap-2 classic:border-b classic:border-dashed classic:border-[var(--yy-rule)] classic:pb-3">
        <h3 class="text-lg font-bold text-foreground classic:text-[18px] classic:leading-[25px]">
          <span class="yunyou-kicker" data-heading>{{ t('personalCenter.affiliate.withdrawRecordTitle') }}</span>
        </h3>
        <Button type="button" variant="outline" size="sm" data-yy-action="soft" @click="loadWithdraws(withdrawsPagination.page)">
          {{ t('orders.filters.refresh') }}
        </Button>
      </div>

      <div v-if="withdrawsLoading" class="space-y-3" aria-busy="true">
        <div v-for="idx in 3" :key="idx" aria-hidden="true" class="theme-skeleton h-14 rounded-md border border-border"></div>
      </div>
      <div v-else-if="withdraws.length === 0" class="rounded-md border border-dashed border-hairline-strong px-4 py-6 text-center text-sm text-ink-secondary classic:rounded-[10px] classic:border-[var(--yy-rule)]">
        {{ t('personalCenter.affiliate.withdrawEmpty') }}
      </div>
      <template v-else>
        <div class="space-y-3 md:hidden">
          <article
            v-for="item in withdraws"
            :key="item.id"
            class="rounded-md border border-border bg-card p-3.5 classic:rounded-[10px] classic:border-[var(--yy-edge)] classic:p-[14px]"
          >
            <div class="flex items-center justify-between gap-2">
              <div class="flex flex-wrap items-center gap-2">
                <Badge :variant="withdrawStatusVariant(item.status)" size="sm">
                  {{ withdrawStatusLabel(item.status) }}
                </Badge>
                <span class="text-xs text-ink-secondary">{{ item.channel }}</span>
              </div>
              <span class="font-mono text-sm font-bold tabular-nums whitespace-nowrap text-foreground">{{ item.amount }}</span>
            </div>
            <div class="mt-2 font-mono text-xs tabular-nums text-muted-foreground">{{ formatDate(item.created_at) }}</div>
          </article>
        </div>

        <div class="hidden overflow-x-auto rounded-md border border-border md:block classic:rounded-[10px] classic:border-[var(--yy-edge)]">
          <Table>
            <TableHeader>
              <TableRow class="bg-secondary/60 classic:min-h-10 classic:border-b classic:border-[var(--yy-edge)] classic:bg-secondary classic:hover:bg-secondary">
                <TableHead class="px-4 text-end classic:h-10 classic:px-3.5 classic:py-2 classic:text-end classic:text-[12px] classic:leading-[18px] classic:font-semibold classic:text-ink-secondary">
                  {{ t('personalCenter.affiliate.withdrawTable.amount') }}
                </TableHead>
                <TableHead class="px-4 classic:h-10 classic:px-3.5 classic:py-2 classic:text-[12px] classic:leading-[18px] classic:font-semibold classic:text-ink-secondary">
                  {{ t('personalCenter.affiliate.withdrawTable.channel') }}
                </TableHead>
                <TableHead class="px-4 classic:h-10 classic:px-3.5 classic:py-2 classic:text-[12px] classic:leading-[18px] classic:font-semibold classic:text-ink-secondary">
                  {{ t('personalCenter.affiliate.withdrawTable.status') }}
                </TableHead>
                <TableHead class="px-4 classic:h-10 classic:px-3.5 classic:py-2 classic:text-[12px] classic:leading-[18px] classic:font-semibold classic:text-ink-secondary">
                  {{ t('personalCenter.affiliate.withdrawTable.createdAt') }}
                </TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow
                v-for="item in withdraws"
                :key="item.id"
                class="classic:min-h-[52px] classic:border-b classic:border-dashed classic:border-[var(--yy-rule)] classic:last:border-b-0 classic:hover:bg-secondary/40"
              >
                <TableCell class="px-4 text-end font-mono text-sm font-semibold tabular-nums whitespace-nowrap text-foreground classic:px-3.5 classic:py-3 classic:text-[13px] classic:leading-[21px]">
                  {{ item.amount }}
                </TableCell>
                <TableCell class="px-4 text-sm text-ink-secondary classic:px-3.5 classic:py-3 classic:text-[13px] classic:leading-[21px]">
                  {{ item.channel }}
                </TableCell>
                <TableCell class="px-4 classic:px-3.5 classic:py-3">
                  <Badge :variant="withdrawStatusVariant(item.status)" size="sm">
                    {{ withdrawStatusLabel(item.status) }}
                  </Badge>
                </TableCell>
                <TableCell class="px-4 font-mono text-xs tabular-nums whitespace-nowrap text-muted-foreground classic:px-3.5 classic:py-3 classic:text-[13px] classic:leading-[21px]">
                  {{ formatDate(item.created_at) }}
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>
      </template>

      <PaginationNav
        :current-page="withdrawsPagination.page"
        :total-pages="withdrawsPagination.total_page"
        :loading="withdrawsLoading"
        :scroll-top="false"
        @change-page="loadWithdraws"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Banknote, Clock, Megaphone, Percent, Wallet } from 'lucide-vue-next'
import { getActiveTemplate } from '@/templates/registry'
import PanelHeading from '../../components/shared/PanelHeading.vue'
import StatCard from '../../components/shared/StatCard.vue'
import { affiliateAPI, type AffiliateCommissionData, type AffiliateDashboardData, type AffiliateWithdrawData } from '../../api'
import {
  AFFILIATE_COMMISSION_STATUS_AVAILABLE,
  AFFILIATE_COMMISSION_STATUS_PENDING_CONFIRM,
  AFFILIATE_COMMISSION_STATUS_REJECTED,
  AFFILIATE_COMMISSION_STATUS_WITHDRAWN,
  AFFILIATE_WITHDRAW_STATUS_PAID,
  AFFILIATE_WITHDRAW_STATUS_PENDING_REVIEW,
  AFFILIATE_WITHDRAW_STATUS_REJECTED,
} from '../../constants/affiliate'
import { useAppStore } from '../../stores/app'
import { pageAlertVariant, pageAlertToneClass, type PageAlert } from '../../utils/alerts'
import type { BadgeTone } from '../../utils/status'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Label } from '@/components/ui/label'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import PaginationNav from '../../components/PaginationNav.vue'

const { t } = useI18n()
const route = useRoute()
const appStore = useAppStore()
const isClassicUi = computed(() => getActiveTemplate() === 'classic' || route.meta.resellerConsole === true)

const loading = ref(true)
const opening = ref(false)
const submittingWithdraw = ref(false)
const commissionsLoading = ref(false)
const withdrawsLoading = ref(false)
const dashboard = ref<AffiliateDashboardData | null>(null)
const panelAlert = ref<PageAlert | null>(null)

const commissions = ref<AffiliateCommissionData[]>([])
const withdraws = ref<AffiliateWithdrawData[]>([])

const commissionsPagination = reactive({
  page: 1,
  page_size: 20,
  total: 0,
  total_page: 1,
})

const withdrawsPagination = reactive({
  page: 1,
  page_size: 20,
  total: 0,
  total_page: 1,
})

const withdrawForm = reactive({
  amount: '',
  channel: '',
  account: '',
})

const channelOptions = computed(() => {
  const channels = appStore.config?.affiliate?.withdraw_channels
  if (!Array.isArray(channels)) return []
  return channels.map((item: any) => String(item || '').trim()).filter(Boolean)
})

const promotionUrl = computed(() => {
  if (!dashboard.value?.affiliate_code) return '-'
  const path = dashboard.value.promotion_path || `/?aff=${dashboard.value.affiliate_code}`
  const origin = typeof window !== 'undefined' ? window.location.origin : ''
  return `${origin}${path}`
})

const conversionRateText = computed(() => {
  const value = Number(dashboard.value?.conversion_rate || 0)
  if (!Number.isFinite(value)) return '0.00%'
  return `${value.toFixed(2)}%`
})

const formatDate = (raw?: string) => {
  if (!raw) return '-'
  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) return raw
  return date.toLocaleString()
}

const loadDashboard = async () => {
  try {
    const response = await affiliateAPI.dashboard()
    dashboard.value = response.data.data || null
  } catch (err: any) {
    panelAlert.value = {
      level: 'error',
      message: err?.message || t('personalCenter.affiliate.errors.loadFailed'),
    }
  }
}

const loadCommissions = async (page = 1) => {
  commissionsLoading.value = true
  try {
    const response = await affiliateAPI.commissions({
      page,
      page_size: commissionsPagination.page_size,
    })
    commissions.value = response.data.data || []
    Object.assign(commissionsPagination, response.data.pagination || commissionsPagination)
  } catch {
    commissions.value = []
  } finally {
    commissionsLoading.value = false
  }
}

const loadWithdraws = async (page = 1) => {
  withdrawsLoading.value = true
  try {
    const response = await affiliateAPI.withdraws({
      page,
      page_size: withdrawsPagination.page_size,
    })
    withdraws.value = response.data.data || []
    Object.assign(withdrawsPagination, response.data.pagination || withdrawsPagination)
  } catch {
    withdraws.value = []
  } finally {
    withdrawsLoading.value = false
  }
}

const reloadOpenedData = async () => {
  if (!dashboard.value?.opened) return
  await Promise.all([loadCommissions(1), loadWithdraws(1)])
}

const initialize = async () => {
  loading.value = true
  panelAlert.value = null
  await appStore.loadConfig()
  await loadDashboard()
  await reloadOpenedData()
  loading.value = false
}

const openAffiliate = async () => {
  opening.value = true
  panelAlert.value = null
  try {
    await affiliateAPI.open()
    await loadDashboard()
    await reloadOpenedData()
    panelAlert.value = {
      level: 'success',
      message: t('personalCenter.affiliate.openSuccess'),
    }
  } catch (err: any) {
    panelAlert.value = {
      level: 'error',
      message: err?.message || t('personalCenter.affiliate.errors.openFailed'),
    }
  } finally {
    opening.value = false
  }
}

const handleApplyWithdraw = async () => {
  panelAlert.value = null
  if (!withdrawForm.amount.trim()) {
    panelAlert.value = {
      level: 'warning',
      message: t('personalCenter.affiliate.errors.withdrawAmountRequired'),
    }
    return
  }
  if (!withdrawForm.channel.trim()) {
    panelAlert.value = {
      level: 'warning',
      message: t('personalCenter.affiliate.errors.withdrawChannelRequired'),
    }
    return
  }
  if (!withdrawForm.account.trim()) {
    panelAlert.value = {
      level: 'warning',
      message: t('personalCenter.affiliate.errors.withdrawAccountRequired'),
    }
    return
  }

  submittingWithdraw.value = true
  try {
    await affiliateAPI.applyWithdraw({
      amount: withdrawForm.amount.trim(),
      channel: withdrawForm.channel.trim(),
      account: withdrawForm.account.trim(),
    })
    withdrawForm.amount = ''
    withdrawForm.account = ''
    panelAlert.value = {
      level: 'success',
      message: t('personalCenter.affiliate.withdrawSuccess'),
    }
    await Promise.all([loadDashboard(), loadWithdraws(1)])
  } catch (err: any) {
    panelAlert.value = {
      level: 'error',
      message: err?.message || t('personalCenter.affiliate.errors.withdrawFailed'),
    }
  } finally {
    submittingWithdraw.value = false
  }
}

const copyPromotionUrl = async () => {
  if (!dashboard.value?.affiliate_code || !promotionUrl.value || promotionUrl.value === '-') return
  try {
    await navigator.clipboard.writeText(promotionUrl.value)
    panelAlert.value = {
      level: 'success',
      message: t('personalCenter.affiliate.copySuccess'),
    }
  } catch {
    panelAlert.value = {
      level: 'error',
      message: t('personalCenter.affiliate.errors.copyFailed'),
    }
  }
}

const commissionStatusLabel = (status?: string) => {
  if (status === AFFILIATE_COMMISSION_STATUS_PENDING_CONFIRM) return t('personalCenter.affiliate.commissionStatus.pendingConfirm')
  if (status === AFFILIATE_COMMISSION_STATUS_AVAILABLE) return t('personalCenter.affiliate.commissionStatus.available')
  if (status === AFFILIATE_COMMISSION_STATUS_REJECTED) return t('personalCenter.affiliate.commissionStatus.rejected')
  if (status === AFFILIATE_COMMISSION_STATUS_WITHDRAWN) return t('personalCenter.affiliate.commissionStatus.withdrawn')
  return status || '-'
}

const commissionStatusVariant = (status?: string): BadgeTone => {
  if (status === AFFILIATE_COMMISSION_STATUS_PENDING_CONFIRM) return 'warning'
  if (status === AFFILIATE_COMMISSION_STATUS_AVAILABLE) return 'success'
  if (status === AFFILIATE_COMMISSION_STATUS_WITHDRAWN) return 'info'
  return 'neutral'
}

const withdrawStatusLabel = (status?: string) => {
  if (status === AFFILIATE_WITHDRAW_STATUS_PENDING_REVIEW) return t('personalCenter.affiliate.withdrawStatus.pendingReview')
  if (status === AFFILIATE_WITHDRAW_STATUS_REJECTED) return t('personalCenter.affiliate.withdrawStatus.rejected')
  if (status === AFFILIATE_WITHDRAW_STATUS_PAID) return t('personalCenter.affiliate.withdrawStatus.paid')
  return status || '-'
}

const withdrawStatusVariant = (status?: string): BadgeTone => {
  if (status === AFFILIATE_WITHDRAW_STATUS_PENDING_REVIEW) return 'warning'
  if (status === AFFILIATE_WITHDRAW_STATUS_PAID) return 'success'
  return 'neutral'
}

onMounted(() => {
  initialize()
})
</script>
