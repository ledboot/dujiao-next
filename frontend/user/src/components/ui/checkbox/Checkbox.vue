<script setup lang="ts">
import type { CheckboxRootEmits, CheckboxRootProps } from "reka-ui"
import type { HTMLAttributes } from "vue"
import { reactiveOmit } from "@vueuse/core"
import { Check, Minus } from "lucide-vue-next"
import { CheckboxIndicator, CheckboxRoot, useForwardPropsEmits } from "reka-ui"
import { cn } from "@/lib/utils"

const props = defineProps<CheckboxRootProps & { class?: HTMLAttributes["class"] }>()
const emits = defineEmits<CheckboxRootEmits>()

const delegatedProps = reactiveOmit(props, "class")

const forwarded = useForwardPropsEmits(delegatedProps, emits)
</script>

<template>
  <CheckboxRoot
    v-slot="slotProps"
    data-slot="checkbox"
    v-bind="forwarded"
    :class="
      cn('peer border-input data-[state=checked]:bg-primary data-[state=checked]:text-primary-foreground data-[state=checked]:border-primary data-[state=indeterminate]:bg-primary data-[state=indeterminate]:text-primary-foreground data-[state=indeterminate]:border-primary focus-visible:border-ring focus-visible:ring-ring/50 aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive size-4 shrink-0 rounded-[4px] border shadow-xs transition-[background-color,border-color,color,box-shadow] duration-[var(--ui-duration-fast)] ease-out outline-none focus-visible:ring-[3px] disabled:cursor-not-allowed disabled:opacity-50 classic:size-5 classic:rounded-[5px] classic:bg-card classic:shadow-none classic:hover:border-leaf classic:focus-visible:ring-0 classic:focus-visible:outline-solid classic:focus-visible:outline-2 classic:focus-visible:outline-offset-[3px] classic:focus-visible:outline-ring classic:aria-invalid:border-danger classic:disabled:opacity-100 classic:disabled:bg-muted classic:disabled:border-input classic:disabled:text-muted-foreground',
         props.class)"
  >
    <CheckboxIndicator
      data-slot="checkbox-indicator"
      class="grid place-content-center text-current transition-none"
    >
      <slot v-bind="slotProps">
        <Minus v-if="slotProps.modelValue === 'indeterminate'" class="size-3.5" :stroke-width="2.25" />
        <Check v-else class="size-3.5" :stroke-width="2.25" />
      </slot>
    </CheckboxIndicator>
  </CheckboxRoot>
</template>
