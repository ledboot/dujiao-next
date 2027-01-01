<template>
  <section
    v-if="manualFormProducts.length"
    class="rounded-2xl border border-border bg-card p-5 text-card-foreground md:p-6 classic:rounded-lg classic:shadow-[var(--ui-shadow-1)]"
  >
    <h2 class="text-lg font-bold text-foreground">{{ t('checkout.manualFormTitle') }}</h2>
    <p class="mt-1.5 text-sm text-ink-secondary">{{ t('checkout.manualFormTip') }}</p>
    <div class="mt-5 space-y-5">
      <div
        v-for="manualItem in manualFormProducts"
        :key="manualItem.itemKey"
        class="rounded-xl border border-border bg-secondary p-4 classic:rounded-md"
      >
        <h3 class="mb-4 text-base font-semibold text-foreground [overflow-wrap:anywhere]">{{ manualItemTitle(manualItem) }}</h3>
        <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
          <div
            v-for="field in manualItem.fields"
            :key="`${manualItem.itemKey}-${field.key}`"
            class="min-w-0 space-y-2"
            :class="field.type === 'textarea' ? 'md:col-span-2' : ''"
          >
            <label
              v-if="field.type !== 'radio' && field.type !== 'checkbox'"
              :for="fieldDomId(manualItem.itemKey, field.key)"
              class="block text-sm font-semibold text-foreground"
            >
              {{ getManualFieldLabel(field) }}
              <span v-if="field.required" class="ml-1 text-danger" aria-hidden="true">*</span>
            </label>
            <div v-else class="block text-sm font-semibold text-foreground">
              {{ getManualFieldLabel(field) }}
              <span v-if="field.required" class="ml-1 text-danger" aria-hidden="true">*</span>
            </div>

            <Textarea
              v-if="field.type === 'textarea'"
              :id="fieldDomId(manualItem.itemKey, field.key)"
              :model-value="getFieldValue(manualItem.itemKey, field.key)"
              @update:model-value="updateFieldValue(manualItem.itemKey, field.key, $event)"
              rows="3"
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
                hasFieldError(manualItem.itemKey, field.key) ? 'border-danger' : '',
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
              class="space-y-1 rounded-md border bg-card p-2"
              :class="hasFieldError(manualItem.itemKey, field.key) ? 'border-danger' : 'border-input'"
            >
              <label
                v-for="option in field.options"
                :key="option"
                class="flex min-h-11 cursor-pointer items-center gap-2.5 rounded-sm px-2.5 py-2 text-sm text-foreground transition-colors hover:bg-secondary"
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
              class="space-y-1 rounded-md border bg-card p-2"
              :class="hasFieldError(manualItem.itemKey, field.key) ? 'border-danger' : 'border-input'"
            >
              <label
                v-for="option in field.options"
                :key="option"
                class="flex min-h-11 cursor-pointer items-center gap-2.5 rounded-sm px-2.5 py-2 text-sm text-foreground transition-colors hover:bg-secondary"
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
              :placeholder="getManualFieldPlaceholder(field)"
              :aria-invalid="hasFieldError(manualItem.itemKey, field.key) ? 'true' : undefined"
              :aria-describedby="hasFieldError(manualItem.itemKey, field.key) ? fieldErrorId(manualItem.itemKey, field.key) : undefined"
            />

            <p
              v-if="hasFieldError(manualItem.itemKey, field.key)"
              :id="fieldErrorId(manualItem.itemKey, field.key)"
              role="alert"
              class="mt-1.5 text-xs font-medium text-danger"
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
  'block h-11 min-h-11 w-full min-w-0 max-w-full rounded-md border border-input bg-card px-3 py-2 text-base md:text-sm text-foreground transition-colors duration-[var(--ui-duration-fast)] hover:border-leaf focus-visible:border-leaf focus-visible:outline-none focus-visible:ring-[3px] focus-visible:ring-primary/15 classic:focus-visible:ring-0 classic:focus-visible:outline-solid classic:focus-visible:outline-2 classic:focus-visible:outline-offset-[3px] classic:focus-visible:outline-ring'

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
