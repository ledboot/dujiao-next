<template>
  <Teleport to="body">
    <!-- Overlay (MUST keep appear for tests/quickBuyTransition.test.ts) -->
    <Transition
      appear
      enter-active-class="transition-opacity duration-[var(--ui-duration-normal)] ease-out"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition-opacity duration-[var(--ui-duration-fast)] ease-[var(--ui-ease-exit)]"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div
        v-if="visible"
        class="fixed inset-0 z-50 bg-black/40 backdrop-blur-[2px] classic:z-[110] classic:bg-[var(--ui-scrim)] classic:backdrop-blur-none"
        :class="{ 'classic-ui': isClassicTemplate }"
        aria-hidden="true"
        @click="close"
      />
    </Transition>

    <!--
      Responsive panel (MUST keep appear for tests/quickBuyTransition.test.ts):
      - Mobile (<md): bottom sheet, slides up
      - Desktop (md+): centered modal, fades + scales in
    -->
    <Transition
      appear
      enter-active-class="quick-buy-enter-active"
      enter-from-class="quick-buy-enter-from"
      enter-to-class="quick-buy-enter-to"
      leave-active-class="quick-buy-leave-active"
      leave-from-class="quick-buy-leave-from"
      leave-to-class="quick-buy-leave-to"
    >
      <div
        v-if="visible"
        class="fixed inset-x-0 bottom-0 z-50 md:inset-0 md:flex md:items-center md:justify-center md:p-6 classic:z-[110] classic:md:p-3"
        :class="{ 'classic-ui': isClassicTemplate }"
        @click.self="close"
      >
        <div
          ref="dialogRef"
          role="dialog"
          aria-modal="true"
          :aria-labelledby="dialogTitleId"
          class="yunyou-modal flex max-h-[85vh] w-full flex-col overflow-hidden rounded-t-2xl border-t bg-card/95 text-card-foreground shadow-2xl backdrop-blur-xl md:max-h-[75vh] md:max-w-md md:rounded-2xl md:border classic:max-h-[88dvh] classic:w-full classic:max-w-none classic:gap-0 classic:rounded-t-[18px] classic:rounded-b-none classic:border classic:border-b-0 classic:border-[var(--yy-edge)] classic:bg-[var(--yy-paper)] classic:p-0 classic:text-[var(--yy-ink)] classic:backdrop-blur-none classic:shadow-[var(--yy-modal-shadow)] classic:md:max-h-[min(86dvh,680px)] classic:md:max-w-[min(520px,100%)] classic:md:rounded-[16px] classic:md:border-b"
          :style="isClassicTemplate ? { '--yy-dialog-w': '520px' } : undefined"
          @click.stop
        >
          <span class="yunyou-tape hidden classic:block" aria-hidden="true" />

          <!-- Mobile drag handle -->
          <div class="quickbuy-handle-bg flex shrink-0 justify-center pt-2.5 pb-1 md:hidden" aria-hidden="true">
            <div class="h-1 w-9 rounded-full bg-hairline-strong" />
          </div>

          <!-- Header bar (desktop in vault, mobile & desktop in classic) -->
          <div class="yunyou-header-band hidden shrink-0 items-center justify-between gap-2 px-5 pt-4 pb-0 md:flex classic:flex classic:border-b-0 classic:px-4 classic:py-3 classic:md:px-[23px] classic:md:py-[19px]">
            <h2 :id="dialogTitleId" class="text-sm font-semibold text-foreground classic:text-[18px] classic:font-[750] classic:leading-[26px] classic:md:text-[20px] classic:md:leading-[29px]">
              <span class="yunyou-kicker" data-heading>{{ t('quickBuy.title') }}</span>
            </h2>
            <button
              v-if="isClassicTemplate"
              type="button"
              class="yunyou-close-btn"
              :aria-label="t('classic.close')"
              @click="close"
            >
              <X class="size-[18px]" :stroke-width="2" aria-hidden="true" />
            </button>
            <Button
              v-else
              type="button"
              variant="ghost"
              size="icon"
              class="shrink-0 text-ink-secondary hover:text-foreground"
              :aria-label="t('classic.close')"
              @click="close"
            >
              <X class="size-5" :stroke-width="1.75" aria-hidden="true" />
            </Button>
          </div>

          <!-- Scrollable content area -->
          <div class="yunyou-modal-body min-h-0 flex-1 overflow-y-auto overscroll-contain px-4 md:px-5 md:pt-4 classic:p-4 classic:md:px-[23px] classic:md:py-5">
            <!-- Product header (90/100px in vault, 64/80px in classic) -->
            <div class="mb-4 flex gap-3.5">
              <button
                type="button"
                class="h-[90px] w-[90px] shrink-0 cursor-pointer overflow-hidden rounded-xl border border-border bg-secondary md:h-[100px] md:w-[100px] md:rounded-2xl classic:size-16 classic:rounded-[10px] classic:md:size-20"
                :class="isClassicTemplate && currentClassicImage?.type === 'brand' ? 'classic:border-0 classic:bg-transparent' : ''"
                :aria-label="productTitle"
                @click="goToDetail"
              >
                <span
                  v-if="isClassicTemplate && currentClassicImage?.type === 'brand' && brandMark.brand"
                  class="yunyou-brand h-full w-full"
                  :data-brand="brandMark.brand"
                  aria-hidden="true"
                >
                  <img
                    :key="currentClassicImage.src"
                    :src="currentClassicImage.src"
                    alt=""
                    width="38"
                    height="38"
                    decoding="async"
                    class="size-[38px] object-contain md:size-12"
                    @error="handleClassicImageError"
                  />
                </span>
                <span
                  v-else-if="isClassicTemplate && currentClassicImage?.type === 'category'"
                  class="flex h-full w-full items-center justify-center bg-[var(--yy-brand-bg)]"
                  aria-hidden="true"
                >
                  <img
                    :key="currentClassicImage.src"
                    :src="currentClassicImage.src"
                    alt=""
                    width="38"
                    height="38"
                    decoding="async"
                    class="size-[38px] object-contain md:size-12"
                    @error="handleClassicImageError"
                  />
                </span>
                <img
                  v-else-if="isClassicTemplate && currentClassicImage?.type === 'photo'"
                  :key="currentClassicImage.src"
                  :src="currentClassicImage.src"
                  alt=""
                  decoding="async"
                  class="h-full w-full object-cover"
                  @error="handleClassicImageError"
                />
                <img
                  v-else-if="!isClassicTemplate && productImage && !imageErrored"
                  :src="productImage"
                  :alt="productTitle"
                  class="h-full w-full object-cover"
                  @error="imageErrored = true"
                />
                <span v-else class="flex h-full w-full items-center justify-center text-muted-foreground" aria-hidden="true">
                  <ImageIcon class="size-6" :stroke-width="1.5" />
                </span>
              </button>

              <!-- Info -->
              <div class="flex min-w-0 flex-1 flex-col">
                <h3 class="line-clamp-2 text-sm font-semibold leading-snug text-foreground md:text-base">
                  <button
                    type="button"
                    class="text-start text-foreground transition-colors duration-[var(--ui-duration-fast)] hover:text-leaf hover:underline underline-offset-[3px]"
                    @click="goToDetail"
                  >
                    {{ productTitle }}
                  </button>
                </h3>

                <div class="mt-1.5 flex flex-wrap items-center gap-1.5">
                  <Badge :variant="product.fulfillment_type === 'auto' ? 'info' : 'neutral'" size="xs">
                    {{ getFulfillmentTypeLabel(product.fulfillment_type) }}
                  </Badge>
                  <Badge :variant="getStockBadgeVariant(product.stock_status)" size="xs">
                    {{ getStockStatusLabel(product) }}
                  </Badge>
                  <Badge v-if="hasSelectedSkuWholesalePrice" variant="success" size="xs">
                    {{ t('products.wholesaleTag') }}
                  </Badge>
                  <Badge v-if="showSelectedSkuMemberBadge" variant="warning" size="xs">
                    {{ t('products.memberPriceTag') }}
                  </Badge>
                </div>

                <!-- Price -->
                <div class="mt-auto flex flex-wrap items-baseline gap-x-2 gap-y-0.5 pt-2">
                  <template v-if="selectedSku && hasSelectedSkuWholesalePrice">
                    <span
                      class="font-mono text-lg font-bold tabular-nums whitespace-nowrap md:text-xl classic:text-2xl"
                      :class="selectedSkuWholesaleFinalIsMember ? 'text-warning' : 'text-success'"
                    >
                      {{ formatPrice(selectedSkuWholesaleFinalPrice!, siteCurrency) }}
                    </span>
                    <span class="theme-price-original text-xs">
                      {{ formatPrice(selectedSku.price_amount, siteCurrency) }}
                    </span>
                  </template>
                  <template v-else-if="selectedSku && hasSkuPromotionPrice(selectedSku)">
                    <span
                      class="font-mono text-lg font-bold tabular-nums whitespace-nowrap md:text-xl classic:text-2xl"
                      :class="selectedSkuPromotionFinalIsMember ? 'text-warning' : 'theme-price-promotion'"
                    >
                      {{ formatPrice(selectedSkuPromotionFinalPrice!, siteCurrency) }}
                    </span>
                    <span class="theme-price-original text-xs">
                      {{ formatPrice(selectedSku.price_amount, siteCurrency) }}
                    </span>
                  </template>
                  <template v-else-if="selectedSku && hasMemberPrice">
                    <span class="font-mono text-lg font-bold tabular-nums whitespace-nowrap text-warning md:text-xl classic:text-2xl">
                      {{ formatPrice(selectedSkuMemberPrice!, siteCurrency) }}
                    </span>
                    <span class="theme-price-original text-xs">
                      {{ formatPrice(selectedSku.price_amount, siteCurrency) }}
                    </span>
                  </template>
                  <template v-else-if="selectedSku">
                    <span class="font-mono text-lg font-bold tabular-nums whitespace-nowrap text-foreground md:text-xl classic:text-2xl">
                      {{ formatPrice(selectedSku.price_amount, siteCurrency) }}
                    </span>
                  </template>
                  <template v-else-if="hasPromotionPrice(product)">
                    <span class="font-mono text-lg font-bold tabular-nums whitespace-nowrap theme-price-promotion md:text-xl classic:text-2xl">
                      {{ formatPrice(getPromotionPriceAmount(product), siteCurrency) }}
                    </span>
                    <span class="theme-price-original text-xs">
                      {{ formatPrice(product.price_amount, siteCurrency) }}
                    </span>
                  </template>
                  <template v-else>
                    <span class="font-mono text-lg font-bold tabular-nums whitespace-nowrap text-foreground md:text-xl classic:text-2xl">
                      {{ formatPrice(product.price_amount, siteCurrency) }}
                    </span>
                  </template>
                </div>
              </div>

              <!-- Mobile close (vault only; classic uses the header bar close button) -->
              <Button
                type="button"
                variant="ghost"
                size="icon"
                class="-mr-1 shrink-0 self-start text-muted-foreground md:hidden classic:hidden"
                :aria-label="t('classic.close')"
                @click="close"
              >
                <X class="size-5" :stroke-width="1.75" aria-hidden="true" />
              </Button>
            </div>

            <!-- Product description (max 3 lines + link to detail) -->
            <div v-if="productDescription" class="mb-4 space-y-1.5 border-t border-border pt-3.5">
              <p class="line-clamp-3 text-sm leading-relaxed text-ink-secondary">
                {{ productDescription }}
              </p>
              <button
                type="button"
                class="inline-flex min-h-11 items-center text-xs font-semibold text-leaf underline decoration-1 underline-offset-[3px] hover:text-foreground"
                @click="goToDetail"
              >
                {{ t('quickBuy.viewDetail') }}
              </button>
            </div>

            <!-- Wholesale rules -->
            <div
              v-if="selectedSkuWholesaleRules.length"
              class="mb-4 rounded-md border border-success/25 bg-success-soft px-3.5 py-2.5"
            >
              <div class="mb-1.5 text-xs font-semibold text-success">
                {{ t('products.wholesaleRulesTitle') }}
              </div>
              <div class="flex flex-wrap gap-1.5">
                <Badge
                  v-for="tier in selectedSkuWholesaleRules"
                  :key="`${tier.sku_id || tier.sku_code || 'all'}-${tier.min_quantity}`"
                  variant="success"
                  size="xs"
                >
                  {{ formatWholesaleTier(tier) }}
                </Badge>
              </div>
            </div>

            <!-- Promotion rules -->
            <div
              v-if="hasPromotionRules(product)"
              class="mb-4 rounded-md border border-warning/25 bg-warning-soft px-3.5 py-2.5"
            >
              <div class="mb-1 flex items-center gap-1.5 text-xs font-semibold text-warning">
                <Tag class="size-3.5 shrink-0" :stroke-width="1.75" aria-hidden="true" />
                <span>{{ t('products.promotionRulesTitle') }}</span>
              </div>
              <ul class="space-y-1">
                <li
                  v-for="rule in getPromotionRules(product)"
                  :key="rule.id"
                  class="text-xs leading-relaxed text-warning"
                >
                  {{ formatPromotionRule(rule) }}
                </li>
              </ul>
            </div>

            <!-- SKU Selection (each option >= 44px) -->
            <div v-if="activeSkus.length > 1" class="mb-4">
              <div class="mb-2 text-sm font-semibold text-foreground">
                {{ t('quickBuy.selectSku') }}
              </div>
              <div class="flex flex-wrap gap-2">
                <button
                  v-for="sku in activeSkus"
                  :key="sku.id"
                  type="button"
                  data-yy-action="choice"
                  :aria-pressed="normalizeSkuId(sku.id) === selectedSkuId"
                  class="inline-flex min-h-11 items-center gap-1.5 rounded-md border px-3.5 py-2 text-sm transition-[border-color,background-color,color] duration-[var(--ui-duration-fast)] [-webkit-tap-highlight-color:transparent]"
                  :class="[
                    normalizeSkuId(sku.id) === selectedSkuId
                      ? 'border-leaf bg-primary-soft font-semibold text-foreground ring-1 ring-leaf classic:ring-0'
                      : 'border-input bg-card font-medium text-foreground hover:border-hairline-strong hover:bg-secondary',
                    isSkuPurchasable(sku)
                      ? 'cursor-pointer'
                      : 'cursor-not-allowed border-dashed bg-muted text-muted-foreground hover:bg-muted',
                  ]"
                  :disabled="!isSkuPurchasable(sku)"
                  @click="selectedSkuId = normalizeSkuId(sku.id)"
                >
                  <Check
                    v-if="normalizeSkuId(sku.id) === selectedSkuId"
                    class="size-4 shrink-0 text-leaf"
                    :stroke-width="2"
                    aria-hidden="true"
                  />
                  <span>{{ skuDisplayText(sku) }}</span>
                  <span v-if="!isSkuPurchasable(sku)" class="text-xs text-muted-foreground">
                    ({{ t('productDetail.skuStockOut') }})
                  </span>
                </button>
              </div>
            </div>

            <!-- Selected SKU stock info -->
            <div v-if="selectedSku" class="mb-4 flex flex-wrap items-center gap-2 text-sm">
              <span class="text-ink-secondary">{{ t('quickBuy.stock') }}:</span>
              <span
                class="inline-flex items-center rounded-sm px-2 py-0.5 text-xs font-semibold"
                :class="skuStockBadgeClass(selectedSku)"
              >
                {{ skuStockText(selectedSku) }}
              </span>
            </div>

            <!-- Quantity (44x44px buttons) -->
            <div class="mb-4 flex flex-wrap items-center gap-3">
              <label :for="quantityInputId" class="text-sm font-semibold text-foreground">
                {{ t('quickBuy.quantity') }}
              </label>
              <div class="inline-flex items-center rounded-md border border-input bg-card focus-within:border-leaf">
                <button
                  type="button"
                  data-yy-action="soft"
                  class="flex h-11 w-11 items-center justify-center rounded-l-md text-foreground transition-colors duration-[var(--ui-duration-fast)] hover:bg-secondary focus-visible:relative focus-visible:z-10 focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-[-2px] focus-visible:outline-ring disabled:cursor-not-allowed disabled:bg-muted disabled:text-muted-foreground classic:cursor-pointer"
                  :aria-label="t('classic.decreaseQty')"
                  :disabled="quantity <= effectiveMin"
                  @click="quantity = Math.max(effectiveMin, quantity - 1)"
                >
                  <Minus class="size-4" :stroke-width="2" aria-hidden="true" />
                </button>
                <input
                  :id="quantityInputId"
                  type="text"
                  inputmode="numeric"
                  class="h-11 w-14 cursor-text border-x border-input bg-card text-center font-mono text-base font-semibold tabular-nums text-foreground focus-visible:relative focus-visible:z-10 focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-[-2px] focus-visible:outline-ring sm:text-sm [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
                  :value="quantity"
                  @change="handleQuantityInput($event)"
                  @keydown.enter.prevent="($event.target as HTMLInputElement)?.blur()"
                />
                <button
                  type="button"
                  data-yy-action="soft"
                  class="flex h-11 w-11 items-center justify-center rounded-r-md text-foreground transition-colors duration-[var(--ui-duration-fast)] hover:bg-secondary focus-visible:relative focus-visible:z-10 focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-[-2px] focus-visible:outline-ring disabled:cursor-not-allowed disabled:bg-muted disabled:text-muted-foreground classic:cursor-pointer"
                  :aria-label="t('classic.increaseQty')"
                  :disabled="effectiveLimit !== null && quantity >= effectiveLimit"
                  @click="quantity = quantity + 1"
                >
                  <Plus class="size-4" :stroke-width="2" aria-hidden="true" />
                </button>
              </div>
            </div>

            <!-- Warning -->
            <p
              v-if="stockBelowMinPurchase"
              role="alert"
              class="mb-2 rounded-md border border-warning/35 bg-warning-soft px-3.5 py-2.5 text-sm font-medium text-warning"
            >
              {{ t('productDetail.stockBelowMinPurchase', { count: effectiveMin }) }}
            </p>
            <p
              v-else-if="purchaseWarning"
              role="alert"
              class="mb-2 rounded-md border border-warning/35 bg-warning-soft px-3.5 py-2.5 text-sm font-medium text-warning"
            >
              {{ purchaseWarning }}
            </p>
          </div>

          <!-- Actions (sticky bottom, safe-area applied once) -->
          <div class="yunyou-modal-foot yunyou-stub theme-safe-bottom shrink-0 border-t border-border px-4 py-3 md:px-5 md:py-4 classic:rounded-none classic:border-0 classic:border-t classic:border-dashed classic:border-[var(--yy-seam)] classic:bg-[var(--yy-pine)] classic:px-4 classic:pt-3.5 classic:pb-[calc(14px+var(--ui-safe-b,0px))] classic:text-[var(--yy-light)] classic:md:px-[23px] classic:md:py-4">
            <Button
              v-if="requiresLogin"
              type="button"
              size="lg"
              data-yy-action="gold"
              class="w-full classic:min-h-[46px]"
              @click="goLogin"
            >
              {{ t('quickBuy.loginToBuy') }}
            </Button>
            <div v-else-if="isSoldOut(product)" class="flex gap-3">
              <Button
                type="button"
                variant="outline"
                size="lg"
                data-yy-action="inverse"
                class="flex-1 classic:min-h-[46px]"
                @click="goToDetail"
              >
                {{ t('quickBuy.viewDetail') }}
              </Button>
            </div>
            <div v-else class="flex flex-wrap gap-2.5 classic:grid classic:grid-cols-1 classic:gap-2.5 classic:min-[360px]:grid-cols-2">
              <Button
                type="button"
                variant="outline"
                size="lg"
                data-yy-action="inverse"
                :disabled="!canPurchase"
                class="flex-1 min-w-[132px] gap-1.5 classic:min-w-0 classic:min-h-[46px]"
                @click="handleAddToCart"
              >
                <ShoppingCart class="size-4 shrink-0" :stroke-width="1.75" aria-hidden="true" />
                {{ t('quickBuy.addToCart') }}
              </Button>
              <Button
                type="button"
                size="lg"
                data-yy-action="gold"
                :disabled="!canPurchase"
                class="flex-1 min-w-[132px] classic:min-w-0 classic:min-h-[46px]"
                @click="handleBuyNow"
              >
                {{ t('quickBuy.buyNow') }}
              </Button>
            </div>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { ref, computed, watch, nextTick, onBeforeUnmount, useId } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '../stores/app'
