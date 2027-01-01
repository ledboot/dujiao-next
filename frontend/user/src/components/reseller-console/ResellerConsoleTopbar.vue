<template>
  <header class="sticky top-0 z-50 border-b border-border bg-[var(--ui-bg-overlay-strong)]">
    <div class="theme-container flex h-14 items-center justify-between gap-3 md:h-16">
      <!-- Left -->
      <div class="flex min-w-0 items-center gap-2">
        <Button
          ref="mobileTriggerRef"
          type="button"
          variant="ghost"
          size="icon"
          class="lg:hidden"
          :aria-label="t('classic.mobileNav')"
          :aria-expanded="drawerOpen"
          @click="drawerOpen = true"
        >
          <Menu class="h-5 w-5" aria-hidden="true" />
        </Button>

        <RouterLink to="/" class="group relative hidden shrink-0 items-center rounded-md px-1.5 py-1 sm:inline-flex" :title="brandSiteName">
          <img v-if="brandLogo" :src="brandLogo" :alt="brandSiteName" class="h-7 max-w-[150px] object-contain" />
          <span v-else class="text-base font-bold text-foreground">{{ brandSiteName }}</span>
        </RouterLink>

        <span class="hidden h-5 w-px shrink-0 bg-border sm:block" aria-hidden="true"></span>

        <p class="min-w-0 truncate text-sm font-bold text-foreground">{{ title }}</p>
      </div>

      <!-- Right -->
      <div class="flex shrink-0 items-center gap-1 sm:gap-2">
        <Button as-child variant="ghost" size="sm" class="hidden sm:inline-flex">
          <RouterLink to="/">
            <ArrowLeft class="h-4 w-4" aria-hidden="true" />
            {{ t('resellerConsole.nav.backStore') }}
          </RouterLink>
        </Button>

        <Button
          type="button"
          variant="ghost"
          size="icon"
          :aria-label="t('resellerConsole.common.toggleTheme')"
          @click="toggleTheme"
        >
          <Sun v-if="theme === 'dark'" class="h-4 w-4" aria-hidden="true" />
          <Moon v-else class="h-4 w-4" aria-hidden="true" />
        </Button>

        <Button
          as-child
          variant="ghost"
          size="icon"
          class="hidden sm:inline-flex"
          :aria-label="t('navbar.personalCenter')"
        >
          <RouterLink to="/me">
            <CircleUserRound class="h-5 w-5" aria-hidden="true" />
          </RouterLink>
        </Button>

        <Button
          v-if="userAuthStore.isAuthenticated"
          type="button"
          variant="ghost"
          size="sm"
          class="hidden text-danger hover:bg-danger-soft hover:text-danger lg:inline-flex"
          @click="userAuthStore.logout()"
        >
          <LogOut class="h-4 w-4" aria-hidden="true" />
          {{ t('navbar.logout') }}
        </Button>
      </div>
    </div>
  </header>

  <!-- Mobile drawer -->
  <Teleport to="body">
    <Transition
      enter-active-class="transition-opacity duration-[var(--ui-duration-normal)] ease-out"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition-opacity duration-[var(--ui-duration-fast)] ease-[var(--ui-ease-exit)]"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div v-if="drawerOpen" class="fixed inset-0 z-[60] bg-[var(--ui-scrim)] lg:hidden" @click="drawerOpen = false"></div>
    </Transition>

    <Transition
      enter-active-class="transition-transform duration-[var(--ui-duration-slow)] ease-[var(--ui-ease-spring)]"
      enter-from-class="-translate-x-full"
      enter-to-class="translate-x-0"
      leave-active-class="transition-transform duration-[var(--ui-duration-panel)] ease-[var(--ui-ease-exit)]"
      leave-from-class="translate-x-0"
      leave-to-class="-translate-x-full"
    >
      <aside
        v-if="drawerOpen"
        ref="drawerRef"
        role="dialog"
        aria-modal="true"
        :aria-label="title"
        class="fixed bottom-0 start-0 top-0 z-[70] flex w-[min(336px,calc(100%-32px))] flex-col border-e border-border bg-card shadow-[var(--ui-shadow-3)] lg:hidden"
      >
        <div class="flex items-center justify-between gap-2 border-b border-border px-4 py-3">
          <span class="min-w-0 truncate text-sm font-bold text-foreground">{{ title }}</span>
          <Button type="button" variant="ghost" size="icon-sm" :aria-label="t('classic.close')" @click="drawerOpen = false">
            <X class="h-5 w-5" aria-hidden="true" />
          </Button>
        </div>

        <div class="min-h-0 flex-1 space-y-2 overflow-y-auto overscroll-contain p-3 theme-safe-bottom">
          <div v-for="group in navGroups" :key="group.key" class="space-y-1">
            <p class="px-3 pb-1 pt-2 text-xs font-semibold text-muted-foreground">
              {{ group.title }}
            </p>
            <RouterLink
              v-for="item in group.items"
              :key="item.to"
              :to="item.to"
              :aria-current="isActive(item.to) ? 'page' : undefined"
              class="flex min-h-11 items-center gap-3 rounded-md px-3 py-2 text-sm font-semibold transition-[background-color,color] duration-[var(--ui-duration-fast)]"
              :class="isActive(item.to) ? 'bg-primary-soft text-leaf' : 'text-ink-secondary hover:bg-secondary hover:text-foreground'"
              @click="drawerOpen = false"
            >
              <component :is="item.icon" class="h-[18px] w-[18px] shrink-0" :stroke-width="isActive(item.to) ? 2 : 1.75" aria-hidden="true" />
              <span class="min-w-0 truncate">{{ item.label }}</span>
            </RouterLink>
          </div>

          <div class="mt-3 space-y-1 border-t border-border pt-3">
            <RouterLink
              to="/"
              class="flex min-h-11 items-center gap-3 rounded-md px-3 py-2 text-sm font-semibold text-ink-secondary transition-colors duration-[var(--ui-duration-fast)] hover:bg-secondary hover:text-foreground"
              @click="drawerOpen = false"
            >
              <ArrowLeft class="h-[18px] w-[18px] shrink-0" aria-hidden="true" />
              <span>{{ t('resellerConsole.nav.backStore') }}</span>
            </RouterLink>
            <RouterLink
              to="/me"
              class="flex min-h-11 items-center gap-3 rounded-md px-3 py-2 text-sm font-semibold text-ink-secondary transition-colors duration-[var(--ui-duration-fast)] hover:bg-secondary hover:text-foreground"
              @click="drawerOpen = false"
            >
              <CircleUserRound class="h-[18px] w-[18px] shrink-0" aria-hidden="true" />
              <span>{{ t('navbar.personalCenter') }}</span>
            </RouterLink>
            <button
              v-if="userAuthStore.isAuthenticated"
              type="button"
              class="flex min-h-11 w-full items-center gap-3 rounded-md px-3 py-2 text-start text-sm font-semibold text-danger transition-colors duration-[var(--ui-duration-fast)] hover:bg-danger-soft"
              @click="userAuthStore.logout(); drawerOpen = false"
            >
              <LogOut class="h-[18px] w-[18px] shrink-0" aria-hidden="true" />
              <span>{{ t('navbar.logout') }}</span>
            </button>
          </div>
        </div>
      </aside>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch, type Component } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import {
  ArrowLeft,
  CircleUserRound,
  LogOut,
  Menu,
  Moon,
  Sun,
  X,
} from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { useAppStore } from '../../stores/app'
import { useUserAuthStore } from '../../stores/userAuth'
import { useTheme } from '../../utils/theme'
import { getImageUrl } from '../../utils/image'

