<template>
  <div class="not-found-page bg-background text-foreground pt-[76px] md:pt-[96px] pb-12 md:pb-16">
    <div class="mx-auto w-full max-w-[608px] px-4 md:px-6">
      <Card class="mx-auto w-full max-w-[560px] p-6 text-center sm:p-8">
        <p class="font-mono text-5xl font-bold leading-none tracking-[-0.02em] tabular-nums text-leaf sm:text-6xl">
          404
        </p>

        <h1 class="mt-4 text-2xl font-bold leading-[1.3] tracking-[-0.015em] text-foreground text-balance sm:text-[1.75rem]">
          {{ t('notFoundPage.title') }}
        </h1>

        <p class="mt-2.5 text-sm leading-[1.625] text-ink-secondary text-pretty sm:text-base">
          {{ t('notFoundPage.description', { site: brandSiteName }) }}
        </p>

        <!-- Primary & Secondary Actions -->
        <div class="mt-6 flex flex-col items-stretch justify-center gap-3 sm:flex-row sm:items-center">
          <Button as-child size="lg" class="w-full sm:w-auto sm:min-w-[160px]">
            <RouterLink to="/">
              <Home class="size-[18px]" :stroke-width="1.75" aria-hidden="true" />
              <span>{{ t('notFoundPage.backHome') }}</span>
            </RouterLink>
          </Button>
          <Button
            type="button"
            variant="outline"
            size="lg"
            class="w-full sm:w-auto sm:min-w-[160px]"
            @click="goBack"
          >
            <ArrowLeft class="size-[18px]" :stroke-width="1.75" aria-hidden="true" />
            <span>{{ t('notFoundPage.backPrevious') }}</span>
          </Button>
        </div>

        <!-- Quick Links -->
        <div class="mt-7 border-t border-border pt-5">
          <p class="mb-3 text-[13px] font-medium text-muted-foreground">
            {{ t('notFoundPage.quickLinksTitle') }}
          </p>
          <div class="flex flex-wrap items-center justify-center gap-2">
            <Button variant="secondary" size="sm" as-child>
              <RouterLink to="/products">
                <ShoppingBag class="size-4" :stroke-width="1.75" aria-hidden="true" />
                <span>{{ t('nav.products') }}</span>
              </RouterLink>
            </Button>
            <Button variant="secondary" size="sm" as-child>
              <RouterLink to="/notice">
                <Bell class="size-4" :stroke-width="1.75" aria-hidden="true" />
                <span>{{ t('nav.notice') }}</span>
              </RouterLink>
            </Button>
            <Button variant="secondary" size="sm" as-child>
              <RouterLink to="/blog">
                <BookOpen class="size-4" :stroke-width="1.75" aria-hidden="true" />
                <span>{{ t('nav.blog') }}</span>
              </RouterLink>
            </Button>
          </div>
        </div>
      </Card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ArrowLeft, Bell, BookOpen, Home, ShoppingBag } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { useNotFound } from '../composables/useNotFound'

const { t } = useI18n()

const { brandSiteName, goBack } = useNotFound()
</script>
