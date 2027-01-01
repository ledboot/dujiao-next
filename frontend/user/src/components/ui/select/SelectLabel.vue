<script setup lang="ts">
import type { SelectLabelProps } from "reka-ui"
import type { HTMLAttributes } from "vue"
import { SelectLabel } from "reka-ui"
import { cn } from "@/lib/utils"

const props = defineProps<SelectLabelProps & { class?: HTMLAttributes["class"] }>()
</script>

<template>
  <SelectLabel :class="cn('px-2 py-1.5 text-sm font-semibold classic:px-2 classic:py-1.5 classic:text-[13px] classic:font-semibold classic:text-muted-foreground', props.class)">
    <slot />
  </SelectLabel>
</template>
