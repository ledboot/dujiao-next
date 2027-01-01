<template>
  <Transition
    enter-active-class="transition-[opacity,transform] duration-[var(--ui-duration-normal)] ease-out"
    enter-from-class="opacity-0 translate-y-2 scale-95"
    enter-to-class="opacity-100 translate-y-0 scale-100"
    leave-active-class="transition-[opacity,transform] duration-[var(--ui-duration-fast)] ease-[var(--ui-ease-exit)]"
    leave-from-class="opacity-100 translate-y-0 scale-100"
    leave-to-class="opacity-0 translate-y-1 scale-95"
  >
    <Button
      v-if="visible"
      type="button"
      variant="outline"
      size="icon"
      class="back-to-top fixed right-4 lg:right-6 z-30 h-11 w-11 rounded-full border-hairline-strong bg-card text-foreground shadow-[var(--ui-shadow-2)] hover:border-leaf hover:bg-secondary hover:text-leaf [&_svg]:size-5"
      :aria-label="t('common.backToTop')"
      @click="scrollToTop"
    >
      <ChevronUp :stroke-width="2" aria-hidden="true" />
    </Button>
  </Transition>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { ChevronUp } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'

const { t } = useI18n()
const visible = ref(false)

const onScroll = () => {
  visible.value = window.scrollY > 400
}

const scrollToTop = () => {
  const prefersReducedMotion =
    typeof window.matchMedia === 'function' &&
    window.matchMedia('(prefers-reduced-motion: reduce)').matches
  window.scrollTo({ top: 0, behavior: prefersReducedMotion ? 'auto' : 'smooth' })
}

onMounted(() => window.addEventListener('scroll', onScroll, { passive: true }))
onUnmounted(() => window.removeEventListener('scroll', onScroll))
</script>

<style scoped>
.back-to-top {
  bottom: calc(var(--ui-dock, calc(56px + env(safe-area-inset-bottom, 0px))) + 16px);
}
@media (min-width: 1024px) {
  .back-to-top {
    bottom: 24px;
  }
}
</style>
