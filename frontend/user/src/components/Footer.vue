<template>
  <footer class="border-t border-border bg-card text-ink-secondary">
    <div class="theme-container py-10 md:py-12">
      <div
        class="grid grid-cols-1 gap-8 pb-8 sm:grid-cols-2 lg:gap-10 md:pb-10"
        :class="categoryLinks.length > 0
          ? 'lg:grid-cols-[minmax(0,1.55fr)_minmax(0,0.9fr)_minmax(0,0.9fr)_minmax(0,1.35fr)]'
          : 'lg:grid-cols-[minmax(0,1.6fr)_minmax(0,1fr)_minmax(0,1.35fr)]'"
      >
        <!-- Column 1: Brand & Real Payment/Currency Info -->
        <div class="min-w-0 space-y-4">
          <div class="space-y-3">
            <router-link
              to="/"
              class="inline-flex max-w-full items-center gap-3 rounded-md focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
              :title="brandSiteName"
            >
              <img
                v-if="brandLogo"
                :src="brandLogo"
                :alt="brandSiteName"
                class="h-8 max-w-[180px] shrink-0 object-contain"
              />
              <div
                v-else
                class="flex h-8 w-8 shrink-0 items-center justify-center rounded-md bg-primary text-sm font-bold text-primary-foreground"
                aria-hidden="true"
              >
                {{ brandInitial }}
              </div>
              <h2 class="min-w-0 text-lg font-bold text-foreground break-words">{{ brandSiteName }}</h2>
            </router-link>
            <p v-if="brandDescription" class="max-w-sm text-sm leading-relaxed text-ink-secondary text-pretty">
              {{ brandDescription }}
            </p>
          </div>

          <div v-if="paymentBadges.length > 0 || siteCurrency" class="space-y-2 pt-1">
            <p class="text-xs font-medium text-muted-foreground">{{ t('footer.paymentMethods') }}</p>
            <div class="flex flex-wrap items-center gap-2">
              <span
                v-for="label in paymentBadges"
                :key="label"
                class="inline-flex items-center rounded-sm border border-border bg-secondary px-2.5 py-1 text-xs font-medium text-ink-secondary"
              >
                {{ label }}
              </span>
              <span
                v-if="siteCurrency"
                class="inline-flex items-center rounded-sm border border-border bg-secondary px-2.5 py-1 font-mono text-xs font-medium tabular-nums text-ink-secondary"
              >
                {{ siteCurrency }}
              </span>
            </div>
          </div>
        </div>

        <!-- Column 2: Product Categories (hidden automatically when empty) -->
        <div v-if="categoryLinks.length > 0" class="min-w-0">
          <h3 class="mb-3 text-sm font-semibold text-foreground">{{ t('footer.categories') }}</h3>
          <ul class="space-y-1 text-sm">
            <li v-for="cat in categoryLinks" :key="cat.slug">
              <router-link
                :to="`/categories/${cat.slug}`"
                class="inline-flex min-h-11 items-center gap-1.5 rounded-sm text-ink-secondary transition-colors duration-[var(--ui-duration-fast)] hover:text-leaf focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring md:min-h-9"
              >
                <ChevronRight class="size-3.5 shrink-0 text-muted-foreground" :stroke-width="1.75" aria-hidden="true" />
                <span class="break-words">{{ cat.label }}</span>
              </router-link>
            </li>
            <li v-if="hasMoreCategories">
              <router-link
                to="/products"
                class="inline-flex min-h-11 items-center gap-1.5 rounded-sm font-medium text-leaf transition-colors duration-[var(--ui-duration-fast)] hover:text-foreground focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring md:min-h-9"
              >
                <ChevronRight class="size-3.5 shrink-0" :stroke-width="1.75" aria-hidden="true" />
                <span>{{ t('products.allCategories') }}</span>
              </router-link>
            </li>
          </ul>
        </div>

        <!-- Column 3: Quick Links -->
        <div class="min-w-0">
          <h3 class="mb-3 text-sm font-semibold text-foreground">{{ t('footer.quickLinks') }}</h3>
          <ul class="space-y-1 text-sm">
            <li v-for="item in quickLinks" :key="item.path">
              <router-link
                :to="item.path"
                class="inline-flex min-h-11 items-center gap-2 rounded-sm text-ink-secondary transition-colors duration-[var(--ui-duration-fast)] hover:text-leaf focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring md:min-h-9"
              >
                <component :is="item.icon" class="size-4 shrink-0 text-muted-foreground" :stroke-width="1.75" aria-hidden="true" />
                <span>{{ t(item.label) }}</span>
              </router-link>
            </li>
          </ul>
        </div>

        <!-- Column 4: Service & Contact -->
        <div class="min-w-0">
          <h3 class="mb-3 text-sm font-semibold text-foreground">{{ t('footer.supportAndContact') }}</h3>
          <ul class="space-y-1 text-sm">
            <li v-for="item in serviceLinks" :key="item.path">
              <router-link
                :to="item.path"
                class="inline-flex min-h-11 items-center gap-2 rounded-sm text-ink-secondary transition-colors duration-[var(--ui-duration-fast)] hover:text-leaf focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring md:min-h-9"
              >
                <component :is="item.icon" class="size-4 shrink-0 text-muted-foreground" :stroke-width="1.75" aria-hidden="true" />
                <span>{{ t(item.label) }}</span>
              </router-link>
            </li>
          </ul>

          <div v-if="hasContactOrFooterLinks" class="mt-3 space-y-2">
            <a
              v-if="contactTelegram"
              :href="contactTelegram"
              target="_blank"
              rel="noopener noreferrer"
              class="flex min-h-11 items-center gap-2.5 rounded-md border border-border bg-secondary px-3 py-2 text-sm font-medium text-foreground transition-[background-color,border-color,color] duration-[var(--ui-duration-fast)] hover:border-leaf hover:bg-primary-soft hover:text-leaf focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
            >
              <svg class="size-[18px] shrink-0 text-current" fill="currentColor" viewBox="0 0 24 24" aria-hidden="true">
                <path
                  d="M12 0C5.373 0 0 5.373 0 12s5.373 12 12 12 12-5.373 12-12S18.627 0 12 0zm5.894 8.221l-1.97 9.28c-.145.658-.537.818-1.084.508l-3-2.21-1.446 1.394c-.14.18-.357.295-.6.295-.002 0-.003 0-.005 0l.213-3.054 5.56-5.022c.24-.213-.054-.334-.373-.121l-6.869 4.326-2.96-.924c-.64-.203-.658-.64.135-.954l11.566-4.458c.538-.196 1.006.128.832.941z"
                />
              </svg>
              <span class="min-w-0 truncate">Telegram</span>
            </a>

            <a
              v-if="contactWhatsapp"
              :href="contactWhatsapp"
              target="_blank"
              rel="noopener noreferrer"
              class="flex min-h-11 items-center gap-2.5 rounded-md border border-border bg-secondary px-3 py-2 text-sm font-medium text-foreground transition-[background-color,border-color,color] duration-[var(--ui-duration-fast)] hover:border-leaf hover:bg-primary-soft hover:text-leaf focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
            >
              <svg class="size-[18px] shrink-0 text-current" fill="currentColor" viewBox="0 0 24 24" aria-hidden="true">
                <path
                  d="M17.472 14.382c-.297-.149-1.758-.867-2.03-.967-.273-.099-.471-.148-.67.15-.197.297-.767.966-.94 1.164-.173.199-.347.223-.644.075-.297-.15-1.255-.463-2.39-1.475-.883-.788-1.48-1.761-1.653-2.059-.173-.297-.018-.458.13-.606.134-.133.298-.347.446-.52.149-.174.198-.298.298-.497.099-.198.05-.371-.025-.52-.075-.149-.669-1.612-.916-2.207-.242-.579-.487-.5-.669-.51-.173-.008-.371-.01-.57-.01-.198 0-.52.074-.792.372-.272.297-1.04 1.016-1.04 2.479 0 1.462 1.065 2.875 1.213 3.074.149.198 2.096 3.2 5.077 4.487.709.306 1.262.489 1.694.625.712.227 1.36.195 1.871.118.571-.085 1.758-.719 2.006-1.413.248-.694.248-1.289.173-1.413-.074-.124-.272-.198-.57-.347m-5.421 7.403h-.004a9.87 9.87 0 01-5.031-1.378l-.361-.214-3.741.982.998-3.648-.235-.374a9.86 9.86 0 01-1.51-5.26c.001-5.45 4.436-9.884 9.888-9.884 2.64 0 5.122 1.03 6.988 2.898a9.825 9.825 0 012.893 6.994c-.003 5.45-4.437 9.884-9.885 9.884m8.413-18.297A11.815 11.815 0 0012.05 0C5.495 0 .16 5.335.157 11.892c0 2.096.547 4.142 1.588 5.945L.057 24l6.305-1.654a11.882 11.882 0 005.683 1.448h.005c6.554 0 11.89-5.335 11.893-11.893a11.821 11.821 0 00-3.48-8.413Z"
                />
              </svg>
              <span class="min-w-0 truncate">WhatsApp</span>
            </a>

            <a
              v-if="contactEmail"
              :href="`mailto:${contactEmail}`"
              class="flex min-h-11 items-center gap-2.5 rounded-md border border-border bg-secondary px-3 py-2 text-sm font-medium text-foreground transition-[background-color,border-color,color] duration-[var(--ui-duration-fast)] hover:border-leaf hover:bg-primary-soft hover:text-leaf focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
            >
              <AtSign class="size-[18px] shrink-0 text-current" :stroke-width="1.75" aria-hidden="true" />
              <span class="min-w-0 truncate">{{ t('footer.email') }}</span>
            </a>

            <a
              v-if="contactSupportUrl"
              :href="contactSupportUrl"
              :target="contactSupportUrl.startsWith('https://') ? '_blank' : undefined"
              rel="noopener noreferrer"
              class="flex min-h-11 items-center gap-2.5 rounded-md border border-border bg-secondary px-3 py-2 text-sm font-medium text-foreground transition-[background-color,border-color,color] duration-[var(--ui-duration-fast)] hover:border-leaf hover:bg-primary-soft hover:text-leaf focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
            >
              <Headphones class="size-[18px] shrink-0 text-current" :stroke-width="1.75" aria-hidden="true" />
              <span class="min-w-0 truncate">{{ t('footer.supportUrl') }}</span>
            </a>

            <template v-for="link in footerLinks" :key="`${link.name}-${link.url}`">
              <a
                v-if="isNavigableUrl(link.url)"
                :href="link.url"
                :target="link.url.startsWith('/') ? undefined : '_blank'"
                rel="noopener noreferrer"
                class="flex min-h-11 items-center justify-between gap-2.5 rounded-md border border-border bg-secondary px-3 py-2 text-sm font-medium text-foreground transition-[background-color,border-color,color] duration-[var(--ui-duration-fast)] hover:border-leaf hover:bg-primary-soft hover:text-leaf focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
              >
                <span class="min-w-0 break-words">{{ link.name }}</span>
                <ExternalLink class="size-4 shrink-0 text-muted-foreground" :stroke-width="1.75" aria-hidden="true" />
              </a>

              <button
                v-else-if="link.url"
                type="button"
                class="flex min-h-11 w-full items-center justify-between gap-2.5 rounded-md border border-border bg-secondary px-3 py-2 text-start text-sm font-medium text-foreground transition-[background-color,border-color,color] duration-[var(--ui-duration-fast)] hover:border-leaf hover:bg-primary-soft hover:text-leaf focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
                :aria-label="t('footer.copyValueAria', { label: link.name })"
                @click="copyFooterValue(link.key, link.url)"
              >
                <span class="flex min-w-0 items-center gap-2">
                  <MessageCircle class="size-4 shrink-0 text-muted-foreground" :stroke-width="1.75" aria-hidden="true" />
                  <span class="min-w-0 break-words font-mono text-[13px] tabular-nums sm:font-sans sm:text-sm">{{ link.name }}</span>
                </span>
                <span
                  v-if="copiedKey === link.key"
                  class="inline-flex shrink-0 items-center gap-1 text-xs font-semibold text-leaf"
                >
                  <Check class="size-3.5 shrink-0" :stroke-width="2" aria-hidden="true" />
                  <span>{{ t('footer.copied') }}</span>
                </span>
                <Copy v-else class="size-4 shrink-0 text-muted-foreground" :stroke-width="1.75" aria-hidden="true" />
              </button>

              <div
                v-else
                class="flex min-h-11 items-center rounded-md border border-border bg-secondary/60 px-3 py-2 text-sm text-ink-secondary break-words"
              >
                {{ link.name }}
              </div>
            </template>
          </div>
        </div>
      </div>

      <!-- Bottom Copyright & Legal Bar -->
      <div class="flex flex-col gap-3 border-t border-dashed border-border pt-6 text-[13px] text-muted-foreground md:flex-row md:items-center md:justify-between">
        <p class="text-start">&copy; {{ currentYear }} {{ brandSiteName }}. {{ t('footer.rights') }}</p>
        <div
          v-if="hasPrivacy || hasTerms"
          class="flex flex-wrap items-center gap-x-4 gap-y-1"
        >
          <router-link
            v-if="hasPrivacy"
            to="/privacy"
            class="theme-link inline-flex min-h-11 items-center md:min-h-8"
          >
            {{ t('footer.privacy') }}
          </router-link>
          <router-link
            v-if="hasTerms"
            to="/terms"
            class="theme-link inline-flex min-h-11 items-center md:min-h-8"
          >
            {{ t('footer.terms') }}
          </router-link>
        </div>
      </div>
    </div>
  </footer>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  AtSign,
  Check,
  ChevronRight,
  ClipboardList,
  Copy,
  ExternalLink,
  Headphones,
  Home,
  Info,
  LayoutGrid,
  LogIn,
  Megaphone,
  MessageCircle,
  Newspaper,
  ShoppingCart,
  User,
} from 'lucide-vue-next'
import { categoryAPI } from '../api'
import { useAppStore } from '../stores/app'
import { useUserAuthStore } from '../stores/userAuth'
import { buildCategoryGroups, type PublicCategory } from '../utils/category'
import { getImageUrl } from '../utils/image'
import { getLocalizedText } from '../utils/resellerSiteConfig'

