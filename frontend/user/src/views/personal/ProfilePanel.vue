<template>
  <div
    class="yunyou-ticket-panel rounded-2xl border border-border bg-card p-5 shadow-sm sm:p-6 classic:rounded-[14px] classic:border-[var(--yy-edge)] classic:bg-[var(--yy-panel)] classic:p-[var(--yy-block)_var(--yy-pad)] classic:sm:p-[var(--yy-block)_var(--yy-pad)] classic:shadow-[var(--yy-lift)]"
  >
    <PanelHeading :title="t('personalCenter.profile.title')" :description="t('personalCenter.profile.subtitle')" :icon="UserCircle">
      <template #actions>
        <Badge variant="accent" size="sm">{{ t('personalCenter.tabs.profile') }}</Badge>
      </template>
    </PanelHeading>

    <Alert v-if="profileAlert" class="mb-5" :variant="pageAlertVariant(profileAlert.level)" :class="pageAlertToneClass(profileAlert.level)">
      <AlertDescription>{{ profileAlert.message }}</AlertDescription>
    </Alert>

    <form class="max-w-[560px] space-y-5 classic:max-w-none" @submit.prevent="handleSaveProfile">
      <div class="space-y-4 classic:grid classic:grid-cols-1 classic:gap-4 classic:space-y-0 classic:md:grid-cols-2">
        <div class="min-w-0">
          <Label class="mb-2 block text-sm font-semibold classic:mb-1.5 classic:text-[14px] classic:leading-[20px]">
            {{ t('personalCenter.profile.emailLabel') }}
          </Label>
          <Input
            :model-value="userProfileStore.profile?.email || ''"
            disabled
            class="min-h-11 text-base sm:text-sm classic:min-h-[46px] classic:rounded-[9px] classic:bg-muted classic:text-[16px] classic:text-muted-foreground classic:md:text-[14px]"
          />
        </div>

        <div class="min-w-0">
          <Label class="mb-2 block text-sm font-semibold classic:mb-1.5 classic:text-[14px] classic:leading-[20px]">
            {{ t('personalCenter.profile.nicknameLabel') }}
          </Label>
          <Input
            v-model="profileForm.nickname"
            :placeholder="t('personalCenter.profile.nicknamePlaceholder')"
            maxlength="32"
            class="min-h-11 text-base sm:text-sm classic:min-h-[46px] classic:rounded-[9px] classic:text-[16px] classic:md:text-[14px]"
          />
        </div>
      </div>

      <div class="flex flex-col gap-3 border-t border-border pt-5 sm:flex-row sm:items-center sm:justify-between classic:border-dashed classic:border-[var(--yy-rule)] classic:pt-4">
        <p class="text-xs text-muted-foreground">{{ t('personalCenter.profile.subtitle') }}</p>
        <Button
          type="submit"
          :disabled="userProfileStore.savingProfile"
          class="min-h-11 w-full font-semibold sm:w-auto classic:min-h-[46px] classic:rounded-[10px]"
        >
          {{ userProfileStore.savingProfile ? t('personalCenter.profile.saving') : t('personalCenter.profile.save') }}
        </Button>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { UserCircle } from 'lucide-vue-next'
import { pageAlertVariant, pageAlertToneClass, type PageAlert } from '../../utils/alerts'
import { useUserProfileStore } from '../../stores/userProfile'
import PanelHeading from '../../components/shared/PanelHeading.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Label } from '@/components/ui/label'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'

const { t } = useI18n()
const userProfileStore = useUserProfileStore()

const profileForm = reactive({
  nickname: '',
})

const profileAlert = ref<PageAlert | null>(null)

const handleSaveProfile = async () => {
  profileAlert.value = null
  const payload = {
    nickname: profileForm.nickname.trim(),
    locale: 'zh-CN',
  }
  const ok = await userProfileStore.saveProfile(payload)
  if (!ok) {
    profileAlert.value = {
      level: 'error',
      message: userProfileStore.profileError || t('personalCenter.common.saveFailed'),
    }
    return
  }
  profileAlert.value = {
    level: 'success',
    message: t('personalCenter.profile.saveSuccess'),
  }
}

watch(
  () => userProfileStore.profile,
  (profile) => {
    if (!profile) return
    profileForm.nickname = profile.nickname || ''
  },
  { immediate: true }
)
</script>
