<template>
  <TelegramBindingSection
    :telegram-enabled="telegramEnabled"
    :telegram-bound="telegramBound"
    :loading-telegram-binding="userProfileStore.loadingTelegramBinding"
    :avatar-url="userProfileStore.telegramBinding?.avatar_url || ''"
    :telegram-display-name="telegramDisplayName"
    :provider-user-id="userProfileStore.telegramBinding?.provider_user_id || '-'"
    :formatted-auth-at="formatDate(userProfileStore.telegramBinding?.auth_at) || '-'"
    :unbinding-telegram="userProfileStore.unbindingTelegram"
    :can-unbind-telegram="canUnbindTelegram"
    :show-telegram-mini-app-entry="showTelegramMiniAppEntry"
    :show-mini-app-bind-action="showMiniAppBindAction"
    :show-telegram-widget="showTelegramWidget"
    :show-telegram-oidc-bind="showTelegramOidcBind"
    :binding-telegram="userProfileStore.bindingTelegram"
    :mini-app-init-data="miniAppInitData"
    ref="telegramSectionRef"
    @unbind="handleUnbindTelegram"
    @mini-app-bind="handleTelegramMiniAppBind"
    @open-mini-app-entry="openTelegramMiniAppEntry"
    @oidc-bind="startTelegramOidcBind"
  />

  <div class="my-[18px] hidden border-t border-dashed border-[var(--yy-rule)] classic:block" aria-hidden="true" />

  <GoogleBindingSection
    :google-enabled="googleAuthorizationEnabled"
    :google-bound="googleBound"
    :loading-google-binding="userProfileStore.loadingGoogleBinding"
    :client-id="googleClientID"
    :locale="googleButtonLocale"
    :avatar-url="userProfileStore.googleBinding?.avatar_url || ''"
    :google-display-name="googleDisplayName"
    :email="userProfileStore.googleBinding?.email || userProfileStore.googleBinding?.username || ''"
    :provider-user-id="userProfileStore.googleBinding?.provider_user_id || '-'"
    :formatted-auth-at="formatDate(userProfileStore.googleBinding?.auth_at) || '-'"
    :binding-google="userProfileStore.bindingGoogle"
    :unbinding-google="userProfileStore.unbindingGoogle"
    :can-unbind-google="canUnbindGoogle"
    :is-telegram-mini-app="isTelegramMiniApp"
    :google-ux-mode="googleIdentityUXMode"
    :google-login-uri="googleRedirectLoginURI"
    :prepare-redirect="prepareGoogleRedirectBind"
    @credential="handleGoogleBind"
    @script-error="handleGoogleScriptError"
    @unbind="handleUnbindGoogle"
  />

  <div class="my-[18px] hidden border-t border-dashed border-[var(--yy-rule)] classic:block" aria-hidden="true" />
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import type { PageAlert } from '../../utils/alerts'
import { userProfileAPI } from '../../api/user'
import type { TelegramAuthPayload } from '../../api'
import { useAppStore } from '../../stores/app'
import { useTelegramMiniAppStore } from '../../stores/telegramMiniApp'
import { useUserProfileStore } from '../../stores/userProfile'
import { buildTelegramMiniAppEntryLink, isTelegramUrlEnvironment, openTelegramCompatibleLink } from '../../utils/telegramMiniApp'
import { canUnbindExternalIdentity } from '../../utils/externalIdentity'
import { detectGoogleIdentityUXMode } from '../../utils/googleIdentity'
import {
  createGoogleRedirectIntent,
  createGoogleRedirectPreparedIntent,
  getGoogleRedirectSessionStorage,
  storeGoogleRedirectIntent,
  tryBuildGoogleRedirectCredentialCallbackURL,
} from '../../utils/googleRedirect'
import TelegramBindingSection from './TelegramBindingSection.vue'
import GoogleBindingSection from './GoogleBindingSection.vue'

const emit = defineEmits<{
  alert: [value: PageAlert | null]
}>()

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const appStore = useAppStore()
const telegramMiniAppStore = useTelegramMiniAppStore()
const userProfileStore = useUserProfileStore()

