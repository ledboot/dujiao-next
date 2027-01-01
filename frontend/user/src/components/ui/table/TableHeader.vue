<script setup lang="ts">
import type { HTMLAttributes } from "vue"
import { cn } from "@/lib/utils"

const props = defineProps<{
  class?: HTMLAttributes["class"]
}>()
</script>

<template>
  <thead :class="cn('[&_tr]:border-b classic:[&_tr]:border-border classic:bg-secondary/60', props.class)">
    <slot />
  </thead>
</template>
