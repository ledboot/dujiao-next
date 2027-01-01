<template>
  <div class="flex flex-col items-start gap-4 sm:flex-row sm:items-center">
    <div class="relative shrink-0 self-center sm:self-auto" :style="{ width: `${size}px`, height: `${size}px` }">
      <div class="absolute inset-0 rounded-full" :style="ringStyle" aria-hidden="true"></div>
      <svg
        v-if="dividerAngles.length > 0"
        :width="size"
        :height="size"
        :viewBox="`0 0 ${size} ${size}`"
        class="pointer-events-none absolute inset-0"
        aria-hidden="true"
      >
        <line
          v-for="(line, idx) in dividerLines"
          :key="idx"
          :x1="line.x1"
          :y1="line.y1"
          :x2="line.x2"
          :y2="line.y2"
          stroke="var(--ui-bg-elevated)"
          stroke-width="2"
        />
      </svg>
      <div class="absolute inset-0 flex flex-col items-center justify-center px-3 text-center">
        <span class="font-mono text-base font-bold tabular-nums text-foreground">{{ centerValue }}</span>
        <span v-if="centerLabel" class="mt-0.5 text-xs font-medium leading-tight text-muted-foreground">{{ centerLabel }}</span>
      </div>
    </div>
    <ul v-if="showLegend" class="min-w-0 w-full flex-1 space-y-2">
      <li v-for="(seg, i) in normalizedSegments" :key="i" class="flex items-start justify-between gap-3 text-xs">
        <span class="flex min-w-0 items-start gap-2">
          <span class="mt-1 h-2.5 w-2.5 shrink-0 rounded-xs" :style="{ background: seg.color }" aria-hidden="true"></span>
          <span class="min-w-0 text-ink-secondary [overflow-wrap:anywhere]">{{ seg.label }}</span>
        </span>
        <span class="shrink-0 text-end font-mono font-semibold tabular-nums whitespace-nowrap text-foreground">{{ seg.percentText }}</span>
      </li>
    </ul>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    segments: Array<{ value: number; color: string; label?: string }>
    size?: number
    thickness?: number
    centerValue?: string | number
    centerLabel?: string
    showLegend?: boolean
  }>(),
  { size: 120, thickness: 16, showLegend: true },
)

const total = computed(() => props.segments.reduce((sum, s) => sum + (s.value > 0 ? s.value : 0), 0))

const normalizedSegments = computed(() =>
  props.segments.map((s) => {
    const pct = total.value > 0 ? (Math.max(s.value, 0) / total.value) * 100 : 0
    return { ...s, pct, percentText: `${pct.toFixed(0)}%` }
  }),
)

const dividerAngles = computed(() => {
  const nonZero = normalizedSegments.value.filter((s) => s.pct > 0)
  if (nonZero.length <= 1) return []
  const angles: number[] = [0]
  let acc = 0
  for (let i = 0; i < nonZero.length - 1; i++) {
    acc += nonZero[i]!.pct
    angles.push((acc / 100) * 360)
  }
  return angles
})

const dividerLines = computed(() => {
  const cx = props.size / 2
  const cy = props.size / 2
  const rInner = Math.max(0, cx - props.thickness - 1)
  const rOuter = cx + 1
  return dividerAngles.value.map((deg) => {
    const rad = ((deg - 90) * Math.PI) / 180
    const cos = Math.cos(rad)
    const sin = Math.sin(rad)
    return {
      x1: cx + rInner * cos,
      y1: cy + rInner * sin,
      x2: cx + rOuter * cos,
      y2: cy + rOuter * sin,
    }
  })
})

const gradient = computed(() => {
  if (total.value <= 0) return 'conic-gradient(var(--ui-bg-muted) 0% 100%)'
  let acc = 0
  const stops: string[] = []
  for (const seg of normalizedSegments.value) {
    const start = acc
    acc += seg.pct
    stops.push(`${seg.color} ${start}% ${acc}%`)
  }
  return `conic-gradient(${stops.join(', ')})`
})

// 用 mask 打透明镂空，使中心透出所在容器背景（明暗主题、任意卡片色均适配）
const ringStyle = computed(() => {
  const mask = `radial-gradient(farthest-side, transparent calc(100% - ${props.thickness}px), #000 calc(100% - ${props.thickness}px))`
  return {
    background: gradient.value,
    maskImage: mask,
    WebkitMaskImage: mask,
  }
})
</script>
