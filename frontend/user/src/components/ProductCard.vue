<template>
  <article
    ref="cardRef"
    class="product-card group relative flex h-full flex-col rounded-[13px] border bg-card text-card-foreground"
    :class="{
      'is-sold-out': soldOut,
      'is-hovered': isHovered,
      'is-tracking': isTracking,
      'is-pressed': isPressed,
      'is-touch-pulse': isTouchPulse,
    }"
    :style="{ '--card-delay': `${Math.min(props.index, 8) * 34}ms` }"
    @pointerenter="handlePointerEnter"
    @pointermove="handlePointerMove"
    @pointerleave="handlePointerLeave"
    @pointerdown="handlePointerDown"
    @pointerup="handlePointerUp"
    @pointercancel="handlePointerCancel"
  >
    <!-- Clipped pointer-following warm radial wash (keeps card overflow visible for side notches) -->
    <span class="ticket-wash" aria-hidden="true" />

    <!-- Top Row: Brand/Service Icon Tile + Delivery Pill (+ optional stock anomaly pill) -->
    <div class="flex items-center justify-between gap-2">
      <!-- Official brand logo uses standalone .yunyou-brand (never .ticket-mark) -->
      <span
        v-if="currentMark?.type === 'brand'"
        class="yunyou-brand ticket-brand-tile shrink-0"
        :data-brand="currentMark.brand"
        aria-hidden="true"
      >
        <img
          :key="currentMark.src"
          :src="currentMark.src"
          alt=""
          width="22"
          height="22"
          decoding="async"
          @error="handleMarkError"
        />
      </span>

      <span
        v-else
        class="ticket-mark shrink-0"
        :class="ticketMarkClass"
        aria-hidden="true"
      >
        <!-- Admin category icon takes priority over brand / service marks -->
        <img
          v-if="currentMark?.type === 'category'"
          :key="currentMark.src"
          :src="currentMark.src"
          alt=""
          width="22"
          height="22"
          loading="lazy"
          decoding="async"
          class="size-[22px] object-contain md:size-[25px]"
          @error="handleMarkError"
        />

        <!-- SMS Verification Bubble -->
        <svg
          v-else-if="currentMark?.type === 'service' && currentMark.kind === 'receive-sms'"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="1.8"
          stroke-linecap="round"
          stroke-linejoin="round"
        >
          <path d="M3 4H21V17H10L4 21V17H3ZM7 9H17M7 13H13" />
        </svg>

        <!-- Static Residential IP Globe -->
        <svg
          v-else-if="currentMark?.type === 'service' && currentMark.kind === 'static-ip'"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="1.8"
          stroke-linecap="round"
          stroke-linejoin="round"
        >
          <path d="M22 12A10 10 0 1 1 2 12A10 10 0 1 1 22 12M2 12H22M12 2Q4 12 12 22Q20 12 12 2" />
        </svg>

        <!-- Agents / Reseller -->
        <svg
          v-else-if="currentMark?.type === 'service' && currentMark.kind === 'agents'"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="1.8"
          stroke-linecap="round"
          stroke-linejoin="round"
        >
          <path d="M13 8A4 4 0 1 1 5 8A4 4 0 1 1 13 8M2 20Q2 15 9 15Q16 15 16 20M16 5Q22 8 16 12M18 15Q22 16 22 20" />
        </svg>

        <!-- Fallback: real product thumbnail or neutral package icon -->
        <img
          v-else-if="currentMark?.type === 'photo'"
          :key="currentMark.src"
          :src="currentMark.src"
          alt=""
          loading="lazy"
          decoding="async"
          class="h-full w-full rounded-[inherit] object-cover"
          :class="soldOut ? 'grayscale saturate-50 opacity-80' : ''"
          @error="handleMarkError"
        />
        <Package v-else class="size-5" :stroke-width="1.75" />
      </span>

      <div class="flex min-w-0 flex-wrap items-center justify-end gap-1">
        <span
          v-if="hasStockAnomaly"
          class="ticket-tag"
          :class="soldOut ? 'is-soldout' : 'is-lowstock'"
        >
          {{ soldOut ? t('products.stockStatus.outOfStock') : getStockStatusLabel(product) }}
        </span>
        <span
          class="ticket-tag"
          :class="`is-${deliveryMode}`"
        >
          <Zap v-if="deliveryMode === 'auto'" class="size-3.5 shrink-0" :stroke-width="2" aria-hidden="true" />
          <ShieldCheck v-else-if="deliveryMode === 'upstream'" class="size-3.5 shrink-0" :stroke-width="2" aria-hidden="true" />
          <User v-else class="size-3.5 shrink-0" :stroke-width="2" aria-hidden="true" />
          <span>{{ deliveryLabel }}</span>
        </span>
      </div>
    </div>

    <!-- Clean Title (stretched primary link; sibling to quick-buy button) -->
    <h3 class="mt-3.5 mb-1 line-clamp-2 text-[15px] font-bold leading-[1.32] tracking-[-0.02em] text-foreground [overflow-wrap:anywhere] md:text-[18px]">
      <router-link
        :to="`/products/${product.slug}`"
        class="product-card-link text-foreground transition-colors duration-[var(--ui-duration-fast)] focus-visible:outline-none after:absolute after:inset-0 after:z-10"
        @click="handleCardLinkClick"
      >
        {{ getLocalizedText(product.title) }}
      </router-link>
    </h3>

    <!-- Concise 1-line Subtitle (description, falling back to tags) -->
    <p
      v-if="subtitleText"
      class="mb-3.5 line-clamp-1 min-h-[1.55em] text-xs leading-[1.55] text-ink-secondary md:text-[13.5px]"
    >
      {{ subtitleText }}
    </p>
    <div
      v-else
      class="mb-3.5 min-h-[1.55em]"
      aria-hidden="true"
    />

    <!-- Dashed Cutout Price Bar & Circular ↗ Quick-Buy Button -->
    <div class="ticket-pricebar relative mt-auto flex items-center justify-between gap-2">
      <div class="min-w-0 max-w-full overflow-x-auto">
        <div class="flex flex-wrap items-baseline gap-x-2 gap-y-0.5">
          <span
            v-if="exclusivePrice !== null"
            class="ticket-price text-warning"
            :aria-label="t('products.priceAria', { price: formatPrice(exclusivePrice, siteCurrency) })"
          >
            <small v-if="exclusiveParts.prefix" class="ticket-currency">{{ exclusiveParts.prefix }}</small>{{ exclusiveParts.number }}<small v-if="exclusiveParts.suffix" class="ticket-currency-suffix">{{ exclusiveParts.suffix }}</small>
          </span>
          <span
            v-else-if="hasPromotionPrice(product)"
            class="ticket-price theme-price-promotion"
            :aria-label="t('products.promotionPriceAria', { price: formatPrice(getPromotionPriceAmount(product), siteCurrency) })"
          >
            <small v-if="promotionParts.prefix" class="ticket-currency">{{ promotionParts.prefix }}</small>{{ promotionParts.number }}<small v-if="promotionParts.suffix" class="ticket-currency-suffix">{{ promotionParts.suffix }}</small>
          </span>
          <span
            v-else
            class="ticket-price"
            :aria-label="t('products.priceAria', { price: formatPrice(product.price_amount, siteCurrency) })"
          >
            <small v-if="regularParts.prefix" class="ticket-currency">{{ regularParts.prefix }}</small>{{ regularParts.number }}<small v-if="regularParts.suffix" class="ticket-currency-suffix">{{ regularParts.suffix }}</small>
          </span>

          <span
            v-if="exclusivePrice !== null || hasPromotionPrice(product)"
            class="theme-price-original text-xs"
            :aria-label="t('products.originalPriceAria', { price: formatPrice(product.price_amount, siteCurrency) })"
          >
            {{ regularParts.prefix }}{{ regularParts.number }}{{ regularParts.suffix ? ` ${regularParts.suffix}` : '' }}
          </span>
        </div>
      </div>

      <button
        type="button"
        class="ticket-go relative z-20 grid size-11 shrink-0 place-items-center rounded-full text-foreground"
        :aria-label="t('products.quickBuyAria')"
        :disabled="soldOut"
        @click.stop="$emit('quickBuy', product)"
      >
        <ArrowUpRight class="size-[18px]" :stroke-width="2" aria-hidden="true" />
      </button>
    </div>
  </article>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ArrowUpRight, Package, ShieldCheck, User, Zap } from 'lucide-vue-next'
