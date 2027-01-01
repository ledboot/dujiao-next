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
            {{ step === 'totp' ? t('auth.login.totp.title') : t('auth.login.title') }}
          </h1>
          <p class="mt-1.5 text-sm leading-relaxed text-ink-secondary text-pretty">
            {{ step === 'totp' ? t('auth.login.totp.subtitle') : t('auth.login.subtitle') }}
          </p>
        </header>

        <!-- TOTP / Recovery Code Step -->
        <form
          v-if="step === 'totp'"
          class="space-y-5"
          @submit.prevent="handleVerify2FA"
        >
          <div
            role="status"
            aria-live="polite"
            class="rounded-md border border-border bg-secondary px-4 py-2.5 text-center font-mono text-[13px] font-medium tabular-nums text-ink-secondary"
          >
            {{ t('auth.login.totp.countdown', { seconds: challengeRemainingSeconds }) }}
          </div>

          <FormField
            v-if="totpMode === 'code'"
            :label="t('auth.login.totp.codeLabel')"
          >
            <template #default="{ id }">
              <Input
                :id="id"
                v-model="totpCode"
                inputmode="numeric"
                autocomplete="one-time-code"
                maxlength="6"
                class="text-center font-mono tracking-[0.35em]"
                :placeholder="t('auth.login.totp.codePlaceholder')"
              />
            </template>
          </FormField>

          <FormField
            v-else
            :label="t('auth.login.totp.recoveryLabel')"
          >
            <template #default="{ id }">
              <Input
                :id="id"
                v-model="recoveryCode"
                autocomplete="off"
                class="font-mono"
                :placeholder="t('auth.login.totp.recoveryPlaceholder')"
              />
            </template>
          </FormField>

          <div class="text-center">
            <Button
              type="button"
              variant="link"
              size="sm"
              @click="totpMode = totpMode === 'code' ? 'recovery' : 'code'"
            >
              {{ totpMode === 'code' ? t('auth.login.totp.useRecovery') : t('auth.login.totp.useCode') }}
            </Button>
          </div>

          <Alert v-if="error" variant="destructive">
            <AlertCircle class="size-[18px]" :stroke-width="1.75" aria-hidden="true" />
            <AlertDescription class="min-w-0 [overflow-wrap:anywhere]">{{ error }}</AlertDescription>
          </Alert>

          <Button type="submit" size="lg" :disabled="userAuthStore.loading" class="w-full">
            {{ userAuthStore.loading ? t('auth.login.totp.verifying') : t('auth.login.totp.submit') }}
          </Button>

          <Button
            type="button"
            variant="ghost"
            size="sm"
            class="w-full text-ink-secondary hover:text-foreground"
            @click="cancel2FA"
          >
            {{ t('auth.login.totp.cancel') }}
          </Button>
        </form>

        <!-- Email + Password & Third-Party Step -->
        <form
          v-else
          class="space-y-5"
          @submit.prevent="handleLogin"
        >
          <FormField
            :label="t('auth.login.emailLabel')"
            :error="formValidation.getError('email')"
          >
            <template #icon>
              <AtSign class="size-4" :stroke-width="1.75" aria-hidden="true" />
            </template>
            <template #default="{ id, hasError, describedBy }">
              <Input
                :id="id"
                v-model="email"
                type="email"
                autocomplete="email"
                required
                :aria-invalid="hasError || undefined"
                :aria-describedby="describedBy"
                :placeholder="t('auth.login.emailPlaceholder')"
                @blur="formValidation.touchField('email', email)"
              />
            </template>
          </FormField>

          <FormField
            :label="t('auth.login.passwordLabel')"
            :error="formValidation.getError('password')"
          >
            <template #icon>
              <Lock class="size-4" :stroke-width="1.75" aria-hidden="true" />
            </template>
            <template #default="{ id, hasError, describedBy }">
              <div class="relative">
                <Input
                  :id="id"
                  v-model="password"
                  :type="showPassword ? 'text' : 'password'"
                  autocomplete="current-password"
                  required
                  class="pr-[52px]"
                  :aria-invalid="hasError || undefined"
                  :aria-describedby="describedBy"
                  :placeholder="t('auth.login.passwordPlaceholder')"
                  @blur="formValidation.touchField('password', password)"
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

          <div v-if="loginCaptchaEnabled">
            <p class="mb-2 flex items-center gap-1.5 text-sm font-semibold text-foreground">
              <ShieldCheck class="size-4 shrink-0 text-muted-foreground" :stroke-width="1.75" aria-hidden="true" />
              <span>{{ t('auth.common.captchaLabel') }}</span>
            </p>
            <ImageCaptcha
              v-if="captchaProvider === 'image'"
              ref="imageCaptchaRef"
              v-model="captchaPayload"
              :disabled="userAuthStore.loading"
              @config-stale="handleCaptchaConfigStale"
            />
            <TurnstileCaptcha
              v-else-if="captchaProvider === 'turnstile'"
              ref="turnstileRef"
              v-model="turnstileToken"
              :site-key="turnstileSiteKey"
            />
          </div>

          <div class="flex flex-wrap items-center justify-between gap-2">
            <label class="inline-flex min-h-11 cursor-pointer items-center gap-2.5 text-sm text-ink-secondary">
              <input
                v-model="rememberMe"
                type="checkbox"
                class="size-5 shrink-0 rounded-[5px] border-input accent-primary"
              />
              <span>{{ t('auth.login.rememberMe') }}</span>
            </label>
            <router-link
              v-if="emailVerificationEnabled"
              to="/auth/forgot"
              class="theme-link inline-flex min-h-11 items-center text-sm font-medium"
            >
              {{ t('auth.login.forgot') }}
            </router-link>
          </div>

          <Alert
            v-if="info"
            class="border-success/35 bg-success-soft text-success"
          >
            <CheckCircle2 class="size-[18px]" :stroke-width="1.75" aria-hidden="true" />
            <AlertDescription class="min-w-0 [overflow-wrap:anywhere]">{{ info }}</AlertDescription>
          </Alert>

          <Alert v-if="error" variant="destructive">
            <AlertCircle class="size-[18px]" :stroke-width="1.75" aria-hidden="true" />
            <AlertDescription class="min-w-0 [overflow-wrap:anywhere]">{{ error }}</AlertDescription>
          </Alert>

          <Button
            type="submit"
            size="lg"
            :disabled="userAuthStore.loading || !captchaReady"
            class="w-full"
          >
            <LogIn v-if="!userAuthStore.loading" class="size-[18px]" :stroke-width="1.75" aria-hidden="true" />
            <span>{{ userAuthStore.loading ? t('auth.login.submitting') : t('auth.login.submit') }}</span>
          </Button>

          <!-- Third-Party Auth -->
          <div v-if="showThirdPartyLogin" class="space-y-4 pt-2">
            <div class="flex items-center gap-3 text-xs font-medium text-muted-foreground">
              <span class="h-px flex-1 bg-border" aria-hidden="true" />
              <span>{{ t('auth.login.socialOr') }}</span>
              <span class="h-px flex-1 bg-border" aria-hidden="true" />
            </div>

            <div class="space-y-3">
              <div v-if="showTelegramWidget" class="space-y-2">
                <div ref="telegramWidgetRef" class="flex justify-center overflow-x-auto" />
                <p class="text-center text-[13px] text-muted-foreground text-pretty">
                  {{ t('auth.login.telegramHint') }}
                </p>
              </div>
              <div v-else-if="showTelegramOidc" class="space-y-2">
                <Button type="button" variant="outline" size="lg" class="w-full" @click="startTelegramOidc">
                  {{ t('auth.login.telegramOidcButton') }}
                </Button>
                <p class="text-center text-[13px] text-muted-foreground text-pretty">
                  {{ t('auth.login.telegramOidcHint') }}
                </p>
              </div>
              <div v-else-if="showMiniAppLoginHint" class="space-y-2">
                <p class="text-center text-[13px] text-muted-foreground text-pretty">
                  {{ attemptingMiniAppLogin ? t('auth.login.telegramMiniAppLoggingIn') : t('auth.login.telegramMiniAppHint') }}
                </p>
              </div>
              <div v-if="showGoogleLogin" class="space-y-2">
                <GoogleIdentityButton
                  :client-id="googleClientID"
                  :locale="googleButtonLocale"
                  :ux-mode="googleIdentityUXMode"
                  :login-uri="googleRedirectLoginURI"
                  :prepare-redirect="prepareGoogleRedirectLogin"
                  :disabled="userAuthStore.loading"
                  :loading-label="t('auth.login.googleLoading')"
                  @credential="handleGoogleCredential"
                  @error="handleGoogleScriptError"
                />
                <p class="text-center text-[13px] text-muted-foreground text-pretty">
                  {{ t('auth.login.googleHint') }}
                </p>
              </div>
            </div>
          </div>

          <div v-if="showTelegramMiniAppEntry" class="space-y-2 border-t border-border pt-4">
            <p class="text-center text-[13px] text-muted-foreground text-pretty">
              {{ t('auth.login.telegramMiniAppEntryHint') }}
            </p>
            <Button type="button" variant="secondary" size="lg" class="w-full" @click="openTelegramMiniAppEntry">
              {{ t('auth.login.telegramMiniAppEntryAction') }}
            </Button>
          </div>
        </form>
      </Card>

      <!-- Register Footer Link -->
      <div v-if="registrationEnabled" class="mt-4 text-center">
        <router-link
          :to="registerLink"
          class="theme-link inline-flex min-h-11 items-center text-sm font-medium"
        >
          {{ t('auth.login.noAccount') }}
        </router-link>
        <p v-if="inviteOnlyEnabled" class="mt-1 text-[13px] text-muted-foreground text-pretty">
          {{ t('auth.login.inviteOnlyHint') }}
        </p>
      </div>
    </div>

    <InviteCodeDialog @success="continueAfterLogin" />
  </div>