defineProps<{
  title: string
  navGroups: Array<{ key: string; title: string; items: Array<{ to: string; label: string; icon: Component }> }>
}>()

const { t } = useI18n()
const route = useRoute()
const appStore = useAppStore()
const userAuthStore = useUserAuthStore()
const { theme, toggleTheme } = useTheme()

const drawerOpen = ref(false)
const drawerRef = ref<HTMLElement | null>(null)
const mobileTriggerRef = ref<{ $el?: HTMLElement } | null>(null)
let lgMediaQuery: MediaQueryList | null = null

const getFocusableElements = (container: HTMLElement | null) => {
  if (!container) return []
  return Array.from(
    container.querySelectorAll<HTMLElement>(
      'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])',
    ),
  )
}

const closeDrawer = () => {
  drawerOpen.value = false
}

const onDrawerKeydown = (e: KeyboardEvent) => {
  if (e.key === 'Escape') {
    closeDrawer()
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

const handleDesktopBreakpointChange = (e: MediaQueryListEvent) => {
  if (e.matches && drawerOpen.value) {
    drawerOpen.value = false
    document.body.style.overflow = ''
  }
}

const brandSiteName = computed(() => {
  const text = String(appStore.config?.brand?.site_name || '').trim()
  return text !== '' ? text : t('nav.home')
})

const brandLogo = computed(() => {
  const raw = String(appStore.config?.brand?.site_logo || '').trim()
  return raw ? getImageUrl(raw) : ''
})

const isActive = (path: string) => {
  if (path === '/reseller') return route.path === path
  return route.path === path || route.path.startsWith(`${path}/`)
}

watch(drawerOpen, async (isOpen) => {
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

watch(
  () => route.path,
  () => {
    drawerOpen.value = false
  },
)

onMounted(() => {
  if (typeof window !== 'undefined' && typeof window.matchMedia === 'function') {
    lgMediaQuery = window.matchMedia('(min-width: 1024px)')
    lgMediaQuery.addEventListener?.('change', handleDesktopBreakpointChange)
  }
})

onUnmounted(() => {
  document.removeEventListener('keydown', onDrawerKeydown)
  document.body.style.overflow = ''
  lgMediaQuery?.removeEventListener?.('change', handleDesktopBreakpointChange)
})
</script>
