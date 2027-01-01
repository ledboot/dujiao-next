<template>
  <header
    class="fixed top-0 left-0 right-0 z-50 h-[60px] md:h-[72px] border-b bg-surface-page/95 backdrop-blur-md transition-[border-color,box-shadow,background-color] duration-[var(--ui-duration-normal)] ease-out"
    :class="scrolled ? 'border-hairline-strong shadow-[var(--ui-shadow-1)]' : 'border-border'"
  >
    <div class="theme-container flex h-full items-center justify-between gap-3 md:gap-5">
      <!-- Brand -->
      <router-link
        to="/"
        class="theme-wordmark group relative shrink-0 gap-2.5"
        :title="brandSiteName"
      >
        <img
          v-if="brandLogo"
          :src="brandLogo"
          :alt="brandSiteName"
          class="h-[30px] md:h-9 max-w-[168px] shrink-0 object-contain"
        />
        <span
          v-else
          class="flex h-[30px] w-[30px] md:h-9 md:w-9 shrink-0 items-center justify-center rounded-md bg-primary text-sm font-bold text-primary-foreground"
          aria-hidden="true"
        >
          {{ brandSiteName.charAt(0).toUpperCase() }}
        </span>
        <span class="theme-wordmark-text">{{ brandSiteName }}</span>
      </router-link>

      <!-- Desktop Primary Navigation -->
      <nav
        class="hidden lg:flex items-center gap-5 min-w-0"
        :aria-label="t('classic.mainNav')"
      >
        <template v-for="item in visibleDesktopItems" :key="item.key">
          <router-link
            v-if="item.type === 'route'"
            :to="item.path"
            :aria-current="isNavItemActive(item.path) ? 'page' : undefined"
            class="relative inline-flex min-h-11 items-center whitespace-nowrap px-1 text-[15px] font-semibold transition-colors duration-[var(--ui-duration-fast)] ease-out"
            :class="isNavItemActive(item.path)
              ? 'text-leaf'
              : 'text-ink-secondary hover:text-foreground'"
          >
            <span>{{ item.label }}</span>
            <span
              aria-hidden="true"
              class="pointer-events-none absolute inset-x-0 bottom-0 h-[3px] rounded-full bg-leaf transition-[opacity,transform] duration-[var(--ui-duration-panel)] ease-[var(--ui-ease-spring)]"
              :class="isNavItemActive(item.path) ? 'opacity-100 scale-x-100' : 'opacity-0 scale-x-50'"
            />
          </router-link>
          <a
            v-else
            :href="item.path"
            :target="item.target"
            rel="noopener noreferrer"
            class="inline-flex min-h-11 items-center whitespace-nowrap px-1 text-[15px] font-semibold text-ink-secondary transition-colors duration-[var(--ui-duration-fast)] ease-out hover:text-foreground"
          >
            <span>{{ item.label }}</span>
          </a>
        </template>

        <!-- Overflow "More" Popover at 1024px or when links are numerous / long -->
        <Popover v-if="overflowDesktopItems.length > 0" v-model:open="moreOpen">
          <PopoverTrigger as-child>
            <Button
              variant="ghost"
              size="sm"
              class="px-2.5 text-[15px] font-semibold"
              :class="hasActiveOverflowItem ? 'text-leaf' : 'text-ink-secondary hover:text-foreground'"
              :aria-expanded="moreOpen"
            >
              <span>{{ t('navbar.more') }}</span>
              <ChevronDown
                class="size-4 transition-transform duration-[var(--ui-duration-fast)] ease-out"
                :class="moreOpen ? 'rotate-180' : ''"
                aria-hidden="true"
              />
            </Button>
          </PopoverTrigger>
          <PopoverContent align="start" class="w-56 p-1.5">
            <div class="flex flex-col gap-0.5">
              <template v-for="item in overflowDesktopItems" :key="item.key">
                <router-link
                  v-if="item.type === 'route'"
                  :to="item.path"
                  :aria-current="isNavItemActive(item.path) ? 'page' : undefined"
                  class="flex min-h-11 w-full items-center justify-between gap-2 rounded-sm px-3 py-2 text-sm font-medium transition-colors duration-[var(--ui-duration-fast)]"
                  :class="isNavItemActive(item.path)
                    ? 'bg-primary-soft text-leaf font-semibold'
                    : 'text-foreground hover:bg-secondary'"
                  @click="moreOpen = false"
                >
                  <span class="min-w-0 break-words">{{ item.label }}</span>
                  <Check v-if="isNavItemActive(item.path)" class="size-4 shrink-0 text-leaf" aria-hidden="true" />
                </router-link>
                <a
                  v-else
                  :href="item.path"
                  :target="item.target"
                  rel="noopener noreferrer"
                  class="flex min-h-11 w-full items-center justify-between gap-2 rounded-sm px-3 py-2 text-sm font-medium text-foreground transition-colors duration-[var(--ui-duration-fast)] hover:bg-secondary"
                  @click="moreOpen = false"
                >
                  <span class="min-w-0 break-words">{{ item.label }}</span>
                  <ExternalLink class="size-3.5 shrink-0 text-muted-foreground" aria-hidden="true" />
                </a>
              </template>
            </div>
          </PopoverContent>
        </Popover>
      </nav>

      <!-- Right Side Actions -->
      <div class="flex items-center shrink-0 gap-1.5 md:gap-2">
        <!-- Cart (desktop only; mobile uses bottom nav + drawer) -->
        <Button
          as-child
          variant="ghost"
          size="sm"
          class="hidden lg:inline-flex relative px-3 gap-1.5"
          :class="isNavItemActive('/cart') ? 'bg-primary-soft text-leaf' : 'text-ink-secondary hover:text-foreground'"
        >
          <router-link
            to="/cart"
            :aria-current="isNavItemActive('/cart') ? 'page' : undefined"
            :aria-label="t('navbar.cart')"
          >
            <ShoppingCart class="size-5 shrink-0" :stroke-width="1.75" aria-hidden="true" />
            <span class="hidden xl:inline text-sm font-semibold">{{ t('navbar.cart') }}</span>
            <span
              v-if="cartCount > 0"
              class="inline-flex min-w-[20px] h-5 items-center justify-center rounded-full bg-primary px-1.5 font-mono text-xs font-bold tabular-nums leading-none text-primary-foreground"
              :class="{ 'theme-bounce-in': cartBounce }"
            >
              {{ cartCount > 99 ? '99+' : cartCount }}
            </span>
          </router-link>
        </Button>

        <!-- Guest Orders (desktop, unauthenticated) -->
        <Button
          v-if="!userAuthStore.isAuthenticated"
          as-child
          variant="ghost"
          size="sm"
          class="hidden lg:inline-flex px-3 gap-1.5 text-ink-secondary hover:text-foreground"
          :class="isNavItemActive('/guest/orders') ? 'bg-primary-soft text-leaf' : ''"
        >
          <router-link
            to="/guest/orders"
            :aria-current="isNavItemActive('/guest/orders') ? 'page' : undefined"
          >
            <ClipboardList class="size-[18px] shrink-0" :stroke-width="1.75" aria-hidden="true" />
            <span>{{ t('navbar.guestOrders') }}</span>
          </router-link>
        </Button>

        <!-- Login (desktop, unauthenticated) -->
        <Button
          v-if="!userAuthStore.isAuthenticated"
          as-child
          size="sm"
          class="hidden lg:inline-flex px-4 gap-1.5"
        >
          <router-link to="/auth/login">
            <LogIn class="size-[18px] shrink-0" :stroke-width="1.75" aria-hidden="true" />
            <span>{{ t('navbar.login') }}</span>
          </router-link>
        </Button>

        <!-- Personal Center (desktop, authenticated) -->
        <Button
          v-if="userAuthStore.isAuthenticated"
          as-child
          variant="secondary"
          size="sm"
          class="hidden lg:inline-flex px-3.5 gap-1.5"
          :class="isNavItemActive('/me') ? 'bg-primary-soft text-leaf' : ''"
        >
          <router-link
            to="/me"
            :aria-current="isNavItemActive('/me') ? 'page' : undefined"
          >
            <User class="size-[18px] shrink-0" :stroke-width="1.75" aria-hidden="true" />
            <span>{{ t('navbar.personalCenter') }}</span>
          </router-link>
        </Button>

        <!-- Logout (desktop, authenticated) -->
        <Button
          v-if="userAuthStore.isAuthenticated"
          variant="ghost"
          size="icon"
          class="hidden lg:inline-flex text-ink-secondary hover:text-danger hover:bg-danger-soft"
          :title="t('navbar.logout')"
          :aria-label="t('navbar.logout')"
          @click="userAuthStore.logout()"
        >
          <LogOut class="size-5 shrink-0" :stroke-width="1.75" aria-hidden="true" />
        </Button>

        <!-- Theme Switcher -->
        <Button
          variant="ghost"
          size="icon"
          class="text-ink-secondary hover:text-foreground"
          :title="t('resellerConsole.common.toggleTheme')"
          :aria-label="t('resellerConsole.common.toggleTheme')"
          @click="toggleTheme"
        >
          <Sun v-if="theme === 'dark'" class="size-5" :stroke-width="1.75" aria-hidden="true" />
          <Moon v-else class="size-5" :stroke-width="1.75" aria-hidden="true" />
        </Button>

        <!-- Mobile Menu Trigger -->
        <Button
          ref="mobileTriggerRef"
          variant="ghost"
          size="icon"
          class="lg:hidden text-foreground"
          :aria-label="t('navbar.more')"
          :aria-expanded="showMobileMenu"
          aria-controls="classic-mobile-drawer"
          @click="toggleMobileMenu"
        >
          <Menu class="size-5" :stroke-width="1.75" aria-hidden="true" />
        </Button>
      </div>
    </div>
  </header>

  <!-- Teleport drawer outside header to avoid backdrop-filter containing block -->
  <Teleport to="body">
    <Transition
      enter-active-class="transition-opacity duration-[var(--ui-duration-normal)] ease-out"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition-opacity duration-[var(--ui-duration-fast)] ease-[var(--ui-ease-exit)]"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div
        v-if="showMobileMenu"
        class="lg:hidden fixed inset-0 z-[60] bg-[var(--ui-scrim)]"
        aria-hidden="true"
        @click="closeMobileMenu"
      />
    </Transition>

    <Transition
      enter-active-class="transition-transform duration-[var(--ui-duration-slow)] ease-[var(--ui-ease-spring)]"
      enter-from-class="translate-x-full"
      enter-to-class="translate-x-0"
      leave-active-class="transition-transform duration-[var(--ui-duration-panel)] ease-[var(--ui-ease-exit)]"
      leave-from-class="translate-x-0"
      leave-to-class="translate-x-full"
    >
      <div
        v-if="showMobileMenu"
        id="classic-mobile-drawer"
        ref="drawerRef"
        role="dialog"
        aria-modal="true"
        :aria-label="t('navbar.more')"
        class="lg:hidden fixed right-0 top-0 bottom-0 z-[70] flex w-[min(336px,calc(100%-32px))] flex-col border-l border-border bg-card text-card-foreground shadow-[var(--ui-shadow-3)]"
      >
        <!-- Drawer Header -->
        <div class="flex shrink-0 items-center justify-between gap-3 border-b border-border px-4 py-3">
          <span class="min-w-0 truncate text-base font-semibold text-foreground">{{ brandSiteName }}</span>
          <Button
            variant="ghost"
            size="icon"
            class="shrink-0 text-ink-secondary hover:text-foreground"
            :aria-label="t('classic.close')"
            @click="closeMobileMenu"
          >
            <X class="size-5" :stroke-width="1.75" aria-hidden="true" />
          </Button>
        </div>

        <!-- Drawer Body (keeps ALL route entries reachable even when ProductMobileBar hides bottom nav) -->
        <div class="min-h-0 flex-1 overflow-y-auto overscroll-contain px-4 py-4 space-y-5 theme-safe-bottom">
          <!-- Primary & Custom Navigation -->
          <div class="space-y-1">
            <template v-for="item in menuItems" :key="item.key">
              <router-link
                v-if="item.type === 'route'"
                :to="item.path"
                :aria-current="isNavItemActive(item.path) ? 'page' : undefined"
                class="flex min-h-11 w-full items-center gap-3 rounded-md px-3 py-2.5 text-sm font-medium transition-colors duration-[var(--ui-duration-fast)]"
                :class="isNavItemActive(item.path)
                  ? 'bg-primary-soft text-leaf font-semibold'
                  : 'text-foreground hover:bg-secondary'"
                @click="closeMobileMenu"
              >
                <component :is="item.icon" class="size-[18px] shrink-0" :stroke-width="1.75" aria-hidden="true" />
                <span class="min-w-0 flex-1 break-words">{{ item.label }}</span>
              </router-link>
              <a
                v-else
                :href="item.path"
                :target="item.target"
                rel="noopener noreferrer"
                class="flex min-h-11 w-full items-center gap-3 rounded-md px-3 py-2.5 text-sm font-medium text-foreground transition-colors duration-[var(--ui-duration-fast)] hover:bg-secondary"
                @click="closeMobileMenu"
              >
                <component :is="item.icon" class="size-[18px] shrink-0" :stroke-width="1.75" aria-hidden="true" />
                <span class="min-w-0 flex-1 break-words">{{ item.label }}</span>
                <ExternalLink class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
              </a>
            </template>
          </div>

          <!-- Account & Cart Routes -->
          <div class="space-y-1 border-t border-border pt-4">
            <router-link
              to="/cart"
              :aria-current="isNavItemActive('/cart') ? 'page' : undefined"
              class="flex min-h-11 w-full items-center justify-between gap-3 rounded-md px-3 py-2.5 text-sm font-medium transition-colors duration-[var(--ui-duration-fast)]"
              :class="isNavItemActive('/cart')
                ? 'bg-primary-soft text-leaf font-semibold'
                : 'text-foreground hover:bg-secondary'"
              @click="closeMobileMenu"
            >
              <span class="flex items-center gap-3">
                <ShoppingCart class="size-[18px] shrink-0" :stroke-width="1.75" aria-hidden="true" />
                <span>{{ t('navbar.cart') }}</span>
              </span>
              <span
                v-if="cartCount > 0"
                class="inline-flex min-w-[22px] h-5 items-center justify-center rounded-full bg-primary px-1.5 font-mono text-xs font-bold tabular-nums text-primary-foreground"
              >
                {{ cartCount > 99 ? '99+' : cartCount }}
              </span>
            </router-link>

            <router-link
              v-if="!userAuthStore.isAuthenticated"
              to="/guest/orders"
              :aria-current="isNavItemActive('/guest/orders') ? 'page' : undefined"
              class="flex min-h-11 w-full items-center gap-3 rounded-md px-3 py-2.5 text-sm font-medium transition-colors duration-[var(--ui-duration-fast)]"
              :class="isNavItemActive('/guest/orders')
                ? 'bg-primary-soft text-leaf font-semibold'
                : 'text-foreground hover:bg-secondary'"
              @click="closeMobileMenu"
            >
              <ClipboardList class="size-[18px] shrink-0" :stroke-width="1.75" aria-hidden="true" />
              <span>{{ t('navbar.guestOrders') }}</span>
            </router-link>

            <router-link
              v-if="!userAuthStore.isAuthenticated"
              to="/auth/login"
              :aria-current="isNavItemActive('/auth/login') ? 'page' : undefined"
              class="flex min-h-11 w-full items-center gap-3 rounded-md px-3 py-2.5 text-sm font-semibold text-primary-foreground bg-primary transition-colors duration-[var(--ui-duration-fast)] hover:bg-primary-hover"
              @click="closeMobileMenu"
            >
              <LogIn class="size-[18px] shrink-0" :stroke-width="1.75" aria-hidden="true" />
              <span>{{ t('navbar.login') }}</span>
            </router-link>

            <router-link
              v-if="userAuthStore.isAuthenticated"
              to="/me"
              :aria-current="isNavItemActive('/me') ? 'page' : undefined"
              class="flex min-h-11 w-full items-center gap-3 rounded-md px-3 py-2.5 text-sm font-medium transition-colors duration-[var(--ui-duration-fast)]"
              :class="isNavItemActive('/me')
                ? 'bg-primary-soft text-leaf font-semibold'
                : 'text-foreground hover:bg-secondary'"
              @click="closeMobileMenu"
            >
              <User class="size-[18px] shrink-0" :stroke-width="1.75" aria-hidden="true" />
              <span>{{ t('navbar.personalCenter') }}</span>
            </router-link>

            <button
              v-if="userAuthStore.isAuthenticated"
              type="button"
              class="flex min-h-11 w-full items-center gap-3 rounded-md px-3 py-2.5 text-start text-sm font-medium text-danger transition-colors duration-[var(--ui-duration-fast)] hover:bg-danger-soft"
              @click="handleMobileLogout"
            >
              <LogOut class="size-[18px] shrink-0" :stroke-width="1.75" aria-hidden="true" />
              <span>{{ t('navbar.logout') }}</span>
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { ref, computed, nextTick, onMounted, onUnmounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '../stores/app'
import { useCartStore } from '../stores/cart'
import { useUserAuthStore } from '../stores/userAuth'
import { useTheme } from '../utils/theme'
import { getImageUrl } from '../utils/image'
import { useNavConfig, type NavItem } from '../composables/useNavConfig'
import {
  Sun, Moon, ShoppingCart, ClipboardList, LogIn, User, LogOut,
  Menu, X, ChevronDown, Check, ExternalLink,
} from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'

const { t } = useI18n()
const route = useRoute()
const appStore = useAppStore()
const cartStore = useCartStore()
const userAuthStore = useUserAuthStore()
const { theme, toggleTheme } = useTheme()
const { primaryNavItems } = useNavConfig()

const showMobileMenu = ref(false)
const moreOpen = ref(false)
const scrolled = ref(false)
const cartBounce = ref(false)
const isXlViewport = ref(typeof window !== 'undefined' ? window.innerWidth >= 1280 : true)
const drawerRef = ref<HTMLElement | null>(null)
const mobileTriggerRef = ref<{ $el?: HTMLElement } | null>(null)
let bounceTimer: ReturnType<typeof setTimeout> | null = null
let xlMediaQuery: MediaQueryList | null = null

const menuItems = primaryNavItems

const desktopSplit = computed(() => {
  const maxDirect = isXlViewport.value ? 5 : 3
  const maxLabelLen = isXlViewport.value ? 16 : 12
  const visible: NavItem[] = []
  const overflow: NavItem[] = []

  for (const item of menuItems.value) {
    const isCore = item.key === 'home' || item.key === 'products'
    const isLongCustom = item.key.startsWith('custom-') && item.label.length > maxLabelLen
    if (visible.length < maxDirect && (isCore || !isLongCustom)) {
      visible.push(item)
    } else {
      overflow.push(item)
    }
  }
  return { visible, overflow }
})

const visibleDesktopItems = computed(() => desktopSplit.value.visible)
const overflowDesktopItems = computed(() => desktopSplit.value.overflow)

const isNavItemActive = (path: string) => {
  if (path === '/') return route.path === '/'
  return route.path === path || route.path.startsWith(`${path}/`)
}

const hasActiveOverflowItem = computed(() =>
  overflowDesktopItems.value.some((item) => item.type === 'route' && isNavItemActive(item.path)),
)

const cartCount = computed(() => cartStore.totalItems)

const brandSiteName = computed(() => {
  const text = String(appStore.config?.brand?.site_name || '').trim()
  return text !== '' ? text : t('nav.home')
})

const brandLogo = computed(() => {
  const raw = String(appStore.config?.brand?.site_logo || '').trim()
  return raw ? getImageUrl(raw) : ''
})

const toggleMobileMenu = () => {
  showMobileMenu.value = !showMobileMenu.value
}

const closeMobileMenu = () => {
  showMobileMenu.value = false
}

const handleMobileLogout = () => {
  userAuthStore.logout()
  closeMobileMenu()
}

const handleScroll = () => {
  scrolled.value = window.scrollY > 20
}

const handleViewportChange = (e: MediaQueryListEvent) => {
  isXlViewport.value = e.matches
}

const getFocusableElements = (container: HTMLElement | null) => {
  if (!container) return []
  return Array.from(
    container.querySelectorAll<HTMLElement>(
      'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])',
    ),
  )
}

const onDrawerKeydown = (e: KeyboardEvent) => {
  if (e.key === 'Escape') {
    closeMobileMenu()
    return
  }
  if (e.key !== 'Tab') return
  const focusables = getFocusableElements(drawerRef.value)
  if (focusables.length === 0) return
  const first = focusables[0]
  const last = focusables[focusables.length - 1]
  if (e.shiftKey && document.activeElement === first) {
    e.preventDefault()
    last?.focus()
  } else if (!e.shiftKey && document.activeElement === last) {
    e.preventDefault()
    first?.focus()
  }
}

watch(showMobileMenu, async (isOpen) => {
  if (isOpen) {
    document.addEventListener('keydown', onDrawerKeydown)
    document.body.style.overflow = 'hidden'
    await nextTick()
    const focusables = getFocusableElements(drawerRef.value)
    focusables[0]?.focus()
  } else {
    document.removeEventListener('keydown', onDrawerKeydown)
    document.body.style.overflow = ''
    await nextTick()
    mobileTriggerRef.value?.$el?.focus()
  }
})

watch(() => route.fullPath, () => {
  showMobileMenu.value = false
  moreOpen.value = false
})

// Cart badge subtle pop on count increment
watch(cartCount, (newVal, oldVal) => {
  if (newVal > oldVal) {
    cartBounce.value = true
    if (bounceTimer) clearTimeout(bounceTimer)
    bounceTimer = setTimeout(() => { cartBounce.value = false }, 220)
  }
})

onMounted(() => {
  window.addEventListener('scroll', handleScroll, { passive: true })
  if (typeof window.matchMedia === 'function') {
    xlMediaQuery = window.matchMedia('(min-width: 1280px)')
    isXlViewport.value = xlMediaQuery.matches
    xlMediaQuery.addEventListener('change', handleViewportChange)
  }
})

onUnmounted(() => {
  window.removeEventListener('scroll', handleScroll)
  document.removeEventListener('keydown', onDrawerKeydown)
  document.body.style.overflow = ''
  if (bounceTimer) clearTimeout(bounceTimer)
  xlMediaQuery?.removeEventListener('change', handleViewportChange)
})
</script>