</template>

<script setup lang="ts">
import ImageCaptcha from '../../components/captcha/ImageCaptcha.vue'
import TurnstileCaptcha from '../../components/captcha/TurnstileCaptcha.vue'
import FormField from '../../components/FormField.vue'
import GoogleIdentityButton from '../../components/auth/GoogleIdentityButton.vue'
import InviteCodeDialog from '../../components/InviteCodeDialog.vue'
import { useI18n } from 'vue-i18n'
import {
  AlertCircle, ArrowLeft, AtSign, CheckCircle2, Eye, EyeOff, Lock, LogIn, ShieldCheck,
} from 'lucide-vue-next'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { useLogin } from '../../composables/useLogin'

const { t } = useI18n()

const {
  userAuthStore, brandSiteName,
  email, password, showPassword, rememberMe,
  step, totpMode, totpCode, recoveryCode, challengeRemainingSeconds, handleVerify2FA, cancel2FA,
  error, info, formValidation,
  captchaReady, loginCaptchaEnabled, captchaProvider, captchaPayload, turnstileToken, turnstileSiteKey,
  imageCaptchaRef, turnstileRef, handleCaptchaConfigStale,
  registrationEnabled, emailVerificationEnabled, inviteOnlyEnabled, registerLink, continueAfterLogin,
  showTelegramWidget, telegramWidgetRef, showTelegramOidc, startTelegramOidc,
  showMiniAppLoginHint, attemptingMiniAppLogin, showTelegramMiniAppEntry, openTelegramMiniAppEntry,
  googleClientID, googleButtonLocale, googleIdentityUXMode, googleRedirectLoginURI,
  prepareGoogleRedirectLogin, showGoogleLogin, showThirdPartyLogin,
  handleGoogleCredential, handleGoogleScriptError,
  handleLogin,
} = useLogin()

// 以下三个引用仅通过模板字符串 ref 绑定（相关逻辑在 composable 内），
// vue-tsc 不将字符串模板 ref 计为使用，这里显式标记避免 noUnusedLocals 误报。
void imageCaptchaRef
void turnstileRef
void telegramWidgetRef
</script>
