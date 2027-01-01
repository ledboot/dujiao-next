<template>
  <div class="space-y-3.5 py-3.5">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div class="min-w-0 text-sm font-bold text-foreground [overflow-wrap:anywhere]">{{ label }}</div>
      <label class="inline-flex min-h-11 shrink-0 cursor-pointer items-center gap-2 text-sm font-medium text-foreground">
        <Switch :model-value="modelValue.is_listed" @update:model-value="updateBoolean" />
        <span>{{ t('personalCenter.reseller.productSettings.listed') }}</span>
      </label>
    </div>

    <div class="flex flex-wrap items-center gap-2">
      <Badge variant="neutral" size="xs" class="font-mono tabular-nums whitespace-nowrap">{{ t('personalCenter.reseller.productSettings.basePrice') }} {{ basePrice }}</Badge>
      <Badge :variant="invalid ? 'danger' : 'accent'" size="xs" class="font-mono tabular-nums whitespace-nowrap">{{ t('personalCenter.reseller.productSettings.effectivePrice') }} {{ hasSalePrice ? effectivePrice : '-' }}</Badge>
      <span v-if="hasSalePrice && invalid && errorHint" class="text-xs font-medium text-danger">{{ errorHint }}</span>
    </div>

    <Alert v-if="!hasSalePrice" variant="destructive">
      <AlertDescription>{{ t('personalCenter.reseller.productSettings.priceNotSetHint') }}</AlertDescription>
    </Alert>

    <div class="grid grid-cols-1 gap-3 md:grid-cols-[220px_minmax(0,1fr)]">
      <Select :model-value="modelValue.pricing_mode" @update:model-value="(v) => updateString('pricing_mode', v)">
        <SelectTrigger class="min-h-11 w-full classic:min-h-[46px] classic:rounded-[9px]">
          <SelectValue :placeholder="t('personalCenter.reseller.productSettings.pricingMode')" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="inherit">{{ t('personalCenter.reseller.productSettings.inherit') }}</SelectItem>
          <SelectItem value="markup_percent">{{ t('personalCenter.reseller.productSettings.markupPercent') }}</SelectItem>
          <SelectItem value="fixed_markup">{{ t('personalCenter.reseller.productSettings.fixedMarkup') }}</SelectItem>
          <SelectItem value="fixed_price">{{ t('personalCenter.reseller.productSettings.fixedPrice') }}</SelectItem>
        </SelectContent>
      </Select>
      <Input
        v-if="modelValue.pricing_mode === 'markup_percent'"
        :model-value="modelValue.markup_percent"
        type="text"
        inputmode="decimal"
        class="min-h-11 font-mono tabular-nums text-base sm:text-sm classic:min-h-[46px] classic:rounded-[9px] classic:text-[16px] classic:md:text-[14px]"
        :placeholder="t('personalCenter.reseller.productSettings.markupPercentField')"
        @update:model-value="(v) => updateString('markup_percent', v)"
      />
      <Input
        v-else-if="modelValue.pricing_mode === 'fixed_markup'"
        :model-value="modelValue.fixed_markup_amount"
        type="text"
        inputmode="decimal"
        class="min-h-11 font-mono tabular-nums text-base sm:text-sm classic:min-h-[46px] classic:rounded-[9px] classic:text-[16px] classic:md:text-[14px]"
        :placeholder="t('personalCenter.reseller.productSettings.fixedMarkupField')"
        @update:model-value="(v) => updateString('fixed_markup_amount', v)"
      />
      <Input
        v-else-if="modelValue.pricing_mode === 'fixed_price'"
        :model-value="modelValue.fixed_price_amount"
        type="text"
        inputmode="decimal"
        class="min-h-11 font-mono tabular-nums text-base sm:text-sm classic:min-h-[46px] classic:rounded-[9px] classic:text-[16px] classic:md:text-[14px]"
        :placeholder="t('personalCenter.reseller.productSettings.fixedPriceField')"
        @update:model-value="(v) => updateString('fixed_price_amount', v)"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Badge } from '@/components/ui/badge'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Switch } from '@/components/ui/switch'
import type { ResellerProductSettingPayloadItem } from '../../api/types'

const props = defineProps<{
  label: string
  basePrice: string
  effectivePrice?: string
  invalid?: boolean
  errorCode?: string
  modelValue: ResellerProductSettingPayloadItem
}>()

const emit = defineEmits<{
  (event: 'update:modelValue', value: ResellerProductSettingPayloadItem): void
}>()

const { t } = useI18n()

const hasSalePrice = computed(() => Number(props.effectivePrice) > 0)

const errorHint = computed(() => {
  if (!props.invalid) return ''
  if (props.errorCode === 'markup_exceeded') return t('personalCenter.reseller.productSettings.markupExceededHint')
  return t('personalCenter.reseller.productSettings.priceInvalidHint')
})

const updateValue = <K extends keyof ResellerProductSettingPayloadItem>(
  key: K,
  value: ResellerProductSettingPayloadItem[K],
) => {
  emit('update:modelValue', {
    ...props.modelValue,
    [key]: value,
  })
}

const updateString = (
  key: 'pricing_mode' | 'markup_percent' | 'fixed_markup_amount' | 'fixed_price_amount',
  value: unknown,
) => {
  updateValue(key, String(value ?? '').trim())
}

const updateBoolean = (value: boolean) => {
  updateValue('is_listed', value)
}
</script>
