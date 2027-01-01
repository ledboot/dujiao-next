<template>
  <div class="legal-page bg-background text-foreground pt-[76px] md:pt-[96px] pb-12 md:pb-16">
    <div class="mx-auto w-full max-w-[888px] px-4 md:px-6">
      <!-- Loading State -->
      <Card
        v-if="loading"
        role="status"
        aria-live="polite"
        aria-busy="true"
        class="p-5 sm:p-8 md:p-10 space-y-5"
      >
        <span class="sr-only">{{ t('common.loading') }}</span>
        <div aria-hidden="true" class="border-b border-border pb-5">
          <div class="h-8 w-48 theme-skeleton" />
        </div>
        <div aria-hidden="true" class="space-y-3">
          <div class="h-4 w-full theme-skeleton" />
          <div class="h-4 w-full theme-skeleton" />
          <div class="h-4 w-5/6 theme-skeleton" />
          <div class="h-4 w-2/3 theme-skeleton" />
        </div>
      </Card>

      <!-- Legal Content -->
      <Card v-else class="p-5 sm:p-8 md:p-10">
        <h1 class="mb-6 border-b border-border pb-5 text-2xl font-bold leading-[1.3] tracking-[-0.015em] text-foreground text-balance [overflow-wrap:anywhere] md:text-[2rem]">
          {{ title }}
        </h1>

        <div
          v-if="content"
          class="legal-prose prose max-w-none dark:prose-invert theme-prose text-base leading-[1.75]"
          v-html="content"
        />

        <EmptyState
          v-else
          variant="soft"
          size="md"
          :title="t('common.noContent')"
        >
          <template #icon>
            <FileText class="size-8 text-muted-foreground" :stroke-width="1.75" aria-hidden="true" />
          </template>
        </EmptyState>
      </Card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { FileText } from 'lucide-vue-next'
import { Card } from '@/components/ui/card'
import EmptyState from '../components/EmptyState.vue'
import { useLegal } from '../composables/useLegal'

const { t } = useI18n()

const props = defineProps<{
  type: 'terms' | 'privacy'
}>()

const { loading, title, content } = useLegal(() => props.type)
</script>

<style scoped>
.legal-prose {
  font-size: 1rem;
  line-height: 1.75;
}

.legal-prose :deep(p) {
  margin-top: 0;
  margin-bottom: 1rem;
  text-wrap: pretty;
}

.legal-prose :deep(h2),
.legal-prose :deep(h3),
.legal-prose :deep(h4) {
  margin-top: 2rem;
  margin-bottom: 0.75rem;
}

.legal-prose :deep(pre) {
  overflow-x: auto;
  max-width: 100%;
  border-radius: var(--ui-radius-md);
  border: 1px solid var(--ui-border);
  padding: 1rem;
}

.legal-prose :deep(img) {
  max-width: 100%;
  height: auto;
  border-radius: var(--ui-radius-md);
}
</style>
