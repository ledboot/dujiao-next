<template>
  <div class="min-h-screen bg-background pt-[76px] pb-12 text-foreground md:pt-24 md:pb-16">
    <div class="theme-container">
      <header class="mb-6">
        <h1 class="text-2xl font-bold tracking-[-0.015em] leading-[1.3] text-foreground text-balance [overflow-wrap:anywhere] md:text-[2rem]">
          {{ t('cart.title') }}
        </h1>
        <p class="mt-1.5 text-sm text-ink-secondary text-pretty">{{ t('cart.subtitle') }}</p>
      </header>

      <CheckoutSteps class="mb-6" current-step="cart" />

      <!-- Empty State -->
      <EmptyState
        v-if="cartItems.length === 0"
        icon="cart"
        :title="t('cart.empty')"
        :action-label="t('cart.emptyAction')"
        action-to="/products"
      />

      <div
        v-else
        class="grid grid-cols-1 gap-6 lg:grid-cols-[minmax(0,1fr)_320px] xl:grid-cols-[minmax(0,1fr)_384px] lg:items-start"
      >
        <div class="min-w-0 space-y-4">
          <article
            v-for="item in cartItems"
            :key="cartItemKey(item)"
            class="rounded-lg border border-border bg-card p-4 text-card-foreground shadow-[var(--ui-shadow-1)] md:p-5"
          >
            <div class="flex gap-3.5 md:gap-5">
              <div
                class="h-14 w-14 shrink-0 overflow-hidden rounded-sm bg-muted theme-img-edge md:h-20 md:w-20 md:rounded-md"
              >
                <SmartImage
                  :src="cartItemImage(item)"
                  :alt="getLocalizedText(item.title)"
                  img-class="h-full w-full object-cover"
                />
              </div>

              <div class="min-w-0 flex-1">
                <div class="flex items-start justify-between gap-3">
                  <div class="min-w-0">
                    <router-link
                      :to="`/products/${item.slug}`"
                      class="block text-base font-semibold leading-[1.4] text-foreground transition-colors duration-[var(--ui-duration-fast)] hover:text-leaf [overflow-wrap:anywhere] md:text-lg"
                    >
                      {{ getLocalizedText(item.title) }}
                    </router-link>
                    <p class="mt-1 text-sm text-ink-secondary">
                      {{ t('cart.priceLabel') }}：<span class="font-mono font-semibold tabular-nums whitespace-nowrap text-foreground">{{ formatPrice(item.priceAmount, totalCurrency) }}</span>
                    </p>
                    <p v-if="itemSkuDisplay(item)" class="mt-1 text-xs text-muted-foreground [overflow-wrap:anywhere]">
                      {{ t('cart.skuLabel') }}：{{ itemSkuDisplay(item) }}
                    </p>
                    <p v-if="itemStockHint(item)" class="mt-1 text-xs text-muted-foreground">
                      {{ itemStockHint(item) }}
                    </p>
                    <div class="mt-2.5 flex flex-wrap gap-2">
                      <Badge
                        :variant="item.purchaseType === 'guest' ? 'warning' : 'success'"
                        size="xs"
                      >
                        {{ item.purchaseType === 'guest' ? t('productPurchase.guest') : t('productPurchase.member') }}
                      </Badge>
                      <Badge
                        :variant="item.fulfillmentType === 'auto' ? 'info' : 'neutral'"
                        size="xs"
                      >
                        {{ item.fulfillmentType === 'auto' ? t('products.fulfillmentType.auto') : t('products.fulfillmentType.manual') }}
                      </Badge>
                    </div>
                  </div>
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    @click="removeWithUndo(item)"
                    class="shrink-0 gap-1.5 text-ink-secondary hover:bg-danger-soft hover:text-danger"
                  >
                    <Trash2 class="h-4 w-4 shrink-0" :stroke-width="1.75" aria-hidden="true" />
                    <span class="hidden sm:inline">{{ t('cart.remove') }}</span>
                    <span class="sr-only sm:hidden">{{ t('cart.remove') }}</span>
                  </Button>
                </div>

                <div class="mt-4 flex flex-wrap items-center justify-between gap-3 border-t border-border pt-4">
                  <div class="flex items-center gap-2">
                    <Button
                      type="button"
                      variant="outline"
                      size="icon"
                      :aria-label="t('classic.decreaseQty')"
                      @click="updateQty(item, item.quantity - 1)"
                      :disabled="item.quantity <= itemPurchaseMin(item)"
                    >
                      <Minus class="h-4 w-4" :stroke-width="2" aria-hidden="true" />
                    </Button>
                    <input
                      type="number"
                      :id="`cart-qty-${item.productId}`"
                      :name="`cart-qty-${item.productId}`"
                      :aria-label="t('checkout.quantityLabel')"
                      :value="item.quantity"
                      @change="handleQtyChange(item, $event)"
                      :min="itemPurchaseMin(item)"
                      :max="itemMaxQuantity(item)"
                      class="cart-qty-input h-11 min-h-11 w-14 rounded-md border border-input bg-card px-2 text-center font-mono text-base font-semibold tabular-nums text-foreground transition-colors duration-[var(--ui-duration-fast)] hover:border-leaf focus-visible:border-leaf focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-ring"
                    />
                    <Button
                      type="button"
                      variant="outline"
                      size="icon"
                      :aria-label="t('classic.increaseQty')"
                      @click="updateQty(item, item.quantity + 1)"
                      :disabled="item.quantity >= itemMaxQuantity(item)"
                    >
                      <Plus class="h-4 w-4" :stroke-width="2" aria-hidden="true" />
                    </Button>
                  </div>

                  <div class="text-end">
                    <p class="text-xs font-medium text-muted-foreground">{{ t('checkout.totalPriceLabel') }}</p>
                    <p class="mt-0.5 font-mono text-base font-bold tabular-nums whitespace-nowrap text-foreground">
                      {{ itemSubtotal(item) }}
                    </p>
                  </div>
                </div>
                <p
                  v-if="quantityWarning(item)"
                  role="alert"
                  class="mt-3 rounded-md border border-warning/35 bg-warning-soft px-3 py-2 text-xs font-medium text-warning"
                >
                  {{ quantityWarning(item) }}
                </p>
              </div>
            </div>
          </article>
        </div>

        <aside
          ref="summaryRef"
          class="overflow-hidden rounded-lg border border-border bg-card text-card-foreground shadow-[var(--ui-shadow-1)]"
          :class="isSummarySticky ? 'lg:sticky lg:top-24' : ''"
        >
          <div class="p-5 md:p-6">
            <h2 class="mb-4 text-lg font-bold text-foreground">{{ t('cart.summaryTitle') }}</h2>
            <dl class="space-y-3 text-sm">
              <div class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
                <dt class="text-ink-secondary">{{ t('cart.itemsCount') }}</dt>
                <dd class="font-mono font-semibold tabular-nums whitespace-nowrap text-foreground">{{ totalItems }}</dd>
              </div>
            </dl>
            <div class="mt-4 rounded-md border border-border bg-secondary p-3 text-xs leading-relaxed text-ink-secondary">
              {{ t('cart.disclaimer') }}
            </div>
          </div>

          <div class="bg-summary p-5 text-on-summary md:p-6">
            <div class="theme-dashed-divider-summary mb-4" aria-hidden="true"></div>
            <div class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1.5">
              <span class="text-sm font-medium text-on-summary">{{ t('cart.totalLabel') }}</span>
              <div
                tabindex="0"
                role="region"
                :aria-label="t('cart.totalLabel')"
                class="max-w-full overflow-x-auto rounded-sm focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-warm"
              >
                <span class="font-mono text-2xl font-bold tabular-nums whitespace-nowrap text-warm">
                  {{ formatPrice(totalAmount, totalCurrency) }}
                </span>
              </div>
            </div>
            <Button
              as-child
              size="lg"
              class="mt-5 w-full border-transparent bg-warm font-semibold text-warm-foreground hover:bg-warm-hover classic:[&:not(:disabled):not([aria-disabled=true])]:active:bg-warm-active classic:focus-visible:outline-warm classic:focus-visible:outline-solid"
            >
              <router-link to="/checkout">
                {{ t('cart.checkout') }}
              </router-link>
            </Button>
          </div>

          <div class="border-t border-border bg-card p-4">
            <Button as-child variant="outline" size="lg" class="w-full font-semibold">
              <router-link to="/products">
                {{ t('cart.emptyAction') }}
              </router-link>
            </Button>
          </div>
        </aside>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Minus, Plus, Trash2 } from 'lucide-vue-next'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import EmptyState from '../components/EmptyState.vue'
import SmartImage from '../components/SmartImage.vue'
import CheckoutSteps from '../components/checkout/CheckoutSteps.vue'
import { useCart } from '../composables/useCart'

const { t } = useI18n()

const {
  getLocalizedText, formatPrice, totalCurrency,
  cartItems, totalItems, totalAmount,
  cartItemKey, cartItemImage, itemSkuDisplay, itemSubtotal, itemStockHint, quantityWarning,
  itemPurchaseMin, itemMaxQuantity,
  removeWithUndo, updateQty, handleQtyChange,
} = useCart()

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
<style scoped>
.cart-qty-input {
  appearance: textfield;
}
.cart-qty-input::-webkit-outer-spin-button,
.cart-qty-input::-webkit-inner-spin-button {
  appearance: none;
  margin: 0;
}
</style>
