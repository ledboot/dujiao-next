<template>
  <div v-if="props.channels.length > 0" class="grid grid-cols-1 gap-3 sm:grid-cols-2">
    <button
      v-for="channel in props.channels"
      :key="channel.id"
      type="button"
      :disabled="isDisabled(channel)"
      :aria-pressed="isSelected(channel)"
      :title="isDisabled(channel) ? channelHint(channel) : ''"
      @click="handleSelect(channel)"
      class="min-h-[68px] w-full rounded-xl border p-4 text-left transition-[background-color,border-color,box-shadow] duration-[var(--ui-duration-fast)] [-webkit-tap-highlight-color:transparent] focus-visible:outline-none focus-visible:ring-[3px] focus-visible:ring-ring/20 classic:rounded-md classic:focus-visible:ring-0 classic:focus-visible:outline-solid classic:focus-visible:outline-2 classic:focus-visible:outline-offset-[3px] classic:focus-visible:outline-ring disabled:cursor-not-allowed disabled:opacity-60 classic:disabled:opacity-100 classic:disabled:border-input classic:disabled:bg-muted classic:disabled:text-muted-foreground"
      :class="isSelected(channel)
        ? 'border-leaf bg-primary-soft shadow-[inset_0_0_0_1px_var(--classic-leaf,var(--ui-accent))]'
        : 'border-border bg-card hover:border-hairline-strong hover:bg-secondary'"
    >
      <div class="flex items-start justify-between gap-2.5">
        <div class="flex min-w-0 items-center gap-2.5">
          <img
            v-if="channel.icon"
            :src="getImageUrl(channel.icon)"
            alt=""
            aria-hidden="true"
            loading="lazy"
            class="h-6 w-6 shrink-0 rounded-sm object-contain"
          />
          <div class="min-w-0 text-sm font-semibold leading-snug text-foreground [overflow-wrap:anywhere]">
            {{ channel.name }}
          </div>
        </div>
        <Badge v-if="isSelected(channel)" variant="accent" size="xs" class="shrink-0">
          <Check class="h-3.5 w-3.5 shrink-0" :stroke-width="2.25" aria-hidden="true" />
          <span>{{ t('payment.selected') }}</span>
        </Badge>
      </div>
      <div
        v-if="channel.fee_policy === 'customer_surcharge'"
        class="mt-2 text-xs font-medium text-warning"
      >
        {{ t('payment.feeLabel') }}：<span class="font-mono tabular-nums">{{ customerFeeDescription(channel) }}</span>
      </div>
      <div v-if="isDisabled(channel)" class="mt-2 text-xs font-medium text-warning">
        {{ channelHint(channel) }}
      </div>
    </button>
  </div>
  <div
    v-else-if="props.showBalanceOption"
    class="rounded-md border border-border bg-secondary px-4 py-3 text-sm text-ink-secondary"
  >
    {{ t('payment.channelEmptyUseBalance') }}
  </div>
  <div
    v-else
    class="rounded-md border border-border bg-secondary px-4 py-3 text-sm text-ink-secondary"
  >
    {{ t('payment.channelEmpty') }}
  </div>
</template>

<script setup lang="ts">
import { Check } from 'lucide-vue-next'
import { useI18n } from 'vue-i18n'
import { getImageUrl } from '../../utils/image'
import { Badge } from '@/components/ui/badge'

const emit = defineEmits<{
  'update:modelValue': [value: number]
}>()

const { t } = useI18n()

const props = defineProps<{
  channels: any[]
  modelValue: number | null
  showBalanceOption: boolean
  isChannelDisabledForAmount?: (channel?: any) => boolean
  channelAmountLimitHint?: (channel?: any) => string
}>()

const isDisabled = (channel?: any) => {
  if (!props.isChannelDisabledForAmount) return false
  return Boolean(props.isChannelDisabledForAmount(channel))
}

const isSelected = (channel?: any) => Boolean(channel && props.modelValue === channel.id && !isDisabled(channel))

const channelHint = (channel?: any) => {
  if (!props.channelAmountLimitHint) return ''
  return String(props.channelAmountLimitHint(channel) || '')
}

const customerFeeDescription = (channel?: any) => {
  const parts: string[] = []
  const rate = Number(channel?.fee_rate || 0)
  const fixed = Number(channel?.fixed_fee || 0)
  if (rate > 0) parts.push(`${rate.toFixed(2)}%`)
  if (fixed > 0) parts.push(fixed.toFixed(2))
  return parts.join(' + ') || t('payment.feeFree')
}

const handleSelect = (channel?: any) => {
  if (!channel || isDisabled(channel)) return
  const id = Number(channel.id)
  if (!Number.isFinite(id) || id <= 0) return
  emit('update:modelValue', id)
}
</script>
