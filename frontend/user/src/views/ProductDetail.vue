<template>
  <div class="product-detail-page bg-background text-foreground pt-[76px] pb-12 md:pt-24 md:pb-16">
    <div class="theme-container">
      <!-- Loading Skeleton (matches 5:6 top-aligned split) -->
      <div v-if="loading" class="space-y-6" aria-hidden="true">
        <div class="h-5 w-48 rounded-sm theme-skeleton" />
        <div class="grid grid-cols-1 gap-6 lg:grid-cols-[minmax(0,5fr)_minmax(0,6fr)] lg:items-start">
          <div class="space-y-3">
            <div class="aspect-[4/3] w-full rounded-lg theme-skeleton" />
            <div class="flex gap-2">
              <div v-for="i in 4" :key="i" class="size-[52px] rounded-sm theme-skeleton md:size-16" />
            </div>
          </div>
          <div class="space-y-4 rounded-lg border border-border bg-card p-5 md:p-6">
            <div class="h-4 w-24 rounded-sm theme-skeleton" />
            <div class="h-9 w-4/5 rounded-sm theme-skeleton" />
            <div class="flex gap-2">
              <div class="h-6 w-20 rounded-sm theme-skeleton" />
              <div class="h-6 w-20 rounded-sm theme-skeleton" />
              <div class="h-6 w-20 rounded-sm theme-skeleton" />
            </div>
            <div class="h-12 w-44 rounded-sm theme-skeleton" />
            <div class="grid grid-cols-2 gap-2.5">
              <div class="h-14 rounded-md theme-skeleton" />
              <div class="h-14 rounded-md theme-skeleton" />
            </div>
            <div class="h-11 w-40 rounded-md theme-skeleton" />
            <div class="grid grid-cols-2 gap-3 pt-2">
              <div class="h-12 rounded-md theme-skeleton" />
              <div class="h-12 rounded-md theme-skeleton" />
            </div>
          </div>
        </div>
      </div>

      <!-- Product Content -->
      <div v-else-if="product">
        <BreadcrumbNav
          class="mb-4 md:mb-6"
          :items="[
            { label: t('nav.home'), to: '/' },
            { label: t('nav.products'), to: '/products' },
            { label: getLocalizedText(product.title) },
          ]"
        />

        <!-- Top-aligned 5:6 Split (eliminates left-column void; CTA fits cleanly inside 900px viewport) -->
        <div class="mb-8 grid grid-cols-1 gap-6 lg:grid-cols-[minmax(0,5fr)_minmax(0,6fr)] lg:items-start md:mb-10">
          <!-- Left: Product Image Gallery -->
          <ProductImageGallery
            :images="images"
            :current-image="currentImage"
            :product-title="getLocalizedText(product.title)"
            @update:current-image="currentImage = $event"
          />

          <!-- Right: Compact Purchase Info Card -->
          <div class="rounded-lg border border-border bg-card p-5 text-card-foreground shadow-[var(--ui-shadow-1)] md:p-6">
            <!-- Category & Tags -->
            <div
              v-if="categoryName || (product.tags && product.tags.length > 0)"
              class="mb-2 flex flex-wrap items-center gap-2 text-xs text-muted-foreground"
            >
              <span v-if="categoryName" class="font-medium text-ink-secondary">
                {{ categoryName }}
              </span>
              <template v-if="product.tags && product.tags.length > 0">
                <Badge
                  v-for="(tag, index) in product.tags"
                  :key="index"
                  variant="neutral"
                  size="xs"
                >
                  {{ tag }}
                </Badge>
              </template>
            </div>

            <!-- Balanced Product Title -->
            <h1 class="mb-3 min-w-0 text-2xl font-bold leading-[1.3] tracking-[-0.015em] text-foreground text-balance [overflow-wrap:anywhere] md:text-[2rem]">
              {{ getLocalizedText(product.title) }}
            </h1>

            <!-- Key Purchase Conditions -->
            <div class="mb-4 flex flex-wrap items-center gap-1.5">
              <Badge :variant="product.purchase_type === 'guest' ? 'warning' : 'success'">
                <UserPlus v-if="product.purchase_type === 'guest'" class="size-3.5 shrink-0" aria-hidden="true" />
                <Lock v-else class="size-3.5 shrink-0" aria-hidden="true" />
                {{ getPurchaseTypeLabel(product.purchase_type) }}
              </Badge>

              <Badge :variant="product.fulfillment_type === 'auto' ? 'info' : 'neutral'">
                <Zap v-if="product.fulfillment_type === 'auto'" class="size-3.5 shrink-0" aria-hidden="true" />
                <Pencil v-else class="size-3.5 shrink-0" aria-hidden="true" />
                {{ getFulfillmentTypeLabel(product.fulfillment_type) }}
              </Badge>

              <Badge :variant="getStockBadgeVariant(product.stock_status)">
                {{ getStockStatusLabel(product) }}
              </Badge>
            </div>

            <!-- Price Section -->
            <div ref="priceSection" class="mb-4 pt-1">
              <div class="mb-1.5 flex flex-wrap items-center gap-2">
                <span class="text-xs font-medium text-muted-foreground">{{ t('products.price') }}</span>
                <Badge
                  v-if="(selectedSku && hasSkuPromotionPrice(selectedSku)) || (!selectedSku && hasPromotionPrice(product))"
                  variant="danger"
                  size="xs"
                >
                  {{ t('products.promotionTag') }}
                </Badge>
                <Badge v-if="showSelectedSkuMemberBadge" variant="warning" size="xs">
                  {{ t('products.memberPriceTag') }}
                </Badge>
                <Badge v-if="hasSelectedSkuWholesalePrice" variant="success" size="xs">
                  {{ t('products.wholesaleTag') }}
                </Badge>
              </div>

              <!-- Selected SKU Wholesale Price -->
              <div v-if="selectedSku && hasSelectedSkuWholesalePrice" class="space-y-1">
                <div class="flex flex-wrap items-baseline gap-x-3 gap-y-1">
                  <span
                    class="theme-price-lg"
                    :class="selectedSkuWholesaleFinalIsMember ? 'text-warning' : 'text-success'"
                  >
                    {{ formatPrice(selectedSkuWholesaleFinalPrice!, siteCurrency) }}
                  </span>
                  <span class="theme-price-original text-sm">
                    {{ formatPrice(selectedSku.price_amount, siteCurrency) }}
                  </span>
                </div>
                <p
                  class="text-sm font-medium"
                  :class="selectedSkuWholesaleFinalIsMember ? 'text-warning' : 'text-success'"
                >
                  {{ selectedSkuWholesaleFinalIsMember ? t('products.memberPriceTag') : t('products.wholesaleTag') }}
                  · {{ t('products.saveAmount') }}
                  <span class="font-mono tabular-nums">{{ formatPrice(Number(selectedSku.price_amount) - Number(selectedSkuWholesaleFinalPrice), siteCurrency) }}</span>
                </p>
              </div>

              <!-- Selected SKU Promotion Price -->
              <div v-else-if="selectedSku && hasSkuPromotionPrice(selectedSku)" class="space-y-1">
                <div class="flex flex-wrap items-baseline gap-x-3 gap-y-1">
                  <span v-if="selectedSkuPromotionFinalIsMember" class="theme-price-lg text-warning">
                    {{ formatPrice(selectedSkuPromotionFinalPrice!, siteCurrency) }}
                  </span>
                  <span v-else class="theme-price-lg theme-price-promotion">
                    {{ formatPrice(selectedSkuPromotionPrice!, siteCurrency) }}
                  </span>
                  <span class="theme-price-original text-sm">
                    {{ formatPrice(selectedSku.price_amount, siteCurrency) }}
                  </span>
                </div>
                <p v-if="selectedSkuPromotionFinalIsMember" class="text-sm font-medium text-warning">
                  {{ t('products.memberPriceTag') }} · {{ t('products.saveAmount') }}
                  <span class="font-mono tabular-nums">{{ formatPrice(Number(selectedSku.price_amount) - Number(selectedSkuPromotionFinalPrice), siteCurrency) }}</span>
                </p>
                <p v-else class="text-sm font-medium text-danger">
                  {{ t('products.saveAmount') }}
                  <span class="font-mono tabular-nums">{{ formatPrice(getSkuPromotionSaveAmount(selectedSku), siteCurrency) }}</span>
                </p>
              </div>

              <!-- Selected SKU Member Price -->
              <div v-else-if="selectedSku && hasMemberPrice" class="space-y-1">
                <div class="flex flex-wrap items-baseline gap-x-3 gap-y-1">
                  <span class="theme-price-lg text-warning">
                    {{ formatPrice(selectedSkuMemberPrice!, siteCurrency) }}
                  </span>
                  <span class="theme-price-original text-sm">
                    {{ formatPrice(selectedSku.price_amount, siteCurrency) }}
                  </span>
                </div>
                <p class="text-sm font-medium text-warning">
                  {{ t('products.memberPriceTag') }} · {{ t('products.saveAmount') }}
                  <span class="font-mono tabular-nums">{{ formatPrice(Number(selectedSku.price_amount) - selectedSkuMemberPrice!, siteCurrency) }}</span>
                </p>
              </div>

              <!-- Selected SKU Regular Price -->
              <div v-else-if="selectedSku" class="flex flex-wrap items-baseline gap-3">
                <span class="theme-price-lg">
                  {{ formatPrice(selectedSku.price_amount, siteCurrency) }}
                </span>
              </div>

              <!-- Product-level Promotion Price -->
              <div v-else-if="hasPromotionPrice(product)" class="space-y-1">
                <div class="flex flex-wrap items-baseline gap-x-3 gap-y-1">
                  <span class="theme-price-lg theme-price-promotion">
                    {{ formatPrice(getPromotionPriceAmount(product), siteCurrency) }}
                  </span>
                  <span class="theme-price-original text-sm">
                    {{ formatPrice(product.price_amount, siteCurrency) }}
                  </span>
                </div>
                <p class="text-sm font-medium text-danger">
                  {{ t('products.saveAmount') }}
                  <span class="font-mono tabular-nums">{{ formatPrice(getPromotionSaveAmount(product), siteCurrency) }}</span>
                </p>
              </div>

              <!-- Product-level Regular Price -->
              <div v-else class="flex flex-wrap items-baseline gap-3">
                <span class="theme-price-lg">
                  {{ formatPrice(product.price_amount, siteCurrency) }}
                </span>
              </div>

              <hr class="theme-dashed-divider mt-4" aria-hidden="true" />
            </div>

            <!-- Wholesale Rules -->
            <div
              v-if="selectedSkuWholesaleRules.length"
              class="mb-4 rounded-md border border-success/25 bg-success-soft px-3.5 py-2.5"
            >
              <h2 class="mb-1.5 text-sm font-semibold text-success">
                {{ t('products.wholesaleRulesTitle') }}
              </h2>
              <div class="flex flex-wrap gap-1.5">
                <Badge
                  v-for="tier in selectedSkuWholesaleRules"
                  :key="`${tier.sku_id || tier.sku_code || 'all'}-${tier.min_quantity}`"
                  variant="success"
                >
                  {{ formatWholesaleTier(tier) }}
                </Badge>
              </div>
            </div>

            <!-- Promotion Rules -->
            <div
              v-if="hasPromotionRules(product)"
              class="mb-4 rounded-md border border-warning/25 bg-warning-soft px-3.5 py-2.5"
            >
              <h2 class="mb-1.5 flex items-center gap-1.5 text-sm font-semibold text-warning">
                <Tag class="size-4 shrink-0" :stroke-width="1.75" aria-hidden="true" />
                <span>{{ t('products.promotionRulesTitle') }}</span>
              </h2>
              <ul class="space-y-1">
                <li
                  v-for="rule in getPromotionRules(product)"
                  :key="rule.id"
                  class="text-sm leading-relaxed text-warning"
                >
                  {{ formatPromotionRule(rule) }}
                </li>
              </ul>
            </div>

            <!-- SKU Selection -->
            <div v-if="activeSkus.length" class="mb-4">
              <h2 class="mb-2 text-sm font-semibold text-foreground">
                {{ t('productDetail.skuTitle') }}
              </h2>
              <div class="grid grid-cols-1 gap-2.5 sm:grid-cols-2">
                <button
                  v-for="sku in activeSkus"
                  :key="sku.id"
                  type="button"
                  :aria-pressed="normalizeSkuId(sku.id) === selectedSkuId"
                  class="flex min-h-11 flex-col items-start gap-1 rounded-md border px-3.5 py-2.5 text-start text-sm transition-[border-color,background-color,color] duration-[var(--ui-duration-fast)] [-webkit-tap-highlight-color:transparent]"
                  :class="[
                    normalizeSkuId(sku.id) === selectedSkuId
                      ? 'border-leaf bg-primary-soft text-foreground ring-1 ring-leaf'
                      : 'border-input bg-card text-foreground hover:border-hairline-strong hover:bg-secondary',
                    isSkuPurchasable(sku)
                      ? 'cursor-pointer'
                      : 'cursor-not-allowed border-dashed bg-muted text-muted-foreground hover:bg-muted',
                  ]"
                  :disabled="!isSkuPurchasable(sku)"
                  @click="selectedSkuId = normalizeSkuId(sku.id)"
                >
                  <span class="flex w-full items-center justify-between gap-2 font-semibold leading-snug">
                    <span class="min-w-0 break-words">{{ skuDisplayText(sku) }}</span>
                    <Check
                      v-if="normalizeSkuId(sku.id) === selectedSkuId"
                      class="size-4 shrink-0 text-leaf"
                      :stroke-width="2"
                      aria-hidden="true"
                    />
                  </span>
                  <span
                    class="inline-flex items-center rounded-sm px-2 py-0.5 text-xs font-medium"
                    :class="getSemanticSkuStockClass(sku)"
                  >
                    {{ skuStockText(sku) }}
                  </span>
                </button>
              </div>
              <p v-if="requiresSKUSelection" role="alert" class="mt-2 text-xs font-medium text-warning">
                {{ t('productDetail.skuRequired') }}
              </p>
            </div>

            <!-- Concise Product Description -->
            <div v-if="getLocalizedText(product.description)" class="mb-4">
              <h2 class="mb-1.5 text-sm font-semibold text-foreground">
                {{ t('productDetail.description') }}
              </h2>
              <p class="text-sm leading-relaxed text-ink-secondary text-pretty">
                {{ getLocalizedText(product.description) }}
              </p>
            </div>

            <!-- Quantity Selector (44x44px hit targets + localized aria-labels) -->
            <div class="mb-5 flex flex-wrap items-center gap-3">
              <label :for="quantityInputId" class="text-sm font-semibold text-foreground">
                {{ t('productDetail.quantity') }}
              </label>
              <div class="inline-flex items-center rounded-md border border-input bg-card focus-within:border-leaf">
                <button
                  type="button"
                  class="flex h-11 w-11 items-center justify-center rounded-l-md text-foreground transition-colors duration-[var(--ui-duration-fast)] hover:bg-secondary focus-visible:relative focus-visible:z-10 focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-[-2px] focus-visible:outline-ring disabled:cursor-not-allowed disabled:bg-muted disabled:text-muted-foreground"
                  :aria-label="t('classic.decreaseQty')"
                  :disabled="quantity <= quantityEffectiveMin"
                  @click="quantity = Math.max(quantityEffectiveMin, quantity - 1)"
                >
                  <Minus class="size-4" :stroke-width="2" aria-hidden="true" />
                </button>
                <input
                  :id="quantityInputId"
                  type="text"
                  inputmode="numeric"
                  class="h-11 w-16 border-x border-input bg-card text-center font-mono text-base font-semibold tabular-nums text-foreground focus-visible:relative focus-visible:z-10 focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-[-2px] focus-visible:outline-ring sm:text-sm [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
                  :value="quantity"
                  @change="handleQuantityInput($event)"
                  @keydown.enter.prevent="($event.target as HTMLInputElement)?.blur()"
                />
                <button
                  type="button"
                  class="flex h-11 w-11 items-center justify-center rounded-r-md text-foreground transition-colors duration-[var(--ui-duration-fast)] hover:bg-secondary focus-visible:relative focus-visible:z-10 focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-[-2px] focus-visible:outline-ring disabled:cursor-not-allowed disabled:bg-muted disabled:text-muted-foreground"
                  :aria-label="t('classic.increaseQty')"
                  :disabled="quantityEffectiveLimit !== null && quantity >= quantityEffectiveLimit"
                  @click="quantity = quantity + 1"
                >
                  <Plus class="size-4" :stroke-width="2" aria-hidden="true" />
                </button>
              </div>
            </div>

            <!-- Purchase Actions: Deep Pine Summary Stub + Yuzu-Gold Primary CTA -->
            <div ref="purchaseActionsRef" class="space-y-3">
              <Alert v-if="cannotPurchaseReason" variant="destructive">
                <AlertDescription class="font-semibold">{{ cannotPurchaseReason }}</AlertDescription>
              </Alert>
              <Alert v-if="purchaseWarning" class="border-warning/35 bg-warning-soft text-warning">
                <AlertDescription class="font-semibold text-warning">{{ purchaseWarning }}</AlertDescription>
              </Alert>

              <div class="rounded-lg bg-summary p-4 text-on-summary shadow-[var(--ui-shadow-1)] md:p-5">
                <div class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
                  <div class="min-w-0">
                    <div class="text-xs font-medium text-on-summary/80">
                      {{ t('classic.estimatedTotal') }}
                    </div>
                    <div class="mt-0.5 truncate text-xs text-on-summary/75">
                      <template v-if="selectedSku">{{ skuDisplayText(selectedSku) }} × {{ quantity }}</template>
                      <template v-else>{{ t('productDetail.quantity') }} × {{ quantity }}</template>
                    </div>
                  </div>
                  <div
                    tabindex="0"
                    role="region"
                    :aria-label="t('classic.estimatedTotal')"
                    class="max-w-full overflow-x-auto rounded-sm focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-warm"
                  >
                    <span class="font-mono text-2xl font-bold tabular-nums whitespace-nowrap text-warm">
                      {{ estimatedTotalDisplay }}
                    </span>
                  </div>
                </div>

                <hr class="theme-dashed-divider-summary my-3.5" aria-hidden="true" />

                <Button
                  v-if="requiresLogin"
                  type="button"
                  size="lg"
                  class="w-full bg-warm font-bold text-warm-foreground hover:bg-warm-hover classic:[&:not(:disabled):not([aria-disabled=true])]:active:bg-warm-active classic:focus-visible:outline-warm"
                  @click="goLogin"
                >
                  {{ t('productDetail.loginToBuy') }}
                </Button>
                <div v-else class="grid grid-cols-1 gap-2.5 sm:grid-cols-2">
                  <Button
                    type="button"
                    variant="outline"
                    size="lg"
                    class="border-on-summary/35 bg-transparent text-on-summary hover:border-on-summary/60 hover:bg-on-summary/12 hover:text-on-summary classic:bg-transparent classic:hover:bg-on-summary/12 classic:hover:border-on-summary/60 classic:[&:not(:disabled):not([aria-disabled=true])]:active:bg-on-summary/20 classic:focus-visible:outline-warm classic:disabled:border-on-summary/25 classic:disabled:bg-[#234F48] classic:disabled:text-[#B8C8C0]"
                    :disabled="!canPurchase"
                    @click="addToCart"
                  >
                    {{ t('productDetail.addToCart') }}
                  </Button>
                  <Button
                    type="button"
                    size="lg"
                    class="bg-warm font-bold text-warm-foreground hover:bg-warm-hover classic:[&:not(:disabled):not([aria-disabled=true])]:active:bg-warm-active classic:focus-visible:outline-warm classic:disabled:border-on-summary/25 classic:disabled:bg-[#234F48] classic:disabled:text-[#B8C8C0]"
                    :disabled="!canPurchase"
                    @click="buyNow"
                  >
                    {{ t('productDetail.buyNow') }}
                  </Button>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Product Details Rich Text (readable measure max-w-[78ch], semantic prose) -->
        <section
          v-if="product.content"
          class="mb-8 rounded-lg border border-border bg-card p-5 shadow-[var(--ui-shadow-1)] md:mb-10 md:p-8"
        >
          <h2 class="mb-5 border-b border-border pb-4 text-xl font-bold text-foreground md:text-2xl">
            {{ t('productDetail.details') }}
          </h2>
          <div
            v-html="processHtmlForDisplay(getLocalizedText(product.content))"
            class="prose dark:prose-invert max-w-[78ch] text-base leading-[1.75] theme-prose"
          />
        </section>

        <!-- Related Posts -->
        <section
          v-if="relatedPosts.length"
          class="mb-8 rounded-lg border border-border bg-card p-5 shadow-[var(--ui-shadow-1)] md:mb-10 md:p-8"
        >
          <h2 class="mb-5 border-b border-border pb-4 text-xl font-bold text-foreground md:text-2xl">
            {{ t('productDetail.relatedPosts') }}
          </h2>
          <div class="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3">
            <router-link
              v-for="rp in relatedPosts"
              :key="rp.id"
              :to="`/blog/${rp.slug}`"
              class="related-post-card group flex flex-col overflow-hidden rounded-lg border border-border bg-card text-card-foreground shadow-[var(--ui-shadow-1)]"
            >
              <div v-if="rp.thumbnail" class="aspect-[16/9] overflow-hidden bg-secondary theme-img-edge">
                <img
                  :src="getImageUrl(rp.thumbnail)"
                  :alt="getLocalizedText(rp.title)"
                  loading="lazy"
                  decoding="async"
                  class="related-post-img h-full w-full object-cover"
                />
              </div>
              <div class="flex flex-1 flex-col p-4">
                <h3 class="mb-1.5 line-clamp-2 text-base font-semibold leading-snug text-foreground transition-colors duration-[var(--ui-duration-fast)] group-hover:text-leaf">
                  {{ getLocalizedText(rp.title) }}
                </h3>
                <p
                  v-if="rp.summary"
                  class="mb-3 line-clamp-2 text-sm leading-relaxed text-ink-secondary"
                >
                  {{ getLocalizedText(rp.summary) }}
                </p>
                <time class="mt-auto font-mono text-xs tabular-nums text-muted-foreground">
                  {{ formatRelatedPostDate(rp.published_at) }}
                </time>
              </div>
            </router-link>
          </div>
        </section>

        <!-- Back to Products -->
        <div>
          <router-link
            :to="backToListTo"
            class="theme-link inline-flex min-h-11 items-center gap-2 text-sm font-semibold"
          >
            <ArrowLeft class="size-4 shrink-0" :stroke-width="2" aria-hidden="true" />
            <span>{{ t('productDetail.backToProducts') }}</span>
          </router-link>
        </div>

        <!-- Mobile Fixed Purchase Bar -->
        <ProductMobileBar
          :visible="showMobileBar && !!product && !loading"
          :requires-login="requiresLogin"
          :can-purchase="canPurchase"
          :show-member-price="mobileBarShowMemberPrice"
          :member-price-display="mobileBarMemberPriceDisplay"
          :show-sku-promotion-price="mobileBarShowSkuPromotionPrice"
          :sku-promotion-price-display="mobileBarSkuPromotionPriceDisplay"
          :show-sku-price="mobileBarShowSkuPrice"
          :sku-price-display="mobileBarSkuPriceDisplay"
          :show-product-promotion-price="mobileBarShowProductPromotionPrice"
          :product-promotion-price-display="mobileBarProductPromotionPriceDisplay"
          :product-price-display="mobileBarProductPriceDisplay"
          @add-to-cart="addToCart"
          @buy-now="buyNow"
          @go-login="goLogin"
        />
      </div>

      <!-- Error / Not Found State -->
      <EmptyState
        v-else
        size="lg"
        icon="alert"
        :title="t('productDetail.notFound')"
      >
        <template #action>
          <Button type="button" @click="loadProduct">
            <RotateCw class="size-4" :stroke-width="2" aria-hidden="true" />
            <span>{{ t('errorBoundary.retry') }}</span>
          </Button>
          <Button variant="outline" as-child>
            <router-link :to="backToListTo">{{ t('productDetail.backToProducts') }}</router-link>
          </Button>
        </template>
      </EmptyState>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, onUnmounted, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { ArrowLeft, Check, Lock, Minus, Pencil, Plus, RotateCw, Tag, UserPlus, Zap } from 'lucide-vue-next'
