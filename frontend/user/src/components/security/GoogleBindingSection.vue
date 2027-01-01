<template>
  <div
    class="mb-5 rounded-2xl border border-border bg-secondary/40 p-4 sm:p-5 classic:mb-0 classic:rounded-[12px] classic:border-[var(--yy-edge)] classic:bg-secondary/40 classic:p-4 classic:sm:p-4"
  >
    <div class="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between classic:flex-row classic:flex-wrap classic:items-start classic:justify-between">
      <div class="min-w-0 classic:flex-1">
        <h3 class="text-base font-semibold text-foreground classic:text-[15px] classic:font-bold">{{ t('personalCenter.security.googleTitle') }}</h3>
        <p class="mt-1 text-sm text-ink-secondary">
          {{ googleEnabled ? t('personalCenter.security.googleSubtitle') : t('personalCenter.security.googleDisabledTip') }}
        </p>
      </div>
      <Badge :variant="googleBound ? 'success' : 'warning'" size="sm" class="self-start sm:self-center classic:shrink-0 classic:rounded-full">
        {{ googleBound ? t('personalCenter.security.googleBound') : t('personalCenter.security.googleUnbound') }}
      </Badge>
    </div>

    <div v-if="loadingGoogleBinding" class="mt-4 rounded-md border border-dashed border-hairline-strong px-4 py-4 text-sm text-ink-secondary classic:rounded-[10px] classic:border-[var(--yy-rule)]" role="status">
      {{ t('personalCenter.security.googleLoading') }}
    </div>

    <div v-else-if="googleBound" class="mt-4 space-y-4 rounded-md border border-border bg-card p-4 classic:rounded-[10px] classic:border-[var(--yy-edge)]">
      <div class="flex min-w-0 items-center gap-3">
        <img
          v-if="avatarUrl"
          :src="avatarUrl"
          :alt="t('personalCenter.security.googleAvatarAlt')"
          class="theme-img-edge h-11 w-11 shrink-0 rounded-full object-cover classic:h-9 classic:w-9"
        />
        <div v-else class="flex h-11 w-11 shrink-0 items-center justify-center rounded-full border border-border bg-secondary text-sm font-bold text-foreground classic:h-9 classic:w-9">
          G
        </div>
        <div class="min-w-0">
          <p class="text-sm font-semibold text-foreground [overflow-wrap:anywhere]">{{ googleDisplayName }}</p>
          <p v-if="email" class="text-xs text-ink-secondary [overflow-wrap:anywhere]">{{ email }}</p>
          <p class="font-mono text-xs text-muted-foreground [overflow-wrap:anywhere]">
            {{ t('personalCenter.security.googleBindID', { id: providerUserId }) }}
          </p>
        </div>
      </div>
      <p class="text-xs text-muted-foreground classic:[overflow-wrap:anywhere]">
        {{ t('personalCenter.security.googleBindTime', { time: formattedAuthAt }) }}
      </p>
      <Button
        type="button"
        variant="outline"
        size="sm"
        data-yy-action="soft"
        :class="!canUnbindGoogle ? 'classic:mb-2!' : ''"
        :disabled="unbindingGoogle || !canUnbindGoogle"
        @click="$emit('unbind')"
      >
        {{ unbindingGoogle ? t('personalCenter.security.googleUnbinding') : t('personalCenter.security.googleUnbind') }}
      </Button>
      <p v-if="!canUnbindGoogle" class="text-xs text-muted-foreground">
        {{ t('personalCenter.security.googleUnbindDisabledTip') }}
      </p>
    </div>

    <div v-else class="mt-4 space-y-3">
      <p class="text-sm text-ink-secondary">
        {{
          !googleEnabled
            ? t('personalCenter.security.googleDisabledTip')
            : isTelegramMiniApp
              ? t('personalCenter.security.googleMiniAppUnavailable')
              : t('personalCenter.security.googleUnboundTip')
        }}
      </p>
      <GoogleIdentityButton
        v-if="googleEnabled && !isTelegramMiniApp"
        :client-id="clientId"
        :locale="locale"
        text="continue_with"
        :ux-mode="googleUxMode"
        :login-uri="googleLoginUri"
        :prepare-redirect="prepareRedirect"
        :disabled="bindingGoogle"
        :loading-label="t('personalCenter.security.googleButtonLoading')"
        @credential="$emit('credential', $event)"
        @error="$emit('scriptError')"
      />
      <p v-if="bindingGoogle" class="text-xs text-ink-secondary" role="status">
        {{ t('personalCenter.security.googleBinding') }}
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import GoogleIdentityButton from '../auth/GoogleIdentityButton.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import type { GoogleRedirectPreparedIntent } from '../../utils/googleRedirect'

const { t } = useI18n()

defineProps<{
  googleEnabled: boolean
  googleBound: boolean
  loadingGoogleBinding: boolean
  clientId: string
  locale: string
  avatarUrl: string
  googleDisplayName: string
  email: string
  providerUserId: string
  formattedAuthAt: string
  bindingGoogle: boolean
  unbindingGoogle: boolean
  canUnbindGoogle: boolean
  isTelegramMiniApp: boolean
  googleUxMode: 'popup' | 'redirect'
  googleLoginUri: string
  prepareRedirect: () => Promise<GoogleRedirectPreparedIntent>
}>()

defineEmits<{
  credential: [credential: string]
  scriptError: []
  unbind: []
}>()
</script>
