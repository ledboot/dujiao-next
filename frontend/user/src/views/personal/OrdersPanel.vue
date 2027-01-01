<template>
  <div class="space-y-5 classic:space-y-[var(--yy-space)]">
    <PanelHeading :title="t('orders.title')" :description="t('orders.subtitle')" :icon="ShoppingBag">
      <template #actions>
        <Badge variant="neutral" size="sm" class="font-mono tabular-nums">
          {{ t('orders.pageInfo', { page: activePagination.page, total: activePagination.total_page }) }}
        </Badge>
        <Button as-child variant="outline" size="sm" data-yy-action="soft">
          <router-link to="/products">{{ t('orders.continueShopping') }}</router-link>
        </Button>
      </template>
    </PanelHeading>

    <!-- Tab 切换 -->
    <div
      :class="isClassicUi
        ? 'yunyou-tabs'
        : 'grid grid-cols-2 rounded-xl border border-border bg-card p-1'"
    >
      <button
        type="button"
        :data-yy-action="isClassicUi ? undefined : 'pill'"
        :aria-pressed="activeTab === 'product'"
        :class="isClassicUi
          ? 'yunyou-tab'
          : [
              'relative min-h-11 rounded-lg px-3 py-2 text-center text-sm font-semibold transition-[background-color,color] duration-[var(--ui-duration-fast)]',
              activeTab === 'product'
                ? 'bg-primary text-primary-foreground'
                : 'text-ink-secondary hover:bg-secondary hover:text-foreground',
            ]"
        @click="switchTab('product')"
      >
        {{ t('orders.tabs.product') }}
      </button>
      <button
        type="button"
        :data-yy-action="isClassicUi ? undefined : 'pill'"
        :aria-pressed="activeTab === 'recharge'"
        :class="isClassicUi
          ? 'yunyou-tab'
          : [
              'relative min-h-11 rounded-lg px-3 py-2 text-center text-sm font-semibold transition-[background-color,color] duration-[var(--ui-duration-fast)]',
              activeTab === 'recharge'
                ? 'bg-primary text-primary-foreground'
                : 'text-ink-secondary hover:bg-secondary hover:text-foreground',
            ]"
        @click="switchTab('recharge')"
      >
        {{ t('orders.tabs.recharge') }}
      </button>
    </div>

    <!-- 普通订单 Tab -->
    <template v-if="activeTab === 'product'">
      <div class="grid grid-cols-2 gap-3 lg:grid-cols-4 classic:grid-cols-1 classic:min-[360px]:grid-cols-2 classic:lg:grid-cols-4">
        <StatCard :label="t('orders.stats.totalMatched')" :value="orderPagination.total" :icon="ShoppingBag" tone="info" mono />
        <StatCard :label="t('orders.stats.currentPage')" :value="orders.length" :icon="Layers" tone="neutral" mono />
        <StatCard :label="t('orders.stats.pendingPayment')" :value="pendingPaymentCount" :icon="Clock" tone="warning" mono />
        <StatCard :label="t('orders.stats.finished')" :value="finishedCount" :icon="CheckCircle2" tone="success" mono />
      </div>

      <div
        class="yunyou-ticket-panel rounded-2xl border border-border bg-card p-4 shadow-sm classic:rounded-[14px] classic:border-[var(--yy-edge)] classic:bg-[var(--yy-panel)] classic:p-4 classic:shadow-[var(--yy-lift)] classic:md:p-5"
      >
        <div class="flex flex-col gap-3 lg:flex-row lg:items-end classic:md:flex-row classic:md:flex-wrap classic:md:items-end">
          <div class="w-full min-w-0 lg:max-w-sm classic:md:min-w-[200px] classic:md:flex-1">
            <Label class="mb-1.5 block text-xs font-semibold text-ink-secondary classic:text-[14px] classic:leading-[20px]">
              {{ t('orders.filters.keyword') }}
            </Label>
            <Input
              v-model="orderFilters.orderNo"
              type="text"
              :placeholder="t('orders.filters.orderNoPlaceholder')"
              class="min-h-11 text-base sm:text-sm classic:min-h-[46px] classic:rounded-[9px] classic:text-[16px] classic:md:text-[14px]"
              @input="handleOrderNoInput"
              @keyup.enter="applyOrderFilters"
            />
          </div>

          <div class="w-full lg:w-56 classic:md:w-48 classic:lg:w-56">
            <Label class="mb-1.5 block text-xs font-semibold text-ink-secondary classic:text-[14px] classic:leading-[20px]">
              {{ t('orders.filters.status') }}
            </Label>
            <Select v-model="orderStatusProxy">
              <SelectTrigger class="min-h-11 w-full classic:min-h-[46px] classic:rounded-[9px]"><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem v-for="item in orderStatusOptions" :key="item.value || 'all'" :value="item.value || 'all'">
                  {{ item.label }}
                </SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div class="flex w-full flex-wrap items-center gap-2 lg:w-auto classic:md:ms-auto classic:md:w-auto classic:md:justify-end">
            <Button type="button" class="min-h-11 font-semibold classic:min-h-[46px] classic:rounded-[10px]" @click="applyOrderFilters">
              {{ t('orders.filters.search') }}
            </Button>
            <Button type="button" variant="outline" data-yy-action="soft" class="min-h-11 font-semibold classic:min-h-[46px] classic:rounded-[10px]" @click="resetOrderFilters">
              {{ t('orders.filters.reset') }}
            </Button>
            <Button type="button" variant="outline" data-yy-action="soft" class="min-h-11 font-semibold classic:min-h-[46px] classic:rounded-[10px]" @click="refreshOrdersCurrentPage">
              {{ t('orders.filters.refresh') }}
            </Button>
          </div>
        </div>

        <div v-if="hasOrderActiveFilters" class="mt-3 text-xs text-muted-foreground">
          {{ t('orders.filters.current', { orderNo: orderFilters.orderNo || t('orders.filters.any'), status: currentOrderStatusLabel }) }}
        </div>
      </div>

      <div v-if="orderLoading" class="space-y-3" aria-busy="true">
        <div v-for="i in 3" :key="i" aria-hidden="true" class="theme-skeleton h-24 rounded-lg border border-border"></div>
      </div>

      <EmptyState
        v-else-if="orders.length === 0"
        icon="order"
        :description="hasOrderActiveFilters ? t('orders.emptyFiltered') : t('orders.empty')"
        :action-label="t('orders.emptyAction')"
        action-to="/products"
      />

      <div v-else class="space-y-3">
        <article
          v-for="order in orders"
          :key="order.order_no"
          class="yunyou-ticket-panel rounded-2xl border border-border bg-card p-5 shadow-sm transition-[border-color,background-color] duration-[var(--ui-duration-fast)] hover:border-hairline-strong sm:p-6 classic:rounded-[14px] classic:border-[var(--yy-edge)] classic:bg-[var(--yy-panel)] classic:p-4 classic:sm:p-4 classic:md:p-5 classic:shadow-[var(--yy-lift)] classic:transition-none classic:hover:border-[var(--yy-edge)]"
        >
          <!-- Classic two-tier ticket card -->
          <template v-if="isClassicUi">
            <div class="flex flex-wrap items-start justify-between gap-2">
              <div class="min-w-0">
                <div class="text-xs text-muted-foreground [overflow-wrap:anywhere]">
                  {{ t('orders.orderNo') }}：<bdi class="font-mono text-ink-secondary">{{ order.order_no }}</bdi>
                </div>
                <div class="mt-1 font-mono text-xs tabular-nums text-muted-foreground">{{ formatDate(order.created_at) }}</div>
              </div>
              <Badge :variant="statusVariant(order.status)" size="sm" class="shrink-0">
                {{ statusLabel(order.status) }}
              </Badge>
            </div>

            <div class="mt-3 flex flex-col gap-3 border-t border-dashed border-[var(--yy-rule)] pt-3 sm:flex-row sm:items-center sm:justify-between">
              <div class="min-w-0">
                <div class="flex flex-wrap items-baseline gap-x-2 gap-y-1">
                  <span class="text-xs text-muted-foreground">{{ t(order.paid_at ? 'orderDetail.amountTotal' : 'orderDetail.amountPayable') }}</span>
                  <span class="font-mono text-lg font-bold tabular-nums whitespace-nowrap text-foreground">{{ formatMoney(orderDisplayAmount(order), order.currency) }}</span>
                </div>
                <div v-if="hasDiscount(order)" class="mt-1.5 flex flex-wrap gap-2 text-xs">
                  <Badge v-if="hasDiscountAmount(order.discount_amount)" variant="success" size="sm" class="font-mono tabular-nums">
                    {{ t('orderDetail.couponDiscountLabel') }}：{{ formatDiscountMoney(order.discount_amount, order.currency) }}
                  </Badge>
                  <Badge v-if="hasDiscountAmount(order.promotion_discount_amount)" variant="danger" size="sm" class="font-mono tabular-nums">
                    {{ t('orderDetail.promotionDiscountLabel') }}：{{ formatDiscountMoney(order.promotion_discount_amount, order.currency) }}
                  </Badge>
                </div>
              </div>
              <div class="flex flex-wrap items-center gap-2">
                <Button as-child variant="outline" size="sm" data-yy-action="soft">
                  <router-link :to="`/orders/${order.order_no}`">{{ t('orders.viewDetails') }}</router-link>
                </Button>
                <Button v-if="order.status === 'pending_payment'" as-child size="sm" data-yy-action="gold">
                  <router-link :to="`/pay?order_no=${order.order_no}`">{{ t('orders.payNow') }}</router-link>
                </Button>
              </div>
            </div>
          </template>

          <!-- Vault card (preserved untouched) -->
          <div v-else class="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
            <div class="min-w-0">
              <div class="text-xs text-muted-foreground [overflow-wrap:anywhere]">
                {{ t('orders.orderNo') }}：<bdi class="font-mono text-ink-secondary">{{ order.order_no }}</bdi>
              </div>
              <div class="mt-2 flex flex-wrap items-baseline gap-x-2 gap-y-1">
                <span class="text-xs text-muted-foreground">{{ t(order.paid_at ? 'orderDetail.amountTotal' : 'orderDetail.amountPayable') }}</span>
                <span class="font-mono text-lg font-bold tabular-nums whitespace-nowrap text-foreground">{{ formatMoney(orderDisplayAmount(order), order.currency) }}</span>
              </div>
              <div v-if="hasDiscount(order)" class="mt-2 flex flex-wrap gap-2 text-xs">
                <Badge v-if="hasDiscountAmount(order.discount_amount)" variant="success" size="sm" class="font-mono tabular-nums">
                  {{ t('orderDetail.couponDiscountLabel') }}：{{ formatDiscountMoney(order.discount_amount, order.currency) }}
                </Badge>
                <Badge v-if="hasDiscountAmount(order.promotion_discount_amount)" variant="danger" size="sm" class="font-mono tabular-nums">
                  {{ t('orderDetail.promotionDiscountLabel') }}：{{ formatDiscountMoney(order.promotion_discount_amount, order.currency) }}
                </Badge>
              </div>
              <div class="mt-2 font-mono text-xs tabular-nums text-muted-foreground">{{ formatDate(order.created_at) }}</div>
            </div>

            <div class="flex flex-wrap items-center gap-2.5">
              <Badge :variant="statusVariant(order.status)" size="sm">
                {{ statusLabel(order.status) }}
              </Badge>
              <Button as-child variant="outline" size="sm">
                <router-link :to="`/orders/${order.order_no}`">{{ t('orders.viewDetails') }}</router-link>
              </Button>
              <Button v-if="order.status === 'pending_payment'" as-child size="sm">
                <router-link :to="`/pay?order_no=${order.order_no}`">{{ t('orders.payNow') }}</router-link>
              </Button>
            </div>
          </div>
        </article>
      </div>

      <PaginationNav
        :current-page="orderPagination.page"
        :total-pages="orderPagination.total_page"
        :loading="orderLoading"
        :scroll-top="false"
        @change-page="changeOrderPage"
      />
    </template>

    <!-- 充值订单 Tab -->
    <template v-if="activeTab === 'recharge'">
      <div class="grid grid-cols-2 gap-3 lg:grid-cols-3 classic:grid-cols-1 classic:min-[360px]:grid-cols-2 classic:lg:grid-cols-3">
        <StatCard :label="t('orders.stats.totalMatched')" :value="rechargePagination.total" :icon="Wallet" tone="info" mono />
        <StatCard :label="t('orders.stats.currentPage')" :value="rechargeOrders.length" :icon="Layers" tone="neutral" mono />
        <StatCard :label="t('orders.stats.pendingPayment')" :value="rechargePendingCount" :icon="Clock" tone="warning" mono />
      </div>

      <div
        class="yunyou-ticket-panel rounded-2xl border border-border bg-card p-4 shadow-sm classic:rounded-[14px] classic:border-[var(--yy-edge)] classic:bg-[var(--yy-panel)] classic:p-4 classic:shadow-[var(--yy-lift)] classic:md:p-5"
      >
        <div class="flex flex-col gap-3 lg:flex-row lg:items-end classic:md:flex-row classic:md:flex-wrap classic:md:items-end">
          <div class="w-full min-w-0 lg:max-w-sm classic:md:min-w-[200px] classic:md:flex-1">
            <Label class="mb-1.5 block text-xs font-semibold text-ink-secondary classic:text-[14px] classic:leading-[20px]">
              {{ t('orders.rechargeFilters.keyword') }}
            </Label>
            <Input
              v-model="rechargeFilters.rechargeNo"
              type="text"
              :placeholder="t('orders.rechargeFilters.rechargeNoPlaceholder')"
              class="min-h-11 text-base sm:text-sm classic:min-h-[46px] classic:rounded-[9px] classic:text-[16px] classic:md:text-[14px]"
              @input="handleRechargeNoInput"
              @keyup.enter="applyRechargeFilters"
            />
          </div>

          <div class="w-full lg:w-56 classic:md:w-48 classic:lg:w-56">
            <Label class="mb-1.5 block text-xs font-semibold text-ink-secondary classic:text-[14px] classic:leading-[20px]">
              {{ t('orders.filters.status') }}
            </Label>
            <Select v-model="rechargeStatusProxy">
              <SelectTrigger class="min-h-11 w-full classic:min-h-[46px] classic:rounded-[9px]"><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem v-for="item in rechargeStatusOptions" :key="item.value || 'all'" :value="item.value || 'all'">
                  {{ item.label }}
                </SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div class="flex w-full flex-wrap items-center gap-2 lg:w-auto classic:md:ms-auto classic:md:w-auto classic:md:justify-end">
            <Button type="button" class="min-h-11 font-semibold classic:min-h-[46px] classic:rounded-[10px]" @click="applyRechargeFilters">
              {{ t('orders.filters.search') }}
            </Button>
            <Button type="button" variant="outline" data-yy-action="soft" class="min-h-11 font-semibold classic:min-h-[46px] classic:rounded-[10px]" @click="resetRechargeFilters">
              {{ t('orders.filters.reset') }}
            </Button>
            <Button type="button" variant="outline" data-yy-action="soft" class="min-h-11 font-semibold classic:min-h-[46px] classic:rounded-[10px]" @click="refreshRechargeCurrentPage">
              {{ t('orders.filters.refresh') }}
            </Button>
          </div>
        </div>
      </div>

      <div v-if="rechargeLoading" class="space-y-3" aria-busy="true">
        <div v-for="i in 3" :key="i" aria-hidden="true" class="theme-skeleton h-24 rounded-lg border border-border"></div>
      </div>

      <EmptyState
        v-else-if="rechargeOrders.length === 0"
        icon="order"
        :description="t('orders.rechargeEmpty')"
        :action-label="t('orders.rechargeEmptyAction')"
        action-to="/me/wallet"
      />

      <div v-else class="space-y-3">
        <article
          v-for="ro in rechargeOrders"
          :key="ro.recharge_no"
          class="yunyou-ticket-panel rounded-2xl border border-border bg-card p-5 shadow-sm transition-[border-color,background-color] duration-[var(--ui-duration-fast)] hover:border-hairline-strong sm:p-6 classic:rounded-[14px] classic:border-[var(--yy-edge)] classic:bg-[var(--yy-panel)] classic:p-4 classic:sm:p-4 classic:md:p-5 classic:shadow-[var(--yy-lift)] classic:transition-none classic:hover:border-[var(--yy-edge)]"
        >
          <!-- Classic two-tier recharge card -->
          <template v-if="isClassicUi">
            <div class="flex flex-wrap items-start justify-between gap-2">
              <div class="min-w-0">
                <div class="text-xs text-muted-foreground [overflow-wrap:anywhere]">
                  {{ t('personalCenter.wallet.rechargeNoLabel') }}：<bdi class="font-mono text-ink-secondary">{{ ro.recharge_no }}</bdi>
                </div>
                <div class="mt-1 font-mono text-xs tabular-nums text-muted-foreground">{{ formatDate(ro.created_at) }}</div>
              </div>
              <Badge :variant="rechargeStatusVariant(ro.status)" size="sm" class="shrink-0">
                {{ rechargeStatusText(ro.status) }}
              </Badge>
            </div>

            <div class="mt-3 flex flex-col gap-3 border-t border-dashed border-[var(--yy-rule)] pt-3 sm:flex-row sm:items-center sm:justify-between">
              <div class="font-mono text-lg font-bold tabular-nums whitespace-nowrap text-foreground">
                {{ formatMoney(ro.amount, ro.currency) }}
              </div>
              <div class="flex flex-wrap items-center gap-2">
                <Button as-child variant="outline" size="sm" data-yy-action="soft">
                  <router-link :to="`/recharge-orders/${ro.recharge_no}`">{{ t('orders.viewDetails') }}</router-link>
                </Button>
                <Button v-if="ro.status === 'pending'" as-child size="sm" data-yy-action="gold">
                  <router-link :to="`/recharge-orders/${ro.recharge_no}`">{{ t('orders.payNow') }}</router-link>
                </Button>
              </div>
            </div>
          </template>

          <!-- Vault recharge card (preserved untouched) -->
          <div v-else class="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
            <div class="min-w-0">
              <div class="text-xs text-muted-foreground [overflow-wrap:anywhere]">
                {{ t('personalCenter.wallet.rechargeNoLabel') }}：<bdi class="font-mono text-ink-secondary">{{ ro.recharge_no }}</bdi>
              </div>
              <div class="mt-2 font-mono text-lg font-bold tabular-nums whitespace-nowrap text-foreground">{{ formatMoney(ro.amount, ro.currency) }}</div>
              <div class="mt-2 font-mono text-xs tabular-nums text-muted-foreground">{{ formatDate(ro.created_at) }}</div>
            </div>

            <div class="flex flex-wrap items-center gap-2.5">
              <Badge :variant="rechargeStatusVariant(ro.status)" size="sm">
                {{ rechargeStatusText(ro.status) }}
              </Badge>
              <Button as-child variant="outline" size="sm">
                <router-link :to="`/recharge-orders/${ro.recharge_no}`">{{ t('orders.viewDetails') }}</router-link>
              </Button>
              <Button v-if="ro.status === 'pending'" as-child size="sm">
                <router-link :to="`/recharge-orders/${ro.recharge_no}`">{{ t('orders.payNow') }}</router-link>
              </Button>
            </div>
          </div>
        </article>
      </div>

      <PaginationNav
        :current-page="rechargePagination.page"
        :total-pages="rechargePagination.total_page"
        :loading="rechargeLoading"
        :scroll-top="false"
        @change-page="changeRechargePage"
      />
    </template>
  </div>
