<template>
  <Card :class="embedded ? 'p-5 sm:p-6' : 'p-5 sm:p-6'">
    <div
      class="mb-5 flex flex-col gap-3 md:flex-row md:items-center"
      :class="embedded ? 'md:justify-end' : 'md:justify-between'"
    >
      <div v-if="!embedded" class="min-w-0">
        <h2 class="text-xl font-bold text-foreground">{{ t('personalCenter.reseller.siteConfig.title') }}</h2>
        <p class="mt-1 text-sm text-ink-secondary">{{ t('personalCenter.reseller.siteConfig.subtitle') }}</p>
      </div>
      <Button type="button" variant="outline" size="sm" :disabled="loading" @click="loadConfig">
        <RotateCcw class="h-4 w-4" :class="loading ? 'animate-spin' : ''" aria-hidden="true" />
        {{ t('orders.filters.refresh') }}
      </Button>
    </div>

    <Alert
      v-if="alert"
      class="mb-5"
      :variant="pageAlertVariant(alert.level)"
      :class="pageAlertToneClass(alert.level)"
    >
      <AlertDescription>{{ alert.message }}</AlertDescription>
    </Alert>

    <div v-if="loading" class="space-y-3" aria-busy="true">
      <div v-for="idx in 4" :key="idx" aria-hidden="true" class="theme-skeleton h-14 rounded-md border border-border"></div>
    </div>

    <div v-else-if="!canEdit" class="rounded-md border border-dashed border-hairline-strong px-4 py-8 text-center text-sm text-ink-secondary">
      <Lock class="mx-auto mb-2 h-5 w-5 text-muted-foreground" aria-hidden="true" />
      {{ t('personalCenter.reseller.siteConfig.inactive') }}
    </div>

    <form v-else class="space-y-5 pb-20" @submit.prevent="handleSave">
      <div class="space-y-5">
        <div class="rounded-lg border border-border bg-secondary p-2">
          <div class="grid grid-cols-1 gap-2 sm:grid-cols-2 lg:grid-cols-4">
            <button
              v-for="section in siteConfigSections"
              :key="section.value"
              type="button"
              :aria-pressed="activeSection === section.value"
              class="min-h-11 rounded-md border px-3 py-2.5 text-start transition-[background-color,border-color,color] duration-[var(--ui-duration-fast)]"
              :class="activeSection === section.value
                ? 'border-leaf bg-primary-soft text-foreground'
                : 'border-transparent bg-transparent text-ink-secondary hover:bg-card hover:text-foreground'"
              @click="activeSection = section.value"
            >
              <span class="flex min-w-0 items-center gap-2.5">
                <span
                  class="flex h-8 w-8 shrink-0 items-center justify-center rounded-sm"
                  :class="activeSection === section.value ? 'bg-card text-leaf' : 'bg-card/80 text-ink-secondary'"
                  aria-hidden="true"
                >
                  <component :is="section.icon" class="h-4 w-4" />
                </span>
                <span class="min-w-0">
                  <span class="block text-sm font-semibold text-foreground">{{ section.label }}</span>
                  <span class="block text-xs font-normal text-muted-foreground">{{ section.description }}</span>
                </span>
              </span>
            </button>
          </div>
        </div>

        <div v-show="activeSection === 'brand'" class="mt-0">
      <!-- 基础品牌 -->
      <section class="rounded-lg border border-border bg-card p-4 sm:p-5">
        <div class="mb-4 flex items-center gap-3">
          <span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-primary-soft text-leaf" aria-hidden="true">
            <Store class="h-4 w-4" />
          </span>
          <div class="min-w-0">
            <h3 class="text-base font-bold text-foreground">{{ t('personalCenter.reseller.siteConfig.sections.brand') }}</h3>
            <p class="text-xs text-muted-foreground">{{ t('personalCenter.reseller.siteConfig.descriptions.brand') }}</p>
          </div>
        </div>
        <div class="grid grid-cols-1 gap-4 md:grid-cols-3">
          <label class="block">
            <span class="mb-2 block text-sm font-semibold text-foreground">{{ t('personalCenter.reseller.siteConfig.fields.siteName') }}</span>
            <Input v-model.trim="form.site_name" type="text" maxlength="120" class="min-h-11 text-base sm:text-sm" />
          </label>
          <ResellerImageField
            v-model="form.logo"
            :label="t('personalCenter.reseller.siteConfig.fields.logo')"
            :hint="t('personalCenter.reseller.siteConfig.uploadHint')"
          />
          <ResellerImageField
            v-model="form.favicon"
            :label="t('personalCenter.reseller.siteConfig.fields.favicon')"
            :hint="t('personalCenter.reseller.siteConfig.uploadHint')"
          />
        </div>
      </section>
        </div>

        <div v-show="activeSection === 'support'" class="mt-0">
      <!-- 客服联系方式 -->
      <section class="rounded-lg border border-border bg-card p-4 sm:p-5">
        <div class="mb-4 flex items-center gap-3">
          <span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-primary-soft text-leaf" aria-hidden="true">
            <LifeBuoy class="h-4 w-4" />
          </span>
          <div class="min-w-0">
            <h3 class="text-base font-bold text-foreground">{{ t('personalCenter.reseller.siteConfig.sections.support') }}</h3>
            <p class="text-xs text-muted-foreground">{{ t('personalCenter.reseller.siteConfig.descriptions.support') }}</p>
          </div>
        </div>
        <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
          <label v-for="item in supportFields" :key="item.key" class="block">
            <span class="mb-2 block text-sm font-semibold text-foreground">{{ t(item.label) }}</span>
            <div class="relative">
              <component :is="item.icon" class="pointer-events-none absolute start-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
              <Input v-model.trim="form.support![item.key]" type="text" class="min-h-11 ps-9 text-base sm:text-sm" :placeholder="item.placeholder" />
            </div>
            <p class="mt-1.5 font-mono text-xs text-muted-foreground">{{ item.hint }}</p>
          </label>
        </div>
      </section>
        </div>

        <div v-show="activeSection === 'content'" class="mt-0 space-y-5">
      <!-- SEO -->
      <section class="rounded-lg border border-border bg-card p-4 sm:p-5">
        <div class="mb-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div class="flex items-center gap-3">
            <span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-primary-soft text-leaf" aria-hidden="true">
              <Search class="h-4 w-4" />
            </span>
            <div class="min-w-0">
              <h3 class="text-base font-bold text-foreground">{{ t('personalCenter.reseller.siteConfig.sections.seo') }}</h3>
              <p class="text-xs text-muted-foreground">{{ t('personalCenter.reseller.siteConfig.descriptions.seo') }}</p>
            </div>
          </div>
          <ResellerLocaleTabs v-model="activeLocale" :labels="localeLabels" />
        </div>
        <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
          <label class="block">
            <span class="mb-2 block text-sm font-semibold text-foreground">{{ t('personalCenter.reseller.siteConfig.fields.seoTitle') }}</span>
            <Input v-model.trim="form.seo!.title[activeLocale]" type="text" class="min-h-11 text-base sm:text-sm" />
          </label>
          <label class="block">
            <span class="mb-2 block text-sm font-semibold text-foreground">{{ t('personalCenter.reseller.siteConfig.fields.seoKeywords') }}</span>
            <Input v-model.trim="form.seo!.keywords[activeLocale]" type="text" class="min-h-11 text-base sm:text-sm" />
          </label>
          <label class="block md:col-span-2">
            <span class="mb-2 block text-sm font-semibold text-foreground">{{ t('personalCenter.reseller.siteConfig.fields.seoDescription') }}</span>
            <Textarea v-model.trim="form.seo!.description[activeLocale]" rows="2" class="text-base sm:text-sm" />
          </label>
          <div class="md:col-span-2">
            <ResellerImageField
              v-model="form.seo!.default_og_image"
              wide
              :label="t('personalCenter.reseller.siteConfig.fields.ogImage')"
              :hint="t('personalCenter.reseller.siteConfig.uploadHint')"
            />
          </div>
        </div>
      </section>

      <!-- 站点公告 -->
      <section class="overflow-hidden rounded-lg border border-border bg-card">
        <div class="border-b border-border bg-secondary/50 p-4 sm:p-5">
          <div class="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
            <div class="flex items-start gap-3">
              <span class="flex h-10 w-10 shrink-0 items-center justify-center rounded-md bg-primary-soft text-leaf" aria-hidden="true">
                <Megaphone class="h-5 w-5" />
              </span>
              <div class="min-w-0">
                <h3 class="text-base font-bold text-foreground">{{ t('personalCenter.reseller.siteConfig.sections.announcement') }}</h3>
                <p class="mt-1 max-w-2xl text-xs text-ink-secondary">{{ t('personalCenter.reseller.siteConfig.descriptions.announcement') }}</p>
              </div>
            </div>
            <div class="flex flex-wrap items-center gap-2">
              <span
                class="inline-flex min-h-[26px] items-center gap-1.5 rounded-sm px-2.5 py-0.5 text-xs font-semibold"
                :class="form.announcement!.enabled ? 'bg-success-soft text-success' : 'border border-border bg-card text-ink-secondary'"
              >
                <span class="h-1.5 w-1.5 rounded-full" :class="form.announcement!.enabled ? 'bg-success' : 'bg-muted-foreground'" aria-hidden="true"></span>
                {{ form.announcement!.enabled ? t('personalCenter.reseller.siteConfig.announcementPanel.enabledStatus') : t('personalCenter.reseller.siteConfig.announcementPanel.disabledStatus') }}
              </span>
              <label class="inline-flex min-h-11 cursor-pointer items-center gap-2 rounded-md border border-border bg-card px-3 py-1.5 text-sm font-medium text-foreground">
                <Switch v-model="form.announcement!.enabled" />
                <span>{{ t('personalCenter.reseller.siteConfig.fields.announcementEnabled') }}</span>
              </label>
            </div>
          </div>
        </div>

        <div class="grid grid-cols-1 gap-5 p-4 lg:grid-cols-[minmax(0,1.08fr)_minmax(320px,0.92fr)] sm:p-5">
          <div class="min-w-0 space-y-4">
            <div class="rounded-md border border-border bg-secondary/40 p-4">
              <div class="mb-3">
                <h4 class="text-sm font-bold text-foreground">{{ t('personalCenter.reseller.siteConfig.announcementPanel.publishSettings') }}</h4>
                <p class="mt-1 text-xs text-muted-foreground">{{ t('personalCenter.reseller.siteConfig.announcementPanel.publishSettingsHint') }}</p>
              </div>
              <div class="grid gap-4 md:grid-cols-[minmax(0,1fr)_auto] md:items-end">
                <div class="block">
                  <span class="mb-2 block text-sm font-semibold text-foreground">{{ t('personalCenter.reseller.siteConfig.fields.announcementType') }}</span>
                  <Select v-model="form.announcement!.type">
                    <SelectTrigger class="min-h-11 w-full">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem v-for="opt in announcementTypeOptions" :key="opt.value" :value="opt.value">
                        <span class="flex items-center gap-2">
                          <component :is="opt.icon" class="h-4 w-4" :class="opt.iconClass" aria-hidden="true" />
                          {{ t(opt.label) }}
                        </span>
                      </SelectItem>
                    </SelectContent>
                  </Select>
                </div>
                <div class="block">
                  <span class="mb-2 block text-sm font-semibold text-foreground">{{ t('personalCenter.reseller.siteConfig.announcementPanel.language') }}</span>
                  <ResellerLocaleTabs v-model="activeLocale" :labels="localeLabels" />
                </div>
              </div>
            </div>

            <label class="block">
              <span class="mb-2 block text-sm font-semibold text-foreground">{{ t('personalCenter.reseller.siteConfig.fields.announcementTitle') }}</span>
              <Input v-model.trim="form.announcement!.title[activeLocale]" class="min-h-11 text-base font-semibold" type="text" />
            </label>

            <div class="block">
              <span class="mb-2 block text-sm font-semibold text-foreground">{{ t('personalCenter.reseller.siteConfig.fields.announcementContent') }}</span>
              <ResellerRichText :key="`ann-${activeLocale}`" v-model="form.announcement!.content[activeLocale]" />
            </div>
          </div>

          <aside class="min-w-0 rounded-md border border-border bg-background p-3.5">
            <div class="mb-3 flex flex-wrap items-center justify-between gap-2 px-1">
              <div class="min-w-0">
                <p class="text-xs font-semibold text-muted-foreground">{{ t('personalCenter.reseller.siteConfig.announcementPanel.livePreview') }}</p>
                <p class="mt-0.5 text-xs text-muted-foreground">{{ t('personalCenter.reseller.siteConfig.announcementPanel.previewHint') }}</p>
              </div>
              <span class="rounded-sm px-2 py-0.5 text-xs font-semibold" :class="announcementToneView.badgeClass">
                {{ t(announcementToneView.label) }}
              </span>
            </div>

            <div
              class="min-h-[220px] rounded-md border p-4 transition-colors duration-[var(--ui-duration-fast)]"
              :class="form.announcement!.enabled ? announcementToneView.previewClass : 'border-dashed border-hairline-strong bg-secondary/40 text-muted-foreground'"
            >
              <div v-if="form.announcement!.enabled && hasAnnouncementPreview" class="flex items-start gap-3">
                <span class="mt-0.5 flex h-9 w-9 shrink-0 items-center justify-center rounded-md" :class="announcementToneView.iconWrapClass" aria-hidden="true">
                  <component :is="announcementToneView.icon" class="h-5 w-5" />
                </span>
                <div class="min-w-0 flex-1">
                  <p v-if="form.announcement!.title[activeLocale]" class="text-base font-bold text-foreground [overflow-wrap:anywhere]">
                    {{ form.announcement!.title[activeLocale] }}
                  </p>
                  <div
                    v-if="announcementPreviewHtml"
                    class="theme-prose prose prose-sm dark:prose-invert mt-2 max-w-none [overflow-wrap:anywhere]"
                    v-html="announcementPreviewHtml"
                  ></div>
                </div>
              </div>
              <div v-else class="flex min-h-[188px] flex-col items-center justify-center text-center">
                <span class="flex h-12 w-12 items-center justify-center rounded-md border border-border bg-secondary text-muted-foreground" aria-hidden="true">
                  <Megaphone class="h-5 w-5" />
                </span>
                <p class="mt-3 text-sm font-semibold text-foreground">
                  {{ form.announcement!.enabled ? t('personalCenter.reseller.siteConfig.announcementPanel.emptyPreviewTitle') : t('personalCenter.reseller.siteConfig.announcementPanel.disabledPreviewTitle') }}
                </p>
                <p class="mt-1 max-w-xs text-xs text-muted-foreground">
                  {{ form.announcement!.enabled ? t('personalCenter.reseller.siteConfig.announcementPanel.emptyPreviewDescription') : t('personalCenter.reseller.siteConfig.announcementPanel.disabledPreviewDescription') }}
                </p>
              </div>
            </div>
          </aside>
        </div>
      </section>
        </div>

        <div v-show="activeSection === 'navigation'" class="mt-0 space-y-5">
      <!-- 页脚链接 -->
      <section class="rounded-lg border border-border bg-card p-4 sm:p-5">
        <div class="mb-4 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div class="flex items-center gap-3">
            <span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-primary-soft text-leaf" aria-hidden="true">
              <Link2 class="h-4 w-4" />
            </span>
            <div class="min-w-0">
              <h3 class="text-base font-bold text-foreground">{{ t('personalCenter.reseller.siteConfig.fields.footerLinks') }}</h3>
              <p class="text-xs text-muted-foreground">{{ t('personalCenter.reseller.siteConfig.descriptions.footer') }}</p>
            </div>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <ResellerLocaleTabs v-model="activeLocale" :labels="localeLabels" />
            <Button type="button" variant="outline" size="sm" :disabled="(form.footer_links?.length || 0) >= 10" @click="addFooterLink">
              <Plus class="h-4 w-4" aria-hidden="true" />
              {{ t('personalCenter.reseller.siteConfig.actions.addLink') }}
            </Button>
          </div>
        </div>
        <div v-if="!form.footer_links?.length" class="rounded-md border border-dashed border-hairline-strong px-4 py-5 text-center text-sm text-ink-secondary">
          {{ t('personalCenter.reseller.siteConfig.emptyLinks') }}
        </div>
        <div
          v-for="(link, index) in form.footer_links"
          :key="`footer-${index}`"
          class="mb-3 grid grid-cols-1 gap-3 rounded-md border border-border bg-secondary/40 p-3 md:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_auto]"
        >
          <Input v-model.trim="link.name[activeLocale]" type="text" class="min-h-11 text-base sm:text-sm" :placeholder="t('personalCenter.reseller.siteConfig.fields.linkName')" />
          <Input v-model.trim="link.url" type="text" class="min-h-11 text-base sm:text-sm" placeholder="https://example.com" />
          <Button
            type="button"
            variant="ghost"
            size="icon"
            class="text-danger hover:bg-danger-soft hover:text-danger"
            :aria-label="t('personalCenter.reseller.siteConfig.actions.remove')"
            @click="removeFooterLink(Number(index))"
          >
            <Trash2 class="h-4 w-4" aria-hidden="true" />
          </Button>
        </div>
      </section>

      <!-- 导航 -->
      <section class="rounded-lg border border-border bg-card p-4 sm:p-5">
          <div class="mb-4 flex items-center gap-3">
            <span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-primary-soft text-leaf" aria-hidden="true">
              <Compass class="h-4 w-4" />
            </span>
            <div class="min-w-0">
              <h3 class="text-base font-bold text-foreground">{{ t('personalCenter.reseller.siteConfig.fields.navVisibility') }}</h3>
              <p class="text-xs text-muted-foreground">{{ t('personalCenter.reseller.siteConfig.descriptions.nav') }}</p>
            </div>
          </div>
          <div class="space-y-2.5">
            <label
              v-for="key in builtinNavKeys"
              :key="key"
              class="flex min-h-11 cursor-pointer items-center justify-between rounded-md border border-border bg-secondary/40 px-3.5 py-2.5 text-sm text-foreground"
            >
              <span class="font-medium">{{ t(`personalCenter.reseller.siteConfig.nav.${key}`) }}</span>
              <Switch v-model="form.nav_config!.builtin[key]" />
            </label>
          </div>
      </section>
        </div>
      </div>

      <!-- 保存栏 -->
      <div
        class="sticky bottom-0 z-20 -mx-5 mt-2 flex flex-wrap items-center justify-end gap-3 border-t border-border bg-card px-5 py-3 theme-safe-bottom sm:-mx-6 sm:px-6"
      >
        <span v-if="dirtyHint" class="text-xs font-medium text-ink-secondary">{{ t('personalCenter.reseller.siteConfig.unsavedHint') }}</span>
        <Button type="submit" class="min-h-11 font-semibold" :disabled="saving">
          {{ saving ? t('personalCenter.reseller.siteConfig.saving') : t('personalCenter.reseller.siteConfig.save') }}
        </Button>
      </div>
    </form>
  </Card>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, onMounted, reactive, ref, type Component } from 'vue'
