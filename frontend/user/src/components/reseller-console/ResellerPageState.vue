<template>
  <!-- Loading skeleton -->
  <div v-if="loading" class="space-y-4" role="status" aria-busy="true">
    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4" aria-hidden="true">
      <Card v-for="n in skeletonCards" :key="n" class="p-5">
        <div class="theme-skeleton h-3 w-1/2"></div>
        <div class="theme-skeleton mt-4 h-6 w-2/3"></div>
      </Card>
    </div>
    <Card class="p-5" aria-hidden="true">
      <div v-for="n in 4" :key="n" class="flex items-center gap-4 border-t border-border py-3 first:border-t-0">
        <div class="theme-skeleton h-3 flex-1"></div>
        <div class="theme-skeleton h-3 w-20"></div>
        <div class="theme-skeleton h-3 w-16"></div>
      </div>
    </Card>
    <span class="sr-only">{{ title }}</span>
  </div>

  <!-- Empty / message state -->
  <Card v-else class="border-dashed border-hairline-strong px-5 py-10 text-center shadow-none">
    <span class="mx-auto flex h-12 w-12 items-center justify-center rounded-lg border border-border bg-secondary text-muted-foreground" aria-hidden="true">
      <component :is="icon || PackageOpen" class="h-6 w-6" :stroke-width="1.75" />
    </span>
    <h2 class="mt-4 text-lg font-bold text-foreground text-balance">{{ title }}</h2>
    <p v-if="description" class="mx-auto mt-2 max-w-xl text-sm text-ink-secondary text-pretty">{{ description }}</p>
    <div v-if="$slots.default" class="mt-5">
      <slot />
    </div>
  </Card>
</template>

<script setup lang="ts">
import { type Component } from 'vue'
import { PackageOpen } from 'lucide-vue-next'
import { Card } from '@/components/ui/card'

withDefaults(
  defineProps<{ title: string; description?: string; loading?: boolean; icon?: Component; skeletonCards?: number }>(),
  { loading: false, skeletonCards: 4 },
)
</script>
