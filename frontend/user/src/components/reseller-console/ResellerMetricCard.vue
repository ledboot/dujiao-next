<template>
  <Card class="relative overflow-hidden border-border shadow-[var(--ui-shadow-1)]">
    <div class="flex items-start justify-between gap-3 p-4 sm:p-5">
      <div class="min-w-0 flex-1">
        <p class="text-xs font-medium text-muted-foreground">{{ label }}</p>
        <p class="mt-2 overflow-x-auto font-mono text-xl font-bold leading-tight tabular-nums whitespace-nowrap text-foreground sm:text-2xl">{{ value }}</p>
        <p v-if="hint" class="mt-1 text-xs text-muted-foreground [overflow-wrap:anywhere]">{{ hint }}</p>
      </div>
      <span
        v-if="icon"
        aria-hidden="true"
        class="flex h-10 w-10 shrink-0 items-center justify-center rounded-md"
        :class="toneClass"
      >
        <component :is="icon" class="h-[18px] w-[18px]" :stroke-width="1.75" />
      </span>
    </div>
  </Card>
</template>

<script setup lang="ts">
import { computed, type Component } from 'vue'
import { Card } from '@/components/ui/card'

const props = withDefaults(
  defineProps<{
    label: string
    value: string | number
    hint?: string
    icon?: Component
    tone?: 'accent' | 'success' | 'warning' | 'info' | 'neutral'
  }>(),
  { tone: 'accent' },
)

const toneClass = computed(
  () =>
    ({
      success: 'bg-success-soft text-success',
      warning: 'bg-warning-soft text-warning',
      info: 'bg-info-soft text-info',
      neutral: 'bg-secondary text-ink-secondary',
      accent: 'bg-primary-soft text-leaf',
    })[props.tone],
)
</script>