import { useI18n } from 'vue-i18n'
import {
    AtSign,
    Compass,
    CircleAlert,
    CircleCheck,
    Info,
    LifeBuoy,
    Link2,
    Lock,
    Megaphone,
    MessageCircle,
    Plus,
    RotateCcw,
    Search,
    Send,
    Store,
    Trash2,
} from 'lucide-vue-next'
import {
    resellerAPI,
    type ResellerSiteConfigData,
    type ResellerSiteConfigPayload,
    type ResellerSiteConfigSnapshotData,
} from '../../api'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import ResellerImageField from './ResellerImageField.vue'
import ResellerLocaleTabs from './ResellerLocaleTabs.vue'
// TipTap 体积较大，异步加载，进入公告编辑时才拉取对应 chunk
const ResellerRichText = defineAsyncComponent(() => import('./ResellerRichText.vue'))
import { useAppStore } from '../../stores/app'
import { pageAlertToneClass, pageAlertVariant, type PageAlert } from '../../utils/alerts'
import { processHtmlForDisplay } from '../../utils/content'
import DOMPurify from 'dompurify'
import {
    blankLocalizedText,
    canEditResellerSiteConfig,
    normalizeFooterLinksForForm,
    normalizeLocalizedTextForForm,
    type ResellerLocale,
} from '../../utils/resellerSiteConfig'

