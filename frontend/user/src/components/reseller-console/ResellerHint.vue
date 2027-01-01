<template>
  <TooltipProvider :delay-duration="100">
    <Tooltip>
      <TooltipTrigger as-child>
        <button
          type="button"
          class="inline-flex h-11 w-11 -mx-2.5 -my-2.5 shrink-0 items-center justify-center rounded-md align-middle text-muted-foreground transition-colors duration-[var(--ui-duration-fast)] hover:text-foreground"
          :aria-label="text"
        >
          <Info class="h-4 w-4" aria-hidden="true" />
        </button>
      </TooltipTrigger>
      <TooltipContent class="max-w-xs leading-relaxed">
        {{ text }}
      </TooltipContent>
    </Tooltip>
  </TooltipProvider>
</template>

<script setup lang="ts">
import { Info } from 'lucide-vue-next'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'

defineProps<{ text: string }>()
</script>
