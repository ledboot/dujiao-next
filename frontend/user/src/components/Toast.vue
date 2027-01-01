<template>
  <Teleport to="body">
    <div
      class="fixed z-[140] pointer-events-none flex flex-col items-center gap-2 bottom-6 left-1/2 -translate-x-1/2 md:bottom-auto md:top-6 classic:bottom-auto classic:top-[68px] classic:md:top-6 classic:w-[min(400px,calc(100%-32px))]"
    >
      <TransitionGroup
        enter-active-class="transition-[opacity,transform] duration-[var(--ui-duration-normal)] ease-out"
        enter-from-class="opacity-0 -translate-y-1.5"
        enter-to-class="opacity-100 translate-y-0"
        leave-active-class="pointer-events-none transition-[opacity,transform] duration-[var(--ui-duration-fast)] ease-[var(--ui-ease-exit)]"
        leave-from-class="opacity-100 translate-y-0"
        leave-to-class="opacity-0 -translate-y-1"
      >
        <div
          v-for="item in toasts"
          :key="item.id"
          :role="item.type === 'error' ? 'alert' : 'status'"
          :aria-live="item.type === 'error' ? 'assertive' : 'polite'"
          class="pointer-events-auto flex w-full max-w-[400px] items-center gap-2.5 rounded-2xl border bg-card/95 px-4 py-3 text-sm font-medium shadow-xl backdrop-blur-xl classic:rounded-lg classic:bg-popover classic:text-popover-foreground classic:backdrop-blur-none classic:shadow-[var(--ui-shadow-2)]"
          :class="typeClass(item.type)"
        >
          <span
            class="flex size-6 shrink-0 items-center justify-center rounded-full"
            :class="iconWrapClass(item.type)"
            aria-hidden="true"
          >
            <Check v-if="item.type === 'success'" class="size-3.5" :stroke-width="2.25" />
            <AlertCircle v-else-if="item.type === 'error'" class="size-3.5" :stroke-width="2" />
            <Info v-else class="size-3.5" :stroke-width="2" />
          </span>
          <span class="min-w-0 flex-1 break-words text-foreground">{{ item.message }}</span>
          <button
            v-if="item.action"
            type="button"
            class="shrink-0 rounded-md px-2 py-1 text-xs font-semibold text-primary underline underline-offset-[3px] transition-colors duration-[var(--ui-duration-fast)] hover:text-foreground classic:text-leaf classic:hover:text-foreground whitespace-normal text-start"
            @click="handleAction(item)"
          >
            {{ item.action.label }}
          </button>
        </div>
      </TransitionGroup>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { AlertCircle, Check, Info } from 'lucide-vue-next'
import { useToast, type ToastItem } from '../composables/useToast'

const { toasts, removeToast } = useToast()

const typeClass = (type: string) => {
  switch (type) {
    case 'success':
      return 'border-success/30 classic:border-success/40'
    case 'error':
      return 'border-destructive/30 classic:border-danger/40'
    default:
      return 'border-border/85 classic:border-border'
  }
}

const iconWrapClass = (type: string) => {
  switch (type) {
    case 'success':
      return 'bg-success-soft text-success'
    case 'error':
      return 'bg-danger-soft text-danger'
    default:
      return 'bg-info-soft text-info'
  }
}

const handleAction = (item: ToastItem) => {
  item.action?.onClick()
  removeToast(item.id)
}
</script>
