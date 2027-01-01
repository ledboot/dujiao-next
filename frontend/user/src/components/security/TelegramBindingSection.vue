<template>
  <div
    class="mb-5 rounded-2xl border border-border bg-secondary/40 p-4 sm:p-5 classic:mb-0 classic:rounded-[12px] classic:border-[var(--yy-edge)] classic:bg-secondary/40 classic:p-4 classic:sm:p-4"
  >
    <div class="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between classic:flex-row classic:flex-wrap classic:items-start classic:justify-between">
      <div class="min-w-0 classic:flex-1">
        <h3 class="text-base font-semibold text-foreground classic:text-[15px] classic:font-bold">{{ t('personalCenter.security.telegramTitle') }}</h3>
        <p class="mt-1 text-sm text-ink-secondary">
          {{ telegramEnabled ? t('personalCenter.security.telegramSubtitle') : t('personalCenter.security.telegramDisabledTip') }}
        </p>
      </div>
      <Badge :variant="telegramBound ? 'success' : 'warning'" size="sm" class="self-start sm:self-center classic:shrink-0 classic:rounded-full">
        {{ telegramBound ? t('personalCenter.security.telegramBound') : t('personalCenter.security.telegramUnbound') }}
      </Badge>
    </div>

    <div v-if="loadingTelegramBinding" class="mt-4 rounded-md border border-dashed border-hairline-strong px-4 py-4 text-sm text-ink-secondary classic:rounded-[10px] classic:border-[var(--yy-rule)]" role="status">
      {{ t('personalCenter.security.telegramLoading') }}
    </div>

    <div v-else-if="telegramBound" class="mt-4 space-y-4 rounded-md border border-border bg-card p-4 classic:rounded-[10px] classic:border-[var(--yy-edge)]">
      <div class="flex min-w-0 items-center gap-3">
        <img
          v-if="avatarUrl"
          :src="avatarUrl"
          :alt="t('classic.telegramAvatar')"
          class="theme-img-edge h-11 w-11 shrink-0 rounded-full object-cover classic:h-9 classic:w-9"
        />
        <div class="min-w-0">
          <p class="text-sm font-semibold text-foreground [overflow-wrap:anywhere]">{{ telegramDisplayName }}</p>
          <p class="font-mono text-xs text-muted-foreground [overflow-wrap:anywhere]">{{ t('personalCenter.security.telegramBindID', { id: providerUserId }) }}</p>
        </div>
      </div>
      <p class="text-xs text-muted-foreground classic:[overflow-wrap:anywhere]">
        {{ t('personalCenter.security.telegramBindTime', { time: formattedAuthAt }) }}
      </p>
      <Button
        type="button"
        variant="outline"
        size="sm"
        data-yy-action="soft"
        :class="!canUnbindTelegram ? 'classic:mb-2!' : ''"
        :disabled="unbindingTelegram || !canUnbindTelegram"
        @click="$emit('unbind')"
      >
        {{ unbindingTelegram ? t('personalCenter.security.telegramUnbinding') : t('personalCenter.security.telegramUnbind') }}
      </Button>
      <p v-if="!canUnbindTelegram" class="text-xs text-muted-foreground">
        {{ t('personalCenter.security.telegramUnbindDisabledTip') }}
      </p>
      <div v-if="showTelegramMiniAppEntry" class="space-y-2 rounded-md border border-dashed border-hairline-strong px-4 py-3 classic:rounded-[10px] classic:border-[var(--yy-rule)]">
        <p class="text-xs text-ink-secondary">
          {{ t('personalCenter.security.telegramMiniAppEntryHint') }}
        </p>
        <Button
          type="button"
          variant="outline"
          size="sm"
          data-yy-action="soft"
          @click="$emit('openMiniAppEntry')"
        >
          {{ t('personalCenter.security.telegramMiniAppEntryAction') }}
        </Button>
      </div>
    </div>

    <div v-else class="mt-4 space-y-3">
      <p class="text-sm text-ink-secondary">
        {{
          telegramEnabled
            ? (showMiniAppBindAction ? t('personalCenter.security.telegramMiniAppBindHint') : t('personalCenter.security.telegramUnboundTip'))
            : t('personalCenter.security.telegramDisabledTip')
        }}
      </p>
      <Button
        v-if="showMiniAppBindAction"
        type="button"
        :disabled="bindingTelegram || miniAppInitData === ''"
        @click="$emit('miniAppBind')"
      >
        {{
          bindingTelegram
            ? t('personalCenter.security.telegramMiniAppBinding')
            : t('personalCenter.security.telegramMiniAppBindAction')
        }}
      </Button>
      <div v-else-if="showTelegramWidget" ref="telegramWidgetRef" class="flex justify-start classic:overflow-visible"></div>
      <div v-else-if="showTelegramOidcBind" class="space-y-2">
        <Button
          type="button"
          :disabled="bindingTelegram"
          @click="$emit('oidcBind')"
        >
          {{ t('personalCenter.security.telegramOidcBindButton') }}
        </Button>
        <p class="text-xs text-muted-foreground">
          {{ t('personalCenter.security.telegramOidcBindHint') }}
        </p>
      </div>
      <div v-if="showTelegramMiniAppEntry" class="space-y-2 rounded-md border border-dashed border-hairline-strong px-4 py-3 classic:rounded-[10px] classic:border-[var(--yy-rule)]">
        <p class="text-xs text-ink-secondary">
          {{ t('personalCenter.security.telegramMiniAppEntryHint') }}
        </p>
        <Button
          type="button"
          variant="outline"
          size="sm"
          data-yy-action="soft"
          @click="$emit('openMiniAppEntry')"
        >
          {{ t('personalCenter.security.telegramMiniAppEntryAction') }}
        </Button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'

const { t } = useI18n()

defineProps<{
  telegramEnabled: boolean
  telegramBound: boolean
  loadingTelegramBinding: boolean
  avatarUrl: string
  telegramDisplayName: string
  providerUserId: string
  formattedAuthAt: string
  unbindingTelegram: boolean
  canUnbindTelegram: boolean
  showTelegramMiniAppEntry: boolean
  showMiniAppBindAction: boolean
  showTelegramWidget: boolean
  showTelegramOidcBind?: boolean
  bindingTelegram: boolean
  miniAppInitData: string
}>()

defineEmits<{
  unbind: []
  miniAppBind: []
  openMiniAppEntry: []
  oidcBind: []
}>()

const telegramWidgetRef = ref<HTMLDivElement | null>(null)

defineExpose({ telegramWidgetRef })
</script>
