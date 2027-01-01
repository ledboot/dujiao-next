<template>
  <article
    class="product-list-item group relative flex items-center gap-3 rounded-lg border border-border bg-card p-3 text-card-foreground shadow-[var(--ui-shadow-1)] sm:gap-4 sm:p-3.5"
    :class="{ 'is-sold-out': soldOut }"
  >
    <!-- Brand / Category / Product Thumbnail (56/34 mobile -> 72/44 desktop) -->
    <span
      v-if="currentCandidate?.type === 'brand' && brandMark.brand"
      class="yunyou-brand size-14 shrink-0 sm:size-[72px]"
      :data-brand="brandMark.brand"
      aria-hidden="true"
    >
      <img
        :key="currentCandidate.src"
        :src="currentCandidate.src"
        alt=""
        width="34"
        height="34"
        :loading="index < 4 ? 'eager' : 'lazy'"
        decoding="async"
        class="size-[34px] object-contain sm:size-[44px]"
        @error="handleImageError"
      />
    </span>
    <div
      v-else-if="currentCandidate?.type === 'category'"
      class="flex size-14 shrink-0 items-center justify-center overflow-hidden rounded-[10px] border border-[var(--yy-brand-edge)] bg-[var(--yy-brand-bg)] sm:size-[72px]"
      aria-hidden="true"
    >
      <img
        :key="currentCandidate.src"
        :src="currentCandidate.src"
        alt=""
        width="34"
        height="34"
        :loading="index < 4 ? 'eager' : 'lazy'"
        decoding="async"
        class="size-[34px] object-contain sm:size-[44px]"
        @error="handleImageError"
      />
    </div>
    <div
      v-else-if="currentCandidate?.type === 'photo'"
      class="relative size-14 shrink-0 overflow-hidden rounded-sm bg-secondary theme-img-edge sm:size-[72px]"
      aria-hidden="true"
    >
      <img
        :key="currentCandidate.src"
        :src="currentCandidate.src"
        alt=""
        :loading="index < 4 ? 'eager' : 'lazy'"
        decoding="async"
        class="product-list-img h-full w-full object-cover"
        :class="soldOut ? 'grayscale saturate-50 opacity-85' : ''"
        @error="handleImageError"
      />
    </div>
    <div
      v-else
      class="flex size-14 shrink-0 items-center justify-center rounded-sm bg-secondary text-muted-foreground theme-img-edge sm:size-[72px]"
      aria-hidden="true"
    >
      <ImageIcon class="size-6" :stroke-width="1.5" />
    </div>

    <!-- Info Column (shrinkable; 2-line title + prioritized badges + mobile price below) -->
    <div class="flex min-w-0 flex-1 flex-col justify-center gap-1.5">
      <h3 class="line-clamp-2 text-sm font-semibold leading-[1.4] text-foreground [overflow-wrap:anywhere] sm:text-base">
        <router-link
          :to="`/products/${product.slug}`"
          class="product-list-link text-foreground transition-colors duration-[var(--ui-duration-fast)] focus-visible:outline-none after:absolute after:inset-0 after:z-10"
          @click="handleLinkClick"
        >
          {{ getLocalizedText(product.title) }}
        </router-link>
      </h3>

      <!-- Badges (max 2, stock anomaly prioritized) -->
      <div class="flex flex-wrap items-center gap-1.5">
        <template v-if="hasStockAnomaly">
          <Badge
            size="xs"
            :variant="soldOut ? 'destructive' : getStockBadgeVariant(product.stock_status)"
          >
            {{ soldOut ? t('products.stockStatus.outOfStock') : getStockStatusLabel(product) }}
          </Badge>
          <Badge
            size="xs"
            :variant="product.fulfillment_type === 'auto' ? 'info' : 'neutral'"
          >
            {{ getFulfillmentTypeLabel(product.fulfillment_type) }}
          </Badge>
          <span class="hidden text-xs text-muted-foreground sm:inline">
            {{ getPurchaseTypeLabel(product.purchase_type) }}
          </span>
        </template>

        <template v-else>
          <Badge
            size="xs"
            :variant="product.fulfillment_type === 'auto' ? 'info' : 'neutral'"
          >
            {{ getFulfillmentTypeLabel(product.fulfillment_type) }}
          </Badge>
          <Badge
            size="xs"
            :variant="product.purchase_type === 'guest' ? 'warning' : 'success'"
          >
            {{ getPurchaseTypeLabel(product.purchase_type) }}
          </Badge>
        </template>
      </div>

      <!-- Mobile Price (placed cleanly under title & badges on narrow viewports) -->
      <div class="flex flex-wrap items-baseline gap-x-2 gap-y-0.5 sm:hidden">
        <template v-if="exclusivePrice !== null">
          <span class="font-mono text-base font-bold tabular-nums whitespace-nowrap text-warning">
            {{ formatPrice(exclusivePrice, siteCurrency) }}
          </span>
          <span class="theme-price-original text-xs">
            {{ formatPrice(product.price_amount, siteCurrency) }}
          </span>
          <span class="text-xs font-semibold text-warning">{{ t('products.memberPriceTag') }}</span>
        </template>
        <template v-else-if="hasPromotionPrice(product)">
          <span class="font-mono text-base font-bold tabular-nums whitespace-nowrap theme-price-promotion">
            {{ formatPrice(getPromotionPriceAmount(product), siteCurrency) }}
          </span>
          <span class="theme-price-original text-xs">
            {{ formatPrice(product.price_amount, siteCurrency) }}
          </span>
          <span class="text-xs font-semibold text-danger">{{ t('products.promotionTag') }}</span>
        </template>
        <template v-else>
          <span class="font-mono text-base font-bold tabular-nums whitespace-nowrap text-foreground">
            {{ formatPrice(product.price_amount, siteCurrency) }}
          </span>
          <span v-if="hasWholesalePrices(product)" class="text-xs font-semibold text-success">
            {{ t('products.wholesaleTag') }}
          </span>
          <span v-else-if="hasPromotionRules(product)" class="text-xs font-semibold text-warning">
            {{ t('products.promotionBadge') }}
          </span>
        </template>
      </div>
    </div>

    <!-- Trailing Column: Desktop Price + Quick Buy (44x44px sibling button) -->
    <div class="flex shrink-0 items-center gap-2 sm:gap-3">
      <!-- Desktop Price -->
      <div class="hidden text-end sm:flex sm:flex-col sm:items-end">
        <template v-if="exclusivePrice !== null">
          <span class="theme-price-sm text-warning">
            {{ formatPrice(exclusivePrice, siteCurrency) }}
          </span>
          <div class="mt-0.5 flex items-center gap-1.5">
            <span class="theme-price-original text-xs">
              {{ formatPrice(product.price_amount, siteCurrency) }}
            </span>
            <span class="text-xs font-semibold text-warning">
              {{ t('products.memberPriceTag') }}
            </span>
          </div>
        </template>
        <template v-else-if="hasPromotionPrice(product)">
          <span class="theme-price-sm theme-price-promotion">
            {{ formatPrice(getPromotionPriceAmount(product), siteCurrency) }}
          </span>
          <div class="mt-0.5 flex items-center gap-1.5">
            <span class="theme-price-original text-xs">
              {{ formatPrice(product.price_amount, siteCurrency) }}
            </span>
            <span class="text-xs font-semibold text-danger">
              {{ t('products.promotionTag') }}
            </span>
          </div>
        </template>
        <template v-else>
          <span class="theme-price-sm">
            {{ formatPrice(product.price_amount, siteCurrency) }}
          </span>
          <span v-if="hasWholesalePrices(product)" class="mt-0.5 text-xs font-semibold text-success">
            {{ t('products.wholesaleTag') }}
          </span>
          <span v-else-if="hasPromotionRules(product)" class="mt-0.5 text-xs font-semibold text-warning">
            {{ t('products.promotionBadge') }}
          </span>
        </template>
      </div>

      <!-- Quick buy button (wrapped above stretched link so disabled pointer-events-none never falls through) -->
      <div
        class="relative z-20 inline-flex shrink-0"
        :class="{ 'cursor-not-allowed': soldOut }"
        @click.stop
      >
        <Button
          type="button"
          variant="secondary"
          size="icon"
          data-yy-action="soft"
          class="h-11 w-11 rounded-md"
          :aria-label="t('products.quickBuyAria')"
          :disabled="soldOut"
          @click.stop="$emit('quickBuy', product)"
        >
          <ShoppingCart class="size-[18px]" :stroke-width="1.75" aria-hidden="true" />
        </Button>
      </div>

      <ChevronRight
        class="hidden size-4 shrink-0 text-muted-foreground transition-colors duration-[var(--ui-duration-fast)] sm:block"
        :stroke-width="1.75"
        aria-hidden="true"
      />
    </div>
  </article>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ChevronRight, Image as ImageIcon, ShoppingCart } from 'lucide-vue-next'