const { t } = useI18n()
const appStore = useAppStore()
const userAuthStore = useUserAuthStore()

const config = computed(() => appStore.config)
const categories = ref<PublicCategory[]>([])
const copiedKey = ref('')
let copyResetTimer: ReturnType<typeof setTimeout> | null = null

const isNavigableUrl = (raw: string) => /^(https?:\/\/|mailto:|tel:|\/)/i.test(raw)

const copyFooterValue = async (key: string, value: string) => {
  let copied = false
  if (typeof navigator !== 'undefined' && navigator.clipboard?.writeText) {
    try {
      await navigator.clipboard.writeText(value)
      copied = true
    } catch {
      copied = false
    }
  }
  if (!copied && typeof document !== 'undefined') {
    const textarea = document.createElement('textarea')
    textarea.value = value
    textarea.setAttribute('readonly', '')
    textarea.style.position = 'fixed'
    textarea.style.opacity = '0'
    document.body.appendChild(textarea)
    textarea.select()
    try {
      copied = document.execCommand('copy')
    } catch {
      copied = false
    }
    document.body.removeChild(textarea)
  }
  if (!copied) return
  copiedKey.value = key
  if (copyResetTimer) clearTimeout(copyResetTimer)
  copyResetTimer = setTimeout(() => {
    copiedKey.value = ''
    copyResetTimer = null
  }, 2000)
}

