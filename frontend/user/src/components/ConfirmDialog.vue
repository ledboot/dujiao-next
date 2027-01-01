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
        class="fixed inset-0 z-[110] flex items-center justify-center p-4 classic:p-3"
        :class="{ 'classic-ui': isClassicUi }"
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
            class="yunyou-modal relative z-10 flex max-h-[min(86dvh,760px)] w-full max-w-[min(448px,calc(100%-32px))] flex-col overflow-hidden rounded-3xl border border-border/85 bg-card/98 p-6 text-card-foreground shadow-2xl backdrop-blur-xl classic:max-h-[min(86dvh,680px)] classic:w-full classic:max-w-[min(440px,100%)] classic:gap-0 classic:rounded-[16px] classic:border-[var(--yy-edge)] classic:bg-[var(--yy-paper)] classic:p-0 classic:text-[var(--yy-ink)] classic:backdrop-blur-none classic:shadow-[var(--yy-modal-shadow)]"
            :style="isClassicUi ? { '--yy-dialog-w': '440px' } : undefined"
          >
            <span class="yunyou-tape hidden classic:block" aria-hidden="true" />

            <div class="contents classic:flex classic:items-center classic:justify-between classic:gap-3 yunyou-header-band classic:px-4 classic:py-3.5 classic:md:px-[23px] classic:md:py-[19px]">
              <h3
                id="confirm-dialog-title"
                class="text-lg font-bold leading-snug text-foreground classic:min-w-0 classic:flex-1 classic:text-[18px] classic:font-[750] classic:leading-[26px] classic:md:text-[20px] classic:md:leading-[29px]"
              >
                <span class="yunyou-kicker" data-heading>{{ options.title }}</span>
              </h3>
              <button
                v-if="isClassicUi"
                type="button"
                class="yunyou-close-btn"
                :aria-label="t('classic.close')"
                @click="handleCancel"
              >
                <X class="size-[18px]" :stroke-width="2" aria-hidden="true" />
              </button>
            </div>

            <div
              v-if="options.message"
              class="yunyou-modal-body mt-2 min-h-0 flex-1 overflow-y-auto overscroll-contain classic:mt-0 classic:p-4 classic:md:px-[23px] classic:md:py-5"
            >
              <p
                id="confirm-dialog-message"
                class="text-sm leading-relaxed text-ink-secondary text-pretty classic:text-[14px] classic:leading-[24px]"
              >
                {{ options.message }}
              </p>
            </div>

            <div class="yunyou-modal-foot mt-6 flex flex-wrap items-center justify-end gap-3 classic:mt-0 classic:gap-[10px] classic:border-t classic:border-dashed classic:border-[var(--yy-rule)] classic:px-4 classic:pt-3.5 classic:pb-[calc(14px+var(--ui-safe-b,0px))] classic:md:px-[23px] classic:md:py-4">
              <Button
                ref="cancelBtnRef"
                type="button"
                variant="outline"
                data-yy-action="soft"
                class="rounded-xl classic:min-h-[46px] classic:rounded-[10px]"
                @click="handleCancel"
              >
                {{ options.cancelText || t('common.cancel') }}
              </Button>
              <Button
                type="button"
                class="rounded-xl classic:min-h-[46px] classic:rounded-[10px]"
                :class="options.variant === 'danger' ? 'classic:[&:not(:disabled):hover]:bg-danger-hover' : ''"
                :variant="options.variant === 'danger' ? 'destructive' : 'default'"
                :data-yy-action="options.variant === 'danger' ? undefined : 'gold'"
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
import { computed, ref, watch, nextTick, onBeforeUnmount } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { getActiveTemplate } from '@/templates/registry'
import { X } from 'lucide-vue-next'
import { useConfirmDialog } from '../composables/useConfirmDialog'
import { Button } from '@/components/ui/button'

const { t } = useI18n()
const route = useRoute()
const { visible, options, handleConfirm, handleCancel } = useConfirmDialog()

const isClassicUi = computed(() => getActiveTemplate() === 'classic' || route.meta.resellerConsole === true)

const dialogRef = ref<HTMLElement | null>(null)
const cancelBtnRef = ref<{ $el?: HTMLElement } | null>(null)
let previousActiveElement: HTMLElement | null = null

const isVisibleFocusable = (el: HTMLElement): boolean => {
  if (el.hasAttribute('disabled') || el.getAttribute('aria-hidden') === 'true') return false
  if (el.closest('[inert], [aria-hidden="true"]')) return false
  if (typeof window === 'undefined') return true
  const style = window.getComputedStyle(el)
  if (style.display === 'none' || style.visibility === 'hidden' || style.visibility === 'collapse') {
    return false
  }
  return el.getClientRects().length > 0
}

const getFocusableElements = () => {
  if (!dialogRef.value) return []
  return Array.from(
    dialogRef.value.querySelectorAll<HTMLElement>(
      'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])',
    ),
  ).filter(isVisibleFocusable)
}

const onKeydown = (e: KeyboardEvent) => {
  if (e.key === 'Escape') {
    handleCancel()
    return
  }
  if (e.key !== 'Tab') return
  const focusables = getFocusableElements()
  if (focusables.length === 0) {
    e.preventDefault()
    return
  }
  const first = focusables[0]
  const last = focusables[focusables.length - 1]
  const active = document.activeElement as HTMLElement | null
  const activeIndex = active ? focusables.indexOf(active) : -1
  if (e.shiftKey) {
    if (activeIndex <= 0) {
      e.preventDefault()
      last?.focus()
    }
  } else if (activeIndex === -1 || activeIndex >= focusables.length - 1) {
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
    if (previousActiveElement?.isConnected) previousActiveElement.focus()
    previousActiveElement = null
  }
})

onBeforeUnmount(() => {
  document.removeEventListener('keydown', onKeydown)
  document.body.style.overflow = ''
  if (previousActiveElement?.isConnected) previousActiveElement.focus()
  previousActiveElement = null
})
</script>