const telegramSectionRef = ref<InstanceType<typeof TelegramBindingSection> | null>(null)
const telegramCallbackName = '__dujiaoSecurityTelegramBind'

const telegramConfig = computed(() => appStore.config?.telegram_auth || null)
const telegramBotUsername = computed(() => String(telegramConfig.value?.bot_username || '').trim())
const telegramMiniAppURL = computed(() => String(telegramConfig.value?.mini_app_url || '').trim())
const telegramLoginMode = computed(() => String(telegramConfig.value?.mode || '').trim())
const telegramEnabled = computed(() => !!telegramConfig.value?.enabled && telegramBotUsername.value !== '')
const telegramBound = computed(() => !!userProfileStore.telegramBinding?.bound)
const googleConfig = computed(() => appStore.config?.google_auth || null)
const googleClientID = computed(() => String(googleConfig.value?.client_id || '').trim())
const googleEnabled = computed(() => !!googleConfig.value?.enabled && googleClientID.value !== '')
const googleButtonLocale = computed(() => String(appStore.locale || '').trim())
const googleBound = computed(() => !!userProfileStore.googleBinding?.bound)
const googleIdentityUXMode = detectGoogleIdentityUXMode()
const googleRedirectLoginURI = googleIdentityUXMode === 'redirect'
  ? tryBuildGoogleRedirectCredentialCallbackURL()
  : ''
const googleRedirectAvailable = googleIdentityUXMode === 'popup' || googleRedirectLoginURI !== ''
const googleAuthorizationEnabled = computed(() => googleEnabled.value && googleRedirectAvailable)
const isTelegramUrlEnv = isTelegramUrlEnvironment()
const isTelegramMiniApp = computed(() => (telegramMiniAppStore.isMiniApp && telegramMiniAppStore.isReady) || isTelegramUrlEnv)
const miniAppInitData = computed(() => String(telegramMiniAppStore.initData || '').trim())
const showMiniAppBindAction = computed(() => telegramEnabled.value && !telegramBound.value && isTelegramMiniApp.value)
const showTelegramWidget = computed(() => telegramLoginMode.value !== 'oidc' && telegramEnabled.value && !telegramBound.value && !isTelegramMiniApp.value)
const showTelegramOidcBind = computed(() => telegramLoginMode.value === 'oidc' && telegramEnabled.value && !telegramBound.value && !isTelegramMiniApp.value)
const telegramMiniAppEntryLink = computed(() => buildTelegramMiniAppEntryLink(telegramBotUsername.value, telegramMiniAppURL.value))
const showTelegramMiniAppEntry = computed(() => !isTelegramMiniApp.value && telegramMiniAppEntryLink.value !== '')
// External identities can create passwordless accounts. Only an explicit
// backend authorization enables unbinding; missing capability data fails closed.
const canUnbindTelegram = computed(() => canUnbindExternalIdentity(userProfileStore.telegramBinding))
const canUnbindGoogle = computed(() => canUnbindExternalIdentity(userProfileStore.googleBinding))
const telegramDisplayName = computed(() => {
  if (userProfileStore.telegramBinding?.username) {
    return `@${userProfileStore.telegramBinding.username}`
  }
  return t('personalCenter.security.telegramDisplayFallback')
})
const googleDisplayName = computed(() => {
  const displayName = String(userProfileStore.googleBinding?.display_name || '').trim()
  if (displayName !== '') return displayName
  const email = String(userProfileStore.googleBinding?.email || '').trim()
  if (email !== '') return email
  const username = String(userProfileStore.googleBinding?.username || '').trim()
  if (username !== '') return username
  return t('personalCenter.security.googleDisplayFallback')
})

const openTelegramMiniAppEntry = () => {
  if (telegramMiniAppEntryLink.value === '') return
  openTelegramCompatibleLink(telegramMiniAppEntryLink.value)
}

