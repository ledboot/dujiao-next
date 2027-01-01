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
        v-if="userAuthStore.inviteTicket"
        class="fixed inset-0 z-[110] flex items-center justify-center p-4"
        @keydown.esc="cancel"
      >
        <div
          class="pointer-events-none fixed inset-0 bg-black/40 backdrop-blur-sm classic:bg-[var(--ui-scrim)] classic:backdrop-blur-none"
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
          <form
            v-if="userAuthStore.inviteTicket"
            ref="formRef"
            role="dialog"
            aria-modal="true"
            aria-labelledby="invite-code-dialog-title"
            aria-describedby="invite-code-dialog-message"
            class="relative z-10 grid max-h-[min(86dvh,760px)] w-full max-w-[min(448px,calc(100%-32px))] gap-4 overflow-y-auto overscroll-contain rounded-2xl border border-border bg-card p-6 text-card-foreground shadow-2xl classic:rounded-xl classic:shadow-[var(--ui-shadow-3)]"
            @submit.prevent="submit"
          >
            <div>
              <h3 id="invite-code-dialog-title" class="text-lg font-bold leading-snug text-foreground">
                {{ t('auth.invite.dialogTitle') }}
              </h3>
              <p id="invite-code-dialog-message" class="mt-2 text-sm leading-relaxed text-ink-secondary text-pretty">
                {{ t('auth.invite.dialogMessage') }}
              </p>
            </div>
            <FormField :label="t('auth.invite.codeLabel')" :error="error" required>
              <template #default="{ id, hasError, describedBy }">
                <Input
                  :id="id"
                  v-model="code"
                  autocomplete="off"
                  class="h-11"
                  :aria-invalid="hasError || undefined"
                  :aria-describedby="describedBy"
                  :placeholder="t('auth.invite.codePlaceholder')"
                />
              </template>
            </FormField>
            <div class="mt-1 flex flex-wrap items-center justify-end gap-3">
              <Button type="button" variant="outline" @click="cancel">
                {{ t('common.cancel') }}
              </Button>
              <Button type="submit" :disabled="userAuthStore.loading || !code.trim()">
                {{ userAuthStore.loading ? t('auth.invite.submitting') : t('auth.invite.submit') }}
              </Button>
            </div>
          </form>
        </Transition>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { nextTick, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useUserAuthStore } from '../stores/userAuth'
import FormField from './FormField.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'

/**
 * 邀请制注册：第三方登录返回 invite_required 后，凭 store 中的 inviteTicket 补填邀请码。
 * 有票据即显示；成功后把登录结果（可能需要 2FA）交给调用方继续。
 */
const emit = defineEmits<{
  success: [result: { requiresTotp: boolean }]
  cancel: []
}>()

const { t } = useI18n()
const userAuthStore = useUserAuthStore()
const code = ref('')
const error = ref('')
const formRef = ref<HTMLFormElement | null>(null)
let previousActiveElement: HTMLElement | null = null

const getFocusableElements = () => {
  if (!formRef.value) return []
  return Array.from(
    formRef.value.querySelectorAll<HTMLElement>(
      'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])',
    ),
  )
}

const onKeydown = (e: KeyboardEvent) => {
  if (e.key === 'Escape') {
    cancel()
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

watch(() => userAuthStore.inviteTicket, async (ticket) => {
  if (ticket) {
    previousActiveElement = document.activeElement as HTMLElement | null
    document.addEventListener('keydown', onKeydown)
    document.body.style.overflow = 'hidden'
    await nextTick()
    formRef.value?.querySelector('input')?.focus()
  } else {
    document.removeEventListener('keydown', onKeydown)
    document.body.style.overflow = ''
    await nextTick()
    previousActiveElement?.focus()
    previousActiveElement = null
  }
})

// 离开页面即作废未完成的票据，避免下次进入登录页时弹出过期对话框
onUnmounted(() => {
  document.removeEventListener('keydown', onKeydown)
  document.body.style.overflow = ''
  userAuthStore.clearInviteTicket()
})

const submit = async () => {
  if (userAuthStore.loading || !code.value.trim()) return
  error.value = ''
  try {
    const result = await userAuthStore.completeInviteRegistration(code.value.trim())
    code.value = ''
    emit('success', result)
  } catch (err: any) {
    error.value = err?.message || t('auth.invite.failed')
  }
}

const cancel = () => {
  userAuthStore.clearInviteTicket()
  code.value = ''
  error.value = ''
  emit('cancel')
}
</script>