</template>

<script setup lang="ts">
import { orderDisplayAmount } from '../../utils/orderAmounts'
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ShoppingBag, Layers, Clock, CheckCircle2, Wallet } from 'lucide-vue-next'
import { getActiveTemplate } from '@/templates/registry'
import { userOrderAPI } from '../../api'
import { walletAPI } from '../../api/wallet'
import { orderStatusVariant, orderStatusLabel, type BadgeTone } from '../../utils/status'
import { debounceAsync } from '../../utils/debounce'
import { amountToCents } from '../../utils/money'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Input } from '@/components/ui/input'
import EmptyState from '../../components/EmptyState.vue'
import PaginationNav from '../../components/PaginationNav.vue'
import PanelHeading from '../../components/shared/PanelHeading.vue'
import StatCard from '../../components/shared/StatCard.vue'

const { t } = useI18n()
const route = useRoute()
const isClassicUi = computed(() => getActiveTemplate() === 'classic' || route.meta.resellerConsole === true)


// ========== Tab 状态 ==========
const activeTab = ref<'product' | 'recharge'>('product')

const switchTab = (tab: 'product' | 'recharge') => {
  if (activeTab.value === tab) return
  activeTab.value = tab
  if (tab === 'product' && !orderLoaded.value) {
    loadOrders(1)
  }
  if (tab === 'recharge' && !rechargeLoaded.value) {
    loadRechargeOrders(1)
  }
}

