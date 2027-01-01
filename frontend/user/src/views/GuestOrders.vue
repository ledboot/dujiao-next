<template>
  <div class="min-h-screen bg-background pt-[76px] pb-12 text-foreground md:pt-24 md:pb-16">
    <div class="theme-container">
      <header class="mb-6">
        <h1 class="flex items-center gap-3 text-2xl font-bold tracking-[-0.015em] leading-[1.3] text-foreground text-balance [overflow-wrap:anywhere] md:text-[2rem]">
          <ClipboardList class="h-7 w-7 shrink-0 text-leaf" :stroke-width="1.75" aria-hidden="true" />
          <span>{{ t('guestOrders.title') }}</span>
        </h1>
        <p class="mt-1.5 text-sm text-ink-secondary text-pretty">{{ t('guestOrders.subtitle') }}</p>
      </header>

      <section class="mb-6 rounded-lg border border-border bg-card p-5 text-card-foreground shadow-[var(--ui-shadow-1)] md:p-6">
        <div
          v-if="hasSavedAuth"
          class="mb-5 flex flex-col gap-3 rounded-md border border-info/30 bg-info-soft px-4 py-3 text-sm text-foreground md:flex-row md:items-center md:justify-between"
        >
          <span class="min-w-0 [overflow-wrap:anywhere]">{{ t('guestOrders.savedHint', { email: savedAuth.email || '-' }) }}</span>
          <Button type="button" variant="ghost" size="sm" class="shrink-0 self-start text-leaf hover:text-foreground md:self-auto" @click="clearSaved">
            {{ t('guestOrders.clearSaved') }}
          </Button>
        </div>

        <form class="space-y-4" @submit.prevent="handleSearch">
          <div class="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_minmax(0,1fr)_auto] lg:items-end">
            <div class="min-w-0 space-y-2">
              <label for="guest-orders-email" class="flex items-center gap-1.5 text-sm font-semibold text-foreground">
                <AtSign class="h-4 w-4 shrink-0 text-muted-foreground" :stroke-width="1.75" aria-hidden="true" />
                <span>{{ t('classic.guestEmail') }}</span>
              </label>
              <Input
                id="guest-orders-email"
                v-model="email"
                type="email"
                autocomplete="email"
                :placeholder="t('guestOrders.emailPlaceholder')"
              />
            </div>

            <div class="min-w-0 space-y-2">
              <label for="guest-orders-password" class="block text-sm font-semibold text-foreground">
                {{ t('classic.guestPassword') }}
              </label>
              <Input
                id="guest-orders-password"
                v-model="orderPassword"
                type="password"
                autocomplete="current-password"
                :placeholder="t('guestOrders.passwordPlaceholder')"
              />
            </div>

            <div class="min-w-0 space-y-2">
              <label for="guest-orders-order-no" class="block text-sm font-semibold text-foreground">
                {{ t('classic.guestOrderNo') }}
              </label>
              <Input
                id="guest-orders-order-no"
                v-model="orderNo"
                type="text"
                :placeholder="t('guestOrders.orderNoPlaceholder')"
              />
            </div>

            <Button type="submit" :disabled="loading" class="w-full px-6 font-semibold lg:w-auto">
              <Search class="h-4 w-4 shrink-0" :stroke-width="1.75" aria-hidden="true" />
              <span>{{ loading ? t('guestOrders.searching') : t('guestOrders.search') }}</span>
            </Button>
          </div>
        </form>

        <p class="mt-3 text-xs text-muted-foreground">{{ t('guestOrders.tip') }}</p>
        <Alert v-if="error" variant="destructive" class="mt-4">
          <AlertDescription>{{ error }}</AlertDescription>
        </Alert>
      </section>

      <EmptyState
        v-if="orders.length === 0 && !loading"
        icon="order"
        :description="emptyMessage"
      />

      <div v-else class="space-y-3">
        <article
          v-for="order in orders"
          :key="order.order_no"
          class="flex flex-col gap-4 rounded-lg border border-border bg-card p-4 text-card-foreground shadow-[var(--ui-shadow-1)] transition-[border-color,box-shadow] duration-[var(--ui-duration-fast)] hover:border-hairline-strong hover:shadow-[var(--ui-shadow-2)] md:flex-row md:items-center md:justify-between md:p-5"
        >
          <div class="min-w-0 space-y-1.5">
            <div class="flex flex-wrap items-center gap-2.5">
              <Badge :variant="statusVariant(order.status)" size="sm">
                {{ statusLabel(order.status) }}
              </Badge>
              <span class="min-w-0 font-mono text-sm font-semibold text-foreground [overflow-wrap:anywhere]">
                {{ t('orders.orderNo') }}：<bdi>{{ order.order_no }}</bdi>
              </span>
            </div>

            <div class="flex flex-wrap items-baseline gap-x-2 gap-y-0.5">
              <span class="text-xs font-medium text-muted-foreground">
                {{ t(order.paid_at ? 'orderDetail.amountTotal' : 'orderDetail.amountPayable') }}
              </span>
              <span class="font-mono text-lg font-bold tabular-nums whitespace-nowrap text-foreground">
                {{ formatMoney(orderDisplayAmount(order), order.currency) }}
              </span>
            </div>

            <div v-if="hasDiscount(order)" class="flex flex-wrap gap-x-3 gap-y-1 text-xs">
              <span v-if="hasDiscountAmount(order.discount_amount)" class="font-medium text-danger">
                {{ t('orderDetail.couponDiscountLabel') }}：<span class="font-mono tabular-nums whitespace-nowrap">{{ formatDiscountMoney(order.discount_amount, order.currency) }}</span>
              </span>
              <span v-if="hasDiscountAmount(order.promotion_discount_amount)" class="font-medium text-danger">
                {{ t('orderDetail.promotionDiscountLabel') }}：<span class="font-mono tabular-nums whitespace-nowrap">{{ formatDiscountMoney(order.promotion_discount_amount, order.currency) }}</span>
              </span>
            </div>

            <div class="font-mono text-xs tabular-nums whitespace-nowrap text-muted-foreground">
              {{ formatDate(order.created_at) }}
            </div>
          </div>

          <div class="flex flex-wrap items-center gap-2.5 border-t border-border pt-3 md:shrink-0 md:border-t-0 md:pt-0">
            <RouterLink
              :to="{ name: 'guest-order-detail', params: { order_no: order.order_no } }"
              :class="buttonVariants({ variant: 'outline', size: 'sm' })"
            >
              <Eye class="h-4 w-4 shrink-0" :stroke-width="1.75" aria-hidden="true" />
              <span>{{ t('guestOrders.viewDetails') }}</span>
            </RouterLink>
            <Button v-if="order.status === 'pending_payment'" as-child size="sm">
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
import { AtSign, ClipboardList, Search, Eye, CreditCard } from 'lucide-vue-next'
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