const buildTelegramPayload = (raw: any): TelegramAuthPayload | null => {
  const id = Number(raw?.id)
  const authDate = Number(raw?.auth_date)
  const hash = String(raw?.hash || '').trim()
  if (!Number.isFinite(id) || id <= 0 || !Number.isFinite(authDate) || authDate <= 0 || hash === '') {
    return null
  }
  return {
    id,
    first_name: String(raw?.first_name || '').trim(),
    last_name: String(raw?.last_name || '').trim(),
    username: String(raw?.username || '').trim(),
    photo_url: String(raw?.photo_url || '').trim(),
    auth_date: authDate,
    hash,
  }
}

const clearTelegramWidget = () => {
  const widgetEl = telegramSectionRef.value?.telegramWidgetRef
  if (widgetEl) {
    widgetEl.innerHTML = ''
  }
}

const renderTelegramWidget = () => {
  if (telegramLoginMode.value === 'oidc') {
    clearTelegramWidget()
    return
  }
  const widgetEl = telegramSectionRef.value?.telegramWidgetRef
  if (!showTelegramWidget.value || !widgetEl) {
    clearTelegramWidget()
    return
  }
  clearTelegramWidget()
  const script = document.createElement('script')
  script.async = true
  script.src = 'https://telegram.org/js/telegram-widget.js?22'
  script.setAttribute('data-telegram-login', telegramBotUsername.value)
  script.setAttribute('data-size', 'large')
  script.setAttribute('data-userpic', 'false')
  script.setAttribute('data-request-access', 'write')
  script.setAttribute('data-onauth', `${telegramCallbackName}(user)`)
  script.onerror = () => {
    emit('alert', {
      level: 'error',
      message: t('personalCenter.security.telegramWidgetLoadFailed'),
    })
  }
  widgetEl.appendChild(script)
}

const refreshExternalIdentityBindings = async (): Promise<boolean> => {
  const [telegramLoaded, googleLoaded] = await Promise.all([
    userProfileStore.loadTelegramBinding(),
    userProfileStore.loadGoogleBinding(),
  ])
  return telegramLoaded && googleLoaded
}

const finishExternalIdentityMutation = async (successMessage: string) => {
  const refreshed = await refreshExternalIdentityBindings()
  emit('alert', refreshed
    ? {
        level: 'success',
        message: successMessage,
      }
    : {
        level: 'warning',
        message: t('personalCenter.security.externalIdentityRefreshFailed'),
      })
}

const handleTelegramBind = async (raw: any) => {
  emit('alert', null)
  const payload = buildTelegramPayload(raw)
  if (!payload) {
    emit('alert', {
      level: 'warning',
      message: t('personalCenter.security.telegramInvalidPayload'),
    })
    return
  }
  const ok = await userProfileStore.bindTelegram(payload)
  if (!ok) {
    emit('alert', {
      level: 'error',
      message: userProfileStore.securityError || t('personalCenter.security.telegramBindFailed'),
    })
    return
  }
  await finishExternalIdentityMutation(t('personalCenter.security.telegramBindSuccess'))
  renderTelegramWidget()
}

const handleTelegramMiniAppBind = async () => {
  emit('alert', null)
  if (miniAppInitData.value === '') {
    emit('alert', {
      level: 'warning',
      message: t('personalCenter.security.telegramMiniAppInitDataMissing'),
    })
    return
  }

  const ok = await userProfileStore.bindTelegramMiniApp(miniAppInitData.value)
  if (!ok) {
    emit('alert', {
      level: 'error',
      message: userProfileStore.securityError || t('personalCenter.security.telegramBindFailed'),
    })
    return
  }

  await finishExternalIdentityMutation(t('personalCenter.security.telegramBindSuccess'))
}

const startTelegramOidcBind = async () => {
  emit('alert', null)
  try {
    sessionStorage.setItem('tg_oidc_intent', 'bind')
    const res = await userProfileAPI.telegramOidcBindStart()
    const url = String(res?.data?.data?.auth_url || '')
    if (!url) {
      emit('alert', {
        level: 'error',
        message: t('personalCenter.security.telegramOidcBindFailed'),
      })
      return
    }
    window.location.href = url
  } catch (err: any) {
    emit('alert', {
      level: 'error',
      message: err?.message || t('personalCenter.security.telegramOidcBindFailed'),
    })
  }
}

