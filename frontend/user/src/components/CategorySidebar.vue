<template>
  <!-- Mobile Filter Bar (trigger button + optional right toolbar slot) -->
  <div class="lg:hidden flex items-center gap-2.5 min-w-0">
    <Button
      ref="triggerBtnRef"
      type="button"
      variant="outline"
      class="shrink-0 gap-2 bg-card"
      :aria-expanded="showDrawer"
      @click="$emit('update:showDrawer', true)"
    >
      <Filter class="size-4 shrink-0" :stroke-width="1.75" aria-hidden="true" />
      <span>{{ t('products.filter') }}</span>
      <span
        v-if="selectedCategory !== null"
        class="h-2 w-2 rounded-full bg-leaf"
        aria-hidden="true"
      />
    </Button>

    <div v-if="slots['mobile-toolbar-right']" class="min-w-0 flex-1">
      <slot name="mobile-toolbar-right" />
    </div>
  </div>

  <!-- Mobile Filter Drawer (Teleported above Navbar z-50 -> scrim z-60, panel z-70) -->
  <Teleport to="body">
    <Transition
      enter-active-class="transition-opacity duration-[var(--ui-duration-normal)] ease-out"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition-opacity duration-[var(--ui-duration-fast)] ease-[var(--ui-ease-exit)]"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div
        v-if="showDrawer"
        class="lg:hidden fixed inset-0 z-[60] bg-[var(--ui-scrim)] cursor-pointer overscroll-contain"
        aria-hidden="true"
        @click="closeDrawer"
      />
    </Transition>

    <Transition
      enter-active-class="transition-transform duration-[var(--ui-duration-slow)] ease-[var(--ui-ease-spring)]"
      enter-from-class="-translate-x-full"
      enter-to-class="translate-x-0"
      leave-active-class="transition-transform duration-[var(--ui-duration-panel)] ease-[var(--ui-ease-exit)]"
      leave-from-class="translate-x-0"
      leave-to-class="-translate-x-full"
    >
      <div
        v-if="showDrawer"
        ref="drawerRef"
        role="dialog"
        aria-modal="true"
        :aria-labelledby="drawerTitleId"
        class="lg:hidden fixed inset-y-0 left-0 z-[70] flex w-[min(336px,calc(100%-32px))] flex-col border-r border-border bg-card text-card-foreground shadow-[var(--ui-shadow-3)]"
      >
        <!-- Drawer Header -->
        <div class="flex shrink-0 items-center justify-between gap-2 border-b border-border px-4 py-3">
          <span :id="drawerTitleId" class="text-base font-bold text-foreground">
            {{ showSearch ? t('products.filter') : t('products.categories') }}
          </span>
          <Button
            type="button"
            variant="ghost"
            size="icon"
            class="shrink-0 text-ink-secondary hover:text-foreground"
            :aria-label="t('products.closeFilter')"
            @click="closeDrawer"
          >
            <X class="size-5" :stroke-width="1.75" aria-hidden="true" />
          </Button>
        </div>

        <!-- Drawer Scrollable Body -->
        <div class="min-h-0 flex-1 overflow-y-auto overscroll-contain p-4 theme-safe-bottom">
          <!-- Active selection summary & clear action -->
          <div
            v-if="selectedCategory !== null || (showSearch && searchQuery)"
            class="mb-4 flex flex-wrap items-center justify-between gap-2 rounded-md border border-border bg-secondary px-3 py-2"
          >
            <span class="min-w-0 flex-1 truncate text-xs font-medium text-ink-secondary">
              {{ activeCategoryLabel || searchQuery }}
            </span>
            <button
              type="button"
              class="inline-flex min-h-11 items-center px-1 text-xs font-semibold text-leaf underline decoration-1 underline-offset-[3px] hover:text-foreground"
              @click="handleClearFilters"
            >
              {{ t('products.clearFilters') }}
            </button>
          </div>

          <!-- Search in drawer (Products page mode) -->
          <div v-if="showSearch" class="mb-5">
            <label :for="drawerSearchId" class="mb-2 block text-sm font-semibold text-foreground">
              {{ t('products.searchLabel') }}
            </label>
            <div class="relative flex items-center">
              <Input
                :id="drawerSearchId"
                :model-value="searchQuery"
                type="text"
                class="min-h-11 w-full pr-11 text-base sm:text-sm"
                :placeholder="t('products.searchPlaceholder')"
                @update:model-value="$emit('update:searchQuery', String($event))"
              />
              <button
                v-if="searchQuery"
                type="button"
                class="absolute right-0 top-0 flex h-11 w-11 items-center justify-center rounded-md text-muted-foreground transition-colors hover:text-foreground"
                :aria-label="t('classic.clearSearch')"
                @click="$emit('clearSearch')"
              >
                <X class="size-4" :stroke-width="2" aria-hidden="true" />
              </button>
            </div>
          </div>

          <h2 v-if="showSearch" class="mb-2.5 text-sm font-semibold text-foreground">
            {{ t('products.categories') }}
          </h2>

          <!-- Category Tree -->
          <ul class="space-y-1">
            <li>
              <button
                type="button"
                :aria-pressed="selectedCategory === null"
                class="relative flex min-h-11 w-full items-center justify-between gap-2 rounded-md px-3 py-2 text-start text-sm transition-colors duration-[var(--ui-duration-fast)] [-webkit-tap-highlight-color:transparent]"
                :class="selectedCategory === null
                  ? 'bg-primary-soft text-leaf font-semibold'
                  : 'text-ink-secondary hover:bg-secondary hover:text-foreground'"
                @click="$emit('selectCategory', null, true)"
              >
                <span
                  v-if="selectedCategory === null"
                  aria-hidden="true"
                  class="absolute inset-y-2 left-0 w-[3px] rounded-r-full bg-leaf"
                />
                <span class="truncate">{{ t('products.allCategories') }}</span>
              </button>
            </li>
            <li v-for="group in categories" :key="group.id">
              <div class="space-y-1">
                <div class="flex items-center gap-1">
                  <button
                    type="button"
                    :aria-pressed="selectedCategory === group.id"
                    class="relative flex min-h-11 min-w-0 flex-1 items-center gap-2.5 rounded-md px-3 py-2 text-start text-sm transition-colors duration-[var(--ui-duration-fast)] [-webkit-tap-highlight-color:transparent]"
                    :class="selectedCategory === group.id
                      ? 'bg-primary-soft text-leaf font-semibold'
                      : 'text-ink-secondary hover:bg-secondary hover:text-foreground'"
                    @click="$emit('selectCategory', group.id, true)"
                  >
                    <span
                      v-if="selectedCategory === group.id"
                      aria-hidden="true"
                      class="absolute inset-y-2 left-0 w-[3px] rounded-r-full bg-leaf"
                    />
                    <img
                      v-if="group.icon"
                      :src="getImageUrl(group.icon)"
                      alt=""
                      loading="lazy"
                      class="size-4 shrink-0 rounded-sm object-cover"
                    />
                    <span class="truncate">{{ getLocalizedText(group.name) }}</span>
                  </button>
                  <button
                    v-if="group.children.length > 0"
                    type="button"
                    class="flex h-11 w-11 shrink-0 items-center justify-center rounded-md text-muted-foreground transition-colors duration-[var(--ui-duration-fast)] hover:bg-secondary hover:text-foreground"
                    :aria-expanded="expandedParentIds.includes(group.id)"
                    :aria-label="getLocalizedText(group.name)"
                    @click.stop="$emit('toggleParent', group.id)"
                  >
                    <ChevronRight
                      class="size-4 transition-transform duration-[var(--ui-duration-fast)] ease-out"
                      :class="expandedParentIds.includes(group.id) ? 'rotate-90 text-leaf' : ''"
                      :stroke-width="1.75"
                      aria-hidden="true"
                    />
                  </button>
                </div>
                <ul
                  v-if="group.children.length > 0 && expandedParentIds.includes(group.id)"
                  class="space-y-1 pl-5"
                >
                  <li v-for="child in group.children" :key="child.id">
                    <button
                      type="button"
                      :aria-pressed="selectedCategory === child.id"
                      class="relative flex min-h-11 w-full items-center gap-2 rounded-md px-3 py-2 text-start text-sm transition-colors duration-[var(--ui-duration-fast)] [-webkit-tap-highlight-color:transparent]"
                      :class="selectedCategory === child.id
                        ? 'bg-primary-soft text-leaf font-semibold'
                        : 'text-ink-secondary hover:bg-secondary hover:text-foreground'"
                      @click="$emit('selectCategory', child.id, true)"
                    >
                      <span
                        v-if="selectedCategory === child.id"
                        aria-hidden="true"
                        class="absolute inset-y-2 left-0 w-[3px] rounded-r-full bg-leaf"
                      />
                      <img
                        v-if="child.icon"
                        :src="getImageUrl(child.icon)"
                        alt=""
                        loading="lazy"
                        class="size-4 shrink-0 rounded-sm object-cover"
                      />
                      <span class="truncate">{{ getLocalizedText(child.name) }}</span>
                    </button>
                  </li>
                </ul>
              </div>
            </li>
          </ul>
        </div>
      </div>
    </Transition>
  </Teleport>

  <!-- Desktop Sticky Sidebar (208px at lg / 224px at xl, sticky top-24) -->
  <aside class="hidden lg:block shrink-0 lg:w-[208px] xl:w-[224px]">
    <div class="sticky top-24 max-h-[calc(100dvh-120px)] overflow-y-auto overscroll-contain rounded-lg border border-border bg-card p-4 shadow-[var(--ui-shadow-1)]">
      <!-- Search (desktop, only for Products page) -->
      <div v-if="showSearch" class="mb-5">
        <label :for="desktopSearchId" class="mb-2 block text-sm font-semibold text-foreground">
          {{ t('products.searchLabel') }}
        </label>
        <div class="relative flex items-center">
          <Input
            :id="desktopSearchId"
            :model-value="searchQuery"
            type="text"
            class="min-h-11 w-full pr-11 text-sm"
            :placeholder="t('products.searchPlaceholder')"
            @update:model-value="$emit('update:searchQuery', String($event))"
          />
          <button
            v-if="searchQuery"
            type="button"
            class="absolute right-0 top-0 flex h-11 w-11 items-center justify-center rounded-md text-muted-foreground transition-colors hover:text-foreground"
            :aria-label="t('classic.clearSearch')"
            @click="$emit('clearSearch')"
          >
            <X class="size-4" :stroke-width="2" aria-hidden="true" />
          </button>
        </div>
      </div>

      <h2 class="mb-2.5 px-1 text-sm font-semibold text-foreground">
        {{ t('products.categories') }}
      </h2>

      <ul class="space-y-1">
        <li>
          <button
            type="button"
            :aria-pressed="selectedCategory === null"
            class="relative flex min-h-11 w-full items-center justify-between gap-2 rounded-md px-3 py-2 text-start text-sm transition-colors duration-[var(--ui-duration-fast)]"
            :class="selectedCategory === null
              ? 'bg-primary-soft text-leaf font-semibold'
              : 'text-ink-secondary hover:bg-secondary hover:text-foreground'"
            @click="$emit('selectCategory', null)"
          >
            <span
              v-if="selectedCategory === null"
              aria-hidden="true"
              class="absolute inset-y-2 left-0 w-[3px] rounded-r-full bg-leaf"
            />
            <span class="truncate">{{ t('products.allCategories') }}</span>
          </button>
        </li>
        <li v-for="group in categories" :key="group.id">
          <div class="space-y-1">
            <div class="flex items-center gap-1">
              <button
                type="button"
                :aria-pressed="selectedCategory === group.id"
                class="relative flex min-h-11 min-w-0 flex-1 items-center gap-2.5 rounded-md px-3 py-2 text-start text-sm transition-colors duration-[var(--ui-duration-fast)]"
                :class="selectedCategory === group.id
                  ? 'bg-primary-soft text-leaf font-semibold'
                  : 'text-ink-secondary hover:bg-secondary hover:text-foreground'"
                @click="$emit('selectCategory', group.id)"
              >
                <span
                  v-if="selectedCategory === group.id"
                  aria-hidden="true"
                  class="absolute inset-y-2 left-0 w-[3px] rounded-r-full bg-leaf"
                />
                <img
                  v-if="group.icon"
                  :src="getImageUrl(group.icon)"
                  alt=""
                  loading="lazy"
                  class="size-4 shrink-0 rounded-sm object-cover"
                />
                <span class="truncate">{{ getLocalizedText(group.name) }}</span>
              </button>
              <button
                v-if="group.children.length > 0"
                type="button"
                class="flex h-11 w-11 shrink-0 items-center justify-center rounded-md text-muted-foreground transition-colors duration-[var(--ui-duration-fast)] hover:bg-secondary hover:text-foreground"
                :aria-expanded="expandedParentIds.includes(group.id)"
                :aria-label="getLocalizedText(group.name)"
                @click.stop="$emit('toggleParent', group.id)"
              >
                <ChevronRight
                  class="size-4 transition-transform duration-[var(--ui-duration-fast)] ease-out"
                  :class="expandedParentIds.includes(group.id) ? 'rotate-90 text-leaf' : ''"
                  :stroke-width="1.75"
                  aria-hidden="true"
                />
              </button>
            </div>
            <ul
              v-if="group.children.length > 0 && expandedParentIds.includes(group.id)"
              class="space-y-1 pl-5"
            >
              <li v-for="child in group.children" :key="child.id">
                <button
                  type="button"
                  :aria-pressed="selectedCategory === child.id"
                  class="relative flex min-h-11 w-full items-center gap-2 rounded-md px-2.5 py-2 text-start text-sm transition-colors duration-[var(--ui-duration-fast)]"
                  :class="selectedCategory === child.id
                    ? 'bg-primary-soft text-leaf font-semibold'
                    : 'text-ink-secondary hover:bg-secondary hover:text-foreground'"
                  @click="$emit('selectCategory', child.id)"
                >
                  <span
                    v-if="selectedCategory === child.id"
                    aria-hidden="true"
                    class="absolute inset-y-2 left-0 w-[3px] rounded-r-full bg-leaf"
                  />
                  <img
                    v-if="child.icon"
                    :src="getImageUrl(child.icon)"
                    alt=""
                    loading="lazy"
                    class="size-4 shrink-0 rounded-sm object-cover"
                  />
                  <span class="truncate">{{ getLocalizedText(child.name) }}</span>
                </button>
              </li>
            </ul>
          </div>
        </li>
      </ul>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, useId, useSlots, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Filter, X, ChevronRight } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { getImageUrl } from '../utils/image'