const activePagination = computed(() =>
  activeTab.value === 'product' ? orderPagination.value : rechargePagination.value,
)

// ========== 普通订单 ==========
const orderLoading = ref(true)
const orderLoaded = ref(false)
const orders = ref<any[]>([])
const orderPagination = ref({ page: 1, page_size: 20, total: 0, total_page: 1 })
const orderFilters = reactive({ orderNo: '', status: '' })
const orderStats = ref<Record<string, number>>({})

const orderStatusOptions = computed(() => [
  { value: '', label: t('orders.filters.statusAll') },
  { value: 'pending_payment', label: t('order.status.pending_payment') },
  { value: 'paid', label: t('order.status.paid') },
  { value: 'fulfilling', label: t('order.status.fulfilling') },
  { value: 'partially_delivered', label: t('order.status.partially_delivered') },
  { value: 'partially_refunded', label: t('order.status.partially_refunded') },
  { value: 'delivered', label: t('order.status.delivered') },
  { value: 'completed', label: t('order.status.completed') },
  { value: 'expired', label: t('order.status.expired') },
  { value: 'canceled', label: t('order.status.canceled') },
  { value: 'refunded', label: t('order.status.refunded') },
])

const hasOrderActiveFilters = computed(() => Boolean(orderFilters.orderNo || orderFilters.status))
const currentOrderStatusLabel = computed(() => {
  const selected = orderStatusOptions.value.find((item) => item.value === orderFilters.status)
  return selected?.label || t('orders.filters.statusAll')
})
const pendingPaymentCount = computed(() => orderStats.value['pending_payment'] || 0)
const finishedCount = computed(
  () =>
    (orderStats.value['delivered'] || 0) +
    (orderStats.value['completed'] || 0) +
    (orderStats.value['partially_refunded'] || 0) +
    (orderStats.value['refunded'] || 0),
)

