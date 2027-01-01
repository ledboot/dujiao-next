<template>
  <div
    v-if="props.channels.length > 0"
    class="grid grid-cols-1 gap-3 sm:grid-cols-2 classic:grid-cols-[repeat(auto-fit,minmax(min(100%,168px),1fr))] classic:sm:grid-cols-[repeat(auto-fit,minmax(min(100%,168px),1fr))] classic:gap-[10px]"
  >
    <button
      v-for="channel in props.channels"
      :key="channel.id"
      type="button"
      data-yy-action="choice"
      :disabled="isDisabled(channel)"
      :aria-pressed="isSelected(channel)"
      :title="isDisabled(channel) ? channelHint(channel) : ''"
      @click="handleSelect(channel)"
      class="min-h-[68px] w-full rounded-xl border p-4 text-left transition-[background-color,border-color,box-shadow] duration-[var(--ui-duration-fast)] [-webkit-tap-highlight-color:transparent] focus-visible:outline-none focus-visible:ring-[3px] focus-visible:ring-ring/20 disabled:cursor-not-allowed disabled:opacity-60 classic:relative classic:min-h-[76px] classic:cursor-pointer classic:rounded-[10px] classic:p-[14px] classic:pr-9 classic:focus-visible:ring-0 classic:focus-visible:outline-solid classic:focus-visible:outline-2 classic:focus-visible:outline-offset-[3px] classic:focus-visible:outline-ring classic:disabled:cursor-not-allowed classic:disabled:opacity-100"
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
            class="h-6 w-6 shrink-0 rounded-sm object-contain classic:h-7 classic:w-7"
          />
          <div class="min-w-0 text-sm font-semibold leading-snug text-foreground [overflow-wrap:anywhere] classic:text-[14px] classic:font-[650] classic:leading-[20px] classic:text-inherit">
            {{ channel.name }}
          </div>
        </div>
        <Badge
          v-if="isSelected(channel)"
          variant="accent"
          size="xs"
          class="shrink-0 classic:pointer-events-none classic:absolute classic:top-2 classic:right-2 classic:size-5 classic:min-h-0 classic:justify-center classic:gap-0 classic:rounded-full classic:border-0 classic:bg-primary classic:p-0 classic:text-primary-foreground"
        >
          <Check class="h-3.5 w-3.5 shrink-0" :stroke-width="2.25" aria-hidden="true" />
          <span class="classic:sr-only">{{ t('payment.selected') }}</span>
        </Badge>
      </div>
      <div
        v-if="channel.fee_policy === 'customer_surcharge'"
        class="mt-2 text-xs font-medium text-warning classic:mt-1.5 classic:text-[12px] classic:leading-[18px]"
      >
        {{ t('payment.feeLabel') }}：<span class="font-mono tabular-nums">{{ customerFeeDescription(channel) }}</span>
      </div>
      <div v-if="isDisabled(channel)" class="mt-2 text-xs font-medium text-warning classic:mt-1.5 classic:text-[12px] classic:leading-[18px]">
        {{ channelHint(channel) }}
      </div>
    </button>
  </div>
  <div
    v-else-if="props.showBalanceOption"
    class="rounded-md border border-border bg-secondary px-4 py-3 text-sm text-ink-secondary classic:rounded-[10px] classic:border-[var(--yy-edge)] classic:bg-[var(--ui-bg-soft)]"
  >
    {{ t('payment.channelEmptyUseBalance') }}
  </div>
  <div
    v-else
    class="rounded-md border border-border bg-secondary px-4 py-3 text-sm text-ink-secondary classic:rounded-[10px] classic:border-[var(--yy-edge)] classic:bg-[var(--ui-bg-soft)]"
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
