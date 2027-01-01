<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { isIndexableStorefrontRoute } from '../../utils/seo'
import { captchaAPI } from '../../api/auth'
import { STOREFRONT_VERIFICATION_REQUIRED } from '../../api/client'
import TurnstileCaptcha from './TurnstileCaptcha.vue'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const routeReady = ref(false)
const hostname = window.location.hostname
const allowed = ref(false)
const entered = ref(false)
const checking = ref(false)
const verifying = ref(false)
const failed = ref(false)
const needsInteraction = ref(false)
const challenge = ref<{ siteKey: string; action: string } | null>(null)
const verificationRequested = ref(false)
const publicReading = computed(() => isIndexableStorefrontRoute(route.name))
const showContent = computed(() => allowed.value || (publicReading.value && !verificationRequested.value))

const contentReady = async () => {
  entered.value = true
  await nextTick()
  window.dispatchEvent(new Event('storefront-content-ready'))
}

const check = async (expectClearance = false) => {
  if (checking.value) return
  allowed.value = false
  checking.value = true
  failed.value = false
  needsInteraction.value = false
  challenge.value = null
  try {
    const { data } = await captchaAPI.storefrontStatus()
    const status = data.data
    if (status?.required === false) {
      allowed.value = true
      await contentReady()
    } else if (!expectClearance && status?.required === true && status.site_key && status.action) {
      challenge.value = { siteKey: status.site_key, action: status.action }
    } else {
      failed.value = true
    }
  } catch {
    failed.value = true
  } finally {
    checking.value = false
  }
}

const verify = async (token: string) => {
  if (!token || verifying.value || failed.value) return
  verifying.value = true
  try {
    await captchaAPI.verifyStorefront(token)
    await check(true)
  } catch {
    failed.value = true
  } finally {
    verifying.value = false
  }
}

const onChallengeError = () => {
  if (!verifying.value) failed.value = true
}

const onClearanceRequired = () => {
  verificationRequested.value = true
  void check()
}

watch(() => [routeReady.value, route.name, route.fullPath], () => {
  if (!routeReady.value) return
  verificationRequested.value = false
  if (publicReading.value) void contentReady()
  // The server checks the clearance cookie on every protected API request.
  // Reuse its confirmed result across SPA tabs; a 428 requests a fresh check.
  else if (!allowed.value) void check()
}, { immediate: true })

onMounted(() => {
  window.addEventListener(STOREFRONT_VERIFICATION_REQUIRED, onClearanceRequired)
  void router.isReady().then(() => { routeReady.value = true })
})
onBeforeUnmount(() => window.removeEventListener(STOREFRONT_VERIFICATION_REQUIRED, onClearanceRequired))
</script>

<template>
  <div v-if="entered" v-show="showContent" class="contents">
    <slot />
  </div>
  <div v-if="routeReady && !showContent" class="flex min-h-dvh flex-col bg-background px-2 text-foreground min-[348px]:px-6">
    <main class="mx-auto w-full max-w-[56rem] flex-1 pb-12 pt-16 sm:pt-28">
      <h1 class="min-w-0 text-2xl font-bold leading-[1.3] tracking-[-0.015em] text-foreground [overflow-wrap:anywhere] sm:text-[2rem]">{{ hostname }}</h1>
      <h2 class="mt-2 text-lg font-semibold leading-[1.35] text-foreground sm:text-xl">{{ t('storefrontGate.title') }}</h2>
      <p class="mt-2 max-w-2xl text-sm leading-relaxed text-ink-secondary text-pretty sm:text-base">{{ t('storefrontGate.prompt') }}</p>

      <div v-if="!failed" class="mt-7">
        <div v-if="!needsInteraction" role="status" aria-live="polite">
          <span
            aria-hidden="true"
            class="block size-7 rounded-full border-[3px] border-border border-t-primary motion-safe:animate-[spin_960ms_linear_infinite]"
          ></span>
          <span class="sr-only">{{ t(verifying ? 'storefrontGate.verifying' : 'storefrontGate.checking') }}</span>
        </div>
        <TurnstileCaptcha
          v-if="challenge"
          :site-key="challenge.siteKey"
          :action="challenge.action"
          size="normal"
          appearance="interaction-only"
          @interactive="needsInteraction = true"
          @update:model-value="verify"
          @challenge-error="onChallengeError"
        />
      </div>

      <div v-else class="mt-7 space-y-3">
        <p role="alert" class="text-sm font-medium text-danger">{{ t('storefrontGate.failed') }}</p>
        <button
          type="button"
          class="inline-flex min-h-11 min-w-11 items-center justify-center rounded-md border border-input bg-card px-4 py-2 text-sm font-semibold text-foreground transition-[background-color,border-color] duration-[var(--ui-duration-fast)] hover:border-leaf hover:bg-secondary focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-ring"
          @click="check()"
        >
          {{ t('storefrontGate.retry') }}
        </button>
      </div>
    </main>

    <footer class="mx-auto flex w-full max-w-[56rem] flex-wrap items-center justify-center gap-x-2 gap-y-1 border-t border-border py-4 text-center text-xs text-muted-foreground">
      <i18n-t keypath="storefrontGate.poweredBy" tag="span">
        <template #provider>
          <a class="theme-link" href="https://www.cloudflare.com/products/turnstile/" target="_blank" rel="noopener noreferrer">Cloudflare Turnstile</a>
        </template>
      </i18n-t>
      <span class="inline-flex items-center gap-x-2">
        <span aria-hidden="true" class="text-muted-foreground">|</span>
        <a class="theme-link" href="https://www.cloudflare.com/privacypolicy/" target="_blank" rel="noopener noreferrer">
          {{ t('storefrontGate.privacy') }}
        </a>
      </span>
    </footer>
  </div>
</template>