import { getFirstImageUrl } from '../utils/image'
import { resolveBrandLogo, type Brand } from '../utils/brandLogo'
import { useLocalized, useProductLabels } from '../composables/useProduct'

type DeliveryMode = 'auto' | 'upstream' | 'manual'
type CardMarkCandidate =
  | { type: 'category'; src: string }
  | { type: 'brand'; src: string; brand: Brand }
  | { type: 'service'; kind: 'receive-sms' | 'static-ip' | 'agents' }
  | { type: 'photo'; src: string }

interface PriceParts {
  prefix: string
  number: string
  suffix: string
}

const CURRENCY_SYMBOLS: Record<string, string> = {
  CNY: '¥',
  RMB: '¥',
  USD: '$',
  EUR: '€',
  GBP: '£',
  HKD: 'HK$',
  TWD: 'NT$',
  JPY: '¥',
}

const props = withDefaults(defineProps<{
  product: any
  index?: number
  maxTags?: number
  animationStep?: number
}>(), {
  index: 0,
  maxTags: 2,
  animationStep: 50,
})

const emit = defineEmits<{
  click: [slug: string]
  quickBuy: [product: any]
}>()

const { t } = useI18n()
const { getLocalizedText, siteCurrency, formatPrice } = useLocalized()
const {
  getFulfillmentTypeLabel,
  getStockStatusLabel,
  isSoldOut,
  hasPromotionPrice,
  getPromotionPriceAmount,
  getCardExclusivePrice,
} = useProductLabels()

