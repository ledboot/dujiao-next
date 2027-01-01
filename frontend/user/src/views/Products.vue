<template>
  <div class="products-page bg-background text-foreground pt-[76px] pb-12 md:pt-24 md:pb-16">
    <div class="theme-container">
      <!-- Left-aligned Page Header -->
      <header class="mb-5 md:mb-6">
        <div class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-2">
          <div class="min-w-0">
            <h1 class="text-2xl font-bold leading-[1.3] tracking-[-0.015em] text-foreground text-balance md:text-[2rem]">
              {{ seoCategoryName || t('nav.products') }}
            </h1>
            <p class="mt-1.5 text-sm text-ink-secondary md:text-base">
              {{ t('products.subtitle') }}
            </p>
          </div>

          <div
            v-if="selectedCategory !== null || searchQuery"
            class="flex flex-wrap items-center gap-2"
          >
            <span
              v-if="searchQuery"
              class="inline-flex items-center rounded-sm border border-border bg-secondary px-2.5 py-1 text-xs font-medium text-ink-secondary"
            >
              {{ t('products.searchLabel') }}: {{ searchQuery }}
            </span>
            <Button
              type="button"
              variant="outline"
              size="sm"
              @click="clearAllFilters"
            >
              {{ t('products.clearFilters') }}
            </Button>
          </div>
        </div>
      </header>

      <div class="flex flex-col gap-5 lg:flex-row xl:gap-6">
        <CategorySidebar
          :categories="categoryGroups"
          :selected-category="selectedCategory"
          :expanded-parent-ids="expandedParentIds"
          :show-drawer="showFilterDrawer"
          :show-search="true"
          :search-query="searchQuery"
          @select-category="selectCategory"
          @toggle-parent="toggleParentCategory"
          @update:show-drawer="showFilterDrawer = $event"
          @update:search-query="searchQuery = $event"
          @clear-search="clearSearch"
        />

        <!-- Main Catalog Column (App.vue already provides <main>) -->
        <section class="min-w-0 flex-1" :aria-busy="loading">
          <!-- Loading Skeleton (1:1 ticket card proportions) -->
          <div
            v-if="loading"
            class="grid grid-cols-1 gap-3.5 min-[360px]:grid-cols-2 md:gap-[17px] xl:grid-cols-3"
            aria-hidden="true"
          >
            <div
              v-for="i in 6"
              :key="i"
              class="flex flex-col rounded-[13px] border border-border bg-card p-[15px] pb-0 md:p-5 md:pb-0"
            >
              <div class="flex items-center justify-between gap-2">
                <div class="size-[35px] shrink-0 rounded-[10px] theme-skeleton md:size-[41px]" />
                <div class="h-6 w-20 rounded-[6px] theme-skeleton" />
              </div>
              <div class="mt-3.5 mb-1.5 h-5 w-3/4 rounded-sm theme-skeleton" />
              <div class="mb-3.5 h-3.5 w-2/3 rounded-sm theme-skeleton" />
              <div class="mt-auto border-t border-dashed border-border py-3 flex items-center justify-between gap-2">
                <div class="h-6 w-16 rounded-sm theme-skeleton" />
                <div class="size-[28px] shrink-0 rounded-full theme-skeleton md:size-[32px]" />
              </div>
            </div>
          </div>

          <!-- Products Grid -->
          <div v-else-if="products.length > 0">
            <div class="grid grid-cols-1 gap-3.5 min-[360px]:grid-cols-2 md:gap-[17px] xl:grid-cols-3">
              <ProductCard
                v-for="(product, idx) in products"
                :key="product.id"
                :product="product"
                :index="idx"
                :max-tags="isMobileGrid ? 1 : 2"
                @click="goToProduct"
                @quick-buy="openQuickBuy"
              />
            </div>

            <PaginationNav
              :current-page="currentPage"
              :total-pages="totalPages"
              :loading="loading"
              @change-page="changePage"
            />
          </div>

          <!-- Empty State (differentiates filtered vs empty catalog) -->
          <EmptyState
            v-else
            variant="soft"
            size="lg"
            :icon="(searchQuery || selectedCategory !== null) ? 'search' : 'package'"
            :title="(searchQuery || selectedCategory !== null) ? t('products.emptyFiltered') : t('products.empty')"
          >
            <template v-if="searchQuery || selectedCategory !== null" #action>
              <Button type="button" variant="outline" @click="clearAllFilters">
                {{ t('products.clearFilters') }}
              </Button>
            </template>
          </EmptyState>
        </section>
      </div>
    </div>

    <ProductQuickBuy
      v-if="quickBuyProduct"
      :product="quickBuyProduct"
      :visible="quickBuyVisible"
      @update:visible="quickBuyVisible = $event"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useProductList } from '../composables/useProductList'
import { usePageSeo } from '../composables/usePageSeo'
import { useLocalized } from '../composables/useProduct'
import ProductCard from '../components/ProductCard.vue'
import ProductQuickBuy from '../components/ProductQuickBuy.vue'
import CategorySidebar from '../components/CategorySidebar.vue'
import PaginationNav from '../components/PaginationNav.vue'
import EmptyState from '../components/EmptyState.vue'
import { Button } from '@/components/ui/button'

const router = useRouter()
const { t } = useI18n()

const {
  loading,
  products,
  selectedCategory,
  searchQuery,
  currentPage,
  totalPages,
  showFilterDrawer,
  expandedParentIds,
  categoryGroups,
  categoryMap,
  selectCategory,
  toggleParentCategory,
  changePage,
  clearSearch,
  initialize,
  cleanup,
} = useProductList({ pageSize: 12, homeRouteName: 'products' })

// ==================== SEO ====================
const route = useRoute()
const { getLocalizedText } = useLocalized()
const seoCategoryName = computed(() => {
  if (!selectedCategory.value) return ''
  const cat = categoryMap.value.get(selectedCategory.value)
  return cat ? getLocalizedText(cat.name) : ''
})
usePageSeo({
  canonicalPath: () => route.path,
  title: () => {
    if (route.name === 'category-products') {
      return seoCategoryName.value || t('nav.products')
    }
    return t('nav.products')
  },
})

const quickBuyProduct = ref<any>(null)
const quickBuyVisible = ref(false)

const openQuickBuy = (product: any) => {
  quickBuyProduct.value = product
  quickBuyVisible.value = true
}

const clearAllFilters = () => {
  clearSearch()
  selectCategory(null)
}

// Detect mobile 2-col grid (< md breakpoint)
const isMobileGrid = ref(typeof window !== 'undefined' ? window.innerWidth < 768 : false)
const handleResize = () => {
  isMobileGrid.value = window.innerWidth < 768
}

const goToProduct = (slug: string) => {
  router.push(`/products/${slug}`)
}

onMounted(async () => {
  window.addEventListener('resize', handleResize, { passive: true })
  await initialize()
})

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  cleanup()
})
</script>