const brandSiteName = computed(() => {
  const siteName = config.value?.brand?.site_name
  return typeof siteName === 'string' && siteName.trim() ? siteName.trim() : t('nav.home')
})

const brandDescription = computed(() => {
  const desc = config.value?.brand?.site_description
  if (desc && typeof desc === 'object') {
    const val = desc[appStore.locale] || desc['zh-CN'] || ''
    return typeof val === 'string' ? val.trim() : ''
  }
  return ''
})

const brandInitial = computed(() => brandSiteName.value.charAt(0).toUpperCase())

const brandLogo = computed(() => {
  const raw = String(config.value?.brand?.site_logo || '').trim()
  return raw ? getImageUrl(raw) : ''
})

const siteCurrency = computed(() => {
  const raw = String(config.value?.currency || '').trim().toUpperCase()
  return raw
})

const paymentBadges = computed(() => {
  const channels = config.value?.payment_channels
  if (!Array.isArray(channels)) return []
  const seen = new Set<string>()
  const badges: string[] = []
  for (const ch of channels) {
    const channelType = String(ch?.channel_type || '').trim().toLowerCase()
    const providerType = String(ch?.provider_type || '').trim().toLowerCase()
    const key = channelType || providerType || String(ch?.name || '').trim().toLowerCase()
    if (!key) continue

    let label = ''
    if (channelType === 'alipay' || providerType.includes('alipay')) {
      label = t('footer.payAlipay')
    } else if (channelType === 'wechat' || channelType === 'wxpay' || providerType.includes('wechat') || providerType.includes('wxpay')) {
      label = t('footer.payWechat')
    } else if (
      channelType.includes('usdt') ||
      channelType.includes('crypto') ||
      providerType.includes('epusdt') ||
      providerType.includes('bepusdt') ||
      providerType.includes('usdt') ||
      providerType.includes('crypto')
    ) {
      label = 'USDT'
    } else if (channelType === 'card' || providerType.includes('stripe')) {
      label = t('footer.payCard')
    } else if (channelType === 'paypal' || providerType.includes('paypal')) {
      label = 'PayPal'
    } else {
      label = String(ch?.name || '').trim()
    }

    if (!label || seen.has(label)) continue
    seen.add(label)
    badges.push(label)
  }
  return badges
})