const exclusivePrice = computed(() => getCardExclusivePrice(props.product))
const soldOut = computed(() => isSoldOut(props.product))
const hasStockAnomaly = computed(() =>
  soldOut.value ||
  props.product?.stock_status === 'out_of_stock' ||
  props.product?.stock_status === 'low_stock',
)
const subtitleText = computed(() => {
  const desc = getLocalizedText(props.product?.description)?.trim()
  if (desc) return desc
  const tags = Array.isArray(props.product?.tags)
    ? props.product.tags
        .map((tag: unknown) => String(tag ?? '').trim())
        .filter(Boolean)
        .slice(0, 3)
    : []
  return tags.join(' · ')
})

// Resolve delivery tag style & label
const deliveryMode = computed<DeliveryMode>(() => {
  const ft = String(props.product?.fulfillment_type || '').toLowerCase()
  if (ft === 'upstream') return 'upstream'
  if (ft === 'auto') return 'auto'
  return 'manual'
})

const deliveryLabel = computed(() => {
  if (deliveryMode.value === 'upstream') return t('classic.upstreamFulfillment')
  return getFulfillmentTypeLabel(deliveryMode.value)
})

// Resolve brand / service / image candidate queue (category icon -> brand/service -> product photo -> fallback)
const brandMark = computed(() => resolveBrandLogo(props.product, getLocalizedText))

