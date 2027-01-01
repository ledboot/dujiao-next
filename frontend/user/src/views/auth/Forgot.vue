<template>
  <div class="theme-auth-page flex flex-col items-center justify-center bg-background text-foreground px-3 min-[360px]:px-4 pt-[76px] md:pt-[96px] pb-12 md:pb-16">
    <div class="w-full max-w-[448px]">
      <!-- Top Back Action -->
      <div class="mb-3 flex items-center justify-between gap-2">
        <Button as-child variant="ghost" size="sm" class="-ml-2 text-ink-secondary hover:text-foreground">
          <router-link to="/">
            <ArrowLeft class="size-4" :stroke-width="1.75" aria-hidden="true" />
            <span>{{ t('auth.login.backHome') }}</span>
          </router-link>
        </Button>
      </div>

      <Card class="w-full px-4 py-6 min-[360px]:p-6 sm:p-8">
        <!-- Header -->
        <header class="mb-6">
          <p class="text-[13px] font-semibold text-leaf">{{ brandSiteName }}</p>
          <h1 class="mt-1.5 text-2xl font-bold leading-[1.3] tracking-[-0.015em] text-foreground text-balance">
            {{ t('auth.forgot.title') }}
          </h1>
          <p class="mt-1.5 text-sm leading-relaxed text-ink-secondary text-pretty">
            {{ t('auth.forgot.subtitle') }}
          </p>
        </header>

        <!-- Disabled State -->
        <div v-if="!emailVerificationEnabled" class="space-y-4">
          <Alert variant="destructive">
            <AlertCircle class="size-[18px]" :stroke-width="1.75" aria-hidden="true" />
            <AlertDescription class="min-w-0 [overflow-wrap:anywhere]">
              {{ t('auth.forgot.disabled') }}
            </AlertDescription>
          </Alert>
          <Button as-child variant="outline" size="lg" class="w-full">
            <router-link to="/auth/login">
              {{ t('auth.forgot.backLogin') }}
            </router-link>
          </Button>
        </div>

        <!-- Reset Password Form -->
        <form v-else class="space-y-5" @submit.prevent="handleReset">
          <FormField :label="t('auth.forgot.emailLabel')">
            <template #icon>
              <AtSign class="size-4" :stroke-width="1.75" aria-hidden="true" />
            </template>
            <template #default="{ id }">
              <Input
                :id="id"
                v-model="email"
                type="email"
                autocomplete="email"
                required
                :placeholder="t('auth.forgot.emailPlaceholder')"
              />
            </template>
          </FormField>

          <div v-if="sendCodeCaptchaEnabled">
            <p class="mb-2 flex items-center gap-1.5 text-sm font-semibold text-foreground">
              <ShieldCheck class="size-4 shrink-0 text-muted-foreground" :stroke-width="1.75" aria-hidden="true" />
              <span>{{ t('auth.common.captchaLabel') }}</span>
            </p>
            <ImageCaptcha
              v-if="captchaProvider === 'image'"
              ref="imageCaptchaRef"
              v-model="captchaPayload"
              :disabled="sending || countdown > 0"
              @config-stale="handleCaptchaConfigStale"
            />
            <TurnstileCaptcha
              v-else-if="captchaProvider === 'turnstile'"
              ref="turnstileRef"
              v-model="turnstileToken"
              :site-key="turnstileSiteKey"
            />
          </div>

          <FormField :label="t('auth.forgot.codeLabel')">
            <template #icon>
              <ShieldCheck class="size-4" :stroke-width="1.75" aria-hidden="true" />
            </template>
            <template #default="{ id }">
              <div class="flex flex-col gap-2 sm:flex-row">
                <Input
                  :id="id"
                  v-model="code"
                  type="text"
                  autocomplete="one-time-code"
                  required
                  class="min-w-0 flex-1"
                  :placeholder="t('auth.forgot.codePlaceholder')"
                />
                <Button
                  type="button"
                  variant="outline"
                  class="w-full shrink-0 whitespace-nowrap font-mono tabular-nums sm:w-auto sm:min-w-[120px]"
                  :disabled="sending || countdown > 0"
                  @click="handleSendCode"
                >
                  {{ countdown > 0 ? t('auth.common.countdown', { seconds: countdown }) : t('auth.common.sendCode') }}
                </Button>
              </div>
            </template>
          </FormField>

          <FormField :label="t('auth.forgot.newPasswordLabel')">
            <template #icon>
              <KeyRound class="size-4" :stroke-width="1.75" aria-hidden="true" />
            </template>
            <template #default="{ id }">
              <div class="relative">
                <Input
                  :id="id"
                  v-model="newPassword"
                  :type="showPassword ? 'text' : 'password'"
                  autocomplete="new-password"
                  required
                  class="pr-[52px]"
                  :placeholder="t('auth.forgot.newPasswordPlaceholder')"
                />
                <button
                  type="button"
                  class="absolute right-0 top-1/2 inline-flex size-11 -translate-y-1/2 items-center justify-center rounded-md text-muted-foreground transition-colors duration-[var(--ui-duration-fast)] hover:text-foreground"
                  :aria-label="showPassword ? t('auth.common.hidePassword') : t('auth.common.showPassword')"
                  @click="showPassword = !showPassword"
                >
                  <EyeOff v-if="showPassword" class="size-[18px]" :stroke-width="1.75" aria-hidden="true" />
                  <Eye v-else class="size-[18px]" :stroke-width="1.75" aria-hidden="true" />
                </button>
              </div>
            </template>
          </FormField>

          <Alert v-if="error" variant="destructive">
            <AlertCircle class="size-[18px]" :stroke-width="1.75" aria-hidden="true" />
            <AlertDescription class="min-w-0 [overflow-wrap:anywhere]">{{ error }}</AlertDescription>
          </Alert>

          <Button type="submit" size="lg" :disabled="userAuthStore.loading" class="w-full">
            <RotateCw v-if="!userAuthStore.loading" class="size-[18px]" :stroke-width="1.75" aria-hidden="true" />
            <span>{{ userAuthStore.loading ? t('auth.forgot.submitting') : t('auth.forgot.submit') }}</span>
          </Button>
        </form>
      </Card>

      <!-- Back to Login -->
      <div class="mt-4 text-center">
        <router-link
          to="/auth/login"
          class="theme-link inline-flex min-h-11 items-center text-sm font-medium"
        >
          {{ t('auth.forgot.backLogin') }}
        </router-link>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import ImageCaptcha from '../../components/captcha/ImageCaptcha.vue'
import TurnstileCaptcha from '../../components/captcha/TurnstileCaptcha.vue'
import FormField from '../../components/FormField.vue'
import {
  AlertCircle, ArrowLeft, AtSign, Eye, EyeOff, KeyRound, RotateCw, ShieldCheck,
} from 'lucide-vue-next'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { useForgot } from '../../composables/useForgot'

const { t } = useI18n()
const showPassword = ref(false)

const {
  userAuthStore, brandSiteName, emailVerificationEnabled,
  email, code, newPassword, error, sending, countdown,
  captchaPayload, turnstileToken, imageCaptchaRef, turnstileRef,
  captchaProvider, sendCodeCaptchaEnabled, turnstileSiteKey,
  handleCaptchaConfigStale, handleSendCode, handleReset,
} = useForgot()

// imageCaptchaRef / turnstileRef 仅通过字符串模板 ref 绑定，显式标记避免 noUnusedLocals 误报。
void imageCaptchaRef
void turnstileRef
</script>