withDefaults(defineProps<{ embedded?: boolean }>(), { embedded: false })

const { t } = useI18n()
const appStore = useAppStore()

const loading = ref(true)
const saving = ref(false)
const alert = ref<PageAlert | null>(null)
const snapshot = ref<ResellerSiteConfigSnapshotData | null>(null)
const activeLocale = ref<ResellerLocale>('zh-CN')
const activeSection = ref('brand')
const baseline = ref('')
const builtinNavKeys = ['blog', 'notice', 'about']

const localeLabels: Record<string, string> = { 'zh-CN': '简体', 'zh-TW': '繁體', 'en-US': 'EN' }

type SiteConfigSection = {
    value: 'brand' | 'support' | 'content' | 'navigation'
    label: string
    description: string
    icon: Component
}

const siteConfigSections = computed<SiteConfigSection[]>(() => [
    {
        value: 'brand',
        label: t('personalCenter.reseller.siteConfig.tabs.brand'),
        description: t('personalCenter.reseller.siteConfig.tabs.brandDescription'),
        icon: Store,
    },
    {
        value: 'support',
        label: t('personalCenter.reseller.siteConfig.tabs.support'),
        description: t('personalCenter.reseller.siteConfig.tabs.supportDescription'),
        icon: LifeBuoy,
    },
    {
        value: 'content',
        label: t('personalCenter.reseller.siteConfig.tabs.content'),
        description: t('personalCenter.reseller.siteConfig.tabs.contentDescription'),
        icon: Megaphone,
    },
    {
        value: 'navigation',
        label: t('personalCenter.reseller.siteConfig.tabs.navigation'),
        description: t('personalCenter.reseller.siteConfig.tabs.navigationDescription'),
        icon: Compass,
    },
])