import { getImageUrl } from '../utils/image'
import { processHtmlForDisplay } from '../utils/content'
import { resolveSkuStockDisplay } from '../utils/publicStock'
import { useProductDetail } from '../composables/useProductDetail'
import ProductImageGallery from '../components/product/ProductImageGallery.vue'
import ProductMobileBar from '../components/product/ProductMobileBar.vue'
import BreadcrumbNav from '../components/BreadcrumbNav.vue'
import EmptyState from '../components/EmptyState.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'

const { t } = useI18n()
const quantityInputId = `product-detail-qty-${useId()}`

// 视图专属：移动端固定购买条（IntersectionObserver 监听桌面购买区是否出屏）
const purchaseActionsRef = ref<HTMLElement | null>(null)
const showMobileBar = ref(false)
let observer: IntersectionObserver | null = null

const setupMobileBarObserver = () => {
  if (observer) observer.disconnect()
  if (!purchaseActionsRef.value) return
  observer = new IntersectionObserver(
    (entries) => {
      const entry = entries[0]
      if (entry) {
        showMobileBar.value = !entry.isIntersecting
      }
    },
    { threshold: 0.1 },
  )
  observer.observe(purchaseActionsRef.value)
}

// 全部业务逻辑由 useProductDetail 提供（与 vault 模板共用，保证功能一致）
const {
  getLocalizedText, siteCurrency, formatPrice,
  getPurchaseTypeLabel, getFulfillmentTypeLabel, getStockBadgeVariant, getStockStatusLabel,
  hasPromotionPrice, getPromotionPriceAmount, getPromotionSaveAmount,
  hasSkuPromotionPrice, getSkuPromotionSaveAmount,
  hasPromotionRules, getPromotionRules,
  formatPromotionRule, formatWholesaleTier, formatRelatedPostDate, normalizeSkuId,
  loading, product, relatedPosts, currentImage, selectedSkuId, quantity, purchaseWarning,
  activeSkus, selectedSku,
  selectedSkuMemberPrice, hasMemberPrice,
  hasSelectedSkuWholesalePrice, selectedSkuWholesaleFinalIsMember, selectedSkuWholesaleFinalPrice,
  selectedSkuWholesaleRules,
  selectedSkuPromotionPrice, selectedSkuPromotionFinalIsMember, selectedSkuPromotionFinalPrice,
  showSelectedSkuMemberBadge,
  isSkuPurchasable, skuDisplayText, skuStockText,
  quantityEffectiveLimit, quantityEffectiveMin, handleQuantityInput,
  requiresLogin, requiresSKUSelection, canPurchase, cannotPurchaseReason,
  categoryName, images,
  backToListTo,
  addToCart, buyNow, goLogin, loadProduct,
  mobileBarShowMemberPrice, mobileBarMemberPriceDisplay,
  mobileBarShowSkuPromotionPrice, mobileBarSkuPromotionPriceDisplay,
  mobileBarShowSkuPrice, mobileBarSkuPriceDisplay,
  mobileBarShowProductPromotionPrice, mobileBarProductPromotionPriceDisplay, mobileBarProductPriceDisplay,
} = useProductDetail({ onLoaded: () => setupMobileBarObserver() })

