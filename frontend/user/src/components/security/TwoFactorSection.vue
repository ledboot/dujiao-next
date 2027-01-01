<template>
  <div class="rounded-2xl border border-border bg-card p-5 shadow-sm classic:rounded-lg classic:shadow-[var(--ui-shadow-1)] sm:p-6">
    <div class="mb-4 flex flex-col gap-2 md:flex-row md:items-center md:justify-between">
      <div class="min-w-0">
        <h3 class="text-lg font-bold text-foreground">{{ t('personalCenter.security.twofa.title') }}</h3>
        <p class="mt-1 text-sm text-ink-secondary">{{ t('personalCenter.security.twofa.subtitle') }}</p>
      </div>
      <Badge :variant="status?.enabled ? 'success' : 'neutral'" size="sm" class="self-start md:self-center">
        {{ status?.enabled ? t('personalCenter.security.twofa.statusEnabled') : t('personalCenter.security.twofa.statusDisabled') }}
      </Badge>
    </div>

    <Alert v-if="alert" class="mb-4" :variant="pageAlertVariant(alert.level)" :class="pageAlertToneClass(alert.level)">
      <AlertDescription>{{ alert.message }}</AlertDescription>
    </Alert>

    <!-- 已启用：显示状态、关闭、重新生成恢复码 -->
    <div v-if="status?.enabled" class="space-y-4">
      <div class="rounded-md border border-border bg-secondary/50 px-4 py-3 text-sm text-ink-secondary">
        <div>{{ t('personalCenter.security.twofa.enabledAt', { date: formatDate(status.enabled_at) }) }}</div>
        <div class="mt-1 tabular-nums">
          {{ t('personalCenter.security.twofa.recoveryRemaining', {
            remaining: status.recovery_codes_remaining,
            total: status.recovery_codes_total,
          }) }}
        </div>
      </div>

      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <Button type="button" variant="outline" class="min-h-11 font-semibold" @click="openRegenerate">
          {{ t('personalCenter.security.twofa.regenerateAction') }}
        </Button>
        <Button type="button" variant="destructive" class="min-h-11 font-semibold" @click="openDisable">
          {{ t('personalCenter.security.twofa.disableAction') }}
        </Button>
      </div>

      <!-- Disable 表单 -->
      <div v-if="mode === 'disable'" class="space-y-3 rounded-md border border-border bg-secondary/40 p-4">
        <p class="text-sm text-ink-secondary">{{ t('personalCenter.security.twofa.disableHint') }}</p>
        <div class="flex flex-wrap items-center gap-2">
          <button
            type="button"
            :aria-pressed="disableMode === 'code'"
            class="min-h-11 rounded-md border px-3 py-2 text-sm font-semibold transition-[background-color,border-color,color] duration-[var(--ui-duration-fast)]"
            :class="disableMode === 'code'
              ? 'border-leaf bg-primary-soft text-leaf'
              : 'border-border bg-card text-ink-secondary hover:bg-secondary hover:text-foreground'"
            @click="disableMode = 'code'"
          >
            {{ t('personalCenter.security.twofa.useCode') }}
          </button>
          <button
            type="button"
            :aria-pressed="disableMode === 'recovery'"
            class="min-h-11 rounded-md border px-3 py-2 text-sm font-semibold transition-[background-color,border-color,color] duration-[var(--ui-duration-fast)]"
            :class="disableMode === 'recovery'
              ? 'border-leaf bg-primary-soft text-leaf'
              : 'border-border bg-card text-ink-secondary hover:bg-secondary hover:text-foreground'"
            @click="disableMode = 'recovery'"
          >
            {{ t('personalCenter.security.twofa.useRecovery') }}
          </button>
        </div>
        <Input
          v-if="disableMode === 'code'"
          v-model="disableCode"
          inputmode="numeric"
          maxlength="6"
          class="min-h-11 text-center font-mono text-base tracking-[0.4em] tabular-nums"
          :placeholder="t('personalCenter.security.twofa.codePlaceholder')"
        />
        <Input
          v-else
          v-model="disableRecovery"
          autocomplete="off"
          class="min-h-11 font-mono text-base sm:text-sm"
          :placeholder="t('personalCenter.security.twofa.recoveryPlaceholder')"
        />
        <div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
          <Button type="button" variant="destructive" :disabled="loading" class="min-h-11 font-semibold" @click="submitDisable">
            {{ loading ? t('personalCenter.security.twofa.disableSubmitting') : t('personalCenter.security.twofa.disableSubmit') }}
          </Button>
          <Button type="button" variant="outline" class="min-h-11 font-semibold" @click="resetMode">
            {{ t('personalCenter.security.twofa.cancel') }}
          </Button>
        </div>
      </div>

      <!-- Regenerate 表单 -->
      <div v-if="mode === 'regenerate'" class="space-y-3 rounded-md border border-border bg-secondary/40 p-4">
        <p class="text-sm text-ink-secondary">{{ t('personalCenter.security.twofa.regenerateHint') }}</p>
        <Input
          v-model="regenerateCode"
          inputmode="numeric"
          maxlength="6"
          class="min-h-11 text-center font-mono text-base tracking-[0.4em] tabular-nums"
          :placeholder="t('personalCenter.security.twofa.codePlaceholder')"
        />
        <div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
          <Button type="button" :disabled="loading" class="min-h-11 font-semibold" @click="submitRegenerate">
            {{ loading ? t('personalCenter.security.twofa.regenerateSubmitting') : t('personalCenter.security.twofa.regenerateSubmit') }}
          </Button>
          <Button type="button" variant="outline" class="min-h-11 font-semibold" @click="resetMode">
            {{ t('personalCenter.security.twofa.cancel') }}
          </Button>
        </div>
      </div>
    </div>

    <!-- 未启用：显示绑定流程 -->
    <div v-else class="space-y-4">
      <p class="text-sm text-ink-secondary">{{ t('personalCenter.security.twofa.notEnabledHint') }}</p>

      <div v-if="!setupResult">
        <Button type="button" :disabled="loading" class="min-h-11 font-semibold" @click="startSetup">
          {{ loading ? t('personalCenter.security.twofa.startingSetup') : t('personalCenter.security.twofa.startSetup') }}
        </Button>
      </div>

      <div v-else class="space-y-4 rounded-md border border-border bg-secondary/40 p-4">
        <p class="text-sm text-ink-secondary">{{ t('personalCenter.security.twofa.setupStep1') }}</p>
        <div v-if="qrcodeDataUrl" class="mx-auto flex h-52 w-52 items-center justify-center rounded-md border border-border bg-white p-3 sm:h-56 sm:w-56">
          <img
            :src="qrcodeDataUrl"
            :alt="t('classic.twoFactorQr')"
            class="h-full w-full object-contain"
          />
        </div>
        <div class="rounded-md border border-border bg-card px-3.5 py-2.5 text-center">
          <div class="text-xs font-medium text-muted-foreground">{{ t('personalCenter.security.twofa.secret') }}</div>
          <div class="mt-1 select-all font-mono text-sm text-foreground [overflow-wrap:anywhere]">{{ setupResult.secret }}</div>
        </div>

        <p class="text-sm text-ink-secondary">{{ t('personalCenter.security.twofa.setupStep2') }}</p>
        <Input
          v-model="enableCode"
          inputmode="numeric"
          maxlength="6"
          class="min-h-11 text-center font-mono text-base tracking-[0.4em] tabular-nums"
          :placeholder="t('personalCenter.security.twofa.codePlaceholder')"
        />

        <div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
          <Button type="button" :disabled="loading" class="min-h-11 font-semibold" @click="submitEnable">
            {{ loading ? t('personalCenter.security.twofa.enableSubmitting') : t('personalCenter.security.twofa.enableSubmit') }}
          </Button>
          <Button type="button" variant="outline" class="min-h-11 font-semibold" @click="cancelSetup">
            {{ t('personalCenter.security.twofa.cancel') }}
          </Button>
        </div>
      </div>
    </div>

    <!-- 恢复码展示弹窗（启用成功 / 重新生成成功后） -->
    <Teleport to="body">
      <div
        v-if="recoveryCodes.length > 0"
        role="dialog"
        aria-modal="true"
        :aria-label="t('personalCenter.security.twofa.recoveryTitle')"
        class="fixed inset-0 z-[110] flex items-center justify-center bg-[var(--ui-scrim)] px-4 py-6"
        @click.self="recoveryCodes = []"
      >
        <div class="flex max-h-[min(86dvh,760px)] w-full max-w-[448px] flex-col rounded-xl border border-border bg-card shadow-[var(--ui-shadow-3)]">
          <div class="border-b border-border px-5 py-4">
            <h4 class="text-lg font-bold text-foreground">{{ t('personalCenter.security.twofa.recoveryTitle') }}</h4>
          </div>
          <div class="min-h-0 flex-1 overflow-y-auto overscroll-contain px-5 py-4">
            <p class="text-sm text-ink-secondary">{{ t('personalCenter.security.twofa.recoveryWarning') }}</p>
            <div class="mt-4 grid grid-cols-2 gap-2">
              <code
                v-for="(c, idx) in recoveryCodes"
                :key="idx"
                class="rounded-md border border-border bg-secondary px-3 py-2 text-center font-mono text-sm tabular-nums text-foreground [overflow-wrap:anywhere]"
              >{{ c }}</code>
            </div>
          </div>
          <div class="flex flex-wrap gap-2 border-t border-border px-5 py-4 theme-safe-bottom">
            <Button type="button" variant="outline" class="min-h-11 flex-1" @click="copyRecoveryCodes">
              {{ copied ? t('personalCenter.security.twofa.copied') : t('personalCenter.security.twofa.copy') }}
            </Button>
            <Button type="button" class="min-h-11 font-semibold" @click="acknowledgeRecoveryCodes">
              {{ t('personalCenter.security.twofa.acknowledge') }}
            </Button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import QRCode from 'qrcode'