const supportFields = [
    { key: 'telegram' as const, label: 'personalCenter.reseller.siteConfig.fields.telegram', icon: Send, placeholder: 'https://telegram.me/example', hint: 'https://telegram.me/…' },
    { key: 'whatsapp' as const, label: 'personalCenter.reseller.siteConfig.fields.whatsapp', icon: MessageCircle, placeholder: 'https://wa.me/1234567890', hint: 'https://wa.me/…' },
    { key: 'email' as const, label: 'personalCenter.reseller.siteConfig.fields.email', icon: AtSign, placeholder: 'support@example.com', hint: 'name@example.com' },
    { key: 'support_url' as const, label: 'personalCenter.reseller.siteConfig.fields.supportUrl', icon: LifeBuoy, placeholder: 'https://example.com/support', hint: 'https://…' },
]

const announcementTypeOptions = [
    {
        value: 'info',
        label: 'personalCenter.reseller.siteConfig.announcementTypes.info',
        icon: Info,
        iconClass: 'text-info',
        iconWrapClass: 'bg-info-soft text-info',
        badgeClass: 'bg-info-soft text-info',
        previewClass: 'border-info/30 bg-info-soft',
    },
    {
        value: 'success',
        label: 'personalCenter.reseller.siteConfig.announcementTypes.success',
        icon: CircleCheck,
        iconClass: 'text-success',
        iconWrapClass: 'bg-success-soft text-success',
        badgeClass: 'bg-success-soft text-success',
        previewClass: 'border-success/30 bg-success-soft',
    },
    {
        value: 'warning',
        label: 'personalCenter.reseller.siteConfig.announcementTypes.warning',
        icon: CircleAlert,
        iconClass: 'text-warning',
        iconWrapClass: 'bg-warning-soft text-warning',
        badgeClass: 'bg-warning-soft text-warning',
        previewClass: 'border-warning/30 bg-warning-soft',
    },
]

