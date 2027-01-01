<template>
  <slot v-if="!error" />
  <div v-else class="flex flex-col items-center justify-center py-12 px-4 text-center">
    <Card role="alert" class="w-full max-w-md p-6 sm:p-8">
      <div class="mx-auto flex size-12 items-center justify-center rounded-lg bg-danger-soft text-danger" aria-hidden="true">
        <AlertCircle class="size-6" :stroke-width="1.75" />
      </div>
      <h3 class="mt-4 text-lg font-bold text-foreground">{{ t('common.error') }}</h3>
      <p class="mt-2 text-sm leading-relaxed text-ink-secondary text-pretty">{{ displayMessage }}</p>
      <Button type="button" class="mt-6" @click="retry">
        <RotateCw class="size-4" :stroke-width="2" aria-hidden="true" />
        <span>{{ t('errorBoundary.retry') }}</span>
      </Button>
    </Card>
  </div>
</template>

<script setup lang="ts">
import { ref, onErrorCaptured } from 'vue'
import { useI18n } from 'vue-i18n'
import { AlertCircle, RotateCw } from 'lucide-vue-next'
import { Card } from '@/components/ui/card'
import { Button } from '@/components/ui/button'

const { t } = useI18n()

const error = ref<Error | null>(null)

const displayMessage = ref('')

onErrorCaptured((err: Error) => {
  error.value = err
  displayMessage.value = err.message || t('errorBoundary.defaultMessage')
  return false
})

const retry = () => {
  error.value = null
  displayMessage.value = ''
}
</script>
