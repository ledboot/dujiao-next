<template>
  <div class="space-y-6 classic:space-y-[var(--yy-space)]">
    <div
      class="yunyou-ticket-panel rounded-2xl border border-border bg-card p-5 shadow-sm sm:p-6 classic:rounded-[14px] classic:border-[var(--yy-edge)] classic:bg-[var(--yy-panel)] classic:p-[var(--yy-block)_var(--yy-pad)] classic:sm:p-[var(--yy-block)_var(--yy-pad)] classic:shadow-[var(--yy-lift)]"
    >
      <PanelHeading
        ref="panelHeadingRef"
        :tabindex="isClassicUi ? -1 : undefined"
        :title="t('personalCenter.apiPanel.title')"
        :description="t('personalCenter.apiPanel.subtitle')"
        :icon="Key"
      >
        <template #actions>
          <Badge variant="accent" size="sm">{{ t('personalCenter.tabs.api') }}</Badge>
        </template>
      </PanelHeading>

      <Alert v-if="panelAlert" class="mb-5" :variant="pageAlertVariant(panelAlert.level)" :class="pageAlertToneClass(panelAlert.level)">
        <AlertDescription>{{ panelAlert.message }}</AlertDescription>
      </Alert>

      <!-- Loading -->
      <div v-if="loading" class="space-y-3" aria-busy="true">
        <div v-for="idx in 3" :key="idx" aria-hidden="true" class="theme-skeleton h-16 rounded-md border border-border"></div>
      </div>

      <!-- No credential / null -->
      <div v-else-if="!credential" class="rounded-md border border-dashed border-hairline-strong p-5 classic:rounded-[12px] classic:border-[var(--yy-rule)]">
        <p class="text-sm text-ink-secondary">
          {{ t('personalCenter.apiPanel.noCredential') }}
        </p>
        <Button type="button" :disabled="submitting" class="mt-4 min-h-11 font-semibold classic:min-h-[46px] classic:rounded-[10px]" @click="handleApply">
          {{ submitting ? t('personalCenter.apiPanel.applying') : t('personalCenter.apiPanel.apply') }}
        </Button>
      </div>

      <!-- Pending review -->
      <div v-else-if="credential.status === 'pending_review'" class="rounded-md border border-dashed border-hairline-strong p-5 classic:rounded-[12px] classic:border-[var(--yy-rule)]">
        <div class="flex items-start gap-3">
          <div class="mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-warning-soft text-warning" aria-hidden="true">
            <AlertTriangle class="h-4 w-4" />
          </div>
          <div class="min-w-0">
            <h3 class="text-sm font-semibold text-foreground">{{ t('personalCenter.apiPanel.pendingTitle') }}</h3>
            <p class="mt-1 text-sm text-ink-secondary">{{ t('personalCenter.apiPanel.pendingDesc') }}</p>
          </div>
        </div>
      </div>

      <!-- Rejected -->
      <div v-else-if="credential.status === 'rejected'" class="rounded-md border border-dashed border-hairline-strong p-5 classic:rounded-[12px] classic:border-[var(--yy-rule)]">
        <div class="flex items-start gap-3">
          <div class="mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-danger-soft text-danger" aria-hidden="true">
            <XCircle class="h-4 w-4" />
          </div>
          <div class="min-w-0">
            <h3 class="text-sm font-semibold text-foreground">{{ t('personalCenter.apiPanel.rejectedTitle') }}</h3>
            <p v-if="credential.reject_reason" class="mt-1 text-sm text-ink-secondary [overflow-wrap:anywhere]">
              {{ t('personalCenter.apiPanel.rejectReason', { reason: credential.reject_reason }) }}
            </p>
            <Button type="button" :disabled="submitting" class="mt-4 min-h-11 font-semibold classic:min-h-[46px] classic:rounded-[10px]" @click="handleApply">
              {{ submitting ? t('personalCenter.apiPanel.applying') : t('personalCenter.apiPanel.reapply') }}
            </Button>
          </div>
        </div>
      </div>

      <!-- Approved / Active -->
      <template v-else>
        <div class="space-y-4">
          <!-- First-time notice: secret never viewed -->
          <div
            v-if="!hasViewedSecret && !newSecret"
            class="rounded-md border border-info/30 bg-info-soft p-4 classic:rounded-[12px]"
          >
            <div class="flex items-start gap-3">
              <div class="mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-info text-primary-foreground" aria-hidden="true">
                <Info class="h-4 w-4" />
              </div>
              <div class="min-w-0 flex-1">
                <h3 class="text-sm font-semibold text-info">{{ t('personalCenter.apiPanel.approvedNoticeTitle') }}</h3>
                <p class="mt-1 text-sm text-ink-secondary">
                  {{ t('personalCenter.apiPanel.approvedNoticeDesc') }}
                </p>
                <Button
                  type="button"
                  :disabled="submitting"
                  class="mt-3 min-h-11 font-semibold classic:min-h-[46px] classic:rounded-[10px]"
                  @click="handleFirstGenerate"
                >
                  {{ submitting ? t('personalCenter.apiPanel.regenerating') : t('personalCenter.apiPanel.generateSecret') }}
                </Button>
              </div>
            </div>
          </div>

          <!-- API Key -->
          <div class="rounded-md border border-border bg-card p-4 classic:rounded-[10px] classic:border-[var(--yy-edge)]">
            <div class="text-xs font-medium text-muted-foreground">{{ t('classic.apiKey') }}</div>
            <div class="mt-2 flex flex-col items-start gap-2 sm:flex-row sm:flex-wrap sm:items-center classic:sm:justify-between">
              <span class="max-w-full rounded-sm border border-border bg-secondary px-2.5 py-1.5 font-mono text-sm text-foreground [overflow-wrap:anywhere] classic:rounded-[8px] classic:border-[var(--yy-edge)]">
                {{ credential.api_key || '-' }}
              </span>
              <Button type="button" variant="outline" size="sm" data-yy-action="soft" @click="copyToClipboard(credential.api_key || '')">
                {{ t('personalCenter.apiPanel.copy') }}
              </Button>
            </div>
          </div>

          <!-- API Secret -->
          <div class="rounded-md border border-border bg-card p-4 classic:rounded-[10px] classic:border-[var(--yy-edge)]">
            <div class="text-xs font-medium text-muted-foreground">{{ t('classic.apiSecret') }}</div>
            <div class="mt-2 flex flex-col items-start gap-2 sm:flex-row sm:flex-wrap sm:items-center classic:sm:justify-between">
              <span class="max-w-full rounded-sm border border-border bg-secondary px-2.5 py-1.5 font-mono text-sm text-foreground [overflow-wrap:anywhere] classic:rounded-[8px] classic:border-[var(--yy-edge)]">
                {{ maskedSecret }}
              </span>
              <Button
                ref="regenerateBtnRef"
                type="button"
                variant="outline"
                size="sm"
                data-yy-action="soft"
                :disabled="submitting"
                @click="handleRegenerate"
              >
                {{ t('personalCenter.apiPanel.regenerate') }}
              </Button>
            </div>
            <p class="mt-2 text-xs text-muted-foreground">
              {{ t('personalCenter.apiPanel.secretHint') }}
            </p>
          </div>

          <!-- Newly generated secret (shown once) -->
          <div
            v-if="newSecret"
            class="rounded-md border border-success/30 bg-success-soft p-4 classic:rounded-[12px] classic:border-[var(--yy-edge)] classic:bg-[var(--yy-panel)]"
            role="status"
          >
            <div class="flex items-start gap-3">
              <div class="mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-success text-primary-foreground" aria-hidden="true">
                <Check class="h-4 w-4" />
              </div>
              <div class="min-w-0 flex-1">
                <h3 class="text-sm font-semibold text-success">{{ t('personalCenter.apiPanel.newSecretTitle') }}</h3>
                <p class="mt-1 text-xs text-ink-secondary">
                  {{ t('personalCenter.apiPanel.newSecretWarning') }}
                </p>
                <div class="yunyou-code-vault mt-3 flex flex-col items-start gap-2 sm:flex-row sm:flex-wrap sm:items-center">
                  <code
                    data-yy-code
                    class="max-w-full select-all rounded-sm border border-success/30 bg-card px-2.5 py-1.5 font-mono text-sm text-foreground [overflow-wrap:anywhere] classic:border-0 classic:bg-transparent classic:p-0"
                  >
                    {{ newSecret }}
                  </code>
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    data-yy-action="soft"
                    @click="copyToClipboard(newSecret)"
                  >
                    {{ t('personalCenter.apiPanel.copySecret') }}
                  </Button>
                </div>
              </div>
            </div>
          </div>

          <!-- Enable / Disable toggle -->
          <div class="rounded-md border border-border bg-card p-4 classic:rounded-[10px] classic:border-[var(--yy-edge)]">
            <div class="flex flex-wrap items-center justify-between gap-3">
              <div class="min-w-0">
                <div class="text-sm font-semibold text-foreground">{{ t('personalCenter.apiPanel.statusLabel') }}</div>
                <div class="mt-0.5 text-xs text-muted-foreground">
                  {{ credential.is_active ? t('personalCenter.apiPanel.statusEnabled') : t('personalCenter.apiPanel.statusDisabled') }}
                </div>
              </div>
              <button
                type="button"
                :disabled="submitting"
                class="inline-flex min-h-11 min-w-11 items-center justify-center rounded-md px-1"
                role="switch"
                :aria-checked="credential.is_active"
                :aria-label="t('personalCenter.apiPanel.statusLabel')"
                @click="handleToggleStatus"
              >
                <span
                  class="relative inline-flex h-6 w-11 shrink-0 items-center rounded-full border border-transparent transition-colors duration-[var(--ui-duration-fast)]"
                  :class="credential.is_active ? 'bg-primary' : 'bg-input'"
                >
                  <span
                    class="pointer-events-none inline-block h-[18px] w-[18px] rounded-full bg-background transition-transform duration-[var(--ui-duration-normal)] ease-[var(--ui-ease-spring)]"
                    :class="credential.is_active ? 'translate-x-[21px]' : 'translate-x-[2px]'"
                  ></span>
                </span>
              </button>
            </div>
          </div>
        </div>
      </template>

      <!-- Confirm dialog -->
      <Teleport to="body">
        <Transition name="fade">
          <div
            v-if="showConfirm"
            class="fixed inset-0 z-[110] flex items-center justify-center bg-[var(--ui-scrim)] px-4 classic:p-3"
            :class="{ 'classic-ui': isClassicUi }"
            @click.self="closeConfirm"
          >
            <div
              ref="confirmDialogRef"
              role="dialog"
              aria-modal="true"
              aria-labelledby="api-regenerate-title"
              class="yunyou-modal w-full max-w-[448px] rounded-xl border border-border bg-card p-6 shadow-[var(--ui-shadow-3)] classic:max-h-[min(86dvh,680px)] classic:w-full classic:max-w-[min(440px,100%)] classic:gap-0 classic:rounded-[16px] classic:border-[var(--yy-edge)] classic:bg-[var(--yy-paper)] classic:p-0 classic:text-[var(--yy-ink)] classic:shadow-[var(--yy-modal-shadow)]"
              :style="isClassicUi ? { '--yy-dialog-w': '440px' } : undefined"
            >
              <span class="yunyou-tape hidden classic:block" aria-hidden="true" />
              <div class="contents classic:flex classic:items-center classic:justify-between classic:gap-3 yunyou-header-band classic:px-4 classic:py-3.5 classic:md:px-[23px] classic:md:py-[19px]">
                <h3
                  id="api-regenerate-title"
                  class="text-lg font-bold text-foreground classic:min-w-0 classic:flex-1 classic:text-[18px] classic:font-[750] classic:leading-[26px] classic:md:text-[20px] classic:md:leading-[29px]"
                >
                  <span class="yunyou-kicker" data-heading>{{ t('personalCenter.apiPanel.regenerateTitle') }}</span>
                </h3>
                <button
                  v-if="isClassicUi"
                  type="button"
                  class="yunyou-close-btn"
                  :aria-label="t('classic.close')"
                  @click="closeConfirm"
                >
                  <X class="size-[18px]" :stroke-width="2" aria-hidden="true" />
                </button>
              </div>
              <div class="yunyou-modal-body mt-2 classic:mt-0 classic:p-4 classic:md:px-[23px] classic:md:py-5">
                <p class="text-sm text-ink-secondary classic:text-[14px] classic:leading-[24px]">
                  {{ t('personalCenter.apiPanel.regenerateDesc') }}
                </p>
              </div>
              <div class="yunyou-modal-foot mt-5 flex flex-wrap justify-end gap-2.5 classic:mt-0 classic:gap-[10px] classic:border-t classic:border-dashed classic:border-[var(--yy-rule)] classic:px-4 classic:pt-3.5 classic:pb-[calc(14px+var(--ui-safe-b,0px))] classic:md:px-[23px] classic:md:py-4">
                <Button
                  ref="cancelConfirmBtnRef"
                  type="button"
                  variant="outline"
                  data-yy-action="soft"
                  class="min-h-11 font-semibold classic:min-h-[46px] classic:rounded-[10px]"
                  @click="closeConfirm"
                >
                  {{ t('personalCenter.apiPanel.cancel') }}
                </Button>
                <Button
                  type="button"
                  variant="destructive"
                  :disabled="submitting"
                  class="min-h-11 font-semibold classic:min-h-[46px] classic:rounded-[10px]"
                  @click="confirmRegenerate"
                >
                  {{ submitting ? t('personalCenter.apiPanel.regenerating') : t('personalCenter.apiPanel.regenerateConfirm') }}
                </Button>
              </div>
            </div>
          </div>
        </Transition>
      </Teleport>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { getActiveTemplate } from '@/templates/registry'
