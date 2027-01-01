<template>
  <Transition
    enter-active-class="transition-[transform,opacity] duration-[var(--ui-duration-panel)] ease-[var(--ui-ease-spring)]"
    enter-from-class="translate-y-full opacity-0"
    enter-to-class="translate-y-0 opacity-100"
    leave-active-class="transition-[transform,opacity] duration-[var(--ui-duration-normal)] ease-[var(--ui-ease-exit)]"
    leave-from-class="translate-y-0 opacity-100"
    leave-to-class="translate-y-full opacity-0"
  >
    <div
      v-if="visible"
      ref="barRef"
      class="product-mobile-bar lg:hidden fixed bottom-0 left-0 right-0 z-[45] border-t border-border bg-card shadow-[var(--ui-shadow-2)] theme-safe-bottom"
    >
      <div class="flex flex-wrap items-center justify-between gap-x-3 gap-y-2 px-4 py-3">
        <!-- Full price never truncated; actions wrap onto second row if space is tight -->
        <div class="shrink-0">
          <span
            v-if="showMemberPrice"
            class="theme-price-sm text-warning block"
          >
            {{ memberPriceDisplay }}
          </span>
          <span
            v-else-if="showSkuPromotionPrice"
            class="theme-price-sm theme-price-promotion block"
          >
            {{ skuPromotionPriceDisplay }}
          </span>
          <span
            v-else-if="showSkuPrice"
            class="theme-price-sm block"
          >
            {{ skuPriceDisplay }}
          </span>
          <span
            v-else-if="showProductPromotionPrice"
            class="theme-price-sm theme-price-promotion block"
          >
            {{ productPromotionPriceDisplay }}
          </span>
          <span
            v-else
            class="theme-price-sm block"
          >
            {{ productPriceDisplay }}
          </span>
        </div>

        <!-- Purchase actions -->
        <div class="flex flex-1 min-w-[192px] items-center justify-end gap-2">
          <Button
            v-if="requiresLogin"
            type="button"
            class="w-full sm:w-auto flex-1 max-w-[260px]"
            @click="$emit('goLogin')"
          >
            {{ t('productDetail.loginToBuy') }}
          </Button>
          <template v-else>
            <Button
              type="button"
              variant="outline"
              class="flex-1 sm:flex-none px-3"
              :disabled="!canPurchase"
              @click="$emit('addToCart')"
            >
              {{ t('productDetail.addToCart') }}
            </Button>
            <Button
              type="button"
              class="flex-1 sm:flex-none px-3"
              :disabled="!canPurchase"
              @click="$emit('buyNow')"
            >
              {{ t('productDetail.buyNow') }}
            </Button>
          </template>
        </div>
      </div>
    </div>
  </Transition>
</template>

<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Button } from '@/components/ui/button'

const { t } = useI18n()

const props = defineProps<{
  visible: boolean
  requiresLogin: boolean
  canPurchase: boolean
  showMemberPrice: boolean
  memberPriceDisplay: string
  showSkuPromotionPrice: boolean
  skuPromotionPriceDisplay: string
  showSkuPrice: boolean
  skuPriceDisplay: string
  showProductPromotionPrice: boolean
  productPromotionPriceDisplay: string
  productPriceDisplay: string
}>()

defineEmits<{
  addToCart: []
  buyNow: []
  goLogin: []
}>()

const barRef = ref<HTMLElement | null>(null)
let resizeObserver: ResizeObserver | null = null

const syncDockClearance = (height: number) => {
  if (typeof document === 'undefined' || height <= 0) return
  document.documentElement.style.setProperty('--ui-dock', `${Math.ceil(height)}px`)
}

const cleanupObserver = () => {
  if (resizeObserver) {
    resizeObserver.disconnect()
    resizeObserver = null
  }
  if (typeof document !== 'undefined') {
    document.documentElement.style.removeProperty('--ui-dock')
  }
}

watch(
  () => props.visible,
  async (isVisible) => {
    cleanupObserver()
    if (!isVisible) return
    await nextTick()
    const el = barRef.value
    if (!el) return
    syncDockClearance(el.offsetHeight)
    if (typeof ResizeObserver !== 'undefined') {
      resizeObserver = new ResizeObserver((entries) => {
        const entry = entries[0]
        const measured = entry?.borderBoxSize?.[0]?.blockSize ?? el.offsetHeight
        syncDockClearance(measured)
      })
      resizeObserver.observe(el)
    }
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  cleanupObserver()
})
</script>

<style scoped>
/* Fallback for browsers without :has(): stack above fixed mobile bottom nav */
@supports not selector(:has(*)) {
  @media (max-width: 1023.98px) {
    .product-mobile-bar {
      bottom: calc(var(--ui-nav-h, 56px) + var(--ui-safe-b, 0px));
      padding-bottom: 0;
    }
  }
}
</style>
