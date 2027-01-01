<template>
  <form class="space-y-5" @submit.prevent="$emit('submit')">
    <div class="space-y-5 classic:grid classic:grid-cols-1 classic:gap-4 classic:space-y-0 classic:md:grid-cols-2">
      <div class="min-w-0">
        <Label class="mb-2 block text-sm font-semibold classic:mb-1.5 classic:text-[14px] classic:leading-[20px]">
          {{ t('personalCenter.security.currentEmailLabel') }}
        </Label>
        <Input
          :model-value="currentEmailDisplay"
          disabled
          class="min-h-11 text-base sm:text-sm classic:min-h-[46px] classic:rounded-[9px] classic:bg-muted classic:text-[16px] classic:text-muted-foreground classic:md:text-[14px]"
        />
        <p v-if="!requiresOldEmailCode" class="mt-2 text-xs text-muted-foreground">
          {{ t('personalCenter.security.bindOnlyTip') }}
        </p>
      </div>

      <div class="min-w-0">
        <Label class="mb-2 block text-sm font-semibold classic:mb-1.5 classic:text-[14px] classic:leading-[20px]">
          {{ t('personalCenter.security.newEmailLabel') }}
        </Label>
        <Input
          :model-value="newEmail"
          @update:model-value="(v) => $emit('update:newEmail', String(v))"
          type="email"
          :placeholder="t('personalCenter.security.newEmailPlaceholder')"
          class="min-h-11 text-base sm:text-sm classic:min-h-[46px] classic:rounded-[9px] classic:text-[16px] classic:md:text-[14px]"
        />
      </div>
    </div>

    <div class="grid grid-cols-1 gap-4" :class="requiresOldEmailCode ? 'lg:grid-cols-2' : ''">
      <div v-if="requiresOldEmailCode" class="min-w-0">
        <Label class="mb-2 block text-sm font-semibold classic:mb-1.5 classic:text-[14px] classic:leading-[20px]">
          {{ t('personalCenter.security.oldCodeLabel') }}
        </Label>
        <div class="flex flex-col gap-2 sm:flex-row classic:grid classic:grid-cols-1 classic:gap-2 classic:min-[360px]:grid-cols-[minmax(0,1fr)_auto]">
          <Input
            :model-value="oldCode"
            @update:model-value="(v) => $emit('update:oldCode', String(v))"
            :placeholder="t('personalCenter.security.codePlaceholder')"
            class="min-h-11 min-w-0 flex-1 text-base sm:text-sm classic:min-h-[46px] classic:rounded-[9px] classic:text-[16px] classic:md:text-[14px]"
          />
          <Button
            type="button"
            variant="outline"
            size="sm"
            data-yy-action="soft"
            class="min-h-11 shrink-0 whitespace-nowrap classic:min-h-[46px] classic:rounded-[10px]"
            :class="oldCodeCooldown > 0 ? 'classic:font-mono classic:tabular-nums' : ''"
            :disabled="sendingCode || oldCodeCooldown > 0"
            @click="$emit('sendOldCode')"
          >
            {{ oldCodeCooldown > 0 ? t('personalCenter.security.countdown', { seconds: oldCodeCooldown }) : t('personalCenter.security.sendOldCode') }}
          </Button>
        </div>
      </div>

      <div class="min-w-0">
        <Label class="mb-2 block text-sm font-semibold classic:mb-1.5 classic:text-[14px] classic:leading-[20px]">
          {{ t('personalCenter.security.newCodeLabel') }}
        </Label>
        <div class="flex flex-col gap-2 sm:flex-row classic:grid classic:grid-cols-1 classic:gap-2 classic:min-[360px]:grid-cols-[minmax(0,1fr)_auto]">
          <Input
            :model-value="newCode"
            @update:model-value="(v) => $emit('update:newCode', String(v))"
            :placeholder="t('personalCenter.security.codePlaceholder')"
            class="min-h-11 min-w-0 flex-1 text-base sm:text-sm classic:min-h-[46px] classic:rounded-[9px] classic:text-[16px] classic:md:text-[14px]"
          />
          <Button
            type="button"
            variant="outline"
            size="sm"
            data-yy-action="soft"
            class="min-h-11 shrink-0 whitespace-nowrap classic:min-h-[46px] classic:rounded-[10px]"
            :class="newCodeCooldown > 0 ? 'classic:font-mono classic:tabular-nums' : ''"
            :disabled="sendingCode || newCodeCooldown > 0"
            @click="$emit('sendNewCode')"
          >
            {{ newCodeCooldown > 0 ? t('personalCenter.security.countdown', { seconds: newCodeCooldown }) : t('personalCenter.security.sendNewCode') }}
          </Button>
        </div>
      </div>
    </div>

    <div class="border-t border-border pt-5 classic:border-dashed classic:border-[var(--yy-rule)] classic:pt-4">
      <Button type="submit" :disabled="changingEmail" class="min-h-11 font-semibold classic:min-h-[46px] classic:rounded-[10px]">
        {{
          changingEmail
            ? t('personalCenter.security.submitting')
            : (requiresOldEmailCode ? t('personalCenter.security.submit') : t('personalCenter.security.bindSubmit'))
        }}
      </Button>
    </div>
  </form>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'

const { t } = useI18n()

defineProps<{
  currentEmailDisplay: string
  requiresOldEmailCode: boolean
  newEmail: string
  oldCode: string
  newCode: string
  sendingCode: boolean
  oldCodeCooldown: number
  newCodeCooldown: number
  changingEmail: boolean
}>()

defineEmits<{
  submit: []
  sendOldCode: []
  sendNewCode: []
  'update:newEmail': [value: string]
  'update:oldCode': [value: string]
  'update:newCode': [value: string]
}>()
</script>