import { apiCredentialAPI } from '../../api'
import { pageAlertVariant, pageAlertToneClass, type PageAlert } from '../../utils/alerts'
import { AlertTriangle, XCircle, Info, Check, Key, X } from 'lucide-vue-next'
import PanelHeading from '../../components/shared/PanelHeading.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'

const { t } = useI18n()
const route = useRoute()
const isClassicUi = computed(() => getActiveTemplate() === 'classic' || route.meta.resellerConsole === true)

interface CredentialData {
  id: number
  api_key: string
  api_secret_masked?: string
  status: string
  is_active: boolean
  reject_reason?: string
  created_at?: string
  updated_at?: string
}

const loading = ref(true)
const submitting = ref(false)
const credential = ref<CredentialData | null>(null)
const panelAlert = ref<PageAlert | null>(null)
const newSecret = ref('')
const showConfirm = ref(false)
const hasViewedSecret = ref(false)

const panelHeadingRef = ref<{ $el?: HTMLElement } | null>(null)
const regenerateBtnRef = ref<{ $el?: HTMLElement } | null>(null)
const confirmDialogRef = ref<HTMLElement | null>(null)
const cancelConfirmBtnRef = ref<{ $el?: HTMLElement } | null>(null)
let previousActiveElement: HTMLElement | null = null
let isConfirmModalManaged = false
let didLockBodyScroll = false
let previousBodyOverflow = ''
let isUnmounted = false

