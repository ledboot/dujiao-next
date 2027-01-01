<template>
  <header
    class="fixed top-0 left-0 right-0 z-50 h-[60px] md:h-[72px] border-b bg-[var(--yy-glass)] backdrop-blur-[14px] transition-[border-color,box-shadow,background-color] duration-[var(--ui-duration-normal)] ease-out"
    :class="scrolled ? 'border-[var(--yy-rule)] shadow-[0_7px_12px_-11px_rgb(16_63_56_/_0.22)]' : 'border-[var(--yy-edge)]'"
  >
    <div class="theme-container grid h-full grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-3 md:gap-5">
      <!-- Column 1: Brand -->
      <router-link
        to="/"
        data-yy-action="soft"
        class="inline-flex min-h-11 min-w-0 max-w-[calc(100vw-144px)] items-center gap-[7px] rounded-[10px] px-1.5 text-foreground md:max-w-[224px]"
        :title="brandSiteName"
      >
        <img
          v-if="brandLogo"
          :src="brandLogo"
          alt=""
          class="h-8 max-w-[140px] shrink-0 object-contain md:h-10"
        />
        <span
          v-else
          class="flex size-8 shrink-0 items-center justify-center rounded-[10px] bg-primary text-sm font-bold text-primary-foreground md:size-10 md:text-base"
          aria-hidden="true"
        >
          {{ brandSiteName.charAt(0).toUpperCase() }}
        </span>
        <span class="min-w-0 truncate text-[17px] font-[750] leading-[1.2] tracking-[-0.03em] md:text-[20px]">
          {{ brandSiteName }}
        </span>
      </router-link>

      <!-- Column 2: Desktop Primary Navigation (>= 1024px) -->
      <div ref="navSlotRef" class="flex min-w-0 items-center justify-center">
        <nav
          v-if="menuItems.length > 0"
          class="hidden max-w-full min-w-0 items-center justify-center gap-1 lg:flex"
          :aria-label="t('classic.mainNav')"
        >
          <template v-for="item in visibleDesktopItems" :key="item.key">
            <router-link
              v-if="item.type === 'route'"
              :to="item.path"
              data-yy-action="pill"
              :aria-current="isNavItemActive(item.path) ? 'page' : undefined"
              class="relative inline-flex h-11 min-h-11 shrink-0 items-center whitespace-nowrap rounded-full px-2.5 text-[14px] font-[650] leading-[20px] xl:px-3.5"
              :class="isNavItemActive(item.path) ? '' : 'text-ink-secondary'"
            >
              <span>{{ item.label }}</span>
              <span
                aria-hidden="true"
                class="nav-active-bar pointer-events-none absolute bottom-1 left-1/2 h-[3px] w-4 -translate-x-1/2 rounded-full transition-[opacity,transform] duration-[var(--ui-duration-panel)] ease-[var(--ui-ease-spring)]"
                :class="isNavItemActive(item.path) ? 'opacity-100 scale-x-100' : 'opacity-0 scale-x-50'"
              />
            </router-link>
            <a
              v-else
              :href="item.path"
              :target="item.target"
              rel="noopener noreferrer"
              data-yy-action="pill"
              class="inline-flex h-11 min-h-11 shrink-0 items-center whitespace-nowrap rounded-full px-2.5 text-[14px] font-[650] leading-[20px] text-ink-secondary xl:px-3.5"
            >
              <span>{{ item.label }}</span>
            </a>
          </template>

          <!-- Overflow "More" Popover -->
          <Popover v-if="overflowDesktopItems.length > 0" v-model:open="moreOpen">
            <PopoverTrigger as-child>
              <button
                type="button"
                data-yy-action="pill"
                :data-current="hasActiveOverflowItem ? 'true' : undefined"
                :aria-expanded="moreOpen"
                class="relative inline-flex h-11 min-h-11 shrink-0 items-center gap-1.5 whitespace-nowrap rounded-full px-2.5 text-[14px] font-[650] leading-[20px] xl:px-3.5"
                :class="hasActiveOverflowItem ? '' : 'text-ink-secondary'"
              >
                <span>{{ t('navbar.more') }}</span>
                <ChevronDown
                  class="size-4 shrink-0 transition-transform duration-[var(--ui-duration-fast)] ease-out"
                  :class="moreOpen ? 'rotate-180' : ''"
                  aria-hidden="true"
                />
                <span
                  aria-hidden="true"
                  class="nav-active-bar pointer-events-none absolute bottom-1 left-1/2 h-[3px] w-4 -translate-x-1/2 rounded-full transition-[opacity,transform] duration-[var(--ui-duration-panel)] ease-[var(--ui-ease-spring)]"
                  :class="hasActiveOverflowItem ? 'opacity-100 scale-x-100' : 'opacity-0 scale-x-50'"
                />
              </button>
            </PopoverTrigger>
            <PopoverContent
              align="start"
              :side-offset="8"
              class="classic-ui w-max min-w-[180px] max-w-[min(280px,calc(100vw-32px))] rounded-[12px] p-1.5 classic:rounded-[12px]"
            >
              <div class="flex flex-col gap-0.5">
                <template v-for="item in overflowDesktopItems" :key="item.key">
                  <router-link
                    v-if="item.type === 'route'"
                    :to="item.path"
                    data-yy-action="pill"
                    :aria-current="isNavItemActive(item.path) ? 'page' : undefined"
                    class="flex min-h-11 w-full items-center justify-between gap-2 rounded-[8px] px-3 py-2 text-[14px] leading-[20px] font-medium"
                    :class="isNavItemActive(item.path) ? 'font-semibold' : 'text-foreground'"
                    @click="moreOpen = false"
                  >
                    <span class="min-w-0 break-words">{{ item.label }}</span>
                    <Check v-if="isNavItemActive(item.path)" class="size-4 shrink-0 text-current" :stroke-width="2" aria-hidden="true" />
                  </router-link>
                  <a
                    v-else
                    :href="item.path"
                    :target="item.target"
                    rel="noopener noreferrer"
                    data-yy-action="pill"
                    class="flex min-h-11 w-full items-center justify-between gap-2 rounded-[8px] px-3 py-2 text-[14px] leading-[20px] font-medium text-foreground"
                    @click="moreOpen = false"
                  >
                    <span class="min-w-0 break-words">{{ item.label }}</span>
                    <ExternalLink class="size-3.5 shrink-0 opacity-75" :stroke-width="1.75" aria-hidden="true" />
                  </a>
                </template>
              </div>
            </PopoverContent>
          </Popover>
        </nav>
      </div>

      <!-- Column 3: Right Side Actions -->
      <div class="flex shrink-0 items-center gap-1.5">
        <!-- Cart (desktop only; icon-only at 1024-1279, label at >= 1280) -->
        <Button
          as-child
          variant="ghost"
          size="sm"
          data-yy-action="soft"
          class="hidden h-11 min-h-11 gap-1.5 rounded-full classic:rounded-full px-3 lg:inline-flex"
          :class="isNavItemActive('/cart')
            ? 'bg-[var(--yy-mint)] text-[var(--yy-leaf)] shadow-[inset_0_0_0_1px_var(--yy-control)]'
            : 'text-ink-secondary'"
        >
          <router-link
            to="/cart"
            :aria-current="isNavItemActive('/cart') ? 'page' : undefined"
            :aria-label="t('navbar.cart')"
          >
            <ShoppingCart class="size-5 shrink-0" :stroke-width="1.75" aria-hidden="true" />
            <span class="hidden text-[14px] font-semibold xl:inline">{{ t('navbar.cart') }}</span>
            <span
              v-if="cartCount > 0"
              class="inline-flex h-5 min-w-[20px] items-center justify-center rounded-full bg-primary px-1.5 font-mono text-[12px] font-bold leading-none tabular-nums text-primary-foreground"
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
          data-yy-action="soft"
          class="hidden h-11 min-h-11 gap-1.5 rounded-full classic:rounded-full px-3 text-[14px] font-semibold lg:inline-flex"
          :class="isNavItemActive('/guest/orders')
            ? 'bg-[var(--yy-mint)] text-[var(--yy-leaf)] shadow-[inset_0_0_0_1px_var(--yy-control)]'
            : 'text-ink-secondary'"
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
          class="nav-primary-pill hidden h-11 min-h-11 gap-1.5 rounded-full classic:rounded-full bg-primary px-4 text-[14px] font-semibold text-primary-foreground lg:inline-flex"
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
          size="sm"
          class="nav-primary-pill hidden h-11 min-h-11 gap-1.5 rounded-full classic:rounded-full bg-primary px-4 text-[14px] font-semibold text-primary-foreground lg:inline-flex"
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
          data-yy-action="soft"
          class="nav-logout-btn hidden h-11 w-11 rounded-full classic:rounded-full text-ink-secondary lg:inline-flex"
          :title="t('navbar.logout')"
          :aria-label="t('navbar.logout')"
          @click="userAuthStore.logout()"
        >
          <LogOut class="size-[18px] shrink-0" :stroke-width="1.75" aria-hidden="true" />
        </Button>

        <!-- Theme Switcher (standalone 44px circle with 1px control border) -->
        <Button
          variant="ghost"
          size="icon"
          data-yy-action="soft"
          class="h-11 w-11 rounded-full classic:rounded-full border border-[var(--yy-control)] classic:border-[var(--yy-control)] text-ink-secondary"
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
          data-yy-action="soft"
          class="h-11 w-11 rounded-full classic:rounded-full text-foreground lg:hidden"
          :aria-label="t('navbar.more')"
          :aria-expanded="showMobileMenu"
          aria-controls="classic-mobile-drawer"
          @click="toggleMobileMenu"
        >
          <Menu class="size-5" :stroke-width="1.75" aria-hidden="true" />
        </Button>
      </div>
    </div>

    <!-- Hidden non-interactive width probe for desktop overflow measurement (no links, no ids) -->
    <div
      v-if="isLgViewport && baseDesktopSplit.visible.length > 0"
      aria-hidden="true"
      class="pointer-events-none invisible absolute left-0 top-0 h-0 w-0 overflow-hidden"
    >
      <div ref="probeListRef" class="flex w-max items-center gap-1">
        <span
          v-for="item in baseDesktopSplit.visible"
          :key="`probe-${item.key}`"
          class="inline-flex h-11 items-center whitespace-nowrap rounded-full px-2.5 text-[14px] font-[650] leading-[20px] xl:px-3.5"
        >
          {{ item.label }}
        </span>
      </div>
      <span
        ref="probeMoreRef"
        class="inline-flex h-11 w-max items-center gap-1.5 whitespace-nowrap rounded-full px-2.5 text-[14px] font-[650] leading-[20px] xl:px-3.5"
      >
        <span>{{ t('navbar.more') }}</span>
        <span class="inline-block size-4 shrink-0" />
      </span>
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
        class="classic-ui fixed inset-0 z-[60] bg-[var(--ui-scrim)] lg:hidden"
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
        class="classic-ui fixed right-0 top-0 bottom-0 z-[70] flex w-[min(336px,calc(100vw-32px))] flex-col border-l border-[var(--yy-edge)] bg-[var(--yy-paper)] text-[var(--yy-ink)] shadow-[var(--yy-modal-shadow)] lg:hidden"
      >
        <span class="yunyou-tape" aria-hidden="true" />

        <!-- Drawer Header Band (mint wash, 12px 16px, navbar.more kicker + 44px close) -->
        <div class="yunyou-header-band flex shrink-0 items-center justify-between gap-3 border-b border-[var(--yy-edge)] px-4 py-3">
          <span class="yunyou-kicker min-w-0 truncate text-base font-[750] text-foreground" data-heading>
            {{ t('navbar.more') }}
          </span>
          <button
            type="button"
            class="yunyou-close-btn"
            :aria-label="t('classic.close')"
            @click="closeMobileMenu"
          >
            <X class="size-[18px]" :stroke-width="2" aria-hidden="true" />
          </button>
        </div>

        <!-- Drawer Body (keeps ALL route entries reachable even when ProductMobileBar hides bottom nav) -->
        <div class="min-h-0 flex-1 space-y-4 overflow-y-auto overscroll-contain px-4 pt-4 pb-[calc(16px+var(--ui-safe-b,0px))]">
          <!-- Primary & Custom Navigation -->
          <div v-if="menuItems.length > 0" class="space-y-1">
            <template v-for="item in menuItems" :key="item.key">
              <router-link
                v-if="item.type === 'route'"
                :to="item.path"
                data-yy-action="pill"
                :aria-current="isNavItemActive(item.path) ? 'page' : undefined"
                class="flex min-h-12 w-full items-center gap-3 rounded-[10px] px-3 py-2.5 text-[14px] font-medium leading-[20px]"
                :class="isNavItemActive(item.path) ? 'font-semibold' : 'text-foreground'"
                @click="closeMobileMenu"
              >
                <component :is="item.icon" class="size-[18px] shrink-0" :stroke-width="isNavItemActive(item.path) ? 2 : 1.75" aria-hidden="true" />
                <span class="min-w-0 flex-1 break-words">{{ item.label }}</span>
              </router-link>
              <a
                v-else
                :href="item.path"
                :target="item.target"
                rel="noopener noreferrer"
                data-yy-action="pill"
                class="flex min-h-12 w-full items-center gap-3 rounded-[10px] px-3 py-2.5 text-[14px] font-medium leading-[20px] text-foreground"
                @click="closeMobileMenu"
              >
                <component :is="item.icon" class="size-[18px] shrink-0" :stroke-width="1.75" aria-hidden="true" />
                <span class="min-w-0 flex-1 break-words">{{ item.label }}</span>
                <ExternalLink class="size-4 shrink-0 opacity-75" :stroke-width="1.75" aria-hidden="true" />
              </a>
            </template>
          </div>

          <!-- Account & Cart Routes -->
          <div class="space-y-1 border-t border-dashed border-[var(--yy-rule)] pt-4">
            <router-link
              to="/cart"
              data-yy-action="pill"
              :aria-current="isNavItemActive('/cart') ? 'page' : undefined"
              class="flex min-h-12 w-full items-center justify-between gap-3 rounded-[10px] px-3 py-2.5 text-[14px] font-medium leading-[20px]"
              :class="isNavItemActive('/cart') ? 'font-semibold' : 'text-foreground'"
              @click="closeMobileMenu"
            >
              <span class="flex items-center gap-3">
                <ShoppingCart class="size-[18px] shrink-0" :stroke-width="isNavItemActive('/cart') ? 2 : 1.75" aria-hidden="true" />
                <span>{{ t('navbar.cart') }}</span>
              </span>
              <span
                v-if="cartCount > 0"
                class="inline-flex h-5 min-w-[20px] items-center justify-center rounded-full px-1.5 font-mono text-[12px] font-bold leading-none tabular-nums"
                :class="isNavItemActive('/cart')
                  ? 'bg-[var(--yy-gold)] text-[var(--yy-pine)]'
                  : 'bg-primary text-primary-foreground'"
              >
                {{ cartCount > 99 ? '99+' : cartCount }}
              </span>
            </router-link>

            <router-link
              v-if="!userAuthStore.isAuthenticated"
              to="/guest/orders"
              data-yy-action="pill"
              :aria-current="isNavItemActive('/guest/orders') ? 'page' : undefined"
              class="flex min-h-12 w-full items-center gap-3 rounded-[10px] px-3 py-2.5 text-[14px] font-medium leading-[20px]"
              :class="isNavItemActive('/guest/orders') ? 'font-semibold' : 'text-foreground'"
              @click="closeMobileMenu"
            >
              <ClipboardList class="size-[18px] shrink-0" :stroke-width="isNavItemActive('/guest/orders') ? 2 : 1.75" aria-hidden="true" />
              <span>{{ t('navbar.guestOrders') }}</span>
            </router-link>

            <router-link
              v-if="!userAuthStore.isAuthenticated"
              to="/auth/login"
              :aria-current="isNavItemActive('/auth/login') ? 'page' : undefined"
              class="nav-primary-pill flex min-h-12 w-full items-center gap-3 rounded-[10px] bg-primary px-3 py-2.5 text-[14px] font-semibold leading-[20px] text-primary-foreground transition-colors duration-[var(--ui-duration-fast)]"
              @click="closeMobileMenu"
            >
              <LogIn class="size-[18px] shrink-0" :stroke-width="1.75" aria-hidden="true" />
              <span>{{ t('navbar.login') }}</span>
            </router-link>

            <router-link
              v-if="userAuthStore.isAuthenticated"
              to="/me"
              data-yy-action="pill"
              :aria-current="isNavItemActive('/me') ? 'page' : undefined"
              class="flex min-h-12 w-full items-center gap-3 rounded-[10px] px-3 py-2.5 text-[14px] font-medium leading-[20px]"
              :class="isNavItemActive('/me') ? 'font-semibold' : 'text-foreground'"
              @click="closeMobileMenu"
            >
              <User class="size-[18px] shrink-0" :stroke-width="isNavItemActive('/me') ? 2 : 1.75" aria-hidden="true" />
              <span>{{ t('navbar.personalCenter') }}</span>
            </router-link>

            <button
              v-if="userAuthStore.isAuthenticated"
              type="button"
              data-yy-action="soft"
              class="nav-logout-btn flex min-h-12 w-full items-center gap-3 rounded-[10px] px-3 py-2.5 text-start text-[14px] font-medium leading-[20px] text-danger"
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
const isLgViewport = ref(typeof window !== 'undefined' ? window.innerWidth >= 1024 : true)
const isXlViewport = ref(typeof window !== 'undefined' ? window.innerWidth >= 1280 : true)
const drawerRef = ref<HTMLElement | null>(null)
const mobileTriggerRef = ref<{ $el?: HTMLElement } | null>(null)
const navSlotRef = ref<HTMLElement | null>(null)
const probeListRef = ref<HTMLElement | null>(null)
const probeMoreRef = ref<HTMLElement | null>(null)
const maxFitCount = ref<number | null>(null)

