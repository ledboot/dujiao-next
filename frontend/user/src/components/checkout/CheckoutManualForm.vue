<template>
  <section
    v-if="manualFormProducts.length"
    class="yunyou-ticket-panel yunyou-segment rounded-2xl border border-border bg-card p-5 text-card-foreground md:p-6 classic:rounded-[14px] classic:border-[var(--yy-edge)] classic:bg-[var(--yy-panel)] classic:px-[var(--yy-pad)] classic:py-[var(--yy-block)] classic:md:px-[var(--yy-pad)] classic:md:py-[var(--yy-block)] classic:text-[var(--yy-ink)] classic:shadow-[var(--yy-lift)]"
  >
    <h2 class="text-lg font-bold text-foreground classic:text-[16px] classic:leading-[22px] classic:md:text-[18px] classic:md:leading-[25px]">
      <span class="yunyou-kicker" data-heading>{{ t('checkout.manualFormTitle') }}</span>
    </h2>
    <p class="mt-1.5 text-sm text-ink-secondary classic:leading-[22px]">{{ t('checkout.manualFormTip') }}</p>
    <div class="mt-5 space-y-5 classic:mt-4 classic:space-y-0">
      <div
        v-for="(manualItem, idx) in manualFormProducts"
        :key="manualItem.itemKey"
        class="rounded-xl border border-border bg-secondary p-4 classic:rounded-none classic:border-0 classic:bg-transparent classic:p-0"
        :class="idx > 0 ? 'classic:mt-4 classic:border-t classic:border-dashed classic:border-[var(--yy-rule)] classic:pt-4' : ''"
      >
        <h3 class="mb-4 text-base font-semibold text-foreground [overflow-wrap:anywhere] classic:text-[15px] classic:font-bold classic:leading-[21px]">
          {{ manualItemTitle(manualItem) }}
        </h3>
        <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
          <div
            v-for="field in manualItem.fields"
            :key="`${manualItem.itemKey}-${field.key}`"
            class="min-w-0 space-y-2 classic:space-y-1.5"
            :class="field.type === 'textarea' ? 'md:col-span-2' : ''"
          >
            <label
              v-if="field.type !== 'radio' && field.type !== 'checkbox'"
              :for="fieldDomId(manualItem.itemKey, field.key)"
              class="block text-sm font-semibold text-foreground classic:leading-[20px]"
            >
              {{ getManualFieldLabel(field) }}
              <span v-if="field.required" class="ml-1 text-danger" aria-hidden="true">*</span>
            </label>
            <div v-else class="block text-sm font-semibold text-foreground classic:leading-[20px]">
              {{ getManualFieldLabel(field) }}
              <span v-if="field.required" class="ml-1 text-danger" aria-hidden="true">*</span>
            </div>

            <Textarea
              v-if="field.type === 'textarea'"
              :id="fieldDomId(manualItem.itemKey, field.key)"
              :model-value="getFieldValue(manualItem.itemKey, field.key)"
              @update:model-value="updateFieldValue(manualItem.itemKey, field.key, $event)"
              rows="3"
              class="classic:rounded-[9px] classic:border-[var(--yy-control)] classic:px-3 classic:text-base classic:md:text-sm"
              :placeholder="getManualFieldPlaceholder(field)"
              :aria-invalid="hasFieldError(manualItem.itemKey, field.key) ? 'true' : undefined"
              :aria-describedby="hasFieldError(manualItem.itemKey, field.key) ? fieldErrorId(manualItem.itemKey, field.key) : undefined"
            />

            <select
              v-else-if="field.type === 'select'"
              :id="fieldDomId(manualItem.itemKey, field.key)"
              :value="getFieldValue(manualItem.itemKey, field.key)"
              @change="updateFieldValue(manualItem.itemKey, field.key, ($event.target as HTMLSelectElement).value)"
              :class="[
                selectClass,
                hasFieldError(manualItem.itemKey, field.key) ? 'border-danger classic:border-danger' : '',
              ]"
              :aria-invalid="hasFieldError(manualItem.itemKey, field.key) ? 'true' : undefined"
              :aria-describedby="hasFieldError(manualItem.itemKey, field.key) ? fieldErrorId(manualItem.itemKey, field.key) : undefined"
            >
              <option value="">{{ t('checkout.manualFormSelectPlaceholder') }}</option>
              <option v-for="option in field.options" :key="option" :value="option">{{ option }}</option>
            </select>

            <div
              v-else-if="field.type === 'radio'"
              role="radiogroup"
              :aria-label="getManualFieldLabel(field)"
              class="space-y-1 rounded-md border bg-card p-2 classic:space-y-1.5 classic:rounded-[9px]"
              :class="hasFieldError(manualItem.itemKey, field.key) ? 'border-danger classic:border-danger' : 'border-input classic:border-[var(--yy-control)]'"
            >
              <label
                v-for="option in field.options"
                :key="option"
                :data-selected="getFieldValue(manualItem.itemKey, field.key) === option ? 'true' : undefined"
                class="yy-manual-option flex min-h-11 cursor-pointer items-center gap-2.5 rounded-sm px-2.5 py-2 text-sm text-foreground transition-colors hover:bg-secondary classic:rounded-[7px]"
                :class="getFieldValue(manualItem.itemKey, field.key) === option
                  ? 'classic:bg-[var(--yy-mint)] classic:font-semibold classic:text-[var(--yy-ink)] classic:shadow-[inset_0_0_0_1px_var(--yy-leaf)]'
                  : ''"
              >
                <input
                  :checked="getFieldValue(manualItem.itemKey, field.key) === option"
                  @change="updateFieldValue(manualItem.itemKey, field.key, option)"
                  type="radio"
                  :name="`manual-radio-${manualItem.itemKey}-${field.key}`"
                  :value="option"
                  class="h-4 w-4 shrink-0 accent-primary"
                />
                <span class="min-w-0 [overflow-wrap:anywhere]">{{ option }}</span>
              </label>
            </div>

            <div
              v-else-if="field.type === 'checkbox'"
              role="group"
              :aria-label="getManualFieldLabel(field)"
              class="space-y-1 rounded-md border bg-card p-2 classic:space-y-1.5 classic:rounded-[9px]"
              :class="hasFieldError(manualItem.itemKey, field.key) ? 'border-danger classic:border-danger' : 'border-input classic:border-[var(--yy-control)]'"
            >
              <label
                v-for="option in field.options"
                :key="option"
                :data-selected="isCheckboxChecked(manualItem.itemKey, field.key, option) ? 'true' : undefined"
                class="yy-manual-option flex min-h-11 cursor-pointer items-center gap-2.5 rounded-sm px-2.5 py-2 text-sm text-foreground transition-colors hover:bg-secondary classic:rounded-[7px]"
                :class="isCheckboxChecked(manualItem.itemKey, field.key, option)
                  ? 'classic:bg-[var(--yy-mint)] classic:font-semibold classic:text-[var(--yy-ink)] classic:shadow-[inset_0_0_0_1px_var(--yy-leaf)]'
                  : ''"
              >
                <input
                  :checked="isCheckboxChecked(manualItem.itemKey, field.key, option)"
                  @change="toggleCheckboxValue(manualItem.itemKey, field.key, option, ($event.target as HTMLInputElement).checked)"
                  type="checkbox"
                  :value="option"
                  class="h-4 w-4 shrink-0 accent-primary"
                />
                <span class="min-w-0 [overflow-wrap:anywhere]">{{ option }}</span>
              </label>
            </div>

            <Input
              v-else
              :id="fieldDomId(manualItem.itemKey, field.key)"
              :model-value="getFieldValue(manualItem.itemKey, field.key)"
              @update:model-value="updateFieldValue(manualItem.itemKey, field.key, $event)"
              :type="field.type === 'number' ? 'number' : field.type === 'email' ? 'email' : field.type === 'phone' ? 'tel' : 'text'"
              class="classic:h-auto classic:min-h-[46px] classic:rounded-[9px] classic:border-[var(--yy-control)] classic:px-3 classic:text-base classic:md:text-sm"
              :placeholder="getManualFieldPlaceholder(field)"
              :aria-invalid="hasFieldError(manualItem.itemKey, field.key) ? 'true' : undefined"
              :aria-describedby="hasFieldError(manualItem.itemKey, field.key) ? fieldErrorId(manualItem.itemKey, field.key) : undefined"
            />

            <p
              v-if="hasFieldError(manualItem.itemKey, field.key)"
              :id="fieldErrorId(manualItem.itemKey, field.key)"
              role="alert"
              class="mt-1.5 text-xs font-medium text-danger classic:leading-[19px]"
            >
              {{ manualFieldError(manualItem.itemKey, field.key) }}
            </p>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useLocalized } from '../../composables/useProduct'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'

