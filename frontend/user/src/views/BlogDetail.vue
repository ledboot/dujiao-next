<template>
  <div class="blog-detail-page bg-background text-foreground pt-[76px] md:pt-[96px] pb-12 md:pb-16">
    <div class="mx-auto w-full max-w-[888px] px-4 md:px-6">
      <!-- Loading State -->
      <div
        v-if="loading"
        role="status"
        aria-live="polite"
        aria-busy="true"
        class="space-y-6"
      >
        <span class="sr-only">{{ t('common.loading') }}</span>
        <div aria-hidden="true" class="h-5 w-48 theme-skeleton" />
        <Card aria-hidden="true" class="p-5 sm:p-8 md:p-10 space-y-6">
          <div class="space-y-3 border-b border-border pb-6">
            <div class="flex items-center gap-3">
              <div class="h-5 w-14 theme-skeleton" />
              <div class="h-4 w-28 theme-skeleton" />
            </div>
            <div class="h-9 w-4/5 theme-skeleton" />
            <div class="h-5 w-2/3 theme-skeleton" />
          </div>
          <div class="aspect-[16/9] w-full rounded-md theme-skeleton" />
          <div class="space-y-3">
            <div class="h-4 w-full theme-skeleton" />
            <div class="h-4 w-full theme-skeleton" />
            <div class="h-4 w-5/6 theme-skeleton" />
            <div class="h-4 w-3/4 theme-skeleton" />
          </div>
        </Card>
      </div>

      <!-- Post Content -->
      <article v-else-if="post">
        <!-- Breadcrumb -->
        <BreadcrumbNav :items="breadcrumbItems" class="mb-5 md:mb-6" />

        <Card class="p-5 sm:p-8 md:p-10">
          <!-- Post Header -->
          <header class="border-b border-border pb-6">
            <div class="flex flex-wrap items-center gap-3">
              <Badge :variant="post.type === 'blog' ? 'accent' : 'info'" size="sm">
                {{ post.type === 'blog' ? t('nav.blog') : t('nav.notice') }}
              </Badge>
              <time
                v-if="post.published_at"
                class="font-mono text-[13px] font-medium tabular-nums text-muted-foreground"
              >
                {{ formatDate(post.published_at) }}
              </time>
            </div>

            <h1 class="mt-3 min-w-0 text-2xl font-bold leading-[1.3] tracking-[-0.015em] text-foreground text-balance [overflow-wrap:anywhere] md:text-[2rem]">
              {{ getLocalizedText(post.title) }}
            </h1>

            <p
              v-if="getLocalizedText(post.summary)"
              class="mt-3 text-base leading-[1.625] text-ink-secondary text-pretty"
            >
              {{ getLocalizedText(post.summary) }}
            </p>
          </header>

          <!-- Featured Cover Image -->
          <figure
            v-if="post.thumbnail"
            class="mt-6 overflow-hidden rounded-md bg-secondary theme-img-edge"
          >
            <img
              :src="getImageUrl(post.thumbnail)"
              :alt="getLocalizedText(post.title)"
              loading="lazy"
              class="block h-auto max-h-[480px] w-full object-cover"
            />
          </figure>

          <!-- Post Body -->
          <div
            class="blog-prose prose max-w-[40em] [&:lang(en)]:max-w-[72ch] dark:prose-invert theme-prose mt-6 text-base leading-[1.75]"
            v-html="processHtmlForDisplay(getLocalizedText(post.content))"
          />

          <!-- Related Products -->
          <section
            v-if="relatedProducts.length"
            class="mt-10 border-t border-border pt-8"
          >
            <h2 class="mb-5 text-xl font-bold leading-[1.3] tracking-[-0.01em] text-foreground md:text-2xl">
              {{ t('blog.relatedProducts') }}
            </h2>
            <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
              <router-link
                v-for="rp in relatedProducts"
                :key="rp.id"
                :to="`/products/${rp.slug}`"
                class="group flex items-center gap-3.5 rounded-lg border border-border bg-secondary/40 p-3.5 transition-[background-color,border-color,box-shadow] duration-[var(--ui-duration-fast)] ease-out hover:border-hairline-strong hover:bg-secondary hover:shadow-[var(--ui-shadow-1)]"
              >
                <div
                  v-if="rp.image"
                  class="size-16 shrink-0 overflow-hidden rounded-sm bg-secondary theme-img-edge"
                >
                  <img
                    :src="getImageUrl(rp.image)"
                    :alt="getLocalizedText(rp.title)"
                    loading="lazy"
                    class="h-full w-full object-cover motion-safe:transition-transform motion-safe:duration-[var(--ui-duration-slow)] motion-safe:ease-out group-hover:scale-[1.025]"
                  />
                </div>
                <div class="min-w-0 flex-1">
                  <div class="line-clamp-2 text-sm font-semibold leading-snug text-foreground transition-colors duration-[var(--ui-duration-fast)] group-hover:text-leaf md:text-base">
                    {{ getLocalizedText(rp.title) }}
                  </div>
                  <div class="mt-1.5 font-mono text-sm font-bold tabular-nums whitespace-nowrap text-foreground">
                    {{ formatPrice(rp.price_amount) }}
                  </div>
                </div>
              </router-link>
            </div>
          </section>

          <!-- Footer Navigation -->
          <footer class="mt-10 flex justify-start border-t border-border pt-6">
            <Button variant="outline" as-child>
              <router-link :to="backLink">
                <ArrowLeft class="size-4" :stroke-width="1.75" aria-hidden="true" />
                <span>{{ backText }}</span>
              </router-link>
            </Button>
          </footer>
        </Card>
      </article>

      <!-- Not Found / Error State -->
      <EmptyState
        v-else
        icon="alert"
        size="md"
        :title="t('blogDetail.notFound')"
        :action-label="t('blogDetail.backToBlog')"
        action-to="/blog"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { ArrowLeft } from 'lucide-vue-next'
import { getImageUrl } from '../utils/image'
import { processHtmlForDisplay } from '../utils/content'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import BreadcrumbNav from '../components/BreadcrumbNav.vue'
import EmptyState from '../components/EmptyState.vue'
import { useBlogDetail } from '../composables/useBlogDetail'

const { t } = useI18n()

const {
  loading, post, relatedProducts, getLocalizedText, formatDate, formatPrice, backLink, backText,
} = useBlogDetail()

const breadcrumbItems = computed(() => {
  if (!post.value) return []
  return [
    { label: t('nav.home'), to: '/' },
    {
      label: post.value.type === 'notice' ? t('nav.notice') : t('nav.blog'),
      to: backLink.value,
    },
    { label: getLocalizedText(post.value.title) },
  ]
})
</script>

<style scoped>
.blog-prose {
  font-size: 1rem;
  line-height: 1.75;
}

.blog-prose :deep(p) {
  margin-top: 0;
  margin-bottom: 1rem;
  text-wrap: pretty;
}

.blog-prose :deep(h2),
.blog-prose :deep(h3),
.blog-prose :deep(h4) {
  margin-top: 2rem;
  margin-bottom: 0.75rem;
}

.blog-prose :deep(pre) {
  overflow-x: auto;
  max-width: 100%;
  border-radius: var(--ui-radius-md);
  border: 1px solid var(--ui-border);
  padding: 1rem;
}

.blog-prose :deep(code) {
  overflow-wrap: anywhere;
}

.blog-prose :deep(pre code) {
  overflow-wrap: normal;
}

.blog-prose :deep(img) {
  max-width: 100%;
  height: auto;
  border-radius: var(--ui-radius-md);
}
</style>