const loadOrders = async (page = 1) => {
  orderLoading.value = true
  try {
    const response = await userOrderAPI.list({
      page,
      page_size: orderPagination.value.page_size,
      status: orderFilters.status || undefined,
      order_no: orderFilters.orderNo || undefined,
    })
    orders.value = response.data.data || []
    orderPagination.value = response.data.pagination || orderPagination.value
    orderLoaded.value = true
  } catch {
    orders.value = []
  } finally {
    orderLoading.value = false
  }
  loadOrderStats()
}

// 按状态聚合的全量统计（不受分页与状态筛选影响，仅复用关键词筛选）
const loadOrderStats = async () => {
  try {
    const response = await userOrderAPI.stats({ order_no: orderFilters.orderNo || undefined })
    orderStats.value = response.data.data?.by_status || {}
  } catch {
    orderStats.value = {}
  }
}

const debouncedLoadOrders = debounceAsync(loadOrders, 300)

const changeOrderPage = (page: number) => {
  if (page < 1 || page > orderPagination.value.total_page) return
  debouncedLoadOrders(page)
}
const applyOrderFilters = () => loadOrders(1)
const handleOrderNoInput = () => debouncedLoadOrders(1)
const handleOrderStatusChange = () => loadOrders(1)
const orderStatusProxy = computed({
  get: () => orderFilters.status || 'all',
  set: (v: string) => {
    orderFilters.status = v === 'all' ? '' : v
    handleOrderStatusChange()
  },
})
const resetOrderFilters = () => {
  orderFilters.orderNo = ''
  orderFilters.status = ''
  loadOrders(1)
}
const refreshOrdersCurrentPage = () => loadOrders(orderPagination.value.page)

