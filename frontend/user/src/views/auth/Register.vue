<template>
  <div class="theme-auth-page flex flex-col items-center justify-center bg-background text-foreground px-3 min-[360px]:px-4 pt-[76px] md:pt-[96px] pb-12 md:pb-16">
    <div class="w-full max-w-[496px]">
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
        <!-- Registration Closed State -->
        <div v-if="!registrationEnabled" class="py-4 text-center space-y-4">
          <p class="text-[13px] font-semibold text-leaf">{{ brandSiteName }}</p>
          <h1 class="text-2xl font-bold leading-[1.3] tracking-[-0.015em] text-foreground">
            {{ t('auth.register.title') }}
          </h1>
          <Alert class="text-start">
            <AlertCircle class="size-[18px]" :stroke-width="1.75" aria-hidden="true" />
            <AlertDescription>{{ t('auth.register.registrationDisabled') }}</AlertDescription>
          </Alert>
          <Button as-child variant="outline" size="lg" class="w-full">
            <router-link to="/auth/login">
              {{ t('auth.register.hasAccount') }}
            </router-link>
          </Button>
        </div>

        <!-- Registration Form -->
        <template v-else>
          <header class="mb-6">
            <p class="text-[13px] font-semibold text-leaf">{{ brandSiteName }}</p>
            <h1 class="mt-1.5 text-2xl font-bold leading-[1.3] tracking-[-0.015em] text-foreground text-balance">
              {{ t('auth.register.title') }}
            </h1>
            <p class="mt-1.5 text-sm leading-relaxed text-ink-secondary text-pretty">
              {{ t('auth.register.subtitle') }}
            </p>
          </header>

          <form class="space-y-5" @submit.prevent="handleRegister">
            <!-- Invite Code -->
            <FormField
              v-if="inviteOnlyEnabled"
              :label="t('auth.invite.codeLabel')"
              :hint="t('auth.invite.registerHint')"
              required
            >
              <template #icon>
                <Ticket class="size-4" :stroke-width="1.75" aria-hidden="true" />
              </template>
              <template #default="{ id, describedBy }">
                <Input
                  :id="id"
                  v-model="inviteCode"
                  type="text"
                  required
                  autocomplete="off"
                  :aria-describedby="describedBy"
                  :placeholder="t('auth.invite.codePlaceholder')"
                />
              </template>
            </FormField>

            <!-- Email / Domain Allowlist -->
            <FormField
              :label="t('auth.register.emailLabel')"
              :error="formValidation.getError('email')"
              :hint="emailHint"
            >
              <template #icon>
                <AtSign class="size-4" :stroke-width="1.75" aria-hidden="true" />
              </template>
              <template #default="{ id, hasError, describedBy }">
                <div
                  v-if="emailDomainSelectionRequired"
                  class="grid grid-cols-1 gap-2 sm:grid-cols-[minmax(0,1fr)_minmax(9.5rem,auto)]"
                >
                  <Input
                    :id="id"
                    v-model="emailLocalPart"
                    type="text"
                    required
                    autocomplete="username"
                    :aria-invalid="hasError || undefined"
                    :aria-describedby="describedBy"
                    :placeholder="t('auth.register.emailLocalPlaceholder')"
                    @blur="touchRegistrationEmail"
                  />
                  <Select v-model="selectedEmailDomain" @update:model-value="touchRegistrationEmail">
                    <SelectTrigger
                      class="w-full"
                      :aria-label="`${t('auth.register.emailLabel')} - ${t('auth.register.emailDomainSelectHint')}`"
                      :aria-invalid="hasError || undefined"
                      :aria-describedby="describedBy"
                    >
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem v-for="domain in allowedEmailDomains" :key="domain" :value="domain">
                        @{{ domain }}
                      </SelectItem>
                    </SelectContent>
                  </Select>
                </div>
                <Input
                  v-else
                  :id="id"
                  v-model="email"
                  type="email"
                  autocomplete="email"
                  required
                  :aria-invalid="hasError || undefined"
                  :aria-describedby="describedBy"
                  :placeholder="t('auth.register.emailPlaceholder')"
                  @blur="touchRegistrationEmail"
                />
              </template>
            </FormField>

            <!-- Password + Strength Meter -->
            <div>
              <FormField
                :label="t('auth.register.passwordLabel')"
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
                      autocomplete="new-password"
                      required
                      class="pr-[52px]"
                      :aria-invalid="hasError || undefined"
                      :aria-describedby="describedBy"
                      :placeholder="t('auth.register.passwordPlaceholder')"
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

              <div
                v-if="password && !formValidation.hasError('password')"
                class="mt-2 flex items-center gap-2.5"
                role="status"
                aria-live="polite"
              >
                <div class="flex flex-1 gap-1.5" aria-hidden="true">
                  <div
                    class="h-1.5 flex-1 rounded-full transition-colors duration-[var(--ui-duration-fast)]"
                    :class="passwordStrength === 'weak' ? 'bg-danger' : passwordStrength === 'medium' ? 'bg-warning' : 'bg-success'"
                  />
                  <div
                    class="h-1.5 flex-1 rounded-full transition-colors duration-[var(--ui-duration-fast)]"
                    :class="passwordStrength === 'medium' ? 'bg-warning' : passwordStrength === 'strong' ? 'bg-success' : 'bg-muted'"
                  />
                  <div
                    class="h-1.5 flex-1 rounded-full transition-colors duration-[var(--ui-duration-fast)]"
                    :class="passwordStrength === 'strong' ? 'bg-success' : 'bg-muted'"
                  />
                </div>
                <span
                  class="shrink-0 text-xs font-semibold"
                  :class="passwordStrength === 'weak' ? 'text-danger' : passwordStrength === 'medium' ? 'text-warning' : 'text-success'"
                >
                  {{ t(`formValidation.passwordStrength.${passwordStrength}`) }}
                </span>
              </div>
            </div>

            <!-- Captcha -->
            <div v-if="registerCaptchaEnabled">
              <p class="mb-2 flex items-center gap-1.5 text-sm font-semibold text-foreground">
                <ShieldCheck class="size-4 shrink-0 text-muted-foreground" :stroke-width="1.75" aria-hidden="true" />
                <span>{{ t('auth.common.captchaLabel') }}</span>
              </p>
              <ImageCaptcha
                v-if="captchaProvider === 'image'"
                ref="imageCaptchaRef"
                v-model="captchaPayload"
                :disabled="sending || userAuthStore.loading"
                @config-stale="handleCaptchaConfigStale"
              />
              <TurnstileCaptcha
                v-else-if="captchaProvider === 'turnstile'"
                ref="turnstileRef"
                v-model="turnstileToken"
                :site-key="turnstileSiteKey"
              />
            </div>

            <!-- Email Verification Code -->
            <FormField
              v-if="emailVerificationEnabled"
              :label="t('auth.register.codeLabel')"
            >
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
                    :placeholder="t('auth.register.codePlaceholder')"
                  />
                  <Button
                    type="button"
                    variant="outline"
                    class="w-full shrink-0 whitespace-nowrap font-mono tabular-nums sm:w-auto sm:min-w-[120px]"
                    :disabled="sending || userAuthStore.loading || countdown > 0 || !captchaReady"
                    @click="handleSendCode"
                  >
                    {{ countdown > 0 ? t('auth.common.countdown', { seconds: countdown }) : t('auth.common.sendCode') }}
                  </Button>
                </div>
              </template>
            </FormField>

            <!-- Agreement -->
            <label class="flex min-h-11 cursor-pointer items-start gap-3 rounded-md border border-border bg-secondary/60 px-4 py-3 text-sm text-ink-secondary">
              <input
                v-model="agreed"
                type="checkbox"
                class="mt-0.5 size-5 shrink-0 rounded-[5px] border-input accent-primary"
              />
              <span class="min-w-0 leading-6">
                {{ t('auth.register.agreementPrefix') }}
                <router-link to="/privacy" target="_blank" rel="noopener noreferrer" class="theme-link font-medium">
                  {{ t('footer.privacy') }}
                </router-link>
                {{ t('auth.register.agreementAnd') }}
                <router-link to="/terms" target="_blank" rel="noopener noreferrer" class="theme-link font-medium">
                  {{ t('footer.terms') }}
                </router-link>
              </span>
            </label>

            <Alert v-if="error" variant="destructive">
              <AlertCircle class="size-[18px]" :stroke-width="1.75" aria-hidden="true" />
              <AlertDescription class="min-w-0 [overflow-wrap:anywhere]">{{ error }}</AlertDescription>
            </Alert>

            <Button
              type="submit"
              size="lg"
              :disabled="userAuthStore.loading || sending || !agreed || !captchaReady"
              class="w-full"
            >
              <UserPlus v-if="!userAuthStore.loading" class="size-[18px]" :stroke-width="1.75" aria-hidden="true" />
              <span>{{ userAuthStore.loading ? t('auth.register.creating') : t('auth.register.create') }}</span>
            </Button>
          </form>
        </template>
      </Card>

      <!-- Login Footer Link -->
      <div class="mt-4 text-center">
        <router-link
          :to="loginLink"
          class="theme-link inline-flex min-h-11 items-center text-sm font-medium"
        >
          {{ t('auth.register.hasAccount') }}
        </router-link>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import ImageCaptcha from '../../components/captcha/ImageCaptcha.vue'