import { getFirstImageUrl } from '../utils/image'
import { resolveBrandLogo } from '../utils/brandLogo'
import { useLocalized, useProductLabels } from '../composables/useProduct'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'

const props = withDefaults(defineProps<{
  product: any
  index?: number
  animationStep?: number
}>(), {
  index: 0,
  animationStep: 30,
})

const emit = defineEmits<{
  click: [slug: string]
  quickBuy: [product: any]
}>()

const { t } = useI18n()
const { getLocalizedText, siteCurrency, formatPrice } = useLocalized()
const {
  getPurchaseTypeLabel,
  getFulfillmentTypeLabel,
  getStockBadgeVariant,
  getStockStatusLabel,
  isSoldOut,
  hasPromotionPrice,
  getPromotionPriceAmount,
  hasPromotionRules,
  hasWholesalePrices,
  getCardExclusivePrice,
} = useProductLabels()

const exclusivePrice = computed(() => getCardExclusivePrice(props.product))
const soldOut = computed(() => isSoldOut(props.product))
const hasStockAnomaly = computed(() =>
  soldOut.value ||
  props.product?.stock_status === 'out_of_stock' ||
  props.product?.stock_status === 'low_stock',
)

type ListImageCandidate = { src: string; type: 'category' | 'brand' | 'photo' }

