<script setup lang="ts">
import type { HTMLAttributes } from "vue"
import { cn } from "@/lib/utils"

const props = defineProps<{
  class?: HTMLAttributes["class"]
}>()
</script>

<template>
  <h3
    :class="
      cn('font-semibold leading-none tracking-tight classic:text-lg classic:font-semibold classic:leading-snug classic:tracking-normal', props.class)
    "
  >
    <slot />
  </h3>
</template>
