<template>
  <nav
    class="text-sm font-medium text-ink-secondary"
    :aria-label="t('breadcrumb.label')"
  >
    <!-- Desktop: full breadcrumb trail -->
    <ol class="hidden md:flex flex-wrap items-center gap-x-2 gap-y-1">
      <li v-for="(item, idx) in items" :key="idx" class="flex items-center gap-2 min-w-0">
        <router-link
          v-if="item.to && idx < items.length - 1"
          :to="item.to"
          class="inline-flex min-h-8 items-center text-ink-secondary underline-offset-[3px] transition-colors duration-[var(--ui-duration-fast)] hover:text-foreground hover:underline"
        >{{ item.label }}</router-link>
        <span
          v-else
          class="text-foreground font-semibold truncate max-w-[280px]"
          :aria-current="idx === items.length - 1 ? 'page' : undefined"
        >{{ item.label }}</span>
        <span v-if="idx < items.length - 1" aria-hidden="true" class="text-muted-foreground">/</span>
      </li>
    </ol>

    <!-- Mobile: compact back-to-parent + current label -->
    <div class="md:hidden flex items-center gap-1.5 min-w-0">
      <button
        v-if="parent"
        type="button"
        class="inline-flex min-h-11 shrink-0 items-center gap-1 -ml-1.5 px-1.5 rounded-md text-leaf transition-colors duration-[var(--ui-duration-fast)] hover:bg-secondary hover:text-foreground"
        :aria-label="t('breadcrumb.back', { name: parent.label })"
        @click="handleBack"
      >
        <ChevronLeft class="size-4 shrink-0" :stroke-width="2" aria-hidden="true" />
        <span class="truncate max-w-[42vw]">{{ parent.label }}</span>
      </button>
      <span v-if="parent && current" aria-hidden="true" class="shrink-0 text-muted-foreground">/</span>
      <span
        v-if="current"
        class="min-w-0 flex-1 truncate font-medium text-foreground"
        aria-current="page"
      >{{ current.label }}</span>
    </div>
  </nav>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter, type RouteLocationRaw } from 'vue-router'
import { ChevronLeft } from 'lucide-vue-next'

interface BreadcrumbItem {
  label: string
  to?: RouteLocationRaw
}

const props = defineProps<{
  items: BreadcrumbItem[]
}>()

const { t } = useI18n()
const router = useRouter()

const parent = computed<BreadcrumbItem | null>(() =>
  props.items.length >= 2 ? props.items[props.items.length - 2] ?? null : null,
)

const current = computed<BreadcrumbItem | null>(() =>
  props.items.length > 0 ? props.items[props.items.length - 1] ?? null : null,
)

const handleBack = () => {
  if (parent.value?.to) {
    router.push(parent.value.to)
  } else {
    router.back()
  }
}
</script>
