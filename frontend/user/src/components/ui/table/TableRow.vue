<script setup lang="ts">
import type { HTMLAttributes } from "vue"
import { cn } from "@/lib/utils"

const props = defineProps<{
  class?: HTMLAttributes["class"]
}>()
</script>

<template>
  <tr :class="cn('border-b transition-colors hover:bg-muted/50 data-[state=selected]:bg-muted classic:min-h-[52px] classic:border-border classic:duration-[var(--ui-duration-fast)] classic:hover:bg-secondary classic:data-[state=selected]:bg-primary-soft', props.class)">
    <slot />
  </tr>
</template>