import { userTotpAPI } from '../../api/auth'
import { useUserAuthStore } from '../../stores/userAuth'
import { pageAlertVariant, pageAlertToneClass, type PageAlert } from '../../utils/alerts'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'

const { t } = useI18n()
const userAuthStore = useUserAuthStore()

interface TwoFactorStatus {
  enabled: boolean
  enabled_at?: string | null
  recovery_codes_remaining: number
  recovery_codes_total: number
}

interface SetupResult {
  secret: string
  otpauth_url: string
  expires_at: string
}

const status = ref<TwoFactorStatus | null>(null)
const setupResult = ref<SetupResult | null>(null)
const qrcodeDataUrl = ref('')
const enableCode = ref('')
const recoveryCodes = ref<string[]>([])
const copied = ref(false)
const loading = ref(false)
const alert = ref<PageAlert | null>(null)

const mode = ref<'idle' | 'disable' | 'regenerate'>('idle')
const disableMode = ref<'code' | 'recovery'>('code')
const disableCode = ref('')
const disableRecovery = ref('')
const regenerateCode = ref('')

const formatDate = (raw?: string | null) => {
  if (!raw) return '-'
  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) return raw
  return date.toLocaleString()
}

const refreshStatus = async () => {
  try {
    const res = await userTotpAPI.status()
    status.value = res.data.data
  } catch (err: any) {
    alert.value = { level: 'error', message: err?.message || t('personalCenter.security.twofa.loadFailed') }
  }
}

