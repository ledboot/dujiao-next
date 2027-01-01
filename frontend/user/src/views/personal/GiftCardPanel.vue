<template>
  <div class="space-y-6 classic:space-y-[var(--yy-space)]">
    <div
      class="yunyou-ticket-panel rounded-2xl border border-border bg-card p-5 shadow-sm sm:p-6 classic:rounded-[14px] classic:border-[var(--yy-edge)] classic:bg-[var(--yy-panel)] classic:p-[var(--yy-block)_var(--yy-pad)] classic:sm:p-[var(--yy-block)_var(--yy-pad)] classic:shadow-[var(--yy-lift)]"
    >
      <PanelHeading :title="t('personalCenter.giftCard.title')" :description="t('personalCenter.giftCard.subtitle')" :icon="Gift">
        <template #actions>
          <Badge variant="accent" size="sm">{{ t('personalCenter.tabs.giftCard') }}</Badge>
        </template>
      </PanelHeading>

      <Alert v-if="panelAlert" class="mb-5" :variant="pageAlertVariant(panelAlert.level)" :class="pageAlertToneClass(panelAlert.level)">
        <AlertDescription>{{ panelAlert.message }}</AlertDescription>
      </Alert>

      <div
        v-if="lastRedeem"
        class="mb-6 rounded-lg border border-success/30 bg-success-soft p-4 classic:rounded-[12px] classic:border-dashed classic:border-[var(--yy-control)] classic:bg-[var(--yy-mint)]"
        role="status"
      >
        <div class="flex items-start gap-3">
          <div class="mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-success text-primary-foreground" aria-hidden="true">
            <Check class="h-4 w-4" />
          </div>
          <div class="min-w-0 flex-1 space-y-2">
            <h3 class="text-sm font-semibold text-success">{{ t('personalCenter.giftCard.successTitle') }}</h3>
            <div class="grid grid-cols-1 gap-2.5 text-sm sm:grid-cols-3">
              <div class="min-w-0">
                <div class="text-xs text-ink-secondary">{{ t('personalCenter.giftCard.successCode') }}</div>
                <div class="mt-0.5 font-mono font-semibold text-foreground [overflow-wrap:anywhere]">{{ String(lastRedeem.gift_card?.code || '-').toUpperCase() }}</div>
              </div>
              <div class="min-w-0">
                <div class="text-xs text-ink-secondary">{{ t('personalCenter.giftCard.successAmount') }}</div>
                <div class="mt-0.5 font-mono font-semibold tabular-nums whitespace-nowrap text-foreground">{{ redeemedAmountText }}</div>
              </div>
              <div class="min-w-0">
                <div class="text-xs text-ink-secondary">{{ t('personalCenter.giftCard.successBalance') }}</div>
                <div class="mt-0.5 font-mono font-semibold tabular-nums whitespace-nowrap text-foreground">{{ currentBalanceText }}</div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <form class="max-w-[496px] space-y-4 classic:max-w-none" @submit.prevent="submitRedeem">
        <div>
          <Label class="mb-2 block text-sm font-semibold classic:mb-1.5 classic:text-[14px] classic:leading-[20px]">
            {{ t('personalCenter.giftCard.codeLabel') }}
          </Label>
          <Input
            v-model="redeemForm.code"
            type="text"
            maxlength="80"
            autocomplete="off"
            :placeholder="t('personalCenter.giftCard.codePlaceholder')"
            class="min-h-11 font-mono text-base sm:text-sm classic:h-12 classic:min-h-12 classic:max-w-[496px] classic:rounded-[9px] classic:text-[16px] classic:sm:text-[16px]"
          />
        </div>

        <div
          v-if="redeemCaptchaEnabled"
          class="rounded-md border border-border bg-secondary/40 px-4 py-3 classic:rounded-[10px] classic:border-[var(--yy-edge)] classic:bg-secondary/50"
        >
          <p class="text-xs font-semibold text-ink-secondary">{{ t('auth.common.captchaLabel') }}</p>
          <div class="mt-2">
            <ImageCaptcha
              v-if="captchaProvider === 'image'"
              ref="imageCaptchaRef"
              v-model="captchaPayload"
              :disabled="submitting"
              @config-stale="handleCaptchaConfigStale"
            />
            <TurnstileCaptcha
              v-else-if="captchaProvider === 'turnstile'"
              ref="turnstileRef"
              v-model="turnstileToken"
              :site-key="turnstileSiteKey"
            />
          </div>
        </div>

        <div class="flex flex-wrap items-center gap-3 pt-1 classic:border-t classic:border-dashed classic:border-[var(--yy-rule)] classic:pt-4">
          <Button type="submit" :disabled="submitting" class="min-h-11 px-5 font-semibold classic:min-h-[46px] classic:rounded-[10px]">
            {{ submitting ? t('personalCenter.giftCard.redeeming') : t('personalCenter.giftCard.redeemButton') }}
          </Button>
          <Button
            type="button"
            variant="outline"
            data-yy-action="soft"
            :disabled="submitting"
            class="min-h-11 font-semibold classic:min-h-[46px] classic:rounded-[10px]"
            @click="resetForm"
          >
            {{ t('personalCenter.giftCard.resetButton') }}
          </Button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { giftCardAPI, type CaptchaPayload, type GiftCardRedeemResult } from '../../api'