let bounceTimer: ReturnType<typeof setTimeout> | null = null
let lgMediaQuery: MediaQueryList | null = null
let xlMediaQuery: MediaQueryList | null = null
let navResizeObserver: ResizeObserver | null = null
let mounted = false
let didLockBodyScroll = false
let previousBodyOverflow = ''

const acquireBodyScrollLock = () => {
  if (didLockBodyScroll || typeof document === 'undefined') return
  previousBodyOverflow = document.body.style.overflow
  document.body.style.overflow = 'hidden'
  didLockBodyScroll = true
}

const releaseBodyScrollLock = () => {
  if (!didLockBodyScroll || typeof document === 'undefined') return
  document.body.style.overflow = previousBodyOverflow
  previousBodyOverflow = ''
  didLockBodyScroll = false
}

const menuItems = primaryNavItems

const baseDesktopSplit = computed(() => {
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

const desktopSplit = computed(() => {
  const base = baseDesktopSplit.value
  if (maxFitCount.value === null || maxFitCount.value >= base.visible.length) {
    return base
  }
  const keep = Math.max(0, maxFitCount.value)
  return {
    visible: base.visible.slice(0, keep),
    overflow: [...base.visible.slice(keep), ...base.overflow],
  }
})

const visibleDesktopItems = computed(() => desktopSplit.value.visible)
const overflowDesktopItems = computed(() => desktopSplit.value.overflow)

const recalculateNavFit = () => {
  if (!mounted || !isLgViewport.value) {
    maxFitCount.value = null
    return
  }
  const slotEl = navSlotRef.value
  const listEl = probeListRef.value
  if (!slotEl || !listEl) {
    maxFitCount.value = null
    return
  }
  const availableWidth = slotEl.getBoundingClientRect().width
  if (availableWidth <= 0) return

  const itemWidths = Array.from(listEl.children).map((el) => el.getBoundingClientRect().width)
  const n = itemWidths.length
  if (n === 0) {
    maxFitCount.value = null
    return
  }

  const gap = 4
  const moreWidth = probeMoreRef.value?.getBoundingClientRect().width ?? 84
  const hasBaseOverflow = baseDesktopSplit.value.overflow.length > 0

  const totalAll =
    itemWidths.reduce((sum, w) => sum + w, 0) +
    Math.max(0, n - 1) * gap +
    (hasBaseOverflow ? gap + moreWidth : 0)

  if (totalAll <= availableWidth + 0.5) {
    maxFitCount.value = n
    return
  }

  let fitted = 0
  let prefixSum = 0
  for (let k = 1; k < n; k += 1) {
    prefixSum += itemWidths[k - 1] ?? 0
    const widthWithMore = prefixSum + k * gap + moreWidth
    if (widthWithMore <= availableWidth + 0.5) {
      fitted = k
    } else {
      break
    }
  }
  maxFitCount.value = fitted
}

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

const handleLgViewportChange = (e: MediaQueryListEvent) => {
  isLgViewport.value = e.matches
  if (e.matches && showMobileMenu.value) {
    showMobileMenu.value = false
  }
  void nextTick(recalculateNavFit)
}

const handleXlViewportChange = (e: MediaQueryListEvent) => {
  isXlViewport.value = e.matches
  void nextTick(recalculateNavFit)
}

const isVisibleFocusable = (el: HTMLElement): boolean => {
  if (
    el.hasAttribute('disabled') ||
    ('disabled' in el && Boolean((el as HTMLButtonElement).disabled)) ||
    el.getAttribute('aria-disabled') === 'true' ||
    el.getAttribute('aria-hidden') === 'true'
  ) {
    return false
  }
  if (el.closest('[inert], [aria-hidden="true"]')) return false
  if (typeof window === 'undefined') return true
  const style = window.getComputedStyle(el)
  if (style.display === 'none' || style.visibility === 'hidden' || style.visibility === 'collapse') {
    return false
  }
  return el.getClientRects().length > 0
}

const getFocusableElements = (container: HTMLElement | null) => {
  if (!container) return []
  return Array.from(
    container.querySelectorAll<HTMLElement>(
      'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])',
    ),
  ).filter(isVisibleFocusable)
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
  const active = document.activeElement as HTMLElement | null
  const activeIndex = active ? focusables.indexOf(active) : -1
  if (e.shiftKey) {
    if (activeIndex <= 0) {
      e.preventDefault()
      last?.focus()
    }
  } else if (activeIndex === -1 || activeIndex >= focusables.length - 1) {
    e.preventDefault()
    first?.focus()
  }
}

watch(isLgViewport, (isLg) => {
  if (isLg && showMobileMenu.value) {
    showMobileMenu.value = false
  }
})

watch(showMobileMenu, async (isOpen) => {
  if (isOpen) {
    document.addEventListener('keydown', onDrawerKeydown)
    acquireBodyScrollLock()
    await nextTick()
    if (!mounted || !showMobileMenu.value) return
    const focusables = getFocusableElements(drawerRef.value)
    focusables[0]?.focus()
  } else {
    document.removeEventListener('keydown', onDrawerKeydown)
    releaseBodyScrollLock()
    await nextTick()
    if (!mounted || showMobileMenu.value) return
    const triggerEl = mobileTriggerRef.value?.$el
    if (
      triggerEl instanceof HTMLElement &&
      triggerEl.isConnected &&
      triggerEl.getClientRects().length > 0 &&
      isVisibleFocusable(triggerEl)
    ) {
      triggerEl.focus()
    }
  }
})

watch(() => route.fullPath, () => {
  showMobileMenu.value = false
  moreOpen.value = false
})

watch(
  [baseDesktopSplit, () => appStore.locale, isLgViewport, isXlViewport],
  async () => {
    await nextTick()
    recalculateNavFit()
  },
  { flush: 'post' },
)

watch(() => overflowDesktopItems.value.length, (len) => {
  if (len === 0) moreOpen.value = false
})

// Cart badge subtle pop on count increment
watch(cartCount, (newVal, oldVal) => {
  if (newVal > oldVal) {
    cartBounce.value = true
    if (bounceTimer) clearTimeout(bounceTimer)
    bounceTimer = setTimeout(() => {
      cartBounce.value = false
      bounceTimer = null
    }, 220)
  }
})

onMounted(() => {
  mounted = true
  window.addEventListener('scroll', handleScroll, { passive: true })
  window.addEventListener('resize', recalculateNavFit, { passive: true })

  if (typeof window.matchMedia === 'function') {
    lgMediaQuery = window.matchMedia('(min-width: 1024px)')
    isLgViewport.value = lgMediaQuery.matches
    lgMediaQuery.addEventListener('change', handleLgViewportChange)

    xlMediaQuery = window.matchMedia('(min-width: 1280px)')
    isXlViewport.value = xlMediaQuery.matches
    xlMediaQuery.addEventListener('change', handleXlViewportChange)
  }

  if (navSlotRef.value && typeof ResizeObserver !== 'undefined') {
    navResizeObserver = new ResizeObserver(() => recalculateNavFit())
    navResizeObserver.observe(navSlotRef.value)
  }

  void nextTick(recalculateNavFit)
  void document.fonts?.ready?.then(() => {
    if (mounted) recalculateNavFit()
  })
})

onUnmounted(() => {
  mounted = false
  window.removeEventListener('scroll', handleScroll)
  window.removeEventListener('resize', recalculateNavFit)
  document.removeEventListener('keydown', onDrawerKeydown)
  releaseBodyScrollLock()
  if (bounceTimer) {
    clearTimeout(bounceTimer)
    bounceTimer = null
  }
  navResizeObserver?.disconnect()
  navResizeObserver = null
  lgMediaQuery?.removeEventListener('change', handleLgViewportChange)
  xlMediaQuery?.removeEventListener('change', handleXlViewportChange)
})
</script>

<style scoped>
.nav-active-bar {
  background-color: var(--yy-gold);
}

.dark .nav-active-bar {
  background-color: var(--yy-pine);
}

.nav-primary-pill:hover {
  background-color: var(--ui-accent-hover);
}

.nav-primary-pill:active {
  background-color: var(--ui-accent-active);
}

.nav-logout-btn:hover {
  background-color: var(--ui-danger-soft);
  color: var(--ui-danger);
  box-shadow: inset 0 0 0 1px var(--ui-danger);
}
</style>
