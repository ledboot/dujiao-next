<template>
  <div class="flex min-h-screen flex-col bg-background text-foreground">
    <ResellerConsoleTopbar :title="currentTitle" :nav-groups="navGroups" />

    <div class="theme-container flex flex-1 gap-6 py-5 lg:py-6">
      <aside class="hidden w-[224px] shrink-0 lg:block">
        <div class="sticky top-20 rounded-lg border border-border bg-card p-2.5 shadow-[var(--ui-shadow-1)]">
          <nav :aria-label="t('resellerConsole.title')" class="space-y-4">
            <div v-for="group in navGroups" :key="group.key">
              <p class="px-3 pb-1.5 text-xs font-semibold text-muted-foreground">
                {{ group.title }}
              </p>
              <div class="space-y-1">
                <RouterLink
                  v-for="item in group.items"
                  :key="item.to"
                  :to="item.to"
                  :aria-current="isActive(item.to) ? 'page' : undefined"
                  class="group relative flex min-h-11 items-center gap-2.5 rounded-md py-2 ps-4 pe-3 text-sm font-semibold transition-[background-color,color] duration-[var(--ui-duration-fast)] ease-out"
                  :class="isActive(item.to)
                    ? 'bg-primary-soft text-leaf'
                    : 'text-ink-secondary hover:bg-secondary hover:text-foreground'"
                >
                  <span
                    aria-hidden="true"
                    class="absolute start-0 top-1/2 h-5 w-[3px] -translate-y-1/2 rounded-e-sm transition-colors duration-[var(--ui-duration-fast)]"
                    :class="isActive(item.to) ? 'bg-leaf' : 'bg-transparent'"
                  ></span>
                  <component :is="item.icon" class="h-[18px] w-[18px] shrink-0" :stroke-width="isActive(item.to) ? 2 : 1.75" aria-hidden="true" />
                  <span class="min-w-0 truncate">{{ item.label }}</span>
                </RouterLink>
              </div>
            </div>
          </nav>
        </div>
      </aside>

      <main class="min-w-0 flex-1">
        <ResellerPageState v-if="!profileReady || profileLoading" loading :title="t('resellerConsole.common.loading')" />
        <RouterView v-else-if="canRenderCurrentModule" />
        <Card v-else class="p-6 sm:p-8">
          <div class="mx-auto max-w-xl text-center">
            <span class="mx-auto flex h-12 w-12 items-center justify-center rounded-lg bg-primary-soft text-leaf" aria-hidden="true">
              <ClipboardCheck class="h-6 w-6" />
            </span>
            <h2 class="mt-4 text-lg font-bold text-foreground">{{ t('resellerConsole.dashboard.inactiveTitle') }}</h2>
            <p class="mt-2 text-sm text-ink-secondary">{{ t('resellerConsole.dashboard.inactiveDescription') }}</p>
            <Button as-child class="mt-5">
              <RouterLink to="/reseller/apply">{{ t('resellerConsole.nav.apply') }}</RouterLink>
            </Button>
          </div>
        </Card>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, type Component } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import {
  Banknote,
  ClipboardCheck,
  FileText,
  Globe,
  LayoutGrid,
  Settings,
  ShoppingBag,
  Tag,
  Upload,
} from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import ResellerConsoleTopbar from '../../components/reseller-console/ResellerConsoleTopbar.vue'
import ResellerPageState from '../../components/reseller-console/ResellerPageState.vue'
import { useResellerProfile } from '../../composables/reseller/useResellerProfile'
import { canRenderResellerConsoleModule } from '../../utils/resellerConsole'

const { t } = useI18n()
const route = useRoute()
const { loading: profileLoading, state: profileState, load: loadProfile } = useResellerProfile()
const profileReady = ref(false)

type NavDef = { to: string; label: string; icon: Component }

const groupDefs: Array<{ key: string; titleKey: string; items: NavDef[] }> = [
  {
    key: 'operations',
    titleKey: 'resellerConsole.navGroups.operations',
    items: [
      { to: '/reseller', label: 'resellerConsole.nav.dashboard', icon: LayoutGrid },
      { to: '/reseller/orders', label: 'resellerConsole.nav.orders', icon: ShoppingBag },
      { to: '/reseller/finance', label: 'resellerConsole.nav.finance', icon: Banknote },
      { to: '/reseller/ledger', label: 'resellerConsole.nav.ledger', icon: FileText },
      { to: '/reseller/withdraws', label: 'resellerConsole.nav.withdraws', icon: Upload },
    ],
  },
  {
    key: 'config',
    titleKey: 'resellerConsole.navGroups.config',
    items: [
      { to: '/reseller/domains', label: 'resellerConsole.nav.domains', icon: Globe },
      { to: '/reseller/announcements', label: 'resellerConsole.announcements.title', icon: FileText },
      { to: '/reseller/site', label: 'resellerConsole.nav.site', icon: Settings },
      { to: '/reseller/products', label: 'resellerConsole.nav.products', icon: Tag },
    ],
  },
  {
    key: 'account',
    titleKey: 'resellerConsole.navGroups.account',
    items: [{ to: '/reseller/apply', label: 'resellerConsole.nav.apply', icon: ClipboardCheck }],
  },
]

const navGroups = computed(() =>
  groupDefs.map((group) => ({
    key: group.key,
    title: t(group.titleKey),
    items: group.items.map((item) => ({ ...item, label: t(item.label) })),
  })),
)

const isActive = (path: string) => {
  if (path === '/reseller') return route.path === path
  return route.path === path || route.path.startsWith(`${path}/`)
}

const currentTitle = computed(() => {
  for (const group of navGroups.value) {
    const hit = group.items.find((item) => isActive(item.to))
    if (hit) return hit.label
  }
  return t('resellerConsole.title')
})

const canRenderCurrentModule = computed(() => canRenderResellerConsoleModule(route.path, profileState.value))

const initializeProfile = async () => {
  await loadProfile()
  profileReady.value = true
}

onMounted(initializeProfile)
</script>
