<script setup lang="ts">
import type { HTMLAttributes } from "vue"
import { cn } from "@/lib/utils"

const props = defineProps<{
  class?: HTMLAttributes["class"]
}>()
</script>

<template>
  <div :class="cn('flex flex-col gap-y-1.5 p-6 classic:gap-y-2 classic:p-4 classic:md:p-5', props.class)">
    <slot />
  </div>
</template>