const rootCategoryLinks = computed(() => {
  const groups = buildCategoryGroups(categories.value)
  return groups
    .map((cat) => {
      const slug = String(cat.slug || '').trim()
      const label = typeof cat.name === 'string'
        ? cat.name.trim()
        : getLocalizedText(cat.name as Record<string, unknown> | null | undefined, appStore.locale).trim()
      return { slug, label }
    })
    .filter((cat) => Boolean(cat.slug && cat.label))
})

const categoryLinks = computed(() => rootCategoryLinks.value.slice(0, 6))
const hasMoreCategories = computed(() => rootCategoryLinks.value.length > 6)

const contactTelegram = computed(() => String(config.value?.contact?.telegram || '').trim())
const contactWhatsapp = computed(() => String(config.value?.contact?.whatsapp || '').trim())
const contactEmail = computed(() => String(config.value?.contact?.email || '').trim())
const contactSupportUrl = computed(() => String(config.value?.contact?.support_url || '').trim())

const hasPrivacy = computed(() => Boolean(config.value?.legal?.privacy?.[appStore.locale]))
const hasTerms = computed(() => Boolean(config.value?.legal?.terms?.[appStore.locale]))

const isListMode = computed(() => config.value?.template_mode === 'list')
const navConfig = computed(() => config.value?.nav_config as { builtin?: Record<string, boolean> } | undefined)