const selectClass =
  'yy-manual-select block h-11 min-h-11 w-full min-w-0 max-w-full rounded-md border border-input bg-card px-3 py-2 text-base md:text-sm text-foreground transition-colors duration-[var(--ui-duration-fast)] hover:border-leaf focus-visible:border-leaf focus-visible:outline-none focus-visible:ring-[3px] focus-visible:ring-primary/15 classic:h-auto classic:min-h-[46px] classic:rounded-[9px] classic:border-[var(--yy-control)] classic:px-3 classic:text-base classic:md:text-sm classic:focus-visible:ring-0 classic:focus-visible:outline-solid classic:focus-visible:outline-2 classic:focus-visible:outline-offset-[3px] classic:focus-visible:outline-ring'

interface ManualFormField {
  key: string
  type: string
  required: boolean
  label?: Record<string, string>
  placeholder?: Record<string, string>
  regex?: string
  min?: number
  max?: number
  max_len?: number
  options: string[]
}

interface ManualFormProduct {
  itemKey: string
  productId: number
  title: any
  fields: ManualFormField[]
  skuCount: number
}

const props = defineProps<{
  manualFormProducts: ManualFormProduct[]
  modelValue: Record<string, Record<string, any>>
  submitAttempted: boolean
  getManualFieldLabel: (field: ManualFormField) => string
  getManualFieldPlaceholder: (field: ManualFormField) => string
  manualFieldError: (itemKey: string, fieldKey: string) => string
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: Record<string, Record<string, any>>): void
}>()

