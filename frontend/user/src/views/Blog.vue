<template>
  <div class="blog-page bg-background text-foreground pt-[76px] md:pt-[96px] pb-12 md:pb-16">
    <div class="mx-auto w-full max-w-[1008px] px-4 md:px-6">
      <!-- Editorial Header + Search -->
      <header class="flex flex-col gap-4 border-b border-border pb-6 md:flex-row md:items-end md:justify-between">
        <div class="min-w-0">
          <h1 class="text-2xl font-bold leading-[1.3] tracking-[-0.015em] text-foreground text-balance md:text-[2rem]">
            {{ t('nav.blog') }}
          </h1>
          <p class="mt-1.5 text-sm leading-relaxed text-ink-secondary text-pretty md:text-base">
            {{ t('blog.subtitle') }}
          </p>
        </div>

        <div class="w-full shrink-0 md:w-[320px]">
          <div
            class="flex min-h-11 items-center rounded-md border border-input bg-card pl-3 transition-[border-color,background-color] duration-[var(--ui-duration-fast)] ease-out hover:border-leaf focus-within:border-leaf focus-within:outline-2 focus-within:outline-offset-[3px] focus-within:outline-ring"
          >
            <Search class="size-[18px] shrink-0 text-muted-foreground" :stroke-width="1.75" aria-hidden="true" />
            <input
              v-model="searchKeyword"
              type="search"
              :aria-label="t('blog.searchPlaceholder')"
              :placeholder="t('blog.searchPlaceholder')"
              class="min-h-11 min-w-0 flex-1 bg-transparent px-2.5 text-base text-foreground caret-leaf outline-none placeholder:text-muted-foreground focus-visible:outline-none"
            />
            <button
              v-if="searchKeyword"
              type="button"
              :aria-label="t('classic.clearSearch')"
              :title="t('classic.clearSearch')"
              class="inline-flex size-11 shrink-0 items-center justify-center rounded-md text-muted-foreground transition-colors duration-[var(--ui-duration-fast)] hover:bg-secondary hover:text-foreground"
              @click="searchKeyword = ''"
            >
              <X class="size-4" :stroke-width="2" aria-hidden="true" />
            </button>
          </div>
        </div>
      </header>

      <!-- Loading State -->
      <div
        v-if="loading"
        role="status"
        aria-live="polite"
        aria-busy="true"
        class="divide-y divide-border"
      >
        <span class="sr-only">{{ t('common.loading') }}</span>
        <div
          v-for="i in 5"
          :key="i"
          aria-hidden="true"
          class="flex items-start gap-4 py-6 md:gap-6"
        >
          <div class="hidden h-5 w-32 shrink-0 theme-skeleton md:block" />
          <div class="min-w-0 flex-1 space-y-2.5">
            <div class="h-4 w-24 theme-skeleton md:hidden" />
            <div class="h-6 w-3/4 theme-skeleton" />
            <div class="h-4 w-full theme-skeleton" />
            <div class="h-4 w-2/3 theme-skeleton" />
          </div>
          <div class="size-16 shrink-0 theme-skeleton sm:h-20 sm:w-28 md:h-24 md:w-36" />
        </div>
      </div>

      <!-- Article Index List -->
      <div v-else-if="posts.length > 0">
        <div class="divide-y divide-border">
          <article v-for="post in posts" :key="post.id">
            <router-link
              :to="`/blog/${post.slug}`"
              class="group -mx-2 flex items-start gap-4 rounded-md px-2 py-5 transition-colors duration-[var(--ui-duration-fast)] ease-out hover:bg-secondary/60 md:gap-6 md:py-6"
            >
              <!-- Desktop Date Column -->
              <time
                v-if="post.published_at"
                class="hidden w-36 shrink-0 pt-1 font-mono text-[13px] font-medium tabular-nums text-muted-foreground md:block"
              >
                {{ formatDate(post.published_at) }}
              </time>

              <!-- Title + Summary -->
              <div class="min-w-0 flex-1">
                <time
                  v-if="post.published_at"
                  class="mb-1.5 block font-mono text-[13px] font-medium tabular-nums text-muted-foreground md:hidden"
                >
                  {{ formatDate(post.published_at) }}
                </time>

                <h2 class="line-clamp-2 text-base font-semibold leading-[1.4] text-foreground transition-colors duration-[var(--ui-duration-fast)] group-hover:text-leaf md:text-lg">
                  {{ getLocalizedText(post.title) }}
                </h2>

                <p
                  v-if="getLocalizedText(post.summary)"
                  class="mt-1.5 line-clamp-2 text-sm leading-[1.6] text-ink-secondary text-pretty"
                >
                  {{ getLocalizedText(post.summary) }}
                </p>
              </div>

              <!-- Optional Thumbnail -->
              <div
                v-if="post.thumbnail"
                class="size-16 shrink-0 overflow-hidden rounded-sm bg-secondary theme-img-edge sm:h-20 sm:w-28 md:h-24 md:w-36 md:rounded-md"
              >
                <img
                  :src="getImageUrl(post.thumbnail)"
                  :alt="getLocalizedText(post.title)"
                  loading="lazy"
                  class="h-full w-full object-cover motion-safe:transition-transform motion-safe:duration-[var(--ui-duration-slow)] motion-safe:ease-out group-hover:scale-[1.025]"
                />
              </div>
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

      <!-- Empty State: Search No Results vs First-Time Empty -->
      <EmptyState
        v-else-if="searchKeyword.trim()"
        variant="soft"
        size="md"
        icon="search"
        class="mt-6"
        :title="t('blog.noResults')"
        :action-label="t('classic.clearSearch')"
        @action="searchKeyword = ''"
      />

      <EmptyState
        v-else
        variant="soft"
        size="md"
        class="mt-6"
        :title="t('blog.empty')"
      >
        <template #icon>
          <BookOpen class="size-8 text-muted-foreground" :stroke-width="1.75" aria-hidden="true" />
        </template>
      </EmptyState>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { BookOpen, Search, X } from 'lucide-vue-next'
import { getImageUrl } from '../utils/image'
import EmptyState from '../components/EmptyState.vue'
import PaginationNav from '../components/PaginationNav.vue'
import { usePostList } from '../composables/usePostList'

const { t } = useI18n()

const {
  loading, posts, currentPage, totalPages, searchKeyword,
  getLocalizedText, formatDate, changePage,
} = usePostList('blog', { title: () => t('nav.blog'), canonicalPath: '/blog' })
</script>
