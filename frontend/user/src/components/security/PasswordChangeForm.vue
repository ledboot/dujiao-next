<template>
  <div
    class="yunyou-ticket-panel rounded-2xl border border-border bg-card p-5 shadow-sm sm:p-6 classic:rounded-[14px] classic:border-[var(--yy-edge)] classic:bg-[var(--yy-panel)] classic:p-[var(--yy-block)_var(--yy-pad)] classic:sm:p-[var(--yy-block)_var(--yy-pad)] classic:shadow-[var(--yy-lift)]"
  >
    <div class="classic:border-b classic:border-dashed classic:border-[var(--yy-rule)] classic:pb-3.5">
      <h3 class="text-lg font-bold text-foreground classic:text-[18px] classic:leading-[25px]">
        <span class="yunyou-kicker" data-heading>
          {{ requiresOldPassword ? t('personalCenter.security.passwordTitle') : t('personalCenter.security.setPasswordTitle') }}
        </span>
      </h3>
      <p class="mt-1 text-sm text-ink-secondary">
        {{ requiresOldPassword ? t('personalCenter.security.passwordSubtitle') : t('personalCenter.security.setPasswordSubtitle') }}
      </p>
    </div>

    <form class="mt-5 space-y-5 classic:mt-4" @submit.prevent="$emit('submit')">
      <div v-if="requiresOldPassword">
        <Label class="mb-2 block text-sm font-semibold classic:mb-1.5 classic:text-[14px] classic:leading-[20px]">
          {{ t('personalCenter.security.currentPasswordLabel') }}
        </Label>
        <Input
          :model-value="oldPassword"
          @update:model-value="(v) => $emit('update:oldPassword', String(v))"
          type="password"
          autocomplete="current-password"
          :placeholder="t('personalCenter.security.passwordPlaceholder')"
          class="min-h-11 text-base sm:text-sm classic:min-h-[46px] classic:rounded-[9px] classic:text-[16px] classic:md:text-[14px]"
        />
      </div>

      <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
        <div class="min-w-0">
          <Label class="mb-2 block text-sm font-semibold classic:mb-1.5 classic:text-[14px] classic:leading-[20px]">
            {{ t('personalCenter.security.newPasswordLabel') }}
          </Label>
          <Input
            :model-value="newPassword"
            @update:model-value="(v) => $emit('update:newPassword', String(v))"
            type="password"
            autocomplete="new-password"
            :placeholder="t('personalCenter.security.passwordPlaceholder')"
            class="min-h-11 text-base sm:text-sm classic:min-h-[46px] classic:rounded-[9px] classic:text-[16px] classic:md:text-[14px]"
          />
        </div>

        <div class="min-w-0">
          <Label class="mb-2 block text-sm font-semibold classic:mb-1.5 classic:text-[14px] classic:leading-[20px]">
            {{ t('personalCenter.security.confirmPasswordLabel') }}
          </Label>
          <Input
            :model-value="confirmPassword"
            @update:model-value="(v) => $emit('update:confirmPassword', String(v))"
            type="password"
            autocomplete="new-password"
            :placeholder="t('personalCenter.security.passwordPlaceholder')"
            class="min-h-11 text-base sm:text-sm classic:min-h-[46px] classic:rounded-[9px] classic:text-[16px] classic:md:text-[14px]"
          />
        </div>
      </div>

      <div class="border-t border-border pt-5 classic:border-dashed classic:border-[var(--yy-rule)] classic:pt-4">
        <Button
          type="submit"
          variant="outline"
          data-yy-action="soft"
          :disabled="changingPassword"
          class="min-h-11 font-semibold classic:min-h-[46px] classic:rounded-[10px]"
        >
          {{
            changingPassword
              ? (requiresOldPassword ? t('personalCenter.security.changePasswordSubmitting') : t('personalCenter.security.setPasswordSubmitting'))
              : (requiresOldPassword ? t('personalCenter.security.changePassword') : t('personalCenter.security.setPassword'))
          }}
        </Button>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'

const { t } = useI18n()

defineProps<{
  requiresOldPassword: boolean
  oldPassword: string
  newPassword: string
  confirmPassword: string
  changingPassword: boolean
}>()

defineEmits<{
  submit: []
  'update:oldPassword': [value: string]
  'update:newPassword': [value: string]
  'update:confirmPassword': [value: string]
}>()
</script>