import TurnstileCaptcha from '../../components/captcha/TurnstileCaptcha.vue'
import FormField from '../../components/FormField.vue'
import {
  AlertCircle, ArrowLeft, AtSign, Eye, EyeOff, Lock, ShieldCheck, Ticket, UserPlus,
} from 'lucide-vue-next'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { useRegister } from '../../composables/useRegister'

const { t } = useI18n()

const {
  userAuthStore, brandSiteName,
  email, emailLocalPart, selectedEmailDomain, password, showPassword, code, agreed, inviteCode, inviteOnlyEnabled, loginLink,
  passwordStrength, error, sending, countdown,
  captchaPayload, turnstileToken, imageCaptchaRef, turnstileRef,
  captchaReady, captchaProvider, registerCaptchaEnabled, turnstileSiteKey,
  registrationEnabled, emailVerificationEnabled,
  emailDomainAllowlistEnabled, allowedEmailDomains, allowedEmailDomainsText, emailDomainSelectionRequired,
  touchRegistrationEmail, formValidation, handleCaptchaConfigStale, handleSendCode, handleRegister,
} = useRegister()

const emailHint = computed(() => {
  if (emailDomainSelectionRequired.value) {
    return t('auth.register.emailDomainSelectHint')
  }
  if (emailDomainAllowlistEnabled.value) {
    return allowedEmailDomains.value.length > 0
      ? t('auth.register.allowedEmailDomainsHint', { domains: allowedEmailDomainsText.value })
      : t('auth.register.noAllowedEmailDomainsHint')
  }
  return undefined
})

// imageCaptchaRef / turnstileRef 仅通过字符串模板 ref 绑定，显式标记避免 noUnusedLocals 误报。
void imageCaptchaRef
void turnstileRef
</script>