const statusLabel = (status: string) => orderStatusLabel(t, status)
const statusVariant = (status: string) => orderStatusVariant(status)

// ========== 充值订单 ==========
const rechargeLoading = ref(false)
const rechargeLoaded = ref(false)
const rechargeOrders = ref<any[]>([])
const rechargePagination = ref({ page: 1, page_size: 20, total: 0, total_page: 1 })
const rechargeFilters = reactive({ rechargeNo: '', status: '' })
const rechargeStats = ref<Record<string, number>>({})

const rechargeStatusOptions = computed(() => [
  { value: '', label: t('orders.filters.statusAll') },
  { value: 'pending', label: t('personalCenter.wallet.rechargeStatus.pending') },
  { value: 'success', label: t('personalCenter.wallet.rechargeStatus.success') },
  { value: 'failed', label: t('personalCenter.wallet.rechargeStatus.failed') },
  { value: 'expired', label: t('personalCenter.wallet.rechargeStatus.expired') },
])

const rechargePendingCount = computed(() => rechargeStats.value['pending'] || 0)

const loadRechargeOrders = async (page = 1) => {
  rechargeLoading.value = true
  try {
    const response = await walletAPI.rechargeOrders({
      page,
      page_size: rechargePagination.value.page_size,
      status: rechargeFilters.status || undefined,
      recharge_no: rechargeFilters.rechargeNo || undefined,
    })
    rechargeOrders.value = response.data.data || []
    rechargePagination.value = response.data.pagination || rechargePagination.value
    rechargeLoaded.value = true
  } catch {
    rechargeOrders.value = []
  } finally {
    rechargeLoading.value = false
  }
  loadRechargeStats()
}