import { useCartStore } from '../stores/cart'
import { useBuyNowStore } from '../stores/buyNow'
import { useUserAuthStore } from '../stores/userAuth'
import { useUserProfileStore } from '../stores/userProfile'
import { getFirstImageUrl, getImageUrl } from '../utils/image'
import { resolveBrandLogo } from '../utils/brandLogo'
import { normalizeSkuId, buildSkuDisplayText } from '../utils/sku'
import { resolveSkuAvailableStock, resolveSkuStockDisplay, type PublicStockDisplay } from '../utils/publicStock'
import { useLocalized, useProductLabels } from '../composables/useProduct'
import { toast } from '../composables/useToast'
import { getActiveTemplate } from '@/templates/registry'
import { Check, X, Image as ImageIcon, Tag, Minus, Plus, ShoppingCart } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'

const props = defineProps<{
  product: any
  visible: boolean
}>()

const emit = defineEmits<{
  'update:visible': [value: boolean]
}>()

const router = useRouter()
const route = useRoute()
const { t } = useI18n()
const appStore = useAppStore()
const cartStore = useCartStore()
const buyNowStore = useBuyNowStore()
const userAuthStore = useUserAuthStore()
const userProfileStore = useUserProfileStore()

const uid = useId()
const dialogTitleId = `quick-buy-title-${uid}`
const quantityInputId = `quick-buy-qty-${uid}`

