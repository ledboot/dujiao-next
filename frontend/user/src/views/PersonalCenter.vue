<template>
  <div class="relative min-h-screen bg-background text-foreground pt-[76px] pb-12 md:pt-24">
    <div class="theme-container relative z-10">
      <header class="mb-6 rounded-lg border border-border bg-card p-4 shadow-[var(--ui-shadow-1)] sm:p-6">
        <div class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <div class="flex min-w-0 items-center gap-3.5 sm:gap-4">
            <div class="flex h-12 w-12 shrink-0 items-center justify-center rounded-lg border border-border bg-primary-soft text-lg font-bold text-leaf sm:h-14 sm:w-14 sm:text-xl">
              {{ displayInitial }}
            </div>
            <div class="min-w-0">
              <p class="text-xs font-semibold text-leaf">
                {{ t('personalCenter.title') }}
              </p>
              <h1 class="mt-0.5 text-xl font-bold text-foreground text-balance [overflow-wrap:anywhere] sm:text-2xl">
                {{ userProfileStore.displayName }}
              </h1>
              <p class="mt-0.5 text-sm text-ink-secondary [overflow-wrap:anywhere]">
                {{ userProfileStore.profile?.email || t('personalCenter.subtitle') }}
              </p>
            </div>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <Badge :variant="emailVerifiedVariant" size="sm">{{ emailVerifiedLabel }}</Badge>
            <span
              v-if="userProfileStore.currentLevel"
              class="inline-flex min-h-[26px] items-center gap-1.5 rounded-sm bg-warm-soft px-2.5 py-0.5 text-xs font-semibold text-warning"
            >
              <img
                v-if="isImagePath(userProfileStore.currentLevel?.icon)"
                :src="getImageUrl(userProfileStore.currentLevel!.icon)"
                class="h-3.5 w-3.5 shrink-0 object-contain"
                alt=""
              />
              <span v-else-if="userProfileStore.currentLevel?.icon" aria-hidden="true">{{ userProfileStore.currentLevel.icon }}</span>
              <Crown v-else class="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
              <span>{{ levelName(userProfileStore.currentLevel) }}</span>
            </span>
          </div>
        </div>
      </header>

      <div class="grid grid-cols-1 gap-6 lg:grid-cols-[224px_minmax(0,1fr)] lg:items-start">
        <aside class="min-w-0">
          <!-- Desktop 224px sidebar -->
          <nav
            :aria-label="t('personalCenter.title')"
            class="hidden rounded-lg border border-border bg-card p-2 shadow-[var(--ui-shadow-1)] lg:sticky lg:top-24 lg:flex lg:flex-col lg:gap-1"
          >
            <button
              v-for="item in visibleSectionItems"
              :key="item.key"
              type="button"
              :aria-current="currentSection === item.key ? 'page' : undefined"
              @click="switchSection(item.key)"
              class="group relative flex min-h-11 w-full items-center gap-2.5 rounded-md py-2.5 pl-4 pr-3 text-start text-sm font-semibold transition-[background-color,color] duration-[var(--ui-duration-fast)] ease-out"
              :class="currentSection === item.key
                ? 'bg-primary-soft text-leaf'
                : 'text-ink-secondary hover:bg-secondary hover:text-foreground'"
            >
              <span
                aria-hidden="true"
                class="absolute start-0 top-1/2 h-5 w-[3px] -translate-y-1/2 rounded-e-sm transition-colors duration-[var(--ui-duration-fast)]"
                :class="currentSection === item.key ? 'bg-leaf' : 'bg-transparent'"
              ></span>
              <component :is="item.icon" class="h-[18px] w-[18px] shrink-0" :stroke-width="currentSection === item.key ? 2 : 1.75" aria-hidden="true" />
              <span class="min-w-0 truncate">{{ t(item.label) }}</span>
            </button>
          </nav>

          <!-- Mobile horizontal scrollable section strip (peeks next item) -->
          <nav
            :aria-label="t('personalCenter.title')"
            class="-mx-4 overflow-x-auto border-y border-border bg-card px-4 md:-mx-6 md:px-6 lg:hidden"
          >
            <div class="flex items-stretch gap-1 py-1.5 pe-6">
              <button
                v-for="item in visibleSectionItems"
                :key="item.key"
                :ref="(el) => setMobileTabRef(item.key, el)"
                type="button"
                :aria-current="currentSection === item.key ? 'page' : undefined"
                @click="switchSection(item.key)"
                class="relative flex min-h-11 shrink-0 items-center gap-1.5 whitespace-nowrap rounded-md px-3.5 py-2 text-sm font-semibold transition-[background-color,color] duration-[var(--ui-duration-fast)] ease-out"
                :class="currentSection === item.key
                  ? 'bg-primary-soft text-leaf'
                  : 'text-ink-secondary hover:bg-secondary hover:text-foreground'"
              >
                <component :is="item.icon" class="h-4 w-4 shrink-0" :stroke-width="currentSection === item.key ? 2 : 1.75" aria-hidden="true" />
                <span>{{ t(item.label) }}</span>
                <span
                  v-if="currentSection === item.key"
                  aria-hidden="true"
                  class="absolute inset-x-3 bottom-0 h-[3px] rounded-t-sm bg-leaf"
                ></span>
              </button>
            </div>
          </nav>
        </aside>

        <section class="min-w-0 space-y-6">
          <Alert
            v-if="globalAlert"
            :variant="pageAlertVariant(globalAlert.level)"
            :class="pageAlertToneClass(globalAlert.level)"
          >
            <AlertDescription>{{ globalAlert.message }}</AlertDescription>
          </Alert>

          <template v-if="currentSection === 'overview'">
            <!-- 数据一览 -->
            <div class="grid grid-cols-2 gap-3 sm:gap-4 lg:grid-cols-4">
              <StatCard
                :label="t('personalCenter.tabs.orders')"
                :value="userProfileStore.loadingOrders ? '—' : userProfileStore.ordersTotal"
                :icon="ShoppingBag"
                tone="info"
                mono
              />
              <StatCard :label="t('personalCenter.memberLevel.currentLevel')" :icon="Crown" tone="accent">
                <template #value>
                  <span class="inline-flex flex-wrap items-center gap-1.5">
                    <img
                      v-if="isImagePath(userProfileStore.currentLevel?.icon)"
                      :src="getImageUrl(userProfileStore.currentLevel!.icon)"
                      class="h-5 w-5 shrink-0 object-contain"
                      alt=""
                    />
                    <span class="[overflow-wrap:anywhere]">{{ levelName(userProfileStore.currentLevel) }}</span>
                  </span>
                </template>
              </StatCard>
              <StatCard
                :label="t('personalCenter.memberLevel.discountRate')"
                :value="discountText"
                :icon="Percent"
                tone="warning"
                :class="discountText.length > 10 ? 'col-span-2 sm:col-span-1' : ''"
              />
              <StatCard
                :label="t('personalCenter.overview.accountLabel')"
                :icon="ShieldCheck"
                :tone="emailVerifiedVariant === 'success' ? 'success' : 'warning'"
              >
                <template #value>
                  <Badge :variant="emailVerifiedVariant" size="sm">{{ emailVerifiedLabel }}</Badge>
                </template>
              </StatCard>
            </div>

            <!-- Member level card -->
            <div v-if="userProfileStore.memberLevels.length > 0" class="rounded-lg border border-border bg-card p-5 shadow-[var(--ui-shadow-1)] sm:p-6">
              <!-- Current level header -->
              <div class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
                <div class="flex min-w-0 items-center gap-3.5">
                  <div class="flex h-11 w-11 shrink-0 items-center justify-center rounded-md border border-border bg-primary-soft text-xl text-leaf">
                    <img
                      v-if="isImagePath(userProfileStore.currentLevel?.icon)"
                      :src="getImageUrl(userProfileStore.currentLevel!.icon)"
                      class="h-7 w-7 object-contain"
                      alt=""
                    />
                    <span v-else-if="userProfileStore.currentLevel?.icon" aria-hidden="true">{{ userProfileStore.currentLevel.icon }}</span>
                    <Crown v-else class="h-5 w-5" aria-hidden="true" />
                  </div>
                  <div class="min-w-0">
                    <p class="text-xs font-medium text-muted-foreground">{{ t('personalCenter.memberLevel.currentLevel') }}</p>
                    <p class="mt-0.5 text-lg font-bold text-foreground [overflow-wrap:anywhere]">{{ levelName(userProfileStore.currentLevel) }}</p>
                  </div>
                </div>
                <div class="flex flex-wrap items-center gap-2">
                  <Badge variant="accent" size="sm">
                    {{ t('personalCenter.memberLevel.discountRate') }}
                    {{ userProfileStore.currentLevel && userProfileStore.currentLevel.discount_rate < 100
                      ? t('personalCenter.memberLevel.discountOff', { n: userProfileStore.currentLevel.discount_rate / 10 })
                      : t('personalCenter.memberLevel.noDiscount')
                    }}
                  </Badge>
                  <Badge
                    v-if="!userProfileStore.nextLevel && userProfileStore.currentLevel"
                    variant="success"
                    size="sm"
                  >
                    {{ t('personalCenter.memberLevel.highestLevel') }}
                  </Badge>
                </div>
              </div>

              <!-- Next level upgrade progress -->
              <div v-if="userProfileStore.nextLevel" class="mt-5 rounded-md border border-border bg-secondary p-4">
                <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                  <div class="flex min-w-0 items-center gap-3">
                    <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-md border border-border bg-card text-base text-ink-secondary">
                      <img
                        v-if="isImagePath(userProfileStore.nextLevel.icon)"
                        :src="getImageUrl(userProfileStore.nextLevel.icon)"
                        class="h-6 w-6 object-contain"
                        alt=""
                      />
                      <span v-else-if="userProfileStore.nextLevel.icon" aria-hidden="true">{{ userProfileStore.nextLevel.icon }}</span>
                      <Crown v-else class="h-4 w-4" aria-hidden="true" />
                    </div>
                    <div class="min-w-0">
                      <p class="text-xs font-medium text-muted-foreground">{{ t('personalCenter.memberLevel.nextLevel') }}</p>
                      <div class="mt-0.5 flex flex-wrap items-center gap-2">
                        <span class="text-sm font-semibold text-foreground [overflow-wrap:anywhere]">{{ levelName(userProfileStore.nextLevel) }}</span>
                        <span v-if="userProfileStore.nextLevel.discount_rate < 100" class="shrink-0 text-xs font-semibold text-leaf">
                          {{ t('personalCenter.memberLevel.discountOff', { n: userProfileStore.nextLevel.discount_rate / 10 }) }}
                        </span>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Progress bars -->
                <div v-if="userProfileStore.upgradeProgress" class="mt-4 space-y-3">
                  <div v-if="userProfileStore.upgradeProgress.rechargePercent !== null">
                    <div class="mb-1.5 flex flex-wrap items-center justify-between gap-2">
                      <span class="text-xs font-medium text-ink-secondary">{{ t('personalCenter.memberLevel.rechargeProgress') }}</span>
                      <span class="font-mono text-xs tabular-nums whitespace-nowrap text-ink-secondary">
                        {{ userProfileStore.upgradeProgress.recharged.toFixed(2) }} / {{ userProfileStore.upgradeProgress.rechargeThreshold.toFixed(2) }}
                      </span>
                    </div>
                    <div class="relative h-2.5 w-full overflow-hidden rounded-full bg-muted">
                      <div
                        class="absolute inset-y-0 start-0 rounded-full bg-primary transition-[width] duration-300 ease-out"
                        :style="{ width: userProfileStore.upgradeProgress.rechargePercent + '%' }"
                      ></div>
                    </div>
                  </div>
                  <div v-if="userProfileStore.upgradeProgress.spendPercent !== null">
                    <div class="mb-1.5 flex flex-wrap items-center justify-between gap-2">
                      <span class="text-xs font-medium text-ink-secondary">{{ t('personalCenter.memberLevel.spendProgress') }}</span>
                      <span class="font-mono text-xs tabular-nums whitespace-nowrap text-ink-secondary">
                        {{ userProfileStore.upgradeProgress.spent.toFixed(2) }} / {{ userProfileStore.upgradeProgress.spendThreshold.toFixed(2) }}
                      </span>
                    </div>
                    <div class="relative h-2.5 w-full overflow-hidden rounded-full bg-muted">
                      <div
                        class="absolute inset-y-0 start-0 rounded-full bg-primary transition-[width] duration-300 ease-out"
                        :style="{ width: userProfileStore.upgradeProgress.spendPercent + '%' }"
                      ></div>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <!-- 我的专属价：独立于会员等级，没有专属价时不渲染 -->
            <div v-if="exclusivePriceItems.length > 0" class="rounded-lg border border-border bg-card p-5 shadow-[var(--ui-shadow-1)] sm:p-6">
              <div class="mb-1 flex flex-wrap items-center gap-2">
                <BadgePercent class="h-5 w-5 shrink-0 text-leaf" aria-hidden="true" />
                <h2 class="text-lg font-bold text-foreground">{{ t('personalCenter.exclusivePrice.title') }}</h2>
                <span v-if="hasMoreExclusivePrices" class="text-xs font-medium text-muted-foreground">{{ t('personalCenter.exclusivePrice.total', { n: exclusivePriceItems.length }) }}</span>
              </div>
              <p class="mb-4 text-sm text-ink-secondary">{{ t('personalCenter.exclusivePrice.hint') }}</p>
              <div class="space-y-2.5">
                <div
                  v-for="item in visibleExclusivePriceItems"
                  :key="item.key"
                  class="flex flex-col gap-2 rounded-md border border-border bg-card px-4 py-3 sm:flex-row sm:items-center sm:justify-between"
                >
                  <div class="min-w-0">
                    <router-link
                      v-if="item.to"
                      :to="item.to"
                      class="block text-sm font-semibold text-foreground underline-offset-[3px] transition-colors duration-[var(--ui-duration-fast)] hover:text-leaf hover:underline [overflow-wrap:anywhere]"
                    >{{ item.title }}</router-link>
                    <span v-else class="block text-sm font-semibold text-muted-foreground [overflow-wrap:anywhere]">{{ item.title }}</span>
                    <div v-if="item.skuText" class="mt-0.5 text-xs text-ink-secondary [overflow-wrap:anywhere]">{{ item.skuText }}</div>
                    <div v-if="item.unavailable" class="mt-0.5 text-xs text-muted-foreground">{{ t('personalCenter.exclusivePrice.unavailable') }}</div>
                  </div>
                  <div class="shrink-0 text-end font-mono text-base font-bold tabular-nums whitespace-nowrap text-foreground">{{ item.priceText }}</div>
                </div>
              </div>
              <div v-if="hasMoreExclusivePrices" class="mt-4 text-center">
                <Button variant="ghost" size="sm" @click="toggleExclusivePrices">
                  {{ exclusivePriceExpanded
                    ? t('personalCenter.exclusivePrice.collapse')
                    : t('personalCenter.exclusivePrice.showAll', { n: exclusivePriceItems.length }) }}
                </Button>
              </div>
            </div>

            <div class="rounded-lg border border-border bg-card p-5 shadow-[var(--ui-shadow-1)] sm:p-6">
              <div class="mb-4 flex flex-wrap items-center justify-between gap-2">
                <h2 class="text-lg font-bold text-foreground">{{ t('personalCenter.overview.recentOrdersTitle') }}</h2>
                <Button as-child variant="ghost" size="sm">
                  <router-link to="/me/orders">{{ t('personalCenter.overview.viewAllOrders') }}</router-link>
                </Button>
              </div>

              <div v-if="userProfileStore.loadingOrders" class="space-y-3" aria-busy="true">
                <div
                  v-for="idx in 3"
                  :key="idx"
                  aria-hidden="true"
                  class="theme-skeleton h-16 rounded-md border border-border"
                ></div>
              </div>

              <div v-else-if="userProfileStore.recentOrders.length === 0" class="rounded-md border border-dashed border-hairline-strong px-4 py-6 text-center text-sm text-ink-secondary">
                {{ t('personalCenter.overview.emptyOrders') }}
              </div>

              <div v-else class="space-y-3">
                <div
                  v-for="order in userProfileStore.recentOrders"
                  :key="order.order_no"
                  class="rounded-md border border-border bg-card px-4 py-3.5 transition-[border-color,background-color] duration-[var(--ui-duration-fast)] ease-out hover:border-hairline-strong hover:bg-secondary/40"
                >
                  <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                    <div class="min-w-0">
                      <div class="text-xs text-muted-foreground [overflow-wrap:anywhere]">
                        {{ t('orders.orderNo') }}：<bdi class="font-mono text-ink-secondary">{{ order.order_no }}</bdi>
                      </div>
                      <div class="mt-1 flex flex-wrap items-baseline gap-x-2 gap-y-1">
                        <span class="text-xs text-muted-foreground">{{ t(order.paid_at ? 'orderDetail.amountTotal' : 'orderDetail.amountPayable') }}</span>
                        <span class="font-mono text-sm font-bold tabular-nums whitespace-nowrap text-foreground">{{ formatMoney(orderDisplayAmount(order), order.currency) }}</span>
                      </div>
                      <div class="mt-1 font-mono text-xs tabular-nums text-muted-foreground">{{ formatDate(order.created_at) }}</div>
                    </div>
                    <div class="flex flex-wrap items-center gap-2">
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
                </div>
              </div>
            </div>
          </template>

          <ProfilePanel v-else-if="currentSection === 'profile'" />
          <SecurityPanel v-else-if="currentSection === 'security'" />
          <OrdersPanel v-else-if="currentSection === 'orders'" />
          <WalletPanel v-else-if="currentSection === 'wallet'" />
          <AffiliatePanel v-else-if="currentSection === 'affiliate'" />
          <div v-else-if="currentSection === 'reseller' && canAccessResellerConsole" class="rounded-lg border border-border bg-card p-5 shadow-[var(--ui-shadow-1)] sm:p-6">
            <h2 class="text-xl font-bold text-foreground">{{ t('resellerConsole.title') }}</h2>
            <p class="mt-2 text-sm text-ink-secondary">{{ t('resellerConsole.dashboard.description') }}</p>
            <Button as-child class="mt-5">
              <router-link to="/reseller">{{ t('resellerConsole.nav.dashboard') }}</router-link>
            </Button>
          </div>
          <GiftCardPanel v-else-if="currentSection === 'giftCard'" />
          <ApiPanel v-else-if="currentSection === 'api'" />
          <OrdersPanel v-else />
        </section>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { nextTick, watch } from 'vue'