import { useAppStore } from '../../stores/app'
import { pageAlertVariant, pageAlertToneClass, type PageAlert } from '../../utils/alerts'
import ImageCaptcha from '../../components/captcha/ImageCaptcha.vue'
import TurnstileCaptcha from '../../components/captcha/TurnstileCaptcha.vue'
import { Check, Gift } from 'lucide-vue-next'
import PanelHeading from '../../components/shared/PanelHeading.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Label } from '@/components/ui/label'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'

const { t } = useI18n()
const appStore = useAppStore()

const redeemForm = reactive({
  code: '',
})
const submitting = ref(false)
const panelAlert = ref<PageAlert | null>(null)
const lastRedeem = ref<GiftCardRedeemResult | null>(null)

const captchaPayload = ref<CaptchaPayload>({})
const turnstileToken = ref('')
const imageCaptchaRef = ref<InstanceType<typeof ImageCaptcha> | null>(null)
const turnstileRef = ref<InstanceType<typeof TurnstileCaptcha> | null>(null)

const captchaConfig = computed(() => appStore.config?.captcha || null)
const captchaProvider = computed(() => String(captchaConfig.value?.provider || 'none'))
const redeemCaptchaEnabled = computed(() => {
  return !!captchaConfig.value?.scenes?.gift_card_redeem && captchaProvider.value !== 'none'
})
const turnstileSiteKey = computed(() => String(captchaConfig.value?.turnstile?.site_key || ''))

const redeemedAmountText = computed(() => {
  const rawAmount = String(lastRedeem.value?.wallet_delta || lastRedeem.value?.gift_card?.amount || '').trim()
  const currency = String(lastRedeem.value?.gift_card?.currency || appStore.config?.currency || 'CNY').trim()
  if (!rawAmount) return '-'
  return `${rawAmount} ${currency}`
})

const currentBalanceText = computed(() => {
  const balance = String(lastRedeem.value?.wallet?.balance || '').trim()
  const currency = String(lastRedeem.value?.gift_card?.currency || appStore.config?.currency || 'CNY').trim()
  if (!balance) return '-'
  return `${balance} ${currency}`
})

const getCaptchaPayload = (): CaptchaPayload | undefined => {
  if (!redeemCaptchaEnabled.value) return undefined
  if (captchaProvider.value === 'image') {
    return {
      captcha_id: captchaPayload.value.captcha_id || '',
      captcha_code: captchaPayload.value.captcha_code || '',
    }
  }
  if (captchaProvider.value === 'turnstile') {
    return {
      turnstile_token: turnstileToken.value || '',
    }
  }
  return undefined
}

const resetCaptcha = () => {
  captchaPayload.value = {}
  turnstileToken.value = ''
  imageCaptchaRef.value?.refresh()
  turnstileRef.value?.reset()
}

const resetForm = () => {
  redeemForm.code = ''
  panelAlert.value = null
  lastRedeem.value = null
  resetCaptcha()
}

const handleCaptchaConfigStale = async () => {
  await appStore.loadConfig(true)
  captchaPayload.value = {}
  turnstileToken.value = ''
}

const ensureCaptchaPassed = () => {
  if (!redeemCaptchaEnabled.value) return true
  if (captchaProvider.value === 'image') {
    return Boolean(captchaPayload.value.captcha_id && captchaPayload.value.captcha_code)
  }
  if (captchaProvider.value === 'turnstile') {
    return Boolean(turnstileToken.value)
  }
  return false
}

const submitRedeem = async () => {
  panelAlert.value = null
  const code = String(redeemForm.code || '').trim().toUpperCase()
  if (!code) {
    panelAlert.value = {
      level: 'warning',
      message: t('personalCenter.giftCard.errors.codeRequired'),
    }
    return
  }
  if (!ensureCaptchaPassed()) {
    panelAlert.value = {
      level: 'warning',
      message: t('auth.common.captchaRequired'),
    }
    return
  }

  submitting.value = true
  try {
    const response = await giftCardAPI.redeem({
      code,
      captcha_payload: getCaptchaPayload(),
    })
    const payload = response.data.data || ({} as GiftCardRedeemResult)
    lastRedeem.value = payload
    panelAlert.value = {
      level: 'success',
      message: t('personalCenter.giftCard.redeemSuccess', {
        amount: String(payload.wallet_delta || payload.gift_card?.amount || ''),
        currency: String(payload.gift_card?.currency || appStore.config?.currency || 'CNY'),
      }),
    }
    redeemForm.code = ''
    resetCaptcha()
  } catch (err: any) {
    panelAlert.value = {
      level: 'error',
      message: err?.message || t('personalCenter.giftCard.errors.redeemFailed'),
    }
    if (captchaProvider.value === 'image') {
      imageCaptchaRef.value?.refresh()
    }
    if (captchaProvider.value === 'turnstile') {
      turnstileRef.value?.reset()
      turnstileToken.value = ''
    }
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  if (!appStore.config) {
    void appStore.loadConfig()
  }
})
</script>