// Semantic token classes for SKU stock badge (replaces legacy slate/rose/amber/emerald classes)
const getSemanticSkuStockClass = (sku: any) => {
  const display = resolveSkuStockDisplay(product.value, sku)
  if (display.kind === 'unlimited' || display.kind === 'hidden') return 'bg-secondary text-ink-secondary'
  if (display.kind === 'out') return 'bg-danger-soft text-danger'
  if (display.kind === 'low_stock' || (display.kind === 'range' && display.max <= 5)) return 'bg-warning-soft text-warning'
  return 'bg-success-soft text-success'
}

// Display-only estimated total for the deep pine summary stub (zero business-logic change)
const estimatedUnitPrice = computed(() => {
  if (selectedSku.value && hasSelectedSkuWholesalePrice.value && selectedSkuWholesaleFinalPrice.value !== null) {
    return Number(selectedSkuWholesaleFinalPrice.value)
  }
  if (selectedSku.value && hasSkuPromotionPrice(selectedSku.value) && selectedSkuPromotionFinalPrice.value !== null) {
    return Number(selectedSkuPromotionFinalPrice.value)
  }
  if (selectedSku.value && hasMemberPrice.value && selectedSkuMemberPrice.value !== null) {
    return Number(selectedSkuMemberPrice.value)
  }
  if (selectedSku.value) {
    return Number(selectedSku.value.price_amount || 0)
  }
  if (product.value && hasPromotionPrice(product.value)) {
    return Number(getPromotionPriceAmount(product.value) || 0)
  }
  return Number(product.value?.price_amount || 0)
})

