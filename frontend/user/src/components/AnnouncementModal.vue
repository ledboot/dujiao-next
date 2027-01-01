<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import DOMPurify from 'dompurify'
import { CheckCircle2, Info, Megaphone, TriangleAlert, X } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { useLocalized } from '../composables/useProduct'
import { processHtmlForDisplay } from '../utils/content'
import { useAnnouncement, type HomeAnnouncement } from '../composables/useAnnouncement'

const props = defineProps<{
  announcement: HomeAnnouncement
  visible: boolean
}>()

const emit = defineEmits<{
  'update:visible': [value: boolean]
}>()

const { t } = useI18n()
const { getLocalizedText } = useLocalized()
const { dismissForever, dismissToday, closeForSession } = useAnnouncement()

const title = computed(() => getLocalizedText(props.announcement.title))

const sanitizedContent = computed(() => {
  const raw = getLocalizedText(props.announcement.content)
  const withImages = processHtmlForDisplay(String(raw || ''))
  return DOMPurify.sanitize(withImages, {
    ALLOWED_TAGS: ['p', 'br', 'strong', 'em', 'u', 's', 'code', 'pre', 'blockquote', 'ul', 'ol', 'li', 'a', 'h1', 'h2', 'h3', 'h4', 'h5', 'h6', 'span', 'div', 'img', 'hr', 'table', 'thead', 'tbody', 'tr', 'td', 'th', 'colgroup', 'col'],
    ALLOWED_ATTR: ['href', 'target', 'rel', 'src', 'alt', 'title', 'style', 'colspan', 'rowspan', 'width'],
    ALLOW_DATA_ATTR: false,
    ALLOWED_URI_REGEXP: /^(?:https?:|mailto:|tel:|#|\/(?!\/))/i,
  })
})

const typeStyle = computed(() => {
  switch (props.announcement.type) {
    case 'warning':
      return {
        iconWrap: 'bg-warning-soft text-warning ring-warning/20 classic:ring-0',
        icon: TriangleAlert,
      }
    case 'info':
      return {
        iconWrap: 'bg-info-soft text-info ring-info/20 classic:ring-0',
        icon: Info,
      }
    case 'success':
      return {
        iconWrap: 'bg-success-soft text-success ring-success/20 classic:ring-0',
        icon: CheckCircle2,
      }
    default:
      return {
        iconWrap: 'bg-primary-soft text-primary ring-primary/20 classic:text-leaf classic:ring-0',
        icon: Megaphone,
      }
  }
})

const close = () => emit('update:visible', false)

const handleClose = () => {
  closeForSession(props.announcement.version)
  close()
}

const handleDismissToday = () => {
  dismissToday(props.announcement.version)
  close()
}

const handleDismissForever = () => {
  dismissForever(props.announcement.version)
  close()
}

const dialogRef = ref<HTMLElement | null>(null)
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
    handleClose()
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

watch(
  () => props.visible,
  async (isVisible) => {
    if (isVisible) {
      previousActiveElement = document.activeElement as HTMLElement | null
      document.addEventListener('keydown', onKeydown)
      document.body.style.overflow = 'hidden'
      await nextTick()
      const focusables = getFocusableElements()
      focusables[0]?.focus()
    } else {
      document.removeEventListener('keydown', onKeydown)
      document.body.style.overflow = ''
      await nextTick()
      previousActiveElement?.focus()
      previousActiveElement = null
    }
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  document.removeEventListener('keydown', onKeydown)
  document.body.style.overflow = ''
})
</script>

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
        class="fixed inset-0 z-[120] flex items-center justify-center p-4 sm:p-6"
        @click.self="handleClose"
      >
        <div
          class="pointer-events-none fixed inset-0 bg-black/55 backdrop-blur-md classic:bg-[var(--ui-scrim)] classic:backdrop-blur-none"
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
            role="dialog"
            aria-modal="true"
            aria-labelledby="announcement-modal-title"
            class="relative z-10 flex max-h-[86vh] w-full max-w-lg flex-col overflow-hidden rounded-3xl border bg-card text-card-foreground shadow-[var(--ui-shadow-card)] classic:max-h-[min(86dvh,760px)] classic:max-w-[min(560px,calc(100%-32px))] classic:rounded-xl classic:border-border classic:shadow-[var(--ui-shadow-3)]"
          >
            <!-- Header -->
            <div class="flex shrink-0 items-center gap-4 px-6 pb-5 pt-6 classic:items-start classic:gap-3.5 classic:border-b classic:border-border classic:px-5 classic:py-4 classic:sm:px-6 classic:sm:py-5">
              <div
                class="flex size-12 shrink-0 items-center justify-center rounded-2xl ring-1 ring-inset classic:size-11 classic:rounded-lg classic:ring-0"
                :class="typeStyle.iconWrap"
                aria-hidden="true"
              >
                <component :is="typeStyle.icon" class="size-6 classic:size-5" :stroke-width="2" />
              </div>
              <h3
                id="announcement-modal-title"
                class="line-clamp-2 min-w-0 flex-1 text-lg font-semibold leading-snug text-foreground classic:line-clamp-none classic:self-center classic:text-xl classic:font-bold classic:break-words"
              >
                {{ title }}
              </h3>
              <Button
                type="button"
                variant="ghost"
                size="icon"
                class="shrink-0 text-ink-secondary hover:text-foreground"
                :aria-label="t('announcement.close')"
                @click="handleClose"
              >
                <X class="size-5" :stroke-width="1.75" aria-hidden="true" />
              </Button>
            </div>

            <!-- Body -->
            <div class="min-h-0 flex-1 overflow-y-auto overscroll-contain px-6 pb-2 classic:px-5 classic:py-4 classic:sm:px-6 classic:sm:py-5">
              <div
                class="theme-prose prose prose-sm max-w-none dark:prose-invert classic:prose-base classic:leading-[1.75]"
                v-html="sanitizedContent"
              />
            </div>

            <!-- Footer -->
            <div class="flex shrink-0 flex-col gap-3 border-t px-6 pb-5 pt-4 sm:flex-row sm:items-center sm:justify-between classic:border-border classic:px-5 classic:py-4 classic:sm:px-6 theme-safe-bottom">
              <div class="flex flex-wrap items-center justify-center gap-4 sm:justify-start">
                <button
                  type="button"
                  class="inline-flex min-h-11 items-center text-xs font-medium text-muted-foreground underline underline-offset-[3px] transition-colors duration-[var(--ui-duration-fast)] hover:text-foreground"
                  @click="handleDismissToday"
                >
                  {{ t('announcement.dismissToday') }}
                </button>
                <button
                  type="button"
                  class="inline-flex min-h-11 items-center text-xs font-medium text-muted-foreground underline underline-offset-[3px] transition-colors duration-[var(--ui-duration-fast)] hover:text-foreground"
                  @click="handleDismissForever"
                >
                  {{ t('announcement.dismissForever') }}
                </button>
              </div>
              <Button
                type="button"
                class="w-full rounded-xl sm:w-auto classic:rounded-md"
                @click="handleClose"
              >
                {{ t('announcement.close') }}
              </Button>
            </div>
          </div>
        </Transition>
      </div>
    </Transition>
  </Teleport>
</template>
