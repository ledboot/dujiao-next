<template>
  <div :class="gallery ? 'w-24 shrink-0' : ''">
    <span v-if="label" class="mb-2 block text-sm font-semibold text-foreground">{{ label }}</span>
    <div class="flex items-start gap-3">
      <div
        class="group relative flex shrink-0 items-center justify-center overflow-hidden rounded-md border border-dashed border-input bg-secondary transition-[border-color,background-color] duration-[var(--ui-duration-fast)] hover:border-leaf hover:bg-muted focus-within:outline-solid focus-within:outline-2 focus-within:outline-offset-[3px] focus-within:outline-ring"
        :class="gallery ? ['h-24 w-24', modelValue ? 'border-solid border-border' : 'border-dashed'] : wide ? 'h-20 w-32' : 'h-20 w-20'"
      >
        <img v-if="modelValue && !broken" :src="preview" alt="" class="theme-img-edge h-full w-full object-contain" @error="broken = true" />
        <Loader2 v-else-if="uploading" class="h-5 w-5 animate-spin text-muted-foreground" aria-hidden="true" />
        <ImageOff v-else-if="modelValue && broken" class="h-5 w-5 text-danger" aria-hidden="true" />
        <Plus v-else-if="gallery" class="h-6 w-6 text-muted-foreground" aria-hidden="true" />
        <span v-else class="flex flex-col items-center gap-1 px-1 text-center text-muted-foreground">
          <ImagePlus class="h-5 w-5" aria-hidden="true" />
          <span class="text-xs font-medium leading-tight">{{ uploadLabel }}</span>
        </span>
        <span v-if="modelValue && !gallery" class="pointer-events-none absolute inset-x-0 bottom-0 border-t border-border bg-card py-1 text-center text-xs font-medium text-foreground">{{ replaceLabel }}</span>
        <div v-if="gallery && modelValue" class="pointer-events-none absolute inset-0 z-10 flex flex-col items-center justify-center gap-1 bg-[var(--ui-scrim)] opacity-0 transition-opacity duration-[var(--ui-duration-fast)] group-hover:opacity-100 group-focus-within:opacity-100 max-sm:opacity-100">
          <span class="w-[calc(100%-12px)] truncate rounded-sm bg-card px-2 py-1 text-center text-xs font-semibold text-foreground">{{ replaceLabel }}</span>
          <button type="button" class="pointer-events-auto relative z-20 inline-flex h-11 w-11 items-center justify-center rounded-sm bg-danger text-base font-semibold text-destructive-foreground transition-colors duration-[var(--ui-duration-fast)] hover:bg-danger-hover focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring" :aria-label="removeLabel" :disabled="uploading" @click="emit('update:modelValue', '')">&times;</button>
        </div>
        <input
          type="file"
          accept="image/*"
          class="absolute inset-0 h-full w-full cursor-pointer opacity-0 disabled:cursor-not-allowed"
          :aria-label="modelValue ? replaceLabel : uploadLabel"
          :disabled="uploading"
          @change="onFileChange"
        />
      </div>

      <div v-if="!gallery" class="min-w-0 flex-1 space-y-1.5">
        <div class="flex flex-wrap items-center gap-2">
          <Button
            v-if="modelValue"
            type="button"
            variant="ghost"
            size="sm"
            class="text-danger hover:bg-danger-soft hover:text-danger"
            :disabled="uploading"
            @click="emit('update:modelValue', '')"
          >
            <Trash2 class="h-4 w-4" aria-hidden="true" />
            {{ removeLabel }}
          </Button>
        </div>
        <p v-if="error" role="alert" class="text-xs font-medium text-danger">{{ error }}</p>
        <p v-else-if="hint" class="text-xs text-muted-foreground">{{ hint }}</p>
      </div>
    </div>
    <p v-if="gallery && error" role="alert" class="mt-1 text-xs font-medium text-danger">{{ error }}</p>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ImageOff, ImagePlus, Loader2, Plus, Trash2 } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { resellerAPI } from '../../api'
import { getImageUrl } from '../../utils/image'

const props = defineProps<{
  modelValue: string
  label?: string
  hint?: string
  wide?: boolean
  gallery?: boolean
}>()
const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void
  (e: 'uploading', value: boolean): void
}>()

const { t } = useI18n()
const uploading = ref(false)
const error = ref('')
const broken = ref(false)

const preview = computed(() => (props.modelValue ? getImageUrl(props.modelValue) : ''))
const uploadLabel = computed(() => t('personalCenter.reseller.siteConfig.upload'))
const replaceLabel = computed(() => t('personalCenter.reseller.siteConfig.replace'))
const removeLabel = computed(() => t('personalCenter.reseller.siteConfig.actions.remove'))

watch(
  () => props.modelValue,
  () => {
    broken.value = false
  },
)

const onFileChange = async (e: Event) => {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file || uploading.value) return
  uploading.value = true
  emit('uploading', true)
  error.value = ''
  try {
    const res = await resellerAPI.uploadImage(file)
    const url = res.data?.data?.url
    if (!url) throw new Error(t('personalCenter.reseller.siteConfig.uploadFailed'))
    broken.value = false
    emit('update:modelValue', url)
  } catch (err: any) {
    error.value = err?.message || t('personalCenter.reseller.siteConfig.uploadFailed')
  } finally {
    uploading.value = false
    emit('uploading', false)
  }
}
</script>