const dialogRef = ref<HTMLElement | null>(null)
let previousActiveElement: HTMLElement | null = null

const { getLocalizedText, siteCurrency, formatPrice } = useLocalized()
const {
  getFulfillmentTypeLabel,
  getStockBadgeVariant,
  getStockStatusLabel,
  isSoldOut,
  hasPromotionPrice,
  getPromotionPriceAmount,
  hasSkuPromotionPrice,
  getSkuPromotionPriceAmount,
  hasPromotionRules,
  getPromotionRules,
  getWholesalePrices,
  resolveWholesalePriceAmount,
  resolveMemberPriceAmount,
} = useProductLabels()

const selectedSkuId = ref(0)
const quantity = ref(1)
const purchaseWarning = ref('')
const imageErrored = ref(false)

const productTitle = computed(() => getLocalizedText(props.product?.title))
const productDescription = computed(() => getLocalizedText(props.product?.description))

const formatPromotionRule = (rule: any) => {
  const amount = formatPrice(rule.min_amount, siteCurrency.value)
  const value = rule.type === 'percent' ? String(rule.value) : formatPrice(rule.value, siteCurrency.value)
  const hasMin = Number(rule.min_amount) > 0
  switch (rule.type) {
    case 'percent':
      return hasMin ? t('products.promotionHintPercent', { amount, value }) : t('products.promotionHintPercentNoMin', { value })
    case 'fixed':
      return hasMin ? t('products.promotionHintFixed', { amount, value }) : t('products.promotionHintFixedNoMin', { value })
    case 'special_price':
      return hasMin ? t('products.promotionHintSpecial', { amount, value }) : t('products.promotionHintSpecialNoMin', { value })
    default:
      return rule.name || ''
  }
}