const startSetup = async () => {
  alert.value = null
  loading.value = true
  try {
    const res = await userTotpAPI.setup()
    setupResult.value = res.data.data
    qrcodeDataUrl.value = await QRCode.toDataURL(setupResult.value!.otpauth_url, { width: 240, margin: 1 })
    enableCode.value = ''
  } catch (err: any) {
    alert.value = { level: 'error', message: err?.message || t('personalCenter.security.twofa.setupFailed') }
  } finally {
    loading.value = false
  }
}

const cancelSetup = () => {
  setupResult.value = null
  qrcodeDataUrl.value = ''
  enableCode.value = ''
  alert.value = null
}

const submitEnable = async () => {
  alert.value = null
  const code = enableCode.value.trim()
  if (code === '') {
    alert.value = { level: 'warning', message: t('personalCenter.security.twofa.codeRequired') }
    return
  }
  loading.value = true
  try {
    const res = await userTotpAPI.enable({ code })
    const data = res.data.data || {}
    recoveryCodes.value = data.recovery_codes || []
    if (data.token) {
      // 启用 2FA 后旧 token 已失效，立即用服务端返回的新 token 替换，避免被中间件登出
      localStorage.setItem('user_token', data.token)
      userAuthStore.token = data.token
    }
    setupResult.value = null
    qrcodeDataUrl.value = ''
    enableCode.value = ''
    alert.value = { level: 'success', message: t('personalCenter.security.twofa.enableSuccess') }
    await refreshStatus()
  } catch (err: any) {
    alert.value = { level: 'error', message: err?.message || t('personalCenter.security.twofa.enableFailed') }
  } finally {
    loading.value = false
  }
}

