<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { RefreshCw } from 'lucide-vue-next'
import { captchaAPI, type CaptchaPayload } from '../../api'
import { Input } from '@/components/ui/input'

const { t } = useI18n()

const props = withDefaults(defineProps<{
  modelValue?: CaptchaPayload
  disabled?: boolean
}>(), {
  modelValue: () => ({}),
  disabled: false,
})

const emit = defineEmits<{
  (event: 'update:modelValue', value: CaptchaPayload): void
  (event: 'config-stale'): void
}>()

const loading = ref(false)
const imageBase64 = ref('')
const captchaID = ref(props.modelValue?.captcha_id || '')
const captchaCode = ref(props.modelValue?.captcha_code || '')

const syncModel = () => {
  emit('update:modelValue', {
    captcha_id: captchaID.value,
    captcha_code: captchaCode.value,
  })
}

const refresh = async (clearCode = true) => {
  loading.value = true
  try {
    const res = await captchaAPI.image()
    const data = res.data?.data as { captcha_id?: string; image_base64?: string } | undefined
    captchaID.value = String(data?.captcha_id || '')
    imageBase64.value = String(data?.image_base64 || '')
    if (clearCode) {
      captchaCode.value = ''
    }
    syncModel()
  } catch {
    captchaID.value = ''
    imageBase64.value = ''
    captchaCode.value = ''
    syncModel()
    emit('config-stale')
  } finally {
    loading.value = false
  }
}

const clear = () => {
  captchaCode.value = ''
  syncModel()
}

watch(captchaCode, () => {
  syncModel()
})

onMounted(() => {
  refresh()
})

defineExpose({
  refresh,
  clear,
})
</script>

<template>
  <div class="space-y-2.5">
    <div class="flex flex-wrap items-center gap-3">
      <img
        v-if="imageBase64"
        :src="imageBase64"
        :alt="t('classic.captchaImage')"
        class="h-11 w-auto max-w-full rounded-md border border-border bg-secondary object-contain"
      />
      <button
        type="button"
        class="theme-link inline-flex min-h-11 items-center gap-1.5 rounded-md px-2 text-sm font-medium disabled:pointer-events-none disabled:text-muted-foreground"
        :disabled="disabled || loading"
        @click="refresh()"
      >
        <RefreshCw
          class="size-4 shrink-0"
          :class="{ 'motion-safe:animate-[spin_960ms_linear_infinite]': loading }"
          :stroke-width="1.75"
          aria-hidden="true"
        />
        <span>{{ loading ? t('auth.common.captchaRefreshing') : t('auth.common.captchaRefresh') }}</span>
      </button>
    </div>
    <Input
      v-model="captchaCode"
      type="text"
      :placeholder="t('auth.common.captchaCodePlaceholder')"
      :disabled="disabled"
      autocomplete="off"
    />
  </div>
</template>
