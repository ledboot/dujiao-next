<template>
  <div class="relative min-h-screen bg-background text-foreground pt-[76px] pb-12 md:pt-24">
    <div class="theme-container relative z-10">
      <!-- Member pass header -->
      <header class="yunyou-ticket-panel mb-[13px] md:mb-[18px]">
        <div class="yunyou-header-band">
          <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div class="flex min-w-0 items-center gap-[14px] md:gap-4">
              <div
                class="flex h-12 w-12 shrink-0 items-center justify-center rounded-[14px] bg-primary text-lg font-bold text-primary-foreground md:h-14 md:w-14 md:text-xl"
                aria-hidden="true"
              >
                {{ displayInitial }}
              </div>
              <div class="min-w-0">
                <p class="mb-0.5">
                  <span class="yunyou-kicker">{{ t('personalCenter.title') }}</span>
                </p>
                <h1 class="text-[22px] font-extrabold leading-[1.25] tracking-[-0.02em] text-foreground text-balance [overflow-wrap:anywhere] md:text-[28px]">
                  {{ userProfileStore.displayName }}
                </h1>
                <p class="mt-1 text-[14px] leading-[22px] text-ink-secondary [overflow-wrap:anywhere]">
                  {{ userProfileStore.profile?.email || t('personalCenter.subtitle') }}
                </p>
              </div>
            </div>

            <div class="flex flex-wrap items-center gap-2">
              <Badge :variant="emailVerifiedVariant" size="sm" class="min-h-7 px-2.5">
                {{ emailVerifiedLabel }}
              </Badge>
              <span
                v-if="userProfileStore.currentLevel"
                class="inline-flex min-h-7 items-center gap-1.5 rounded-[8px] border border-[var(--yy-edge)] bg-warm-soft px-2.5 py-1 text-xs font-semibold text-warning"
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
        </div>
        <span class="yunyou-tape" aria-hidden="true" />
      </header>

      <div class="grid grid-cols-1 gap-[13px] md:gap-[18px] lg:grid-cols-[224px_minmax(0,1fr)] lg:items-start lg:gap-6">
        <aside class="min-w-0 lg:sticky lg:top-24">
          <!-- Desktop 224px sidebar -->
          <nav
            :aria-label="t('personalCenter.title')"
            class="yunyou-ticket-panel hidden p-2 lg:flex lg:max-h-[calc(100dvh-120px)] lg:flex-col lg:gap-1 lg:overflow-y-auto"
          >
            <button
              v-for="item in visibleSectionItems"
              :key="item.key"
              type="button"
              data-yy-action="pill"
              :aria-current="currentSection === item.key ? 'page' : undefined"
              @click="switchSection(item.key)"
              class="group relative flex min-h-[46px] w-full items-center gap-2.5 rounded-[12px] py-2.5 ps-4 pe-3 text-start text-[14px] font-semibold leading-[20px]"
              :class="currentSection === item.key ? '' : 'text-ink-secondary'"
            >
              <span
                v-if="currentSection === item.key"
                aria-hidden="true"
                class="pointer-events-none absolute start-[5px] top-1/2 h-5 w-[3px] -translate-y-1/2 rounded-full bg-[var(--yy-gold)] dark:bg-[var(--yy-pine)]"
              />
              <component
                :is="item.icon"
                class="h-[18px] w-[18px] shrink-0"
                :stroke-width="currentSection === item.key ? 2 : 1.75"
                aria-hidden="true"
              />
              <span class="min-w-0 truncate">{{ t(item.label) }}</span>
            </button>
          </nav>

          <!-- Mobile / tablet horizontal scrollable pill strip -->
          <nav
            :aria-label="t('personalCenter.title')"
            class="yunyou-ticket-panel overflow-x-auto lg:hidden"
          >
            <div class="flex items-stretch gap-1.5 px-2 py-1.5 pe-6">
              <button
                v-for="item in visibleSectionItems"
                :key="item.key"
                :ref="(el) => setMobileTabRef(item.key, el)"
                type="button"
                data-yy-action="pill"
                :aria-current="currentSection === item.key ? 'page' : undefined"
                @click="switchSection(item.key)"
                class="relative flex min-h-11 shrink-0 items-center gap-1.5 whitespace-nowrap rounded-full px-3.5 py-2 text-[14px] font-semibold leading-[20px] focus-visible:outline-offset-[-2px]"
                :class="currentSection === item.key ? '' : 'text-ink-secondary'"
              >
                <component
                  :is="item.icon"
                  class="h-[18px] w-[18px] shrink-0"
                  :stroke-width="currentSection === item.key ? 2 : 1.75"
                  aria-hidden="true"
                />
                <span>{{ t(item.label) }}</span>
                <span
                  v-if="currentSection === item.key"
                  aria-hidden="true"
                  class="pointer-events-none absolute bottom-1 left-1/2 h-[3px] w-[18px] -translate-x-1/2 rounded-full bg-[var(--yy-gold)] dark:bg-[var(--yy-pine)]"
                />
              </button>
            </div>
          </nav>
        </aside>

        <section class="min-w-0 space-y-[13px] md:space-y-[18px]">
          <Alert
            v-if="globalAlert"
            :variant="pageAlertVariant(globalAlert.level)"
            :class="pageAlertToneClass(globalAlert.level)"
          >
            <AlertDescription>{{ globalAlert.message }}</AlertDescription>
          </Alert>

          <template v-if="currentSection === 'overview'">
            <!-- KPI overview: >=1024 4-col, 360-1023 2-col, <360 1-col -->
            <div class="grid grid-cols-1 gap-3 min-[360px]:grid-cols-2 sm:gap-4 lg:grid-cols-4">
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
                :class="discountText.length > 10 ? 'min-[360px]:col-span-2 sm:col-span-1' : ''"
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

            <!-- Member level ticket card -->
            <div v-if="userProfileStore.memberLevels.length > 0" class="yunyou-ticket-panel">
              <!-- Current level segment -->
              <div class="yunyou-segment">
                <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                  <div class="flex min-w-0 items-center gap-3.5">
                    <div class="flex h-11 w-11 shrink-0 items-center justify-center rounded-[10px] border border-[var(--yy-edge)] bg-[var(--yy-mint)] text-xl text-[var(--yy-leaf)]">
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
              </div>

              <!-- Next level upgrade progress segment -->
              <div v-if="userProfileStore.nextLevel" class="yunyou-segment yunyou-cut" data-notch>
                <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                  <div class="flex min-w-0 items-center gap-3">
                    <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-[9px] border border-[var(--yy-edge)] bg-secondary text-base text-ink-secondary">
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
                        <span v-if="userProfileStore.nextLevel.discount_rate < 100" class="shrink-0 text-xs font-semibold text-[var(--yy-leaf)]">
                          {{ t('personalCenter.memberLevel.discountOff', { n: userProfileStore.nextLevel.discount_rate / 10 }) }}
                        </span>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- 8px Progress bars -->
                <div v-if="userProfileStore.upgradeProgress" class="mt-4 space-y-3">
                  <div v-if="userProfileStore.upgradeProgress.rechargePercent !== null">
                    <div class="mb-1.5 flex flex-wrap items-center justify-between gap-2">
                      <span class="text-xs font-medium text-ink-secondary">{{ t('personalCenter.memberLevel.rechargeProgress') }}</span>
                      <span class="font-mono text-xs tabular-nums whitespace-nowrap text-ink-secondary">
                        {{ userProfileStore.upgradeProgress.recharged.toFixed(2) }} / {{ userProfileStore.upgradeProgress.rechargeThreshold.toFixed(2) }}
                      </span>
                    </div>
                    <div class="relative h-2 w-full overflow-hidden rounded-full bg-muted">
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
                    <div class="relative h-2 w-full overflow-hidden rounded-full bg-muted">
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
            <div v-if="exclusivePriceItems.length > 0" class="yunyou-ticket-panel yunyou-segment">
              <div class="mb-3 border-b border-dashed border-[var(--yy-rule)] pb-3 md:mb-4 md:pb-3.5">
                <div class="flex flex-wrap items-center gap-2">
                  <BadgePercent class="h-5 w-5 shrink-0 text-[var(--yy-leaf)]" aria-hidden="true" />
                  <h2 class="text-[16px] font-bold leading-[22px] text-foreground md:text-[18px] md:leading-[25px]">
                    <span class="yunyou-kicker" data-heading>{{ t('personalCenter.exclusivePrice.title') }}</span>
                  </h2>
                  <span v-if="hasMoreExclusivePrices" class="text-xs font-medium text-muted-foreground">
                    {{ t('personalCenter.exclusivePrice.total', { n: exclusivePriceItems.length }) }}
                  </span>
                </div>
                <p class="mt-1 text-sm text-ink-secondary">{{ t('personalCenter.exclusivePrice.hint') }}</p>
              </div>
              <div class="divide-y divide-dashed divide-[var(--yy-rule)]">
                <div
                  v-for="item in visibleExclusivePriceItems"
                  :key="item.key"
                  class="flex flex-col gap-2 py-3 first:pt-1 last:pb-1 sm:flex-row sm:items-center sm:justify-between"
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
              <div v-if="hasMoreExclusivePrices" class="mt-3 border-t border-dashed border-[var(--yy-rule)] pt-3 text-center">
                <Button variant="ghost" size="sm" data-yy-action="soft" @click="toggleExclusivePrices">
                  {{ exclusivePriceExpanded
                    ? t('personalCenter.exclusivePrice.collapse')
                    : t('personalCenter.exclusivePrice.showAll', { n: exclusivePriceItems.length }) }}
                </Button>
              </div>
            </div>

            <!-- Recent orders -->
            <div class="yunyou-ticket-panel yunyou-segment">
              <div class="mb-3 flex flex-wrap items-center justify-between gap-2 border-b border-dashed border-[var(--yy-rule)] pb-3 md:mb-4 md:pb-3.5">
                <h2 class="text-[16px] font-bold leading-[22px] text-foreground md:text-[18px] md:leading-[25px]">
                  <span class="yunyou-kicker" data-heading>{{ t('personalCenter.overview.recentOrdersTitle') }}</span>
                </h2>
                <Button as-child variant="ghost" size="sm" data-yy-action="soft">
                  <router-link to="/me/orders">{{ t('personalCenter.overview.viewAllOrders') }}</router-link>
                </Button>
              </div>

              <div v-if="userProfileStore.loadingOrders" class="space-y-3" aria-busy="true">
                <div
                  v-for="idx in 3"
                  :key="idx"
                  aria-hidden="true"
                  class="theme-skeleton h-16 rounded-[10px] border border-[var(--yy-edge)]"
                ></div>
              </div>

              <div v-else-if="userProfileStore.recentOrders.length === 0" class="rounded-[10px] border border-dashed border-[var(--yy-rule)] px-4 py-6 text-center text-sm text-ink-secondary">
                {{ t('personalCenter.overview.emptyOrders') }}
              </div>

              <div v-else class="divide-y divide-dashed divide-[var(--yy-rule)]">
                <div
                  v-for="order in userProfileStore.recentOrders"
                  :key="order.order_no"
                  class="py-3.5 first:pt-1 last:pb-1"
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
                      <Button as-child variant="outline" size="sm" data-yy-action="soft">
                        <router-link :to="`/orders/${order.order_no}`">{{ t('orders.viewDetails') }}</router-link>
                      </Button>
                      <Button v-if="order.status === 'pending_payment'" as-child size="sm" data-yy-action="gold">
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
          <div v-else-if="currentSection === 'reseller' && canAccessResellerConsole" class="yunyou-ticket-panel yunyou-segment">
            <h2 class="text-[18px] font-bold text-foreground md:text-[20px]">
              <span class="yunyou-kicker" data-heading>{{ t('resellerConsole.title') }}</span>
            </h2>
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