const markCandidates = computed<CardMarkCandidate[]>(() => {
  const list: CardMarkCandidate[] = []
  const seenUrls = new Set<string>()
  const addUrl = (src: string, item: CardMarkCandidate) => {
    if (!src || seenUrls.has(src)) return
    seenUrls.add(src)
    list.push(item)
  }

  if (brandMark.value.iconSrc) {
    addUrl(brandMark.value.iconSrc, { type: 'category', src: brandMark.value.iconSrc })
  }

  if (brandMark.value.brand && brandMark.value.logoSrc) {
    addUrl(brandMark.value.logoSrc, {
      type: 'brand',
      src: brandMark.value.logoSrc,
      brand: brandMark.value.brand,
    })
  } else if (
    brandMark.value.kind === 'receive-sms' ||
    brandMark.value.kind === 'static-ip' ||
    brandMark.value.kind === 'agents'
  ) {
    list.push({ type: 'service', kind: brandMark.value.kind })
  }

  const photo = getFirstImageUrl(props.product?.images)
  if (photo) {
    addUrl(photo, { type: 'photo', src: photo })
  }

  return list
})

const markIdx = ref(0)
const markExhausted = ref(false)

watch(
  () => [
    props.product?.id,
    props.product?.slug,
    markCandidates.value
      .map((item) => (item.type === 'service' ? `service:${item.kind}` : `${item.type}:${item.src}`))
      .join('|'),
  ],
  () => {
    markIdx.value = 0
    markExhausted.value = false
  },
)

const currentMark = computed(() =>
  markExhausted.value ? null : (markCandidates.value[markIdx.value] ?? null),
)

const handleMarkError = () => {
  if (markIdx.value < markCandidates.value.length - 1) {
    markIdx.value += 1
  } else {
    markExhausted.value = true
  }
}

const ticketMarkClass = computed(() => {
  const active = currentMark.value
  if (!active) return 'is-fallback'
  if (active.type === 'category') return 'is-category-icon'
  if (active.type === 'service') return `is-${active.kind}`
  return 'is-fallback'
})

// Display-only compact price formatter (strips trailing .00, uses currency symbol)
const formatTicketPriceParts = (amount: unknown, currency: string): PriceParts => {
  if (amount === null || amount === undefined || amount === '') {
    return { prefix: '', number: '-', suffix: '' }
  }
  const num = Number(amount)
  let numberText = String(amount)
  if (Number.isFinite(num)) {
    const fixed = num.toFixed(2)
    numberText = fixed.endsWith('.00') ? String(Math.round(num)) : fixed
  }
  const code = String(currency || '').trim().toUpperCase()
  const symbol = CURRENCY_SYMBOLS[code]
  if (symbol) {
    return { prefix: symbol, number: numberText, suffix: '' }
  }
  return { prefix: '', number: numberText, suffix: code }
}

const regularParts = computed(() => formatTicketPriceParts(props.product?.price_amount, siteCurrency.value))
const promotionParts = computed(() => formatTicketPriceParts(getPromotionPriceAmount(props.product), siteCurrency.value))
const exclusiveParts = computed(() => formatTicketPriceParts(exclusivePrice.value, siteCurrency.value))

// Pointer-following warm radial glow + tactile hover & touch/press feedback
const cardRef = ref<HTMLElement | null>(null)
const isHovered = ref(false)
const isTracking = ref(false)
const isPressed = ref(false)
const isTouchPulse = ref(false)
let rafId = 0
let lastX = 0
let lastY = 0
let touchPulseTimer: ReturnType<typeof setTimeout> | null = null
const reducedMotion = typeof window !== 'undefined' && typeof window.matchMedia === 'function'
  ? window.matchMedia('(prefers-reduced-motion: reduce)')
  : null

const setWashCoords = (clientX: number, clientY: number) => {
  const el = cardRef.value
  if (!el) return
  const rect = el.getBoundingClientRect()
  el.style.setProperty('--wash-x', `${clientX - rect.left}px`)
  el.style.setProperty('--wash-y', `${clientY - rect.top}px`)
}

const applyWash = () => {
  rafId = 0
  if (!cardRef.value || reducedMotion?.matches) return
  setWashCoords(lastX, lastY)
  isTracking.value = true
}