const brandMark = computed(() => resolveBrandLogo(props.product, getLocalizedText))
const imageErrored = ref(false)
const attemptIdx = ref(0)

const imageCandidates = computed<ListImageCandidate[]>(() => {
  const arr: ListImageCandidate[] = []
  const seen = new Set<string>()
  const push = (src: string, type: ListImageCandidate['type']) => {
    if (!src || seen.has(src)) return
    seen.add(src)
    arr.push({ src, type })
  }
  push(brandMark.value.iconSrc, 'category')
  push(brandMark.value.logoSrc, 'brand')
  push(getFirstImageUrl(props.product?.images), 'photo')
  return arr
})

const currentCandidate = computed(() =>
  imageErrored.value ? null : (imageCandidates.value[attemptIdx.value] ?? null),
)

watch(
  () => [
    props.product?.id,
    props.product?.slug,
    imageCandidates.value.map((item) => `${item.type}:${item.src}`).join('|'),
  ],
  () => {
    attemptIdx.value = 0
    imageErrored.value = false
  },
)

const handleImageError = () => {
  if (attemptIdx.value < imageCandidates.value.length - 1) {
    attemptIdx.value += 1
  } else {
    imageErrored.value = true
  }
}

const handleLinkClick = (event: MouseEvent) => {
  if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey || event.button !== 0) {
    return
  }
  event.preventDefault()
  emit('click', props.product.slug)
}
</script>

<style scoped>
.product-list-item {
  cursor: pointer;
  transition:
    border-color var(--ui-duration-fast, 120ms) var(--ui-ease-out, cubic-bezier(0.16, 1, 0.3, 1)),
    background-color var(--ui-duration-fast, 120ms) var(--ui-ease-out, cubic-bezier(0.16, 1, 0.3, 1)),
    box-shadow var(--ui-duration-panel, 220ms) var(--ui-ease-out, cubic-bezier(0.16, 1, 0.3, 1));
}

.product-list-item:focus-within {
  border-color: var(--ui-leaf);
}

.product-list-item:has(.product-list-link:focus-visible) {
  outline: 2px solid var(--ui-focus-ring);
  outline-offset: 3px;
}

@supports not selector(:has(*)) {
  .product-list-link:focus-visible {
    outline: 2px solid var(--ui-focus-ring);
    outline-offset: 2px;
  }
}

.product-list-item:not(.is-sold-out):hover {
  border-color: var(--ui-leaf);
  box-shadow: var(--ui-shadow-2);
}

.product-list-item:hover .product-list-link {
  color: var(--ui-leaf, var(--ui-accent));
}
</style>
