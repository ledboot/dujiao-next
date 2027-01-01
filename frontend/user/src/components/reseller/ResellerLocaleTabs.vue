<template>
  <div class="inline-flex flex-wrap rounded-md border border-border bg-secondary p-1">
    <button
      v-for="loc in locales"
      :key="loc"
      type="button"
      :aria-pressed="loc === modelValue"
      class="min-h-11 rounded-sm border px-3 py-1.5 text-sm font-semibold transition-[background-color,border-color,color] duration-[var(--ui-duration-fast)]"
      :class="
        loc === modelValue
          ? 'border-leaf bg-primary-soft text-leaf'
          : 'border-transparent text-ink-secondary hover:bg-card hover:text-foreground'
      "
      @click="emit('update:modelValue', loc)"
    >
      {{ labels?.[loc] ?? loc }}
    </button>
  </div>
</template>

<script setup lang="ts">
import { resellerLocales, type ResellerLocale } from '../../utils/resellerSiteConfig'

defineProps<{ modelValue: ResellerLocale; labels?: Record<string, string> }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: ResellerLocale): void }>()

const locales = resellerLocales
</script>
