<template>
  <div class="notice-page bg-background text-foreground pt-[76px] md:pt-[96px] pb-12 md:pb-16">
    <div class="mx-auto w-full max-w-[1008px] px-4 md:px-6">
      <!-- Page Header (aligned with Blog.vue starting line) -->
      <header class="border-b border-border pb-6">
        <h1 class="text-2xl font-bold leading-[1.3] tracking-[-0.015em] text-foreground text-balance md:text-[2rem]">
          {{ t('nav.notice') }}
        </h1>
        <p class="mt-1.5 text-sm leading-relaxed text-ink-secondary text-pretty md:text-base">
          {{ t('notice.subtitle') }}
        </p>
      </header>

      <!-- Loading State -->
      <div
        v-if="loading"
        role="status"
        aria-live="polite"
        aria-busy="true"
        class="mt-6 space-y-3"
      >
        <span class="sr-only">{{ t('common.loading') }}</span>
        <div
          v-for="i in 4"
          :key="i"
          aria-hidden="true"
          class="flex items-start gap-4 rounded-lg border border-border bg-card p-4 sm:p-5"
        >
          <div class="hidden size-16 shrink-0 rounded-md theme-skeleton sm:block" />
          <div class="min-w-0 flex-1 space-y-2">
            <div class="h-4 w-28 theme-skeleton" />
            <div class="h-5 w-3/4 theme-skeleton" />
            <div class="h-4 w-1/2 theme-skeleton" />
          </div>
        </div>
      </div>

      <!-- Notices List (24px below header) -->
      <div v-else-if="notices.length > 0" class="mt-6">
        <div class="space-y-3">
          <article v-for="notice in notices" :key="notice.id">
            <router-link
              :to="`/blog/${notice.slug}`"
              class="group flex items-start gap-4 rounded-lg border border-border bg-card p-4 shadow-[var(--ui-shadow-1)] transition-[background-color,border-color,box-shadow] duration-[var(--ui-duration-fast)] ease-out hover:border-hairline-strong hover:bg-secondary/50 hover:shadow-[var(--ui-shadow-2)] sm:p-5"
            >
              <!-- 64px Thumbnail or Bell (yields cleanly on mobile) -->
              <div
                v-if="notice.thumbnail"
                class="hidden size-16 shrink-0 overflow-hidden rounded-sm bg-secondary theme-img-edge sm:block"
              >
                <img
                  :src="getImageUrl(notice.thumbnail)"
                  :alt="getLocalizedText(notice.title)"
                  loading="lazy"
                  class="h-full w-full object-cover motion-safe:transition-transform motion-safe:duration-[var(--ui-duration-slow)] motion-safe:ease-out group-hover:scale-[1.025]"
                />
              </div>
              <div
                v-else
                class="hidden size-16 shrink-0 items-center justify-center rounded-md border border-border bg-secondary text-leaf sm:flex"
                aria-hidden="true"
              >
                <Bell class="size-6" :stroke-width="1.75" />
              </div>

              <!-- Content -->
              <div class="min-w-0 flex-1">
                <time
                  v-if="notice.published_at"
                  class="block font-mono text-[13px] font-medium tabular-nums text-muted-foreground"
                >
                  {{ formatDate(notice.published_at) }}
                </time>

                <h2 class="mt-1 line-clamp-2 text-base font-semibold leading-[1.4] text-foreground transition-colors duration-[var(--ui-duration-fast)] group-hover:text-leaf sm:text-lg">
                  {{ getLocalizedText(notice.title) }}
                </h2>

                <p
                  v-if="getLocalizedText(notice.summary)"
                  class="mt-1.5 line-clamp-2 text-sm leading-[1.6] text-ink-secondary text-pretty"
                >
                  {{ getLocalizedText(notice.summary) }}
                </p>
              </div>

              <!-- Trailing Indicator -->
              <ChevronRight
                class="mt-1 size-5 shrink-0 text-muted-foreground transition-[color,transform] duration-[var(--ui-duration-fast)] ease-out group-hover:text-leaf motion-safe:group-hover:translate-x-0.5"
                :stroke-width="1.75"
                aria-hidden="true"
              />
            </router-link>
          </article>
        </div>

        <!-- Pagination -->
        <PaginationNav
          :current-page="currentPage"
          :total-pages="totalPages"
          @change-page="changePage"
        />
      </div>

      <!-- Empty State -->
      <EmptyState
        v-else
        variant="soft"
        size="md"
        class="mt-6"
        :title="t('notice.empty')"
      >
        <template #icon>
          <Bell class="size-8 text-muted-foreground" :stroke-width="1.75" aria-hidden="true" />
        </template>
      </EmptyState>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { Bell, ChevronRight } from 'lucide-vue-next'
import { getImageUrl } from '../utils/image'
import EmptyState from '../components/EmptyState.vue'
import PaginationNav from '../components/PaginationNav.vue'
import { usePostList } from '../composables/usePostList'

const { t } = useI18n()

const {
  loading, posts: notices, currentPage, totalPages,
  getLocalizedText, formatDate, changePage,
} = usePostList('notice', { title: () => t('nav.notice'), canonicalPath: '/notice' })
</script>