import { useLocalized } from '../composables/useProduct'
import type { CategoryGroup } from '../utils/category'

const { t } = useI18n()
const { getLocalizedText } = useLocalized()
const slots = useSlots()

const props = defineProps<{
  categories: CategoryGroup[]
  selectedCategory: number | null
  expandedParentIds: number[]
  showDrawer: boolean
  compact?: boolean
  showSearch?: boolean
  searchQuery?: string
}>()

const emit = defineEmits<{
  'selectCategory': [categoryId: number | null, closeDrawer?: boolean]
  'toggleParent': [categoryId: number]
  'update:showDrawer': [value: boolean]
  'update:searchQuery': [value: string]
  'clearSearch': []
}>()

const uid = useId()
const drawerTitleId = `category-drawer-title-${uid}`
const drawerSearchId = `category-drawer-search-${uid}`
const desktopSearchId = `category-desktop-search-${uid}`

const drawerRef = ref<HTMLElement | null>(null)
const triggerBtnRef = ref<{ $el?: HTMLElement } | null>(null)
let previousActiveElement: HTMLElement | null = null

const activeCategoryLabel = computed(() => {
  if (props.selectedCategory === null) return ''
  for (const group of props.categories) {
    if (group.id === props.selectedCategory) return getLocalizedText(group.name)
    for (const child of group.children) {
      if (child.id === props.selectedCategory) return getLocalizedText(child.name)
    }
  }
  return ''
})

