<template>
  <div
    class="mb-6 flex flex-wrap items-start justify-between gap-3 classic:mb-4 classic:border-b classic:border-dashed classic:border-[var(--yy-rule)] classic:pb-3 classic:md:mb-5 classic:md:pb-3.5"
  >
    <div class="flex min-w-0 flex-1 items-start gap-3 classic:min-w-[min(100%,220px)]">
      <span
        v-if="icon"
        class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-primary-soft text-primary classic:h-[34px] classic:w-[34px] classic:rounded-[9px] classic:bg-[var(--yy-mint)] classic:text-[var(--yy-leaf)]"
        aria-hidden="true"
      >
        <component :is="icon" class="h-5 w-5 classic:h-[18px] classic:w-[18px]" :stroke-width="1.75" />
      </span>
      <div class="min-w-0 classic:flex-1">
        <p v-if="eyebrow" class="text-xs font-semibold text-primary classic:mb-0.5 classic:text-[var(--yy-leaf)]">
          <span class="yunyou-kicker">{{ eyebrow }}</span>
        </p>
        <h2
          class="text-xl font-bold leading-[1.3] text-foreground text-balance [overflow-wrap:anywhere] classic:text-[18px] classic:leading-[25px] classic:md:text-[20px] classic:md:leading-[28px]"
        >
          <span v-if="!eyebrow" class="yunyou-kicker" data-heading>{{ title }}</span>
          <template v-else>{{ title }}</template>
        </h2>
        <p v-if="description" class="mt-1 text-sm text-ink-secondary text-pretty classic:mt-1 classic:text-[14px] classic:leading-[22px]">
          {{ description }}
        </p>
      </div>
    </div>
    <div v-if="$slots.actions" class="flex shrink-0 flex-wrap items-center gap-2 sm:ms-auto classic:max-w-full">
      <slot name="actions" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { type Component } from 'vue'

defineProps<{ eyebrow?: string; title: string; description?: string; icon?: Component }>()
</script>
