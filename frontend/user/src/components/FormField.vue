<template>
  <div class="form-field">
    <label
      v-if="label || $slots.icon"
      :for="fieldId"
      class="mb-2 flex items-center gap-1.5 text-xs font-semibold uppercase tracking-[0.18em] text-muted-foreground classic:normal-case classic:tracking-normal classic:text-sm classic:font-semibold classic:text-foreground"
    >
      <span v-if="$slots.icon" class="shrink-0 text-muted-foreground" aria-hidden="true"><slot name="icon" /></span>
      <span>{{ label }}</span>
      <span v-if="required" class="text-danger" aria-hidden="true">*</span>
    </label>

    <div class="form-field-control">
      <slot
        :id="fieldId"
        :hasError="!!error"
        :describedBy="describedBy"
      />
    </div>

    <p
      v-if="error"
      :id="errorId"
      class="mt-1.5 flex items-start gap-1.5 text-[13px] font-medium leading-snug text-danger"
      role="alert"
    >
      <AlertCircle class="mt-0.5 size-4 shrink-0" :stroke-width="2" aria-hidden="true" />
      <span class="min-w-0 break-words">{{ error }}</span>
    </p>
    <p
      v-else-if="hint"
      :id="hintId"
      class="mt-1.5 text-[13px] leading-snug text-muted-foreground"
    >{{ hint }}</p>
  </div>
</template>

<script setup lang="ts">
import { computed, useId } from 'vue'
import { AlertCircle } from 'lucide-vue-next'

const props = defineProps<{
  label?: string
  error?: string
  hint?: string
  required?: boolean
  fieldId?: string
}>()

const autoId = useId()
const fieldId = computed(() => props.fieldId || `field-${autoId}`)
const errorId = computed(() => `${fieldId.value}-error`)
const hintId = computed(() => `${fieldId.value}-hint`)
const describedBy = computed(() => {
  if (props.error) return errorId.value
  if (props.hint) return hintId.value
  return undefined
})
</script>