const closeDrawer = () => {
  emit('update:showDrawer', false)
}

const handleClearFilters = () => {
  if (props.searchQuery) emit('clearSearch')
  if (props.selectedCategory !== null) emit('selectCategory', null, true)
  else closeDrawer()
}

const getFocusableElements = () => {
  if (!drawerRef.value) return []
  return Array.from(
    drawerRef.value.querySelectorAll<HTMLElement>(
      'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])',
    ),
  )
}

const onKeydown = (e: KeyboardEvent) => {
  if (e.key === 'Escape') {
    closeDrawer()
    return
  }
  if (e.key !== 'Tab') return
  const focusables = getFocusableElements()
  if (focusables.length === 0) return
  const first = focusables[0]
  const last = focusables[focusables.length - 1]
  if (e.shiftKey && document.activeElement === first) {
    e.preventDefault()
    last?.focus()
  } else if (!e.shiftKey && document.activeElement === last) {
    e.preventDefault()
    first?.focus()
  }
}

watch(
  () => props.showDrawer,
  async (isOpen) => {
    if (isOpen) {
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
      const restoreTarget = previousActiveElement || triggerBtnRef.value?.$el || null
      restoreTarget?.focus()
      previousActiveElement = null
    }
  },
)

onBeforeUnmount(() => {
  document.removeEventListener('keydown', onKeydown)
  document.body.style.overflow = ''
})
</script>
