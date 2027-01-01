<template>
  <div
    class="text-center rounded-2xl border border-border classic:rounded-lg"
    :class="[
      variant === 'soft'
        ? 'bg-card/70 shadow-none classic:bg-secondary/60'
        : 'bg-card shadow-sm classic:shadow-[var(--ui-shadow-1)]',
      sizeClass,
    ]"
  >
    <div class="flex justify-center" :class="iconWrapperClass">
      <div class="flex items-center justify-center rounded-2xl bg-secondary p-3.5 border border-border classic:rounded-lg">
        <slot name="icon">
          <component :is="resolvedIcon" :class="iconClass" :stroke-width="1.75" aria-hidden="true" />
        </slot>
      </div>
    </div>

    <p v-if="title" class="font-semibold text-foreground text-balance" :class="titleClass">{{ title }}</p>
    <p v-if="description" class="mt-2 mx-auto text-ink-secondary text-pretty" :class="descriptionClass">
      {{ description }}
    </p>

    <div v-if="hasAction" class="mt-6 flex flex-wrap justify-center gap-3">
      <slot name="action">
        <Button v-if="actionTo" as-child>
          <router-link :to="actionTo">{{ actionLabel }}</router-link>
        </Button>
        <Button
          v-else-if="actionLabel"
          type="button"
          :disabled="actionDisabled"
          @click="$emit('action')"
        >
          {{ actionLabel }}
        </Button>
      </slot>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, useSlots } from 'vue'
import type { RouteLocationRaw } from 'vue-router'
import { AlertCircle, ClipboardList, Package, PackageOpen, Search, ShoppingCart } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'

type IconName = 'package' | 'cart' | 'order' | 'search' | 'inbox' | 'alert'
type Variant = 'default' | 'soft'
type Size = 'sm' | 'md' | 'lg'

const props = withDefaults(
  defineProps<{
    icon?: IconName
    title?: string
    description?: string
    actionLabel?: string
    actionTo?: RouteLocationRaw
    actionDisabled?: boolean
    variant?: Variant
    size?: Size
  }>(),
  {
    icon: 'inbox',
    variant: 'default',
    size: 'md',
  },
)

defineEmits<{ action: [] }>()

const slots = useSlots()

const hasAction = computed(
  () => !!slots.action || !!props.actionTo || !!props.actionLabel,
)

const sizeClass = computed(() => {
  switch (props.size) {
    case 'sm':
      return 'px-5 py-7 classic:px-5 classic:py-6'
    case 'lg':
      return 'px-6 py-12 classic:px-6 classic:py-10'
    default:
      return 'px-6 py-10 classic:px-6 classic:py-10'
  }
})

const iconWrapperClass = computed(() => (props.size === 'sm' ? 'mb-3' : 'mb-4'))

const iconClass = computed(() => {
  const base = 'text-muted-foreground'
  if (props.size === 'sm') return `size-7 ${base}`
  if (props.size === 'lg') return `size-9 classic:size-8 ${base}`
  return `size-8 ${base}`
})

const titleClass = computed(() =>
  props.size === 'sm' ? 'text-base' : 'text-lg',
)

const descriptionClass = computed(() =>
  props.size === 'sm' ? 'text-sm max-w-sm' : 'text-sm max-w-md',
)

const icons: Record<IconName, typeof PackageOpen> = {
  package: Package,
  cart: ShoppingCart,
  order: ClipboardList,
  search: Search,
  inbox: PackageOpen,
  alert: AlertCircle,
}

const resolvedIcon = computed(() => icons[props.icon] ?? PackageOpen)
</script>
