<template>
  <div class="space-y-2.5">
    <div class="flex h-2.5 w-full overflow-hidden rounded-full bg-muted" aria-hidden="true">
      <div
        v-for="(seg, i) in visibleSegments"
        :key="i"
        class="h-full border-e-2 border-card transition-[width] duration-300 ease-out last:border-e-0"
        :style="{ width: `${seg.pct}%`, background: seg.color }"
      ></div>
    </div>
    <ul v-if="showLegend" class="flex flex-wrap gap-x-4 gap-y-1.5 text-xs">
      <li v-for="(seg, i) in normalizedSegments" :key="i" class="flex min-w-0 items-center gap-1.5">
        <span class="h-2.5 w-2.5 shrink-0 rounded-xs" :style="{ background: seg.color }" aria-hidden="true"></span>
        <span class="text-ink-secondary [overflow-wrap:anywhere]">{{ seg.label }}</span>
        <span class="font-mono font-semibold tabular-nums whitespace-nowrap text-foreground">{{ seg.display ?? seg.value }}</span>
      </li>
    </ul>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    segments: Array<{ value: number; color: string; label?: string; display?: string }>
    showLegend?: boolean
  }>(),
  { showLegend: true },
)

const total = computed(() => props.segments.reduce((sum, s) => sum + (s.value > 0 ? s.value : 0), 0))

const normalizedSegments = computed(() =>
  props.segments.map((s) => ({
    ...s,
    pct: total.value > 0 ? (Math.max(s.value, 0) / total.value) * 100 : 0,
  })),
)

const visibleSegments = computed(() => normalizedSegments.value.filter((s) => s.pct > 0))
</script>
