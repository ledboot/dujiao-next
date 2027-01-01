<script setup lang="ts">
import type { SelectItemProps } from "reka-ui"
import type { HTMLAttributes } from "vue"
import { reactiveOmit } from "@vueuse/core"
import { Check } from "lucide-vue-next"
import {
  SelectItem,
  SelectItemIndicator,
  SelectItemText,
  useForwardProps,
} from "reka-ui"
import { cn } from "@/lib/utils"

const props = defineProps<SelectItemProps & { class?: HTMLAttributes["class"] }>()

const delegatedProps = reactiveOmit(props, "class")

const forwardedProps = useForwardProps(delegatedProps)
</script>

<template>
  <SelectItem
    v-bind="forwardedProps"
    :class="
      cn(
        'relative flex w-full cursor-default select-none items-center rounded-sm py-1.5 pl-2 pr-8 text-sm outline-none focus:bg-accent focus:text-accent-foreground data-[disabled]:pointer-events-none data-[disabled]:opacity-50 classic:min-h-11 classic:cursor-pointer classic:rounded-sm classic:py-2.5 classic:pl-3 classic:pr-9 classic:text-sm classic:text-foreground classic:transition-colors classic:duration-[var(--ui-duration-fast)] classic:focus:bg-secondary classic:focus:text-foreground classic:data-[state=checked]:bg-primary-soft classic:data-[state=checked]:text-leaf classic:data-[state=checked]:font-semibold classic:data-[disabled]:opacity-100 classic:data-[disabled]:text-muted-foreground',
        props.class,
      )
    "
  >
    <span class="absolute right-2.5 flex size-4 items-center justify-center">
      <SelectItemIndicator>
        <Check class="size-4 classic:text-leaf" :stroke-width="2" />
      </SelectItemIndicator>
    </span>

    <SelectItemText>
      <slot />
    </SelectItemText>
  </SelectItem>
</template>