const isClassicTemplate = computed(() => getActiveTemplate() === 'classic')
const brandMark = computed(() => resolveBrandLogo(props.product, getLocalizedText))

type QuickBuyImageCandidate = { src: string; type: 'photo' | 'category' | 'brand' }

const classicImageCandidates = computed<QuickBuyImageCandidate[]>(() => {
  const list: QuickBuyImageCandidate[] = []
  const seen = new Set<string>()
  const push = (src: string, type: QuickBuyImageCandidate['type']) => {
    if (!src || seen.has(src)) return
    seen.add(src)
    list.push({ src, type })
  }
  push(getFirstImageUrl(props.product?.images), 'photo')
  push(brandMark.value.iconSrc, 'category')
  push(brandMark.value.logoSrc, 'brand')
  return list
})

const classicImageIdx = ref(0)
const classicImageExhausted = ref(false)

const currentClassicImage = computed(() =>
  classicImageExhausted.value ? null : (classicImageCandidates.value[classicImageIdx.value] ?? null),
)

watch(
  () => [
    props.product?.id,
    props.product?.slug,
    classicImageCandidates.value.map((item) => `${item.type}:${item.src}`).join('|'),
  ],
  () => {
    classicImageIdx.value = 0
    classicImageExhausted.value = false
  },
)

