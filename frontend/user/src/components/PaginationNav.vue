<template>
  <div v-if="totalPages > 1" class="flex justify-center" :class="compact ? 'mt-6' : 'mt-8'">
    <nav
      class="inline-flex items-center gap-2 rounded-full border border-border/80 bg-card/85 px-2 py-1.5 shadow-sm backdrop-blur-xl classic:rounded-lg classic:border-border classic:bg-card classic:px-2 classic:py-1 classic:backdrop-blur-none classic:shadow-[var(--ui-shadow-1)]"
      :aria-label="t('pagination.label')"
    >
      <Button
        type="button"
        variant="ghost"
        size="icon"
        class="rounded-full classic:h-11 classic:w-11 classic:rounded-md"
        :class="compact ? 'h-9 w-9' : 'h-10 w-10'"
        :aria-label="t('pagination.previous')"
        :disabled="currentPage <= 1 || loading"
        @click="handlePage(currentPage - 1)"
      >
        <ChevronLeft class="size-4" :stroke-width="2" aria-hidden="true" />
      </Button>

      <span
        class="flex items-center font-mono tabular-nums text-muted-foreground"
        :class="compact ? 'px-2.5 py-1 text-xs' : 'px-3.5 py-1.5 text-sm'"
        aria-live="polite"
      >
        <Loader2
          v-if="loading"
          class="mr-2 size-4 animate-[spin_960ms_linear_infinite] text-primary"
          aria-hidden="true"
        />
        <span class="font-bold text-foreground">{{ currentPage }}</span>
        <span class="mx-1.5 text-muted-foreground" aria-hidden="true">/</span>
        <span>{{ totalPages }}</span>
      </span>

      <Button
        type="button"
        variant="ghost"
        size="icon"
        class="rounded-full classic:h-11 classic:w-11 classic:rounded-md"
        :class="compact ? 'h-9 w-9' : 'h-10 w-10'"
        :aria-label="t('pagination.next')"
        :disabled="currentPage >= totalPages || loading"
        @click="handlePage(currentPage + 1)"
      >
        <ChevronRight class="size-4" :stroke-width="2" aria-hidden="true" />
      </Button>
    </nav>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ChevronLeft, ChevronRight, Loader2 } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'

const props = defineProps<{
  currentPage: number
  totalPages: number
  compact?: boolean
  loading?: boolean
  scrollTop?: boolean
}>()

const emit = defineEmits<{
  'changePage': [page: number]
}>()

const { t } = useI18n()

const handlePage = (page: number) => {
  if (props.loading || page < 1 || page > props.totalPages || page === props.currentPage) return
  emit('changePage', page)
  if (props.scrollTop !== false) {
    const prefersReducedMotion =
      typeof window.matchMedia === 'function' &&
      window.matchMedia('(prefers-reduced-motion: reduce)').matches
    window.scrollTo({ top: 0, behavior: prefersReducedMotion ? 'auto' : 'smooth' })
  }
}
</script>