const { t } = useI18n()
const { getLocalizedText } = useLocalized()

const manualItemTitle = (manualItem: ManualFormProduct) => {
  const productTitle = getLocalizedText(manualItem.title)
  if (manualItem.skuCount <= 1) return productTitle
  return `${productTitle} (${t('checkout.manualFormAppliesToSkuCount', { count: manualItem.skuCount })})`
}

const fieldDomId = (itemKey: string, fieldKey: string) =>
  `manual-field-${String(itemKey).replace(/[^a-zA-Z0-9_-]/g, '-')}-${String(fieldKey).replace(/[^a-zA-Z0-9_-]/g, '-')}`

const fieldErrorId = (itemKey: string, fieldKey: string) => `${fieldDomId(itemKey, fieldKey)}-error`

const hasFieldError = (itemKey: string, fieldKey: string) =>
  Boolean(props.submitAttempted && props.manualFieldError(itemKey, fieldKey))

const getFieldValue = (itemKey: string, fieldKey: string) => {
  return props.modelValue[itemKey]?.[fieldKey] ?? ''
}

const updateFieldValue = (itemKey: string, fieldKey: string, value: any) => {
  const updated = { ...props.modelValue }
  if (!updated[itemKey]) {
    updated[itemKey] = {}
  }
  updated[itemKey] = { ...updated[itemKey], [fieldKey]: value }
  emit('update:modelValue', updated)
}

const isCheckboxChecked = (itemKey: string, fieldKey: string, option: string) => {
  const value = props.modelValue[itemKey]?.[fieldKey]
  return Array.isArray(value) && value.includes(option)
}

const toggleCheckboxValue = (itemKey: string, fieldKey: string, option: string, checked: boolean) => {
  const current = props.modelValue[itemKey]?.[fieldKey]
  const list = Array.isArray(current) ? [...current] : []
  if (checked) {
    if (!list.includes(option)) list.push(option)
  } else {
    const idx = list.indexOf(option)
    if (idx !== -1) list.splice(idx, 1)
  }
  updateFieldValue(itemKey, fieldKey, list)
}
</script>

<style scoped>
.classic-ui .yy-manual-option:not([data-selected="true"]):hover {
  background-color: var(--ui-bg-soft);
}
.classic-ui .yy-manual-select:not(:disabled):hover {
  border-color: var(--yy-leaf);
}
</style>