// 按状态聚合的全量统计（不受分页与状态筛选影响，仅复用关键词筛选）
const loadRechargeStats = async () => {
  try {
    const response = await walletAPI.rechargeStats({ recharge_no: rechargeFilters.rechargeNo || undefined })
    rechargeStats.value = response.data.data?.by_status || {}
  } catch {
    rechargeStats.value = {}
  }
}

const debouncedLoadRechargeOrders = debounceAsync(loadRechargeOrders, 300)

const changeRechargePage = (page: number) => {
  if (page < 1 || page > rechargePagination.value.total_page) return
  debouncedLoadRechargeOrders(page)
}
const applyRechargeFilters = () => loadRechargeOrders(1)
const handleRechargeNoInput = () => debouncedLoadRechargeOrders(1)
const handleRechargeStatusChange = () => loadRechargeOrders(1)
const rechargeStatusProxy = computed({
  get: () => rechargeFilters.status || 'all',
  set: (v: string) => {
    rechargeFilters.status = v === 'all' ? '' : v
    handleRechargeStatusChange()
  },
})
const resetRechargeFilters = () => {
  rechargeFilters.rechargeNo = ''
  rechargeFilters.status = ''
  loadRechargeOrders(1)
}
const refreshRechargeCurrentPage = () => loadRechargeOrders(rechargePagination.value.page)