const quickLinks = computed(() => {
  const items = [
    { path: '/', label: 'nav.home', icon: Home },
  ]
  if (!isListMode.value) {
    items.push({ path: '/products', label: 'nav.products', icon: LayoutGrid })
  }
  const builtin = navConfig.value?.builtin
  if (!builtin || builtin.notice !== false) {
    items.push({ path: '/notice', label: 'nav.notice', icon: Megaphone })
  }
  if (!builtin || builtin.blog !== false) {
    items.push({ path: '/blog', label: 'nav.blog', icon: Newspaper })
  }
  if (!builtin || builtin.about !== false) {
    items.push({ path: '/about', label: 'nav.about', icon: Info })
  }
  return items
})

const serviceLinks = computed(() => {
  if (userAuthStore.isAuthenticated) {
    return [
      { path: '/me/orders', label: 'footer.myOrders', icon: ClipboardList },
      { path: '/cart', label: 'navbar.cart', icon: ShoppingCart },
      { path: '/me', label: 'navbar.personalCenter', icon: User },
    ]
  }
  return [
    { path: '/guest/orders', label: 'navbar.guestOrders', icon: ClipboardList },
    { path: '/cart', label: 'navbar.cart', icon: ShoppingCart },
    { path: '/auth/login', label: 'navbar.login', icon: LogIn },
  ]
})

const footerLinks = computed(() => {
  const links = config.value?.footer_links
  if (!Array.isArray(links)) return []
  return links
    .map((item: any, idx: number) => {
      const name = typeof item?.name === 'string'
        ? item.name.trim()
        : getLocalizedText(item?.name, appStore.locale).trim()
      const url = String(item?.url || '').trim()
      return {
        key: `${idx}-${name}-${url}`,
        name,
        url,
      }
    })
    .filter((item) => item.name)
})

const hasContactOrFooterLinks = computed(() =>
  Boolean(
    contactTelegram.value ||
    contactWhatsapp.value ||
    contactEmail.value ||
    contactSupportUrl.value ||
    footerLinks.value.length > 0,
  ),
)

const currentYear = new Date().getFullYear()

onMounted(async () => {
  try {
    const response = await categoryAPI.list()
    const list = response.data?.data
    if (Array.isArray(list)) {
      categories.value = list
    }
  } catch {
    categories.value = []
  }
})

onBeforeUnmount(() => {
  if (copyResetTimer) {
    clearTimeout(copyResetTimer)
    copyResetTimer = null
  }
})
</script>