const handlePointerEnter = (event: PointerEvent) => {
  if (event.pointerType === 'touch') return
  isHovered.value = true
  if (reducedMotion?.matches) return
  lastX = event.clientX
  lastY = event.clientY
  if (!rafId) {
    rafId = window.requestAnimationFrame(applyWash)
  }
}

const handlePointerMove = (event: PointerEvent) => {
  if (event.pointerType === 'touch') return
  isHovered.value = true
  if (reducedMotion?.matches) return
  lastX = event.clientX
  lastY = event.clientY
  if (!rafId) {
    rafId = window.requestAnimationFrame(applyWash)
  }
}

const handlePointerDown = (event: PointerEvent) => {
  if (event.pointerType === 'mouse' && event.button !== 0) return
  if ((event.target as HTMLElement | null)?.closest('.ticket-go')) return
  isPressed.value = true
  if (!reducedMotion?.matches) {
    setWashCoords(event.clientX, event.clientY)
  }
  if (event.pointerType === 'touch') {
    isTouchPulse.value = true
    if (touchPulseTimer) clearTimeout(touchPulseTimer)
    touchPulseTimer = setTimeout(() => {
      isTouchPulse.value = false
      touchPulseTimer = null
    }, 260)
  }
}

const handlePointerUp = () => {
  isPressed.value = false
}

const handlePointerCancel = () => {
  isPressed.value = false
}

const handlePointerLeave = () => {
  if (rafId) {
    window.cancelAnimationFrame(rafId)
    rafId = 0
  }
  isHovered.value = false
  isTracking.value = false
  isPressed.value = false
}

onBeforeUnmount(() => {
  if (rafId) {
    window.cancelAnimationFrame(rafId)
    rafId = 0
  }
  if (touchPulseTimer) {
    clearTimeout(touchPulseTimer)
    touchPulseTimer = null
  }
})

const handleCardLinkClick = (event: MouseEvent) => {
  if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey || event.button !== 0) {
    return
  }
  event.preventDefault()
  emit('click', props.product.slug)
}
</script>

<style scoped>
.product-card {
  --ticket-border: var(--ui-border);
  --ticket-hover-border: #62a586;
  --ticket-dash: #d2ded8;
  --ticket-go-bg: #edf3ec;
  --ticket-go-hover-fg: #ffffff;
  isolation: isolate;
  overflow: visible;
  cursor: pointer;
  -webkit-tap-highlight-color: transparent;
  border-color: var(--ticket-border);
  padding: 15px 15px 0;
  box-shadow: 0 2px 2px rgba(22, 58, 42, 0.025);
  transition:
    border-color var(--ui-duration-panel, 220ms) var(--ui-ease-out, cubic-bezier(0.16, 1, 0.3, 1)),
    box-shadow var(--ui-duration-panel, 220ms) var(--ui-ease-out, cubic-bezier(0.16, 1, 0.3, 1)),
    transform var(--ui-duration-panel, 220ms) var(--ui-ease-out, cubic-bezier(0.16, 1, 0.3, 1));
}

