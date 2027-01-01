<template>
  <nav
    class="mobile-bottom-nav lg:hidden fixed bottom-0 left-0 right-0 z-40 border-t border-border bg-card theme-safe-bottom"
    :aria-label="t('classic.mobileNav')"
  >
    <div class="flex h-14 items-stretch">
      <router-link
        v-for="item in navItems"
        :key="item.path"
        :to="item.path"
        :aria-current="isActive(item.path) ? 'page' : undefined"
        class="relative flex min-h-11 min-w-11 flex-1 flex-col items-center justify-center gap-0.5 px-1 text-xs leading-tight transition-colors duration-[var(--ui-duration-fast)] ease-out [-webkit-tap-highlight-color:transparent]"
        :class="isActive(item.path) ? 'text-leaf font-semibold' : 'text-muted-foreground hover:text-foreground'"
      >
        <span
          aria-hidden="true"
          class="pointer-events-none absolute top-0 h-[3px] w-5 rounded-full bg-leaf transition-[opacity,transform] duration-[var(--ui-duration-panel)] ease-[var(--ui-ease-spring)]"
          :class="isActive(item.path) ? 'opacity-100 scale-x-100' : 'opacity-0 scale-x-0'"
        />
        <Home
          v-if="item.icon === 'home'"
          class="size-5 shrink-0"
          :stroke-width="isActive(item.path) ? 2 : 1.75"
          aria-hidden="true"
        />
        <LayoutGrid
          v-else-if="item.icon === 'products'"
          class="size-5 shrink-0"
          :stroke-width="isActive(item.path) ? 2 : 1.75"
          aria-hidden="true"
        />
        <div v-else-if="item.icon === 'cart'" class="relative shrink-0">
          <ShoppingCart
            class="size-5"
            :stroke-width="isActive(item.path) ? 2 : 1.75"
            aria-hidden="true"
          />
          <span
            v-if="cartCount > 0"
            class="absolute -top-1.5 -right-2.5 flex h-4 min-w-[16px] items-center justify-center rounded-full bg-primary px-1 font-mono text-[11px] font-bold tabular-nums leading-none text-primary-foreground"
          >
            {{ cartCount > 99 ? '99+' : cartCount }}
          </span>
        </div>
        <User
          v-else-if="item.icon === 'me'"
          class="size-5 shrink-0"
          :stroke-width="isActive(item.path) ? 2 : 1.75"
          aria-hidden="true"
        />
        <span class="truncate max-w-full">{{ t(item.label) }}</span>
      </router-link>
    </div>
  </nav>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Home, LayoutGrid, ShoppingCart, User } from 'lucide-vue-next'
import { useCartStore } from '../stores/cart'
import { useUserAuthStore } from '../stores/userAuth'
import { useAppStore } from '../stores/app'

const route = useRoute()
const { t } = useI18n()
const cartStore = useCartStore()
const userAuthStore = useUserAuthStore()
const appStore = useAppStore()

const cartCount = computed(() => cartStore.totalItems)
const isListMode = computed(() => appStore.config?.template_mode === 'list')

const navItems = computed(() => {
  const items = [
    { path: '/', icon: 'home', label: 'bottomNav.home' },
    ...(!isListMode.value ? [{ path: '/products', icon: 'products', label: 'bottomNav.products' }] : []),
    { path: '/cart', icon: 'cart', label: 'bottomNav.cart' },
    { path: userAuthStore.isAuthenticated ? '/me' : '/auth/login', icon: 'me', label: 'bottomNav.me' },
  ]
  return items
})

const isActive = (path: string) => {
  if (path === '/') return route.path === '/'
  return route.path === path || route.path.startsWith(`${path}/`)
}
</script>
