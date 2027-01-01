<script setup lang="ts">
import type { HTMLAttributes } from "vue"
import { cn } from "@/lib/utils"

const props = defineProps<{
  class?: HTMLAttributes["class"]
}>()
</script>

<template>
  <h5 :class="cn('mb-1 font-medium leading-none tracking-tight classic:text-sm classic:font-semibold classic:leading-snug classic:tracking-normal', props.class)">
    <slot />
  </h5>
</template>