const openDisable = () => {
  mode.value = 'disable'
  disableMode.value = 'code'
  disableCode.value = ''
  disableRecovery.value = ''
  alert.value = null
}

const openRegenerate = () => {
  mode.value = 'regenerate'
  regenerateCode.value = ''
  alert.value = null
}

const resetMode = () => {
  mode.value = 'idle'
  disableCode.value = ''
  disableRecovery.value = ''
  regenerateCode.value = ''
}

const submitDisable = async () => {
  alert.value = null
  const payload: { code?: string; recovery_code?: string } = {}
  if (disableMode.value === 'code') {
    const code = disableCode.value.trim()
    if (code === '') {
      alert.value = { level: 'warning', message: t('personalCenter.security.twofa.codeRequired') }
      return
    }
    payload.code = code
  } else {
    const rc = disableRecovery.value.trim()
    if (rc === '') {
      alert.value = { level: 'warning', message: t('personalCenter.security.twofa.recoveryRequired') }
      return
    }
    payload.recovery_code = rc
  }
  loading.value = true
  try {
    await userTotpAPI.disable(payload)
    alert.value = { level: 'success', message: t('personalCenter.security.twofa.disableSuccess') }
    resetMode()
    await refreshStatus()
  } catch (err: any) {
    alert.value = { level: 'error', message: err?.message || t('personalCenter.security.twofa.disableFailed') }
  } finally {
    loading.value = false
  }
}

const submitRegenerate = async () => {
  alert.value = null
  const code = regenerateCode.value.trim()
  if (code === '') {
    alert.value = { level: 'warning', message: t('personalCenter.security.twofa.codeRequired') }
    return
  }
  loading.value = true
  try {
    const res = await userTotpAPI.regenerateRecoveryCodes({ code })
    recoveryCodes.value = res.data.data?.recovery_codes || []
    resetMode()
    alert.value = { level: 'success', message: t('personalCenter.security.twofa.regenerateSuccess') }
    await refreshStatus()
  } catch (err: any) {
    alert.value = { level: 'error', message: err?.message || t('personalCenter.security.twofa.regenerateFailed') }
  } finally {
    loading.value = false
  }
}

const copyRecoveryCodes = async () => {
  try {
    await navigator.clipboard.writeText(recoveryCodes.value.join('\n'))
    copied.value = true
    setTimeout(() => { copied.value = false }, 2000)
  } catch (err) {
    /* ignore */
  }
}

const acknowledgeRecoveryCodes = () => {
  recoveryCodes.value = []
}

watch(setupResult, async (val) => {
  if (val) {
    qrcodeDataUrl.value = await QRCode.toDataURL(val.otpauth_url, { width: 240, margin: 1 })
  } else {
    qrcodeDataUrl.value = ''
  }
})

onMounted(() => {
  refreshStatus()
})
</script>