const rechargeStatusText = (status?: string) => {
  const normalized = String(status || '').toLowerCase()
  const key = `personalCenter.wallet.rechargeStatus.${normalized}`
  const translated = t(key)
  if (translated === key) return normalized || '-'
  return translated
}

const rechargeStatusVariant = (status?: string): BadgeTone => {
  const normalized = String(status || '').toLowerCase()
  if (normalized === 'success') return 'success'
  if (normalized === 'failed' || normalized === 'expired') return 'danger'
  return 'warning'
}

// ========== 共用工具 ==========
const formatMoney = (amount?: string, currency?: string) => {
  if (amount === null || amount === undefined || amount === '') return '-'
  if (currency === null || currency === undefined || currency === '') return String(amount)
  return `${amount} ${currency}`
}

const formatDiscountMoney = (amount?: string, currency?: string) => {
  return hasDiscountAmount(amount) ? `-${formatMoney(amount, currency)}` : formatMoney(amount, currency)
}

const hasDiscountAmount = (amount?: string) => {
  if (amount === null || amount === undefined || amount === '') return false
  const valueCents = amountToCents(amount)
  return valueCents !== null && valueCents > 0
}

const hasDiscount = (order: any) => {
  if (!order) return false
  return hasDiscountAmount(order.discount_amount) || hasDiscountAmount(order.promotion_discount_amount)
}

const formatDate = (raw?: string) => {
  if (!raw) return ''
  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) return raw
  return date.toLocaleString()
}

onMounted(() => {
  debouncedLoadOrders(1)
})

onUnmounted(() => {
  debouncedLoadOrders.cancel()
  debouncedLoadRechargeOrders.cancel()
})
</script>
