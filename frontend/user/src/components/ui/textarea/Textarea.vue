<script setup lang="ts">
import type { HTMLAttributes } from "vue"
import { useVModel } from "@vueuse/core"
import { cn } from "@/lib/utils"

const props = defineProps<{
  class?: HTMLAttributes["class"]
  defaultValue?: string | number
  modelValue?: string | number
}>()

const emits = defineEmits<{
  (e: "update:modelValue", payload: string | number): void
}>()

const modelValue = useVModel(props, "modelValue", emits, {
  passive: true,
  defaultValue: props.defaultValue,
})
</script>

<template>
  <textarea v-model="modelValue" :class="cn('block min-h-[68px] w-full min-w-0 max-w-full rounded-lg border border-input bg-card/70 px-3.5 py-2.5 text-sm transition-[border-color,background-color,box-shadow] duration-[var(--ui-duration-fast)] ease-out placeholder:text-muted-foreground/80 hover:border-hairline-strong focus-visible:outline-none focus-visible:border-primary/60 focus-visible:bg-card focus-visible:ring-[3px] focus-visible:ring-primary/15 disabled:cursor-not-allowed disabled:opacity-50 classic:min-h-[112px] classic:resize-y classic:rounded-md classic:border-input classic:bg-card classic:px-3 classic:py-2.5 classic:text-base classic:text-foreground classic:caret-leaf classic:placeholder:text-muted-foreground classic:hover:border-leaf classic:focus-visible:border-leaf classic:focus-visible:ring-0 classic:focus-visible:outline-solid classic:focus-visible:outline-2 classic:focus-visible:outline-offset-[3px] classic:focus-visible:outline-ring classic:aria-invalid:border-danger classic:disabled:opacity-100 classic:disabled:bg-muted classic:disabled:text-muted-foreground classic:disabled:border-input', props.class)" />
</template>
