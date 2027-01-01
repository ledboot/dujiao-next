<template>
  <div class="theme-auth-page flex items-center justify-center bg-background text-foreground px-4 pt-[76px] md:pt-[96px] pb-12 md:pb-16">
    <Card class="w-full max-w-[448px] p-6 text-center sm:p-8">
      <div
        v-if="loading"
        role="status"
        aria-live="polite"
        aria-busy="true"
        class="flex flex-col items-center gap-3 py-4"
      >
        <div class="relative size-8" aria-hidden="true">
          <div class="absolute inset-0 rounded-full border-2 border-border" />
          <div class="absolute inset-0 rounded-full border-2 border-transparent border-t-primary motion-safe:animate-[spin_960ms_linear_infinite]" />
        </div>
        <p class="text-sm font-medium text-foreground text-pretty">
          {{ t('auth.googleCallback.processing') }}
        </p>
      </div>

      <div v-else-if="errMsg" class="space-y-4">
        <Alert variant="destructive" class="text-start">
          <AlertCircle class="size-[18px]" :stroke-width="1.75" aria-hidden="true" />
          <AlertDescription class="min-w-0 [overflow-wrap:anywhere]">{{ errMsg }}</AlertDescription>
        </Alert>
        <Button as-child variant="outline" size="lg" class="w-full">
          <RouterLink :to="retryPath">
            {{ t('auth.googleCallback.back') }}
          </RouterLink>
        </Button>
      </div>
    </Card>

    <InviteCodeDialog @success="continueAfterLogin" @cancel="cancelInvite" />
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { AlertCircle } from 'lucide-vue-next'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import InviteCodeDialog from '../../components/InviteCodeDialog.vue'
import { useGoogleRedirectCallback } from '../../composables/useGoogleRedirectCallback'

const { t } = useI18n()
const { loading, errMsg, retryPath, continueAfterLogin, cancelInvite } = useGoogleRedirectCallback()
</script>
