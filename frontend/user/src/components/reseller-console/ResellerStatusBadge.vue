<template>
  <Badge variant="outline" :class="cn('gap-1.5 font-semibold', toneClass)">
    <span v-if="dot" class="h-1.5 w-1.5 rounded-full" :class="dotClass" aria-hidden="true"></span>
    <slot>{{ label }}</slot>
  </Badge>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Badge } from '@/components/ui/badge'
import { cn } from '@/lib/utils'

export type ResellerBadgeTone = 'success' | 'warning' | 'info' | 'accent' | 'neutral'

const props = withDefaults(
  defineProps<{ label?: string; tone?: ResellerBadgeTone; dot?: boolean }>(),
  { tone: 'neutral', dot: false },
)

const toneClass = computed(
  () =>
    ({
      success: 'border-transparent bg-success-soft text-success',
      warning: 'border-transparent bg-warning-soft text-warning',
      info: 'border-transparent bg-info-soft text-info',
      accent: 'border-transparent bg-primary-soft text-leaf',
      neutral: 'border-border bg-secondary text-ink-secondary',
    })[props.tone],
)

const dotClass = computed(
  () =>
    ({
      success: 'bg-success',
      warning: 'bg-warning',
      info: 'bg-info',
      accent: 'bg-leaf',
      neutral: 'bg-muted-foreground',
    })[props.tone],
)
</script>