const isVisibleFocusable = (el: HTMLElement): boolean => {
  if (
    el.hasAttribute('disabled') ||
    ('disabled' in el && Boolean((el as HTMLButtonElement).disabled)) ||
    el.getAttribute('aria-disabled') === 'true' ||
    el.getAttribute('aria-hidden') === 'true'
  ) {
    return false
  }
  if (el.closest('[inert], [aria-hidden="true"]')) return false
  if (typeof window === 'undefined') return true
  const style = window.getComputedStyle(el)
  if (style.display === 'none' || style.visibility === 'hidden' || style.visibility === 'collapse') {
    return false
  }
  return el.getClientRects().length > 0
}

const canRestoreFocus = (el: HTMLElement | null): el is HTMLElement => {
  if (!el || !el.isConnected) return false
  if (typeof document !== 'undefined' && (el === document.body || el === document.documentElement)) {
    return false
  }
  return isVisibleFocusable(el)
}

const acquireBodyScrollLock = () => {
  if (didLockBodyScroll || typeof document === 'undefined') return
  previousBodyOverflow = document.body.style.overflow
  document.body.style.overflow = 'hidden'
  didLockBodyScroll = true
}

const releaseBodyScrollLock = () => {
  if (!didLockBodyScroll || typeof document === 'undefined') return
  document.body.style.overflow = previousBodyOverflow
  previousBodyOverflow = ''
  didLockBodyScroll = false
}

