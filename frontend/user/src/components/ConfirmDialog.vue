<template>
  <Teleport to="body">
    <Transition
      enter-active-class="transition-opacity duration-[var(--ui-duration-normal)] ease-out"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition-opacity duration-[var(--ui-duration-fast)] ease-[var(--ui-ease-exit)]"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div
        v-if="visible"
        class="fixed inset-0 z-[110] flex items-center justify-center p-4"
        @click.self="handleCancel"
      >
        <div
          class="pointer-events-none fixed inset-0 bg-black/45 backdrop-blur-xs classic:bg-[var(--ui-scrim)] classic:backdrop-blur-none"
          aria-hidden="true"
        />
        <Transition
          appear
          enter-active-class="transition-[opacity,transform] duration-[var(--ui-duration-panel)] ease-out"
          enter-from-class="opacity-0 scale-[0.98] translate-y-2"
          enter-to-class="opacity-100 scale-100 translate-y-0"
          leave-active-class="transition-[opacity,transform] duration-[var(--ui-duration-normal)] ease-[var(--ui-ease-exit)]"
          leave-from-class="opacity-100 scale-100 translate-y-0"
          leave-to-class="opacity-0 scale-[0.99] translate-y-1"
        >
          <div
            v-if="visible"
            ref="dialogRef"
            role="alertdialog"
            aria-modal="true"
            aria-labelledby="confirm-dialog-title"
            :aria-describedby="options.message ? 'confirm-dialog-message' : undefined"
            class="relative z-10 flex max-h-[min(86dvh,760px)] w-full max-w-[min(448px,calc(100%-32px))] flex-col overflow-hidden rounded-3xl border border-border/85 bg-card/98 p-6 text-card-foreground shadow-2xl backdrop-blur-xl classic:rounded-xl classic:border-border classic:bg-card classic:backdrop-blur-none classic:shadow-[var(--ui-shadow-3)]"
          >
            <h3 id="confirm-dialog-title" class="text-lg font-bold leading-snug text-foreground">
              {{ options.title }}
            </h3>
            <div v-if="options.message" class="mt-2 min-h-0 flex-1 overflow-y-auto overscroll-contain">
              <p id="confirm-dialog-message" class="text-sm leading-relaxed text-ink-secondary text-pretty">
                {{ options.message }}
              </p>
            </div>
            <div class="mt-6 flex flex-wrap items-center justify-end gap-3">
              <Button
                ref="cancelBtnRef"
                type="button"
                variant="outline"
                class="rounded-xl classic:rounded-md"
                @click="handleCancel"
              >
                {{ options.cancelText || t('common.cancel') }}
              </Button>
              <Button
                type="button"
                class="rounded-xl classic:rounded-md"
                :variant="options.variant === 'danger' ? 'destructive' : 'default'"
                @click="handleConfirm"
              >
                {{ options.confirmText || t('common.confirm') }}
              </Button>
            </div>
          </div>
        </Transition>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { ref, watch, nextTick, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import { useConfirmDialog } from '../composables/useConfirmDialog'
import { Button } from '@/components/ui/button'

const { t } = useI18n()
const { visible, options, handleConfirm, handleCancel } = useConfirmDialog()

const dialogRef = ref<HTMLElement | null>(null)
const cancelBtnRef = ref<{ $el?: HTMLElement } | null>(null)
let previousActiveElement: HTMLElement | null = null

const getFocusableElements = () => {
  if (!dialogRef.value) return []
  return Array.from(
    dialogRef.value.querySelectorAll<HTMLElement>(
      'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])',
    ),
  )
}

const onKeydown = (e: KeyboardEvent) => {
  if (e.key === 'Escape') {
    handleCancel()
    return
  }
  if (e.key !== 'Tab') return
  const focusables = getFocusableElements()
  if (focusables.length === 0) return
  const first = focusables[0]
  const last = focusables[focusables.length - 1]
  if (e.shiftKey && document.activeElement === first) {
    e.preventDefault()
    last?.focus()
  } else if (!e.shiftKey && document.activeElement === last) {
    e.preventDefault()
    first?.focus()
  }
}

watch(visible, async (isVisible) => {
  if (isVisible) {
    previousActiveElement = document.activeElement as HTMLElement | null
    document.addEventListener('keydown', onKeydown)
    document.body.style.overflow = 'hidden'
    await nextTick()
    if (options.value.variant === 'danger' && cancelBtnRef.value?.$el) {
      cancelBtnRef.value.$el.focus()
    } else {
      const focusables = getFocusableElements()
      focusables[0]?.focus()
    }
  } else {
    document.removeEventListener('keydown', onKeydown)
    document.body.style.overflow = ''
    await nextTick()
    previousActiveElement?.focus()
    previousActiveElement = null
  }
})

onBeforeUnmount(() => {
  document.removeEventListener('keydown', onKeydown)
  document.body.style.overflow = ''
})
</script>