const createBlankForm = (): ResellerSiteConfigPayload => ({
    site_name: '',
    logo: '',
    favicon: '',
    announcement: {
        enabled: false,
        type: 'info',
        title: blankLocalizedText(),
        content: blankLocalizedText(),
    },
    support: {
        telegram: '',
        whatsapp: '',
        email: '',
        support_url: '',
    },
    seo: {
        title: blankLocalizedText(),
        keywords: blankLocalizedText(),
        description: blankLocalizedText(),
        default_og_image: '',
    },
    footer_links: [],
    nav_config: {
        builtin: { blog: true, notice: true, about: true },
        custom_items: [],
    },
})

const form = reactive<any>(createBlankForm())

const canEdit = computed(() => canEditResellerSiteConfig(snapshot.value))
const dirtyHint = computed(
    () => !loading.value && !saving.value && baseline.value !== '' && JSON.stringify(form) !== baseline.value,
)

const hasAnnouncementPreview = computed(
    () => !!(form.announcement?.title?.[activeLocale.value] || form.announcement?.content?.[activeLocale.value]),
)
const announcementToneView = computed(
    () => announcementTypeOptions.find((item) => item.value === form.announcement?.type) || announcementTypeOptions[0]!,
)
const announcementPreviewHtml = computed(() => {
    const raw = form.announcement?.content?.[activeLocale.value] || ''
    return DOMPurify.sanitize(processHtmlForDisplay(String(raw)), {
        ALLOWED_TAGS: ['p', 'br', 'strong', 'em', 'u', 's', 'code', 'pre', 'blockquote', 'ul', 'ol', 'li', 'a', 'h1', 'h2', 'h3', 'h4', 'h5', 'h6', 'span', 'div', 'img', 'hr'],
        ALLOWED_ATTR: ['href', 'target', 'rel', 'src', 'alt', 'title', 'style', 'width'],
        ALLOW_DATA_ATTR: false,
        ALLOWED_URI_REGEXP: /^(?:https?:|mailto:|tel:|#|\/(?!\/))/i,
    })
})

const assignForm = (config?: ResellerSiteConfigData) => {
    const next = createBlankForm()
    if (config) {
        next.site_name = config.site_name || ''
        next.logo = config.logo || ''
        next.favicon = config.favicon || ''
        next.announcement = {
            enabled: config.announcement?.enabled === true,
            type: config.announcement?.type || 'info',
            title: normalizeLocalizedTextForForm(config.announcement?.title),
            content: normalizeLocalizedTextForForm(config.announcement?.content),
        }
        next.support = {
            telegram: config.support?.telegram || '',
            whatsapp: config.support?.whatsapp || '',
            email: config.support?.email || '',
            support_url: config.support?.support_url || '',
        }
        next.seo = {
            title: normalizeLocalizedTextForForm(config.seo?.title),
            keywords: normalizeLocalizedTextForForm(config.seo?.keywords),
            description: normalizeLocalizedTextForForm(config.seo?.description),
            default_og_image: config.seo?.default_og_image || '',
        }
        next.footer_links = normalizeFooterLinksForForm(config.footer_links)
        next.nav_config = {
            builtin: { blog: true, notice: true, about: true, ...(config.nav_config?.builtin || {}) },
            custom_items: normalizeFooterLinksForForm(config.nav_config?.custom_items),
        }
    }
    Object.assign(form, next)
    baseline.value = JSON.stringify(form)
}

const loadConfig = async () => {
    loading.value = true
    alert.value = null
    try {
        const response = await resellerAPI.siteConfig()
        snapshot.value = response.data.data || null
        assignForm(snapshot.value?.config)
    } catch (err: any) {
        alert.value = {
            level: 'error',
            message: err?.message || t('personalCenter.reseller.siteConfig.loadFailed'),
        }
    } finally {
        loading.value = false
    }
}

const addFooterLink = () => {
    if (!form.footer_links) form.footer_links = []
    if (form.footer_links.length >= 10) return
    form.footer_links.push({ name: blankLocalizedText(), url: '' })
}

const removeFooterLink = (index: number) => {
    form.footer_links?.splice(index, 1)
}

const handleSave = async () => {
    saving.value = true
    alert.value = null
    try {
        const response = await resellerAPI.updateSiteConfig(form)
        snapshot.value = { opened: true, can_edit: true, config: response.data.data }
        assignForm(response.data.data)
        alert.value = {
            level: 'success',
            message: t('personalCenter.reseller.siteConfig.saveSuccess'),
        }
        // 全局配置刷新仅为同步展示，属尽力而为：刷新失败不得让已成功的保存被误判为失败。
        await appStore.loadConfig(true).catch(() => {})
    } catch (err: any) {
        alert.value = {
            level: 'error',
            message: err?.message || t('personalCenter.reseller.siteConfig.saveFailed'),
        }
    } finally {
        saving.value = false
    }
}

onMounted(loadConfig)
</script>
