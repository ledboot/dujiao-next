<template>
  <div class="products-page overflow-x-clip bg-background text-foreground pt-[76px] pb-12 md:pt-24 md:pb-16">
    <div class="theme-container">
      <!-- Left-aligned Page Header & Search Toolbar -->
      <header class="mb-4 md:mb-5">
        <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-3">
          <div class="min-w-0">
            <h1 class="text-2xl font-bold leading-[1.3] tracking-[-0.015em] text-foreground text-balance md:text-[2rem]">
              {{ seoCategoryName || t('nav.products') }}
            </h1>
            <p class="mt-1.5 text-sm text-ink-secondary md:text-base">
              {{ t('products.subtitle') }}
            </p>
          </div>

          <div class="flex w-full flex-wrap items-center gap-2 sm:w-auto">
            <div class="relative flex flex-1 items-center sm:w-64 sm:flex-initial">
              <Search
                class="pointer-events-none absolute left-3 size-4 text-muted-foreground"
                :stroke-width="1.75"
                aria-hidden="true"
              />
              <input
                v-model="searchQuery"
                type="search"
                class="h-11 w-full min-w-0 rounded-md border border-input bg-card pl-9 pr-11 text-base text-foreground placeholder:text-muted-foreground transition-colors duration-[var(--ui-duration-fast)] hover:border-leaf focus-visible:border-leaf focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-ring sm:text-sm"
                :placeholder="t('products.searchPlaceholder')"
                :aria-label="t('products.searchPlaceholder')"
                autocomplete="off"
                @keydown.enter="onSearch"
              />
              <button
                v-if="searchQuery"
                type="button"
                data-yy-action="soft"
                class="absolute right-0 top-0 flex h-11 w-11 cursor-pointer items-center justify-center rounded-md text-muted-foreground focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-[-2px] focus-visible:outline-ring"
                :aria-label="t('classic.clearSearch')"
                @click="clearSearch"
              >
                <X class="size-4" :stroke-width="2" aria-hidden="true" />
              </button>
            </div>

            <Button
              v-if="selectedCategory !== null || searchQuery"
              type="button"
              variant="outline"
              size="sm"
              class="h-11 shrink-0"
              @click="clearAllFilters"
            >
              {{ t('products.clearFilters') }}
            </Button>
          </div>
        </div>
      </header>

      <!-- Gooey Category Navigation -->
      <div v-if="categoryGroups.length > 0" class="mb-5 space-y-2.5 md:mb-6">
        <GooeyNav
          :items="primaryCategoryGooeyItems"
          :active-key="activePrimaryCategoryKey"
          variant="catalog"
          size="md"
          aria-mode="filter"
          :aria-label="t('products.categories')"
          @select="handleSelectPrimaryCategory"
        />
        <div v-if="subCategoryGooeyItems.length > 0">
          <GooeyNav
            :items="subCategoryGooeyItems"
            :active-key="activeSubCategoryKey"
            variant="subtle"
            size="sm"
            aria-mode="filter"
            :aria-label="seoCategoryName || t('products.categories')"
            @select="handleSelectSubCategory"
          />
        </div>
      </div>

      <!-- Main Catalog Section (App.vue already provides <main>) -->
      <section class="min-w-0" :aria-busy="loading">
        <!-- Loading Skeleton (1:1 ticket card proportions) -->
        <div
          v-if="loading"
          class="grid grid-cols-1 gap-3.5 min-[360px]:grid-cols-2 md:gap-[17px] lg:grid-cols-3"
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
          <div class="grid grid-cols-1 gap-3.5 min-[360px]:grid-cols-2 md:gap-[17px] lg:grid-cols-3">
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
import { Search, X } from 'lucide-vue-next'
import { useProductList } from '../composables/useProductList'
import { usePageSeo } from '../composables/usePageSeo'
import { useLocalized } from '../composables/useProduct'
import { normalizeCategoryParentId } from '../utils/category'
import type { GooeyNavItem } from '../utils/gooeyNav'
import ProductCard from '../components/ProductCard.vue'
import ProductQuickBuy from '../components/ProductQuickBuy.vue'
import GooeyNav from '../components/GooeyNav.vue'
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
  categoryGroups,
  categoryMap,
  selectCategory,
  changePage,
  clearSearch,
  onSearch,
  initialize,
  cleanup,
} = useProductList({ pageSize: 12, homeRouteName: 'products' })

const activeParentCategoryId = computed<number | null>(() => {
  if (selectedCategory.value === null) return null
  const matched = categoryMap.value.get(selectedCategory.value)
  if (!matched) return selectedCategory.value
  const parentId = normalizeCategoryParentId(matched.parent_id)
  return parentId > 0 ? parentId : matched.id
})

const activeCategoryGroup = computed(() => {
  if (activeParentCategoryId.value === null) return null
  return categoryGroups.value.find((group) => group.id === activeParentCategoryId.value) ?? null
})

const primaryCategoryGooeyItems = computed<GooeyNavItem[]>(() => [
  { key: 'all', label: t('products.allCategories') },
  ...categoryGroups.value.map((group) => ({
    key: String(group.id),
    label: getLocalizedText(group.name),
  })),
])

const activePrimaryCategoryKey = computed(() =>
  activeParentCategoryId.value === null ? 'all' : String(activeParentCategoryId.value),
)

const subCategoryGooeyItems = computed<GooeyNavItem[]>(() => {
  const group = activeCategoryGroup.value
  if (!group || group.children.length === 0) return []
  return [
    { key: String(group.id), label: t('products.allCategories') },
    ...group.children.map((child) => ({
      key: String(child.id),
      label: getLocalizedText(child.name),
    })),
  ]
})

const activeSubCategoryKey = computed(() =>
  selectedCategory.value === null ? null : String(selectedCategory.value),
)

const handleSelectPrimaryCategory = (item: GooeyNavItem) => {
  selectCategory(item.key === 'all' ? null : Number(item.key))
}

const handleSelectSubCategory = (item: GooeyNavItem) => {
  selectCategory(Number(item.key))
}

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