const handleClassicImageError = () => {
  if (classicImageIdx.value < classicImageCandidates.value.length - 1) {
    classicImageIdx.value += 1
  } else {
    classicImageExhausted.value = true
  }
}

const productImage = computed(() => {
  const p = props.product
  if (!p) return ''
  if (p.images) {
    const url = getFirstImageUrl(p.images)
    if (url) return url
  }
  if (p.category?.icon) return getImageUrl(p.category.icon)
  return ''
})

watch(productImage, () => {
  imageErrored.value = false
})

const activeSkus = computed(() => {
  const rows = Array.isArray(props.product?.skus) ? props.product.skus : []
  return rows.filter((sku: any) => Boolean(sku?.is_active))
})

const selectedSku = computed(() => {
  if (selectedSkuId.value <= 0) return null
  return activeSkus.value.find((sku: any) => normalizeSkuId(sku?.id) === selectedSkuId.value) || null
})

const userMemberLevelId = computed(() => Number(userAuthStore.user?.member_level_id || 0))

const currentMemberDiscountRate = computed(() => {
  if (!userMemberLevelId.value) return 0
  const level = userProfileStore.memberLevels.find((item: any) => Number(item?.id || 0) === userMemberLevelId.value)
  return Number(level?.discount_rate || 0)
})

const ensureMemberLevels = () => {
  void userProfileStore.loadMyProductPrices()
  if (userMemberLevelId.value > 0 && userProfileStore.memberLevels.length === 0) {
    void userProfileStore.loadMemberLevels()
  }
}

const getMemberPriceForSku = (skuId: number, basePrice: any): number | null => {
  const price = resolveMemberPriceAmount(
    props.product, skuId, basePrice, userMemberLevelId.value, currentMemberDiscountRate.value,
    userAuthStore.isAuthenticated ? userProfileStore.myProductPrices : [],
  )
  return price === null ? null : Number(price)
}

const selectedSkuMemberPrice = computed(() => {
  if (!selectedSku.value) return null
  return getMemberPriceForSku(normalizeSkuId(selectedSku.value.id), selectedSku.value.price_amount)
})

const hasMemberPrice = computed(() => {
  if (!selectedSku.value || selectedSkuMemberPrice.value === null) return false
  return selectedSkuMemberPrice.value < Number(selectedSku.value.price_amount || 0)
})

const selectedSkuWholesaleRules = computed(() => {
  if (!props.product || !selectedSku.value) return []
  return getWholesalePrices(
    props.product,
    normalizeSkuId(selectedSku.value.id),
    selectedSku.value.sku_code,
  )
})

const selectedSkuWholesalePrice = computed(() => {
  if (!props.product || !selectedSku.value) return null
  return resolveWholesalePriceAmount(
    props.product,
    selectedSku.value.price_amount,
    quantity.value,
    normalizeSkuId(selectedSku.value.id),
    selectedSku.value.sku_code,
    quantity.value,
  )
})

const hasSelectedSkuWholesalePrice = computed(() => {
  if (!selectedSku.value || !selectedSkuWholesalePrice.value) return false
  const comparisonPrice = hasSkuPromotionPrice(selectedSku.value)
    ? Number(getSkuPromotionPriceAmount(selectedSku.value))
    : Number(selectedSku.value.price_amount || 0)
  return Number(selectedSkuWholesalePrice.value) < comparisonPrice
})

const selectedSkuWholesaleMemberPrice = computed(() => {
  if (!selectedSku.value || !selectedSkuWholesalePrice.value) return null
  return getMemberPriceForSku(normalizeSkuId(selectedSku.value.id), selectedSkuWholesalePrice.value)
})

const selectedSkuWholesaleFinalIsMember = computed(() => hasSelectedSkuWholesalePrice.value && selectedSkuWholesaleMemberPrice.value !== null)

const selectedSkuWholesaleFinalPrice = computed(() => {
  if (!hasSelectedSkuWholesalePrice.value || selectedSkuWholesalePrice.value === null) return null
  return selectedSkuWholesaleMemberPrice.value !== null ? selectedSkuWholesaleMemberPrice.value : selectedSkuWholesalePrice.value
})

const selectedSkuPromotionPrice = computed(() => {
  if (!selectedSku.value || !hasSkuPromotionPrice(selectedSku.value)) return null
  return getSkuPromotionPriceAmount(selectedSku.value)
})

const selectedSkuPromotionMemberPrice = computed(() => {
  if (!selectedSku.value || selectedSkuPromotionPrice.value === null) return null
  return getMemberPriceForSku(normalizeSkuId(selectedSku.value.id), selectedSkuPromotionPrice.value)
})

const selectedSkuPromotionFinalIsMember = computed(() => selectedSkuPromotionMemberPrice.value !== null)

const selectedSkuPromotionFinalPrice = computed(() => {
  if (selectedSkuPromotionPrice.value === null) return null
  return selectedSkuPromotionMemberPrice.value !== null ? selectedSkuPromotionMemberPrice.value : selectedSkuPromotionPrice.value
})

const showSelectedSkuMemberBadge = computed(() => {
  if (!selectedSku.value) return false
  if (hasSelectedSkuWholesalePrice.value) return selectedSkuWholesaleFinalIsMember.value
  if (hasSkuPromotionPrice(selectedSku.value)) return selectedSkuPromotionFinalIsMember.value
  return hasMemberPrice.value
})