const restoreConfirmFocus = () => {
  const target = previousActiveElement
  previousActiveElement = null
  if (canRestoreFocus(target)) {
    target.focus()
    if (typeof document === 'undefined' || document.activeElement === target) {
      return
    }
  }
  const regenerateEl = regenerateBtnRef.value?.$el ?? null
  if (canRestoreFocus(regenerateEl)) {
    regenerateEl.focus()
    if (typeof document === 'undefined' || document.activeElement === regenerateEl) {
      return
    }
  }
  const headingEl = panelHeadingRef.value?.$el
  if (headingEl instanceof HTMLElement && headingEl.isConnected && headingEl.getClientRects().length > 0) {
    headingEl.focus()
  }
}

const getConfirmFocusables = () => {
  if (!confirmDialogRef.value) return []
  return Array.from(
    confirmDialogRef.value.querySelectorAll<HTMLElement>(
      'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])',
    ),
  ).filter(isVisibleFocusable)
}

const closeConfirm = () => {
  if (submitting.value) return
  showConfirm.value = false
}

const onConfirmKeydown = (e: KeyboardEvent) => {
  if (e.key === 'Escape') {
    closeConfirm()
    return
  }
  if (e.key !== 'Tab') return
  const focusables = getConfirmFocusables()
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

watch(showConfirm, async (isOpen) => {
  if (isOpen) {
    if (!isClassicUi.value) return
    isConfirmModalManaged = true
    previousActiveElement = document.activeElement instanceof HTMLElement ? document.activeElement : null
    document.addEventListener('keydown', onConfirmKeydown)
    acquireBodyScrollLock()
    await nextTick()
    if (isUnmounted || !isConfirmModalManaged || !showConfirm.value) return
    if (cancelConfirmBtnRef.value?.$el && isVisibleFocusable(cancelConfirmBtnRef.value.$el)) {
      cancelConfirmBtnRef.value.$el.focus()
    } else {
      getConfirmFocusables()[0]?.focus()
    }
  } else if (isConfirmModalManaged) {
    isConfirmModalManaged = false
    document.removeEventListener('keydown', onConfirmKeydown)
    releaseBodyScrollLock()
    await nextTick()
    if (isUnmounted || showConfirm.value) return
    restoreConfirmFocus()
  }
})

watch(isClassicUi, (classic) => {
  if (!classic && isConfirmModalManaged) {
    isConfirmModalManaged = false
    document.removeEventListener('keydown', onConfirmKeydown)
    releaseBodyScrollLock()
    previousActiveElement = null
  }
})

const maskedSecret = computed(() => {
  if (credential.value?.api_secret_masked) {
    return credential.value.api_secret_masked
  }
  return '••••••••••••'
})

const secretViewedKey = 'api_secret_viewed'

const loadCredential = async () => {
  loading.value = true
  panelAlert.value = null
  try {
    const response = await apiCredentialAPI.getMy()
    const data = response.data.data
    // 后端返回 {status: "none"} 表示无凭证
    if (!data || data.status === 'none') {
      credential.value = null
    } else {
      // 将 api_secret_tail 映射为前端需要的 api_secret_masked 格式
      if (data.api_secret_tail) {
        data.api_secret_masked = '••••••••' + data.api_secret_tail
      }
      credential.value = data
      // 检查用户是否已生成过密钥
      hasViewedSecret.value = localStorage.getItem(secretViewedKey) === String(data.id)
    }
  } catch (err: any) {
    // 404 or no credential is normal
    credential.value = null
  } finally {
    loading.value = false
  }
}

const handleApply = async () => {
  submitting.value = true
  panelAlert.value = null
  try {
    await apiCredentialAPI.apply()
    panelAlert.value = {
      level: 'success',
      message: t('personalCenter.apiPanel.applySuccess'),
    }
    await loadCredential()
  } catch (err: any) {
    panelAlert.value = {
      level: 'error',
      message: err?.message || t('personalCenter.apiPanel.applyFailed'),
    }
  } finally {
    submitting.value = false
  }
}

const handleFirstGenerate = async () => {
  submitting.value = true
  panelAlert.value = null
  try {
    const response = await apiCredentialAPI.regenerate()
    const data = response.data.data
    if (data?.api_secret) {
      newSecret.value = data.api_secret
    }
    if (credential.value) {
      localStorage.setItem(secretViewedKey, String(credential.value.id))
      hasViewedSecret.value = true
    }
    await loadCredential()
    panelAlert.value = {
      level: 'success',
      message: t('personalCenter.apiPanel.generateSuccess'),
    }
  } catch (err: any) {
    panelAlert.value = {
      level: 'error',
      message: err?.message || t('personalCenter.apiPanel.regenerateFailed'),
    }
  } finally {
    submitting.value = false
  }
}

const handleRegenerate = () => {
  newSecret.value = ''
  showConfirm.value = true
}

const confirmRegenerate = async () => {
  submitting.value = true
  panelAlert.value = null
  try {
    const response = await apiCredentialAPI.regenerate()
    const data = response.data.data
    if (data?.api_secret) {
      newSecret.value = data.api_secret
    }
    if (credential.value) {
      localStorage.setItem(secretViewedKey, String(credential.value.id))
      hasViewedSecret.value = true
    }
    // Reload credential to get updated masked secret
    await loadCredential()
    panelAlert.value = {
      level: 'success',
      message: t('personalCenter.apiPanel.regenerateSuccess'),
    }
  } catch (err: any) {
    panelAlert.value = {
      level: 'error',
      message: err?.message || t('personalCenter.apiPanel.regenerateFailed'),
    }
  } finally {
    submitting.value = false
    showConfirm.value = false
  }
}

const handleToggleStatus = async () => {
  if (!credential.value) return
  submitting.value = true
  panelAlert.value = null
  const newStatus = !credential.value.is_active
  try {
    await apiCredentialAPI.updateStatus({ is_active: newStatus })
    credential.value.is_active = newStatus
    panelAlert.value = {
      level: 'success',
      message: newStatus ? t('personalCenter.apiPanel.enabled') : t('personalCenter.apiPanel.disabled'),
    }
  } catch (err: any) {
    panelAlert.value = {
      level: 'error',
      message: err?.message || t('personalCenter.apiPanel.toggleFailed'),
    }
  } finally {
    submitting.value = false
  }
}

const copyToClipboard = async (text: string) => {
  if (!text) return
  try {
    await navigator.clipboard.writeText(text)
    panelAlert.value = {
      level: 'success',
      message: t('personalCenter.apiPanel.copied'),
    }
  } catch {
    panelAlert.value = {
      level: 'error',
      message: t('personalCenter.apiPanel.copyFailed'),
    }
  }
}

onMounted(() => {
  loadCredential()
})

onBeforeUnmount(() => {
  isUnmounted = true
  if (isConfirmModalManaged) {
    isConfirmModalManaged = false
    document.removeEventListener('keydown', onConfirmKeydown)
    releaseBodyScrollLock()
    if (canRestoreFocus(previousActiveElement)) {
      previousActiveElement.focus()
    }
  }
  previousActiveElement = null
})
</script>

<style scoped>
.fade-enter-active,
.fade-leave-active {
  transition: opacity var(--ui-duration-normal) var(--ui-ease-out);
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
