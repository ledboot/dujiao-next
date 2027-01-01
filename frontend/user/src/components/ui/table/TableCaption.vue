<script setup lang="ts">
import type { HTMLAttributes } from "vue"
import { cn } from "@/lib/utils"

const props = defineProps<{
  class?: HTMLAttributes["class"]
}>()
</script>

<template>
  <caption :class="cn('mt-4 text-sm text-muted-foreground classic:mt-3 classic:text-[13px]', props.class)">
    <slot />
  </caption>
</template>
