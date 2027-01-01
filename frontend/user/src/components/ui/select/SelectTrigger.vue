<script setup lang="ts">
import type { SelectTriggerProps } from "reka-ui"
import type { HTMLAttributes } from "vue"
import { reactiveOmit } from "@vueuse/core"
import { ChevronDown } from "lucide-vue-next"
import { SelectIcon, SelectTrigger, useForwardProps } from "reka-ui"
import { cn } from "@/lib/utils"

const props = defineProps<SelectTriggerProps & { class?: HTMLAttributes["class"] }>()

const delegatedProps = reactiveOmit(props, "class")

const forwardedProps = useForwardProps(delegatedProps)
</script>

<template>
  <SelectTrigger
    v-bind="forwardedProps"
    :class="cn(
      'flex h-9 w-full min-w-0 max-w-full items-center justify-between gap-2 whitespace-nowrap rounded-lg border border-input bg-card/70 px-3.5 py-2 text-sm transition-[border-color,background-color,box-shadow] duration-[var(--ui-duration-fast)] ease-out ring-offset-background data-[placeholder]:text-muted-foreground hover:border-hairline-strong focus:outline-none focus:border-primary/60 focus:ring-[3px] focus:ring-primary/15 disabled:cursor-not-allowed disabled:opacity-50 [&>span]:min-w-0 [&>span]:truncate text-start classic:h-auto classic:min-h-11 classic:whitespace-normal classic:rounded-md classic:border-input classic:bg-card classic:px-3 classic:py-2 classic:text-base classic:text-foreground classic:hover:border-leaf classic:focus:border-leaf classic:focus:ring-0 classic:focus-visible:outline-solid classic:focus-visible:outline-2 classic:focus-visible:outline-offset-[3px] classic:focus-visible:outline-ring classic:disabled:opacity-100 classic:disabled:bg-muted classic:disabled:text-muted-foreground classic:[&>span]:whitespace-normal classic:[&>span]:text-start',
      props.class,
    )"
  >
    <slot />
    <SelectIcon as-child>
      <ChevronDown class="size-4 opacity-50 classic:opacity-100 classic:text-muted-foreground shrink-0 transition-transform duration-200" aria-hidden="true" />
    </SelectIcon>
  </SelectTrigger>
</template>