const formatWholesaleTier = (tier: any) => t('products.wholesaleTier', {
  count: Number(tier?.min_quantity || 0),
  price: formatPrice(tier?.unit_price, siteCurrency.value),
})

// Stock helpers (same logic as ProductDetail)
const normalizeStockNumber = (value: unknown) => {
  const n = Number(value)
  if (!Number.isFinite(n)) return 0
  return Math.max(Math.floor(n), 0)
}

const normalizeManualStockTotal = (value: unknown) => {
  const n = Number(value)
  if (!Number.isFinite(n)) return 0
  const i = Math.floor(n)
  if (i === -1) return -1
  return Math.max(i, 0)
}

const normalizeOptionalLimitNumber = (value: unknown) => {
  const n = Number(value)
  if (!Number.isFinite(n)) return null
  const i = Math.floor(n)
  if (i <= 0) return null
  return i
}

const effectiveMin = computed(() => {
  const productMin = normalizeOptionalLimitNumber(props.product?.min_purchase_quantity)
  return productMin && productMin > 0 ? productMin : 1
})

const shouldEnforceSkuStock = (sku: any) => {
  if (!sku) return false
  if (sku?.stock_quantity_hidden === true || props.product?.stock_quantity_hidden === true) return false
  if (props.product?.fulfillment_type === 'auto') return true
  if (props.product?.fulfillment_type === 'upstream') return true
  if (props.product?.fulfillment_type !== 'manual') return false
  const total = normalizeManualStockTotal(sku?.manual_stock_total)
  return total !== -1
}

const skuAvailableStock = (sku: any) => {
  if (!sku) return 0
  if (!shouldEnforceSkuStock(sku) && !sku?.stock_quantity_hidden) return null
  return resolveSkuAvailableStock(props.product, sku)
}

const isSkuPurchasable = (sku: any) => {
  const available = skuAvailableStock(sku)
  if (available === null) return true
  return available > 0
}

const syncSelectedSku = () => {
  const rows = activeSkus.value
  if (rows.length === 0) { selectedSkuId.value = 0; return }
  if (rows.length === 1) { selectedSkuId.value = normalizeSkuId(rows[0]?.id); return }
  const firstAvailable = rows.find((sku: any) => isSkuPurchasable(sku))
  if (firstAvailable) { selectedSkuId.value = normalizeSkuId(firstAvailable?.id); return }
  selectedSkuId.value = normalizeSkuId(rows[0]?.id)
}

// Reset state when product changes or drawer opens
watch(() => [props.product, props.visible], () => {
  if (props.visible && props.product) {
    purchaseWarning.value = ''
    quantity.value = effectiveMin.value
    syncSelectedSku()
    ensureMemberLevels()
  }
}, { immediate: true })

const skuStockText = (sku: any) => {
  const display = resolveSkuStockDisplay(props.product, sku)
  return formatSkuStockDisplay(display)
}

const formatSkuStockDisplay = (display: PublicStockDisplay) => {
  switch (display.kind) {
    case 'unlimited':
      return t('productDetail.skuStockUnlimited')
    case 'out':
      return t('productDetail.skuStockOut')
    case 'remaining':
      return t('productDetail.skuStockRemaining', { count: display.count })
    case 'low_stock':
      return t('productDetail.skuStockLow')
    case 'hidden':
      return t('productDetail.skuStockHidden')
    case 'range':
      return t('productDetail.skuStockRange', { min: display.min, max: display.max })
    case 'range_plus':
      return t('productDetail.skuStockRangePlus', { min: display.min })
    case 'in_stock':
    default:
      return t('productDetail.skuStockInStock')
  }
}

const skuStockBadgeClass = (sku: any) => {
  const display = resolveSkuStockDisplay(props.product, sku)
  if (display.kind === 'unlimited' || display.kind === 'hidden') return 'bg-secondary text-ink-secondary'
  if (display.kind === 'out') return 'bg-danger-soft text-danger'
  if (display.kind === 'low_stock' || (display.kind === 'range' && display.max <= 5)) return 'bg-warning-soft text-warning'
  return 'bg-success-soft text-success'
}

const skuDisplayText = (sku: any) => buildSkuDisplayText({
  skuCode: sku?.sku_code,
  specValues: sku?.spec_values,
  fallback: t('productDetail.skuFallback'),
  locale: appStore.locale,
})

const effectiveLimit = computed(() => {
  const sku = selectedSku.value
  const available = skuAvailableStock(sku)
  const productLimit = normalizeOptionalLimitNumber(props.product?.max_purchase_quantity)
  let limit: number | null = productLimit
  if (available !== null) {
    limit = limit === null ? available : Math.min(limit, available)
  }
  return limit
})

const purchaseType = computed(() => props.product?.purchase_type || 'member')
const requiresLogin = computed(() => purchaseType.value === 'member' && !userAuthStore.isAuthenticated)
const requiresSKUSelection = computed(() => activeSkus.value.length > 1 && !selectedSku.value)
const stockBelowMinPurchase = computed(() => {
  const limit = effectiveLimit.value
  if (limit === null) return false
  return limit < effectiveMin.value
})
const canPurchase = computed(() => {
  if (!props.product) return false
  if (activeSkus.value.length === 0) return false
  if (props.product.is_sold_out) return false
  if (requiresSKUSelection.value) return false
  if (props.product.stock_status === 'out_of_stock') return false
  if (selectedSku.value && !isSkuPurchasable(selectedSku.value)) return false
  if (stockBelowMinPurchase.value) return false
  return true
})

const selectedCartQuantity = () => {
  if (!props.product || !selectedSku.value) return 0
  const productId = Number(props.product.id || 0)
  const skuId = normalizeSkuId(selectedSku.value?.id)
  if (productId <= 0 || skuId <= 0) return 0
  const matched = cartStore.items.find((item) => item.productId === productId && normalizeSkuId(item.skuId) === skuId)
  return Number(matched?.quantity || 0)
}