@keyframes ticket-post-in {
  from {
    opacity: 0.36;
    transform: translateY(10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@media (prefers-reduced-motion: no-preference) {
  .product-card {
    animation: ticket-post-in 0.38s cubic-bezier(0.22, 1, 0.36, 1) var(--card-delay, 0ms) backwards;
  }
}

.dark .product-card {
  --ticket-hover-border: #4e8a74;
  --ticket-dash: #345247;
  --ticket-go-bg: #172a24;
  --ticket-go-hover-fg: #0b1512;
  box-shadow: var(--ui-shadow-1);
}

@media (min-width: 768px) {
  .product-card {
    padding: 20px 20px 0;
  }
}

/* Pointer-following radial wash (contained inside rounded corners, behind content) */
.ticket-wash {
  position: absolute;
  inset: 0;
  z-index: -1;
  overflow: hidden;
  border-radius: inherit;
  pointer-events: none;
}

.ticket-wash::before {
  content: '';
  position: absolute;
  left: -140px;
  top: -140px;
  width: 280px;
  height: 280px;
  background: radial-gradient(circle, rgba(255, 204, 67, 0.34), rgba(204, 238, 230, 0.62) 45%, transparent 72%);
  opacity: 0;
  transform: translate3d(var(--wash-x, 120px), var(--wash-y, 40px), 0);
  transition: opacity 280ms ease-out, transform 100ms ease-out;
}

.dark .ticket-wash::before {
  background: radial-gradient(circle, rgba(44, 196, 152, 0.24), rgba(255, 212, 92, 0.11) 45%, transparent 72%);
}

.product-card.is-tracking .ticket-wash::before,
.product-card.is-pressed .ticket-wash::before,
.product-card.is-touch-pulse .ticket-wash::before {
  opacity: 1;
  transition-duration: 110ms, 70ms;
}

.product-card.is-sold-out.is-tracking .ticket-wash::before,
.product-card.is-sold-out.is-pressed .ticket-wash::before,
.product-card.is-sold-out.is-touch-pulse .ticket-wash::before {
  opacity: 0.65;
}

/* Official Brand Tile (sizing only; colors/borders owned by global .yunyou-brand) */
.ticket-brand-tile {
  width: 35px;
  height: 35px;
}

.ticket-brand-tile > img {
  width: 22px;
  height: 22px;
}

@media (min-width: 768px) {
  .ticket-brand-tile {
    width: 41px;
    height: 41px;
  }

  .ticket-brand-tile > img {
    width: 25px;
    height: 25px;
  }
}

/* Service / Category / Fallback Icon Tile */
.ticket-mark {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 35px;
  height: 35px;
  border-radius: 10px;
  color: #ffffff;
  background-color: var(--ui-bg-soft);
  transition: transform 180ms cubic-bezier(0.22, 1, 0.36, 1);
}

.ticket-mark svg {
  width: 22px;
  height: 22px;
  display: block;
}

@media (min-width: 768px) {
  .ticket-mark {
    width: 41px;
    height: 41px;
  }

  .ticket-mark svg {
    width: 25px;
    height: 25px;
  }
}

.ticket-mark.is-receive-sms {
  background-color: #e7edf2;
  color: #355472;
}

.dark .ticket-mark.is-receive-sms {
  background-color: #1b2c38;
  color: #90b8d8;
}

.ticket-mark.is-static-ip {
  background-color: #dcf2ec;
  color: #12705c;
}

.dark .ticket-mark.is-static-ip {
  background-color: #14362e;
  color: #66ddb5;
}

.ticket-mark.is-agents {
  background-color: var(--ui-accent-warm);
  color: #103f38;
}

.ticket-mark.is-category-icon {
  background-color: var(--yy-brand-bg);
  box-shadow: inset 0 0 0 1px var(--yy-brand-edge);
  overflow: hidden;
}

.ticket-mark.is-fallback {
  background-color: var(--ui-bg-soft);
  color: var(--ui-leaf);
  overflow: hidden;
}

/* Delivery & Stock Status Pills */
.ticket-tag {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border-radius: 6px;
  padding: 0 7px;
  font-size: 11px;
  line-height: 22px;
  font-weight: 550;
  white-space: nowrap;
}

@media (min-width: 768px) {
  .ticket-tag {
    padding: 0 9px;
    font-size: 13px;
    line-height: 25px;
  }
}

.ticket-tag.is-auto {
  color: #17634b;
  background-color: #e9f6ed;
}

.dark .ticket-tag.is-auto {
  color: #6fe4a6;
  background-color: #143629;
}

.ticket-tag.is-upstream {
  color: #315e7b;
  background-color: #eaf3f7;
}

.dark .ticket-tag.is-upstream {
  color: #90dbd1;
  background-color: #163331;
}

.ticket-tag.is-manual {
  color: #87541b;
  background-color: #fff3d9;
}

.dark .ticket-tag.is-manual {
  color: #ffd45c;
  background-color: #392e19;
}

.ticket-tag.is-soldout {
  color: #b64332;
  background-color: #ffede8;
}

.dark .ticket-tag.is-soldout {
  color: #ff9988;
  background-color: #3b2421;
}

.ticket-tag.is-lowstock {
  color: #80500d;
  background-color: #fff4d4;
}

.dark .ticket-tag.is-lowstock {
  color: #ffd45c;
  background-color: #392e19;
}

/* Signature Dashed Price Bar with Left/Right Ticket Cutout Notches */
.ticket-pricebar {
  border-top: 1px dashed var(--ticket-dash);
  padding: 11px 0 13px;
}

.ticket-pricebar::before,
.ticket-pricebar::after {
  content: '';
  position: absolute;
  top: -6px;
  z-index: 2;
  width: 7px;
  height: 12px;
  background-color: var(--ui-bg-page);
  border: 1px solid var(--ticket-border);
  pointer-events: none;
  transition: border-color var(--ui-duration-panel, 220ms) var(--ui-ease-out, cubic-bezier(0.16, 1, 0.3, 1));
}

.ticket-pricebar::before {
  left: -16px;
  border-left: 0;
  border-radius: 0 9px 9px 0;
}

.ticket-pricebar::after {
  right: -16px;
  border-right: 0;
  border-radius: 9px 0 0 9px;
}

@media (min-width: 768px) {
  .ticket-pricebar::before {
    left: -21px;
  }

  .ticket-pricebar::after {
    right: -21px;
  }
}

/* Compact Currency + Tabular Price */
.ticket-price {
  font-family: var(--ui-sans, inherit);
  font-size: 19px;
  font-weight: 800;
  line-height: 1.15;
  letter-spacing: -0.04em;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
  color: var(--ui-price-primary);
}

@media (min-width: 768px) {
  .ticket-price {
    font-size: 22px;
  }
}

.ticket-currency {
  font-size: 13px;
  font-weight: 700;
  letter-spacing: 0;
  margin-right: 3px;
}

@media (min-width: 768px) {
  .ticket-currency {
    font-size: 14px;
  }
}

.ticket-currency-suffix {
  font-size: 12px;
  font-weight: 600;
  letter-spacing: 0;
  margin-left: 3px;
}

/* Circular ↗ Action Button */
.ticket-go {
  background-color: var(--ticket-go-bg);
  color: var(--ui-text-primary);
  cursor: pointer;
  -webkit-tap-highlight-color: transparent;
  transition:
    background-color var(--ui-duration-fast, 120ms) var(--ui-ease-out, cubic-bezier(0.16, 1, 0.3, 1)),
    color var(--ui-duration-fast, 120ms) var(--ui-ease-out, cubic-bezier(0.16, 1, 0.3, 1)),
    transform var(--ui-duration-fast, 120ms) var(--ui-ease-out, cubic-bezier(0.16, 1, 0.3, 1));
}

.ticket-go svg {
  transition: transform 180ms cubic-bezier(0.22, 1, 0.36, 1);
}

.ticket-go:active:not(:disabled) {
  transform: scale(0.92);
}

.ticket-go:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

.ticket-go:focus-visible {
  outline: 2px solid var(--ui-focus-ring);
  outline-offset: 2px;
}

/* Focus-within & Focus Ring on Card Link */
.product-card:focus-within {
  border-color: var(--ticket-hover-border);
}

.product-card:focus-within .ticket-pricebar::before,
.product-card:focus-within .ticket-pricebar::after {
  border-color: var(--ticket-hover-border);
}

.product-card:has(.product-card-link:focus-visible) {
  border-color: var(--ticket-hover-border);
  outline: 2px solid var(--ui-focus-ring);
  outline-offset: 3px;
}

.product-card:has(.product-card-link:focus-visible) .ticket-pricebar::before,
.product-card:has(.product-card-link:focus-visible) .ticket-pricebar::after {
  border-color: var(--ticket-hover-border);
}

.product-card:has(.product-card-link:focus-visible) .ticket-go:not(:disabled) {
  background-color: var(--ui-leaf);
  color: var(--ticket-go-hover-fg);
}

.product-card:has(.product-card-link:focus-visible) .ticket-wash::before {
  opacity: 0.85;
  transform: translate3d(116px, 36px, 0);
}

@supports not selector(:has(*)) {
  .product-card-link:focus-visible {
    outline: 2px solid var(--ui-focus-ring);
    outline-offset: 2px;
  }
}

/* Hover States: works in both default and hover:none environments */
.product-card.is-hovered,
.product-card:hover {
  border-color: var(--ticket-hover-border);
  box-shadow: 0 10px 22px rgba(13, 63, 49, 0.09);
}

.dark .product-card.is-hovered,
.dark .product-card:hover {
  box-shadow: 0 12px 26px rgba(0, 8, 6, 0.48);
}

.product-card.is-hovered .ticket-pricebar::before,
.product-card.is-hovered .ticket-pricebar::after,
.product-card:hover .ticket-pricebar::before,
.product-card:hover .ticket-pricebar::after {
  border-color: var(--ticket-hover-border);
}

.product-card.is-hovered .ticket-go:not(:disabled),
.product-card:hover .ticket-go:not(:disabled),
.ticket-go:not(:disabled):hover {
  background-color: var(--ui-leaf);
  color: var(--ticket-go-hover-fg);
}

.product-card.is-hovered .product-card-link,
.product-card:hover .product-card-link {
  color: var(--ui-leaf);
}

@media (prefers-reduced-motion: no-preference) {
  .product-card.is-hovered,
  .product-card:hover {
    transform: translateY(-3px);
  }

  .product-card.is-hovered .ticket-mark,
  .product-card:hover .ticket-mark {
    transform: scale(1.04);
  }

  .product-card.is-hovered .ticket-go:not(:disabled),
  .product-card:hover .ticket-go:not(:disabled) {
    transform: scale(1.06);
  }

  .product-card.is-hovered .ticket-go:not(:disabled) svg,
  .product-card:hover .ticket-go:not(:disabled) svg {
    transform: translate(1.5px, -1.5px);
  }
}

/* Touch / Press Active States (all viewports, overrides hover lift) */
.product-card.is-pressed,
.product-card.is-touch-pulse {
  border-color: var(--ticket-hover-border);
  box-shadow: 0 4px 12px rgba(13, 63, 49, 0.08);
}

.dark .product-card.is-pressed,
.dark .product-card.is-touch-pulse {
  box-shadow: 0 6px 16px rgba(0, 8, 6, 0.42);
}

.product-card.is-pressed .ticket-pricebar::before,
.product-card.is-pressed .ticket-pricebar::after,
.product-card.is-touch-pulse .ticket-pricebar::before,
.product-card.is-touch-pulse .ticket-pricebar::after {
  border-color: var(--ticket-hover-border);
}

.product-card.is-pressed .ticket-go:not(:disabled),
.product-card.is-touch-pulse .ticket-go:not(:disabled) {
  background-color: var(--ui-leaf);
  color: var(--ticket-go-hover-fg);
}

.product-card.is-pressed .product-card-link,
.product-card.is-touch-pulse .product-card-link {
  color: var(--ui-leaf);
}

@media (prefers-reduced-motion: no-preference) {
  .product-card.is-pressed {
    transform: translateY(1px) scale(0.985);
    transition-duration: 90ms;
  }

  .product-card.is-pressed .ticket-mark {
    transform: scale(0.97);
  }
}

@media (prefers-reduced-motion: reduce) {
  .ticket-wash {
    display: none;
  }

  .product-card {
    animation: none;
    transition: none;
  }
}
</style>
