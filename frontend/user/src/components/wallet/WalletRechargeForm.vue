<template>
  <div class="rounded-2xl border border-border bg-card p-5 shadow-sm classic:rounded-lg classic:shadow-[var(--ui-shadow-1)] sm:p-6">
    <PanelHeading :title="t('personalCenter.wallet.rechargeTitle')" :description="t('personalCenter.wallet.rechargeSubtitle')" :icon="CreditCard" />
    <form class="grid grid-cols-1 gap-4 md:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_minmax(0,1.6fr)_auto]" @submit.prevent="$emit('submit')">
      <div class="min-w-0">
        <Label class="mb-2 block text-sm font-semibold">{{ t('personalCenter.wallet.amountLabel') }}</Label>
        <Input
          :model-value="amount"
          @update:model-value="(v) => $emit('update:amount', String(v).trim())"
          type="text"
          inputmode="decimal"
          :placeholder="t('personalCenter.wallet.amountPlaceholder')"
          class="min-h-11 font-mono tabular-nums text-base sm:text-sm"
        />
      </div>
      <div class="min-w-0">
        <Label class="mb-2 block text-sm font-semibold">{{ t('personalCenter.wallet.channelLabel') }}</Label>
        <Select
          :model-value="String(channelId)"
          @update:model-value="(v) => $emit('update:channelId', Number(v))"
          :disabled="!hasChannels || channelLoading || recharging"
        >
          <SelectTrigger class="min-h-11 w-full">
            <SelectValue :placeholder="t('personalCenter.wallet.channelPlaceholder')" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="0">{{ t('personalCenter.wallet.channelPlaceholder') }}</SelectItem>
            <SelectItem v-for="channel in channels" :key="channel.id" :value="String(channel.id)">
              {{ channel.name }}
            </SelectItem>
          </SelectContent>
        </Select>
      </div>
      <div class="min-w-0">
        <Label class="mb-2 block text-sm font-semibold">{{ t('personalCenter.wallet.remarkLabel') }}</Label>
        <Input
          :model-value="remark"
          @update:model-value="(v) => $emit('update:remark', String(v).trim())"
          type="text"
          :placeholder="t('personalCenter.wallet.remarkPlaceholder')"
          class="min-h-11 text-base sm:text-sm"
        />
      </div>
      <div class="flex items-end">
        <Button
          type="submit"
          :disabled="recharging || channelLoading || !hasChannels"
          class="min-h-11 w-full font-semibold"
        >
          {{ recharging ? t('personalCenter.wallet.recharging') : t('personalCenter.wallet.rechargeSubmit') }}
        </Button>
      </div>
    </form>
    <div v-if="selectedChannel?.fee_policy === 'customer_surcharge'" class="mt-4 grid grid-cols-1 gap-3 text-sm sm:grid-cols-3">
      <div class="rounded-md border border-warning/30 bg-warning-soft p-3.5">
        <div class="text-xs font-medium text-warning">{{ t('payment.feeRateLabel') }}</div>
        <div class="mt-1 font-mono font-semibold tabular-nums whitespace-nowrap text-foreground">{{ feeRateDisplay }}</div>
      </div>
      <div class="rounded-md border border-warning/30 bg-warning-soft p-3.5">
        <div class="text-xs font-medium text-warning">{{ t('payment.fixedFeeLabel') }}</div>
        <div class="mt-1 font-mono font-semibold tabular-nums whitespace-nowrap text-foreground">{{ fixedFeeDisplay }}</div>
      </div>
      <div class="rounded-md border border-warning/30 bg-warning-soft p-3.5">
        <div class="text-xs font-medium text-warning">{{ t('payment.feeAmountLabel') }}</div>
        <div class="mt-1 font-mono font-semibold tabular-nums whitespace-nowrap text-foreground">{{ feeAmountDisplay }}</div>
      </div>
    </div>
    <p v-if="channelLoading" class="mt-3 text-sm text-muted-foreground" role="status">
      {{ t('common.loading') }}
    </p>
    <p v-else-if="!hasChannels" class="mt-3 rounded-md bg-warning-soft px-3 py-2 text-sm font-medium text-warning" role="status">
      {{ t('payment.channelEmpty') }}
    </p>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { CreditCard } from 'lucide-vue-next'
import PanelHeading from '../shared/PanelHeading.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'

defineProps<{
  amount: string
  channelId: number
  remark: string
  channels: Array<{ id: number; name: string }>
  hasChannels: boolean
  channelLoading: boolean
  recharging: boolean
  selectedChannel: { id: number; name: string; fee_policy?: string } | null
  feeRateDisplay: string
  fixedFeeDisplay: string
  feeAmountDisplay: string
}>()

defineEmits<{
  (e: 'submit'): void
  (e: 'update:amount', value: string): void
  (e: 'update:channelId', value: number): void
  (e: 'update:remark', value: string): void
}>()

const { t } = useI18n()
</script>