const estimatedTotalDisplay = computed(() => {
  const unit = estimatedUnitPrice.value
  const qty = Math.max(1, Number(quantity.value || 1))
  if (!Number.isFinite(unit)) return ''
  return formatPrice((unit * qty).toFixed(2), siteCurrency.value)
})

onUnmounted(() => {
  if (observer) {
    observer.disconnect()
    observer = null
  }
})
</script>

<style scoped>
.related-post-card {
  transition:
    border-color var(--ui-duration-panel, 220ms) var(--ui-ease-out, cubic-bezier(0.16, 1, 0.3, 1)),
    box-shadow var(--ui-duration-panel, 220ms) var(--ui-ease-out, cubic-bezier(0.16, 1, 0.3, 1)),
    transform var(--ui-duration-panel, 220ms) var(--ui-ease-out, cubic-bezier(0.16, 1, 0.3, 1));
}

.related-post-img {
  transition: transform var(--ui-duration-slow, 320ms) var(--ui-ease-out, cubic-bezier(0.16, 1, 0.3, 1));
}

@media (hover: hover) and (pointer: fine) {
  .related-post-card:hover {
    border-color: var(--ui-border-strong);
    box-shadow: var(--ui-shadow-2);
  }
}

@media (hover: hover) and (pointer: fine) and (prefers-reduced-motion: no-preference) {
  .related-post-card:hover {
    transform: translateY(-2px);
  }

  .related-post-card:hover .related-post-img {
    transform: scale(1.025);
  }
}
</style>