const handleQuantityInput = (event: Event) => {
  const input = event.target as HTMLInputElement
  const parsed = Math.floor(Number(input.value))
  const minimum = effectiveMin.value
  if (!Number.isFinite(parsed) || parsed < minimum) {
    quantity.value = minimum
    input.value = String(minimum)
    return
  }
  const limit = effectiveLimit.value
  if (limit !== null && parsed > limit) {
    quantity.value = limit
    input.value = String(limit)
    return
  }
  quantity.value = parsed
}

const close = () => {
  emit('update:visible', false)
}

const isVisibleFocusable = (el: HTMLElement): boolean => {
  if (el.hasAttribute('disabled') || el.getAttribute('aria-hidden') === 'true') return false
  if (el.closest('[inert], [aria-hidden="true"]')) return false
  if (typeof window === 'undefined') return true
  const style = window.getComputedStyle(el)
  if (style.display === 'none' || style.visibility === 'hidden' || style.visibility === 'collapse') {
    return false
  }
  return el.getClientRects().length > 0
}

const getFocusableElements = () => {
  if (!dialogRef.value) return []
  return Array.from(
    dialogRef.value.querySelectorAll<HTMLElement>(
      'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])',
    ),
  ).filter(isVisibleFocusable)
}

const onKeydown = (e: KeyboardEvent) => {
  if (e.key === 'Escape') {
    close()
    return
  }
  if (e.key !== 'Tab') return
  const focusables = getFocusableElements()
  if (focusables.length === 0) {
    e.preventDefault()
    return
  }
  const first = focusables[0]
  const last = focusables[focusables.length - 1]
  const active = document.activeElement as HTMLElement | null
  const activeIndex = active ? focusables.indexOf(active) : -1
  if (e.shiftKey) {
    if (activeIndex <= 0) {
      e.preventDefault()
      last?.focus()
    }
  } else if (activeIndex === -1 || activeIndex >= focusables.length - 1) {
    e.preventDefault()
    first?.focus()
  }
}

watch(
  () => props.visible,
  async (isVisible) => {
    if (isVisible) {
      previousActiveElement = document.activeElement as HTMLElement | null
      document.addEventListener('keydown', onKeydown)
      document.body.style.overflow = 'hidden'
      await nextTick()
      const focusables = getFocusableElements()
      focusables[0]?.focus()
    } else {
      document.removeEventListener('keydown', onKeydown)
      document.body.style.overflow = ''
      await nextTick()
      if (previousActiveElement?.isConnected) previousActiveElement.focus()
      previousActiveElement = null
    }
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  document.removeEventListener('keydown', onKeydown)
  document.body.style.overflow = ''
})

const handleAddToCart = () => {
  if (!props.product || !canPurchase.value) return
  purchaseWarning.value = ''

  const sku = selectedSku.value
  const available = skuAvailableStock(sku)
  const cartQty = selectedCartQuantity()
  const nextQuantity = cartQty + quantity.value
  const productLimit = normalizeOptionalLimitNumber(props.product?.max_purchase_quantity)
  let limit: number | null = productLimit
  if (available !== null) {
    limit = limit === null ? available : Math.min(limit, available)
  }
  if (limit !== null && nextQuantity > limit) {
    if (available !== null && limit === available && (productLimit === null || available <= productLimit)) {
      purchaseWarning.value = available > 0
        ? (cartQty > 0
            ? t('productDetail.addCartStockExceededWithCart', { count: available, cartCount: cartQty })
            : t('productDetail.addCartStockExceeded', { count: available }))
        : t('productDetail.stockUnavailable')
      return
    }
    purchaseWarning.value = cartQty > 0
      ? t('productDetail.addCartLimitExceededWithCart', { count: limit, cartCount: cartQty })
      : t('productDetail.addCartLimitExceeded', { count: limit })
    return
  }

  const images = getProductImages()
  cartStore.addItem({
    productId: props.product.id,
    skuId: normalizeSkuId(sku?.id),
    skuCode: String(sku?.sku_code || ''),
    skuSpecValues: (sku?.spec_values && typeof sku.spec_values === 'object') ? sku.spec_values : undefined,
    skuManualStockTotal: normalizeManualStockTotal(sku?.manual_stock_total),
    skuManualStockLocked: normalizeStockNumber(sku?.manual_stock_locked),
    skuManualStockSold: normalizeStockNumber(sku?.manual_stock_sold),
    skuAutoStockAvailable: normalizeStockNumber(sku?.auto_stock_available),
    skuUpstreamStock: normalizeManualStockTotal(sku?.upstream_stock),
    skuStockStatus: String(sku?.stock_status || ''),
    skuStockDisplayMode: String(sku?.stock_display_mode || props.product?.stock_display_mode || ''),
    skuStockDisplay: String(sku?.stock_display || ''),
    skuStockRangeMin: normalizeStockNumber(sku?.stock_range_min) || undefined,
    skuStockRangeMax: normalizeStockNumber(sku?.stock_range_max) || undefined,
    skuStockQuantityHidden: Boolean(sku?.stock_quantity_hidden || props.product?.stock_quantity_hidden),
    skuStockEnforced: shouldEnforceSkuStock(sku),
    slug: props.product.slug,
    title: props.product.title,
    priceAmount: String(sku?.price_amount || props.product.price_amount || '0.00'),
    wholesalePrices: Array.isArray(props.product.wholesale_prices) ? props.product.wholesale_prices : undefined,
    image: images[0] || '',
    minPurchaseQuantity: normalizeOptionalLimitNumber(props.product.min_purchase_quantity) ?? undefined,
    maxPurchaseQuantity: normalizeOptionalLimitNumber(props.product.max_purchase_quantity) ?? undefined,
    purchaseType: props.product.purchase_type,
    fulfillmentType: props.product.fulfillment_type,
    manualFormSchema: props.product.manual_form_schema || {},
    paymentChannelIds: Array.isArray(props.product.payment_channel_ids) && props.product.payment_channel_ids.length > 0 ? props.product.payment_channel_ids : undefined,
    quantity: 1,
  }, quantity.value)
  toast.success(t('toast.addedToCart'))
  close()
}

