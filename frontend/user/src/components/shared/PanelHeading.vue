<template>
  <div class="mb-6 flex flex-wrap items-start justify-between gap-3">
    <div class="flex min-w-0 flex-1 items-start gap-3">
      <span
        v-if="icon"
        class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-primary-soft text-primary classic:rounded-md classic:text-leaf"
        aria-hidden="true"
      >
        <component :is="icon" class="h-5 w-5" :stroke-width="1.75" />
      </span>
      <div class="min-w-0">
        <p v-if="eyebrow" class="text-xs font-semibold text-primary classic:text-leaf">{{ eyebrow }}</p>
        <h2 class="text-xl font-bold leading-[1.3] text-foreground text-balance [overflow-wrap:anywhere]">{{ title }}</h2>
        <p v-if="description" class="mt-1 text-sm text-ink-secondary text-pretty">{{ description }}</p>
      </div>
    </div>
    <div v-if="$slots.actions" class="flex shrink-0 flex-wrap items-center gap-2 sm:ms-auto">
      <slot name="actions" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { type Component } from 'vue'

defineProps<{ eyebrow?: string; title: string; description?: string; icon?: Component }>()
</script>
