<template>
  <div class="min-h-screen bg-background pt-[76px] pb-12 text-foreground md:pt-24 md:pb-16">
    <div class="mx-auto w-full max-w-[870px] px-4 md:max-w-[886px] md:px-6">
      <!-- Lookup Ticket -->
      <section class="yunyou-ticket-panel mb-[var(--yy-space)]">
        <header class="yunyou-header-band">
          <h1 class="text-[24px] font-extrabold leading-[31px] tracking-[-0.02em] text-foreground text-balance [overflow-wrap:anywhere] md:text-[32px] md:leading-[40px]">
            <span class="yunyou-kicker" data-heading>{{ t('guestOrders.title') }}</span>
          </h1>
          <p class="mt-1.5 text-sm leading-[22px] text-ink-secondary text-pretty">{{ t('guestOrders.subtitle') }}</p>
        </header>
        <span class="yunyou-tape" aria-hidden="true" />

        <div class="yunyou-segment">
          <div
            v-if="hasSavedAuth"
            class="mb-4 flex flex-col gap-2.5 rounded-[10px] border border-info/30 bg-info-soft px-3.5 py-2.5 text-sm text-foreground sm:flex-row sm:items-center sm:justify-between"
          >
            <span class="min-w-0 [overflow-wrap:anywhere]">{{ t('guestOrders.savedHint', { email: savedAuth.email || '-' }) }}</span>
            <Button
              type="button"
              variant="ghost"
              size="sm"
              data-yy-action="soft"
              class="shrink-0 self-start text-leaf sm:self-auto"
              @click="clearSaved"
            >
              {{ t('guestOrders.clearSaved') }}
            </Button>
          </div>

          <form class="space-y-4" @submit.prevent="handleSearch">
            <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
              <div class="min-w-0 space-y-1.5">
                <label for="guest-orders-email" class="flex items-center gap-1.5 text-sm font-semibold leading-5 text-foreground">
                  <AtSign class="h-4 w-4 shrink-0 text-muted-foreground" :stroke-width="1.75" aria-hidden="true" />
                  <span>{{ t('classic.guestEmail') }}</span>
                </label>
                <Input
                  id="guest-orders-email"
                  v-model="email"
                  type="email"
                  autocomplete="email"
                  class="classic:h-auto classic:min-h-[46px] classic:rounded-[9px] classic:px-3 classic:text-base classic:md:text-sm"
                  :placeholder="t('guestOrders.emailPlaceholder')"
                />
              </div>

              <div class="min-w-0 space-y-1.5">
                <label for="guest-orders-password" class="block text-sm font-semibold leading-5 text-foreground">
                  {{ t('classic.guestPassword') }}
                </label>
                <Input
                  id="guest-orders-password"
                  v-model="orderPassword"
                  type="password"
                  autocomplete="current-password"
                  class="classic:h-auto classic:min-h-[46px] classic:rounded-[9px] classic:px-3 classic:text-base classic:md:text-sm"
                  :placeholder="t('guestOrders.passwordPlaceholder')"
                />
              </div>
            </div>

            <div class="grid grid-cols-1 gap-4 md:grid-cols-[minmax(0,1fr)_140px] md:items-end">
              <div class="min-w-0 space-y-1.5">
                <label for="guest-orders-order-no" class="block text-sm font-semibold leading-5 text-foreground">
                  {{ t('classic.guestOrderNo') }}
                </label>
                <Input
                  id="guest-orders-order-no"
                  v-model="orderNo"
                  type="text"
                  class="font-mono classic:h-auto classic:min-h-[46px] classic:rounded-[9px] classic:px-3 classic:text-base classic:md:text-sm"
                  :placeholder="t('guestOrders.orderNoPlaceholder')"
                />
              </div>

              <Button type="submit" :disabled="loading" class="w-full font-semibold classic:min-h-[46px] md:w-[140px]">
                <Search class="h-4 w-4 shrink-0" :stroke-width="1.75" aria-hidden="true" />
                <span>{{ loading ? t('guestOrders.searching') : t('guestOrders.search') }}</span>
              </Button>
            </div>
          </form>

          <p class="mt-3 text-xs leading-[19px] text-muted-foreground">{{ t('guestOrders.tip') }}</p>
          <Alert v-if="error" variant="destructive" class="mt-4">
            <AlertDescription>{{ error }}</AlertDescription>
          </Alert>
        </div>
      </section>

      <!-- Loading Skeleton -->
      <div v-if="loading && orders.length === 0" aria-busy="true" class="space-y-[var(--yy-space)]">
        <div v-for="i in 2" :key="i" class="yunyou-ticket-panel p-4">
          <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div class="space-y-2">
              <div class="h-4 w-48 rounded-sm theme-skeleton" aria-hidden="true"></div>
              <div class="h-3.5 w-32 rounded-sm theme-skeleton" aria-hidden="true"></div>
            </div>
            <div class="h-6 w-24 rounded-sm theme-skeleton" aria-hidden="true"></div>
          </div>
        </div>
      </div>

      <EmptyState
        v-else-if="orders.length === 0 && !loading"
        icon="order"
        :description="emptyMessage"
      />

      <!-- Result Ticket Cards -->
      <div v-else class="space-y-[var(--yy-space)]">
        <article
          v-for="order in orders"
          :key="order.order_no"
          class="yunyou-ticket-panel p-4"
        >
          <div class="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
            <div class="min-w-0 space-y-1.5">
              <div class="flex flex-wrap items-center gap-2.5">
                <Badge :variant="statusVariant(order.status)" size="sm" class="classic:min-h-[26px] classic:rounded-full classic:px-2.5">
                  {{ statusLabel(order.status) }}
                </Badge>
                <span class="min-w-0 font-mono text-sm font-semibold text-foreground [overflow-wrap:anywhere]">
                  {{ t('orders.orderNo') }}：<bdi>{{ order.order_no }}</bdi>
                </span>
              </div>

              <div class="font-mono text-xs tabular-nums whitespace-nowrap text-muted-foreground">
                {{ formatDate(order.created_at) }}
              </div>

              <div v-if="hasDiscount(order)" class="flex flex-wrap gap-x-3 gap-y-1 text-xs">
                <span v-if="hasDiscountAmount(order.discount_amount)" class="font-medium text-danger">
                  {{ t('orderDetail.couponDiscountLabel') }}：<span class="font-mono tabular-nums whitespace-nowrap">{{ formatDiscountMoney(order.discount_amount, order.currency) }}</span>
                </span>
                <span v-if="hasDiscountAmount(order.promotion_discount_amount)" class="font-medium text-danger">
                  {{ t('orderDetail.promotionDiscountLabel') }}：<span class="font-mono tabular-nums whitespace-nowrap">{{ formatDiscountMoney(order.promotion_discount_amount, order.currency) }}</span>
                </span>
              </div>
            </div>

            <div class="flex min-w-0 max-w-full flex-col items-start sm:shrink-0 sm:items-end">
              <span class="text-xs font-medium text-muted-foreground">
                {{ t(order.paid_at ? 'orderDetail.amountTotal' : 'orderDetail.amountPayable') }}
              </span>
              <span class="mt-0.5 font-mono text-xl font-[750] tabular-nums whitespace-nowrap text-foreground">
                {{ formatMoney(orderDisplayAmount(order), order.currency) }}
              </span>
            </div>
          </div>

          <div class="mt-3.5 flex flex-wrap items-center justify-end gap-2.5 border-t border-dashed border-[var(--yy-rule)] pt-3.5">
            <RouterLink
              :to="{ name: 'guest-order-detail', params: { order_no: order.order_no } }"
              data-yy-action="soft"
              :class="buttonVariants({ variant: 'outline', size: 'sm' })"
            >
              <Eye class="h-4 w-4 shrink-0" :stroke-width="1.75" aria-hidden="true" />
              <span>{{ t('guestOrders.viewDetails') }}</span>
            </RouterLink>
            <Button v-if="order.status === 'pending_payment'" as-child size="sm" data-yy-action="gold">
              <router-link :to="`/pay?guest=1&order_no=${order.order_no}`">
                <CreditCard class="h-4 w-4 shrink-0" :stroke-width="1.75" aria-hidden="true" />
                <span>{{ t('guestOrders.payNow') }}</span>
              </router-link>
            </Button>
          </div>
        </article>
      </div>

      <PaginationNav
        :current-page="pagination.page"
        :total-pages="pagination.total_page"
        :loading="loading"
        @change-page="changePage"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { orderDisplayAmount } from '../utils/orderAmounts'
import { AtSign, Search, Eye, CreditCard } from 'lucide-vue-next'
import { useI18n } from 'vue-i18n'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button, buttonVariants } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import EmptyState from '../components/EmptyState.vue'
import PaginationNav from '../components/PaginationNav.vue'
import { useGuestOrders } from '../composables/useGuestOrders'

const { t } = useI18n()

const {
  savedAuth, email, orderPassword, orderNo, loading, error, orders, pagination,
  hasSavedAuth, clearSaved, handleSearch, emptyMessage, changePage,
  statusLabel, statusVariant, formatMoney, formatDiscountMoney, hasDiscountAmount, hasDiscount, formatDate,
} = useGuestOrders()
</script>
