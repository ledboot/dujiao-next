<template>
  <Card
    :class="
      isClassicUi
        ? 'relative overflow-visible border-border classic:rounded-[14px] classic:border-[var(--yy-edge)] classic:bg-[var(--yy-panel)] classic:shadow-none'
        : 'relative overflow-hidden border-border classic:shadow-[var(--ui-shadow-1)]'
    "
  >
    <!-- Classic ticket stat card -->
    <div v-if="isClassicUi" class="p-[14px] md:p-4">
      <div class="flex items-center justify-between gap-2.5">
        <p class="min-w-0 text-[12px] font-medium leading-[18px] text-muted-foreground [overflow-wrap:anywhere]">
          {{ label }}
        </p>
        <span
          v-if="icon"
          aria-hidden="true"
          class="flex h-7 w-7 shrink-0 items-center justify-center rounded-[8px]"
          :class="toneClass"
        >
          <component :is="icon" class="h-4 w-4" :stroke-width="1.75" />
        </span>
      </div>
      <div
        class="stat-ticket-cut relative -mx-[14px] my-[10px] border-t border-dashed border-[var(--yy-rule)] md:-mx-4"
        aria-hidden="true"
      />
      <div class="min-w-0">
        <div
          class="text-[20px] font-bold leading-[1.25] text-foreground tabular-nums md:text-[24px]"
          :class="mono ? 'font-mono whitespace-nowrap overflow-x-auto' : '[overflow-wrap:anywhere]'"
        >
          <slot name="value">{{ value }}</slot>
        </div>
        <p v-if="hint" class="mt-[5px] text-xs leading-[18px] text-muted-foreground [overflow-wrap:anywhere]">
          {{ hint }}
        </p>
      </div>
    </div>

    <!-- Vault stat card (preserved untouched) -->
    <div v-else class="flex items-start justify-between gap-3 p-4 sm:p-5">
      <div class="min-w-0 flex-1">
        <p class="text-xs font-medium text-muted-foreground">{{ label }}</p>
        <div
          class="mt-2 text-xl font-bold leading-tight text-foreground tabular-nums sm:text-2xl"
          :class="mono ? 'font-mono whitespace-nowrap overflow-x-auto' : '[overflow-wrap:anywhere]'"
        >
          <slot name="value">{{ value }}</slot>
        </div>
        <p v-if="hint" class="mt-1 text-xs text-muted-foreground [overflow-wrap:anywhere]">{{ hint }}</p>
      </div>
      <span
        v-if="icon"
        aria-hidden="true"
        class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl classic:rounded-md"
        :class="toneClass"
      >
        <component :is="icon" class="h-[18px] w-[18px]" :stroke-width="1.75" />
      </span>
    </div>
  </Card>
</template>

<script setup lang="ts">
import { computed, type Component } from 'vue'
import { useRoute } from 'vue-router'
import { getActiveTemplate } from '@/templates/registry'
import { Card } from '@/components/ui/card'

const route = useRoute()
const isClassicUi = computed(() => getActiveTemplate() === 'classic' || route.meta.resellerConsole === true)

const props = withDefaults(
  defineProps<{
    label: string
    value?: string | number
    hint?: string
    icon?: Component
    tone?: 'accent' | 'success' | 'warning' | 'info' | 'neutral'
    mono?: boolean
  }>(),
  { tone: 'accent', mono: false },
)

const toneClass = computed(
  () =>
    ({
      success: 'bg-success-soft text-success',
      warning: 'bg-warning-soft text-warning',
      info: 'bg-info-soft text-info',
      neutral: 'bg-secondary text-ink-secondary',
      accent: 'bg-primary-soft text-primary classic:bg-[var(--yy-mint)] classic:text-[var(--yy-leaf)]',
    })[props.tone],
)
</script>

<style scoped>
.stat-ticket-cut::before,
.stat-ticket-cut::after {
  content: "";
  position: absolute;
  top: -6px;
  width: 6px;
  height: 12px;
  border: 1px solid var(--yy-edge);
  background: var(--yy-paper);
  pointer-events: none;
}

.stat-ticket-cut::before {
  left: -1px;
  border-left: 0;
  border-radius: 0 6px 6px 0;
}

.stat-ticket-cut::after {
  right: -1px;
  border-right: 0;
  border-radius: 6px 0 0 6px;
}
</style>