const handleUnbindTelegram = async () => {
  emit('alert', null)
  if (!canUnbindTelegram.value) {
    emit('alert', {
      level: 'warning',
      message: t('personalCenter.security.telegramUnbindDisabledTip'),
    })
    return
  }

  const ok = await userProfileStore.unbindTelegram()
  if (!ok) {
    emit('alert', {
      level: 'error',
      message: userProfileStore.securityError || t('personalCenter.security.telegramUnbindFailed'),
    })
    return
  }
  await finishExternalIdentityMutation(t('personalCenter.security.telegramUnbindSuccess'))
  renderTelegramWidget()
}

const handleGoogleBind = async (credential: string) => {
  if (userProfileStore.bindingGoogle) return
  emit('alert', null)
  const normalizedCredential = String(credential || '').trim()
  if (normalizedCredential === '') {
    emit('alert', {
      level: 'warning',
      message: t('personalCenter.security.googleInvalidCredential'),
    })
    return
  }

  const ok = await userProfileStore.bindGoogle(normalizedCredential)
  if (!ok) {
    emit('alert', {
      level: 'error',
      message: userProfileStore.securityError || t('personalCenter.security.googleBindFailed'),
    })
    return
  }
  await finishExternalIdentityMutation(t('personalCenter.security.googleBindSuccess'))
}

const handleGoogleScriptError = () => {
  emit('alert', {
    level: 'error',
    message: t('personalCenter.security.googleWidgetLoadFailed'),
  })
}

const prepareGoogleRedirectBind = async () => {
  const response = await userProfileAPI.googleRedirectBindIntent()
  const preparedIntent = createGoogleRedirectPreparedIntent(response.data.data)
  if (!preparedIntent) {
    throw new Error('Google redirect state is invalid')
  }
  const intent = createGoogleRedirectIntent(
    'bind',
    '/me/security',
    preparedIntent.issuedAt,
  )
  storeGoogleRedirectIntent(getGoogleRedirectSessionStorage(), intent)
  return preparedIntent
}

const handleUnbindGoogle = async () => {
  emit('alert', null)
  if (!canUnbindGoogle.value) {
    emit('alert', {
      level: 'warning',
      message: t('personalCenter.security.googleUnbindDisabledTip'),
    })
    return
  }

  const ok = await userProfileStore.unbindGoogle()
  if (!ok) {
    emit('alert', {
      level: 'error',
      message: userProfileStore.securityError || t('personalCenter.security.googleUnbindFailed'),
    })
    return
  }
  await finishExternalIdentityMutation(t('personalCenter.security.googleUnbindSuccess'))
}

const formatDate = (raw?: string | null) => {
  if (!raw) return ''
  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) return raw
  return date.toLocaleString()
}

onMounted(async () => {
  await Promise.all([
    appStore.loadConfig(),
    userProfileStore.loadTelegramBinding(),
    userProfileStore.loadGoogleBinding(),
  ])
  const win = window as Window & Record<string, any>
  win[telegramCallbackName] = handleTelegramBind
  renderTelegramWidget()

  if (route.query.tgBound === '1') {
    await finishExternalIdentityMutation(t('personalCenter.security.telegramBoundOk'))
    const nextQuery = { ...route.query }
    delete nextQuery.tgBound
    router.replace({ path: route.path, query: nextQuery })
  } else if (route.query.googleBound === '1') {
    await finishExternalIdentityMutation(t('personalCenter.security.googleBindSuccess'))
    const nextQuery = { ...route.query }
    delete nextQuery.googleBound
    router.replace({ path: route.path, query: nextQuery })
  }
})

onUnmounted(() => {
  const win = window as Window & Record<string, any>
  delete win[telegramCallbackName]
  clearTelegramWidget()
})

watch([showTelegramWidget, telegramBotUsername], () => {
  renderTelegramWidget()
})
</script>