import { orderDisplayAmount } from '../utils/orderAmounts'
import { useI18n } from 'vue-i18n'
import { Crown, ShoppingBag, ShieldCheck, Percent, BadgePercent } from 'lucide-vue-next'
import { getImageUrl } from '../utils/image'
import { pageAlertVariant, pageAlertToneClass } from '../utils/alerts'
import StatCard from '../components/shared/StatCard.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import ProfilePanel from './personal/ProfilePanel.vue'
import SecurityPanel from './personal/SecurityPanel.vue'
import OrdersPanel from './personal/OrdersPanel.vue'
import WalletPanel from './personal/WalletPanel.vue'
import GiftCardPanel from './personal/GiftCardPanel.vue'
import AffiliatePanel from './personal/AffiliatePanel.vue'
import ApiPanel from './personal/ApiPanel.vue'
import { usePersonalCenter, type PersonalSection } from '../composables/usePersonalCenter'

const { t } = useI18n()

const props = withDefaults(defineProps<{ section?: PersonalSection }>(), {
  section: 'overview',
})

const {
  userProfileStore, canAccessResellerConsole, visibleSectionItems, currentSection, globalAlert,
  displayInitial, switchSection, statusLabel, statusVariant, formatMoney, formatDate,
  emailVerifiedLabel, emailVerifiedVariant, discountText, isImagePath, levelName, exclusivePriceItems,
  visibleExclusivePriceItems, hasMoreExclusivePrices, exclusivePriceExpanded, toggleExclusivePrices,
} = usePersonalCenter(() => props.section)

const mobileTabEls = new Map<string, HTMLElement>()
const setMobileTabRef = (key: string, el: unknown) => {
  if (el instanceof HTMLElement) {
    mobileTabEls.set(key, el)
  } else {
    mobileTabEls.delete(key)
  }
}

watch(
  currentSection,
  async (key) => {
    await nextTick()
    const el = mobileTabEls.get(key)
    if (el && typeof el.scrollIntoView === 'function') {
      el.scrollIntoView({ block: 'nearest', inline: 'center', behavior: 'auto' })
    }
  },
  { immediate: true },
)
</script>
