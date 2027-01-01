<script setup lang="ts">
import type { HTMLAttributes } from "vue"
import { cn } from "@/lib/utils"

const props = defineProps<{
  class?: HTMLAttributes["class"]
}>()
</script>

<template>
  <div :class="cn('flex items-center p-6 pt-0 classic:px-4 classic:pb-4 classic:pt-0 classic:md:px-5 classic:md:pb-5', props.class)">
    <slot />
  </div>
</template>