const handleBuyNow = () => {
  purchaseWarning.value = ''
  if (!canPurchase.value) return
  if (!props.product) return

  const sku = selectedSku.value
  const available = skuAvailableStock(sku)
  const productLimit = normalizeOptionalLimitNumber(props.product?.max_purchase_quantity)
  let limit: number | null = productLimit
  if (available !== null) {
    limit = limit === null ? available : Math.min(limit, available)
  }
  if (limit !== null && quantity.value > limit) {
    purchaseWarning.value = available !== null && limit === available && (productLimit === null || available <= productLimit)
      ? (available > 0 ? t('productDetail.addCartStockExceeded', { count: available }) : t('productDetail.stockUnavailable'))
      : t('productDetail.addCartLimitExceeded', { count: limit })
    return
  }

  const images = getProductImages()
  buyNowStore.setItem({
    productId: props.product.id,
    skuId: normalizeSkuId(sku?.id),
    skuCode: String(sku?.sku_code || ''),
    skuSpecValues: (sku?.spec_values && typeof sku.spec_values === 'object') ? sku.spec_values : undefined,
    skuManualStockTotal: normalizeManualStockTotal(sku?.manual_stock_total),
    skuManualStockLocked: normalizeStockNumber(sku?.manual_stock_locked),
    skuManualStockSold: normalizeStockNumber(sku?.manual_stock_sold),
    skuAutoStockAvailable: normalizeStockNumber(sku?.auto_stock_available),
    skuUpstreamStock: normalizeManualStockTotal(sku?.upstream_stock),
    skuStockStatus: String(sku?.stock_status || ''),
    skuStockDisplayMode: String(sku?.stock_display_mode || props.product?.stock_display_mode || ''),
    skuStockDisplay: String(sku?.stock_display || ''),
    skuStockRangeMin: normalizeStockNumber(sku?.stock_range_min) || undefined,
    skuStockRangeMax: normalizeStockNumber(sku?.stock_range_max) || undefined,
    skuStockQuantityHidden: Boolean(sku?.stock_quantity_hidden || props.product?.stock_quantity_hidden),
    skuStockEnforced: shouldEnforceSkuStock(sku),
    slug: props.product.slug,
    title: props.product.title,
    priceAmount: String(sku?.price_amount || props.product.price_amount || '0.00'),
    wholesalePrices: Array.isArray(props.product.wholesale_prices) ? props.product.wholesale_prices : undefined,
    image: images[0] || '',
    minPurchaseQuantity: normalizeOptionalLimitNumber(props.product.min_purchase_quantity) ?? undefined,
    maxPurchaseQuantity: normalizeOptionalLimitNumber(props.product.max_purchase_quantity) ?? undefined,
    purchaseType: props.product.purchase_type,
    fulfillmentType: props.product.fulfillment_type,
    manualFormSchema: props.product.manual_form_schema || {},
    paymentChannelIds: Array.isArray(props.product.payment_channel_ids) && props.product.payment_channel_ids.length > 0 ? props.product.payment_channel_ids : undefined,
    quantity: quantity.value,
  })
  close()
  router.push('/checkout?mode=buynow')
}

const goLogin = () => {
  close()
  router.push(`/auth/login?redirect=${encodeURIComponent(route.fullPath)}`)
}

const goToDetail = () => {
  close()
  router.push(`/products/${props.product?.slug}`)
}

const getProductImages = () => {
  if (!props.product?.images) return []
  let imageArray: string[] = []
  if (Array.isArray(props.product.images)) {
    imageArray = props.product.images
  } else if (props.product.images.images && Array.isArray(props.product.images.images)) {
    imageArray = props.product.images.images
  }
  return imageArray.map((img: string) => getImageUrl(img))
}
</script>

<style scoped>
.classic-ui .quickbuy-handle-bg {
  background: linear-gradient(108deg in srgb, var(--yy-mint) 30%, var(--yy-wash-end) 100%);
}

/* Mobile: slide up from bottom */
.quick-buy-enter-active {
  transition:
    transform var(--ui-duration-slow, 320ms) var(--ui-ease-spring, cubic-bezier(0.2, 0, 0, 1)),
    opacity var(--ui-duration-panel, 220ms) var(--ui-ease-out, cubic-bezier(0.16, 1, 0.3, 1));
}
.quick-buy-leave-active {
  transition:
    transform var(--ui-duration-panel, 220ms) var(--ui-ease-exit, cubic-bezier(0.4, 0, 1, 1)),
    opacity var(--ui-duration-normal, 160ms) var(--ui-ease-exit, cubic-bezier(0.4, 0, 1, 1));
}
.quick-buy-enter-from {
  transform: translateY(100%);
  opacity: 1;
}
.quick-buy-enter-to {
  transform: translateY(0);
  opacity: 1;
}
.quick-buy-leave-from {
  transform: translateY(0);
  opacity: 1;
}
.quick-buy-leave-to {
  transform: translateY(100%);
  opacity: 1;
}

/* Desktop: centered scale + fade */
@media (min-width: 768px) {
  .quick-buy-enter-active {
    transition:
      transform var(--ui-duration-panel, 220ms) var(--ui-ease-out, cubic-bezier(0.16, 1, 0.3, 1)),
      opacity var(--ui-duration-panel, 220ms) var(--ui-ease-out, cubic-bezier(0.16, 1, 0.3, 1));
  }
  .quick-buy-leave-active {
    transition:
      transform var(--ui-duration-normal, 160ms) var(--ui-ease-exit, cubic-bezier(0.4, 0, 1, 1)),
      opacity var(--ui-duration-normal, 160ms) var(--ui-ease-exit, cubic-bezier(0.4, 0, 1, 1));
  }
  .quick-buy-enter-from {
    transform: translateY(8px) scale(0.98);
    opacity: 0;
  }
  .quick-buy-enter-to {
    transform: translateY(0) scale(1);
    opacity: 1;
  }
  .quick-buy-leave-from {
    transform: translateY(0) scale(1);
    opacity: 1;
  }
  .quick-buy-leave-to {
    transform: translateY(4px) scale(0.99);
    opacity: 0;
  }
}

@media (prefers-reduced-motion: reduce) {
  .quick-buy-enter-from,
  .quick-buy-leave-to {
    transform: none;
    opacity: 0;
  }
}
</style>
