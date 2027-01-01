<template>
  <div class="about-page bg-background text-foreground pt-[76px] md:pt-[96px] pb-12 md:pb-16">
    <div class="mx-auto w-full max-w-[888px] px-4 md:px-6">
      <!-- Page Header -->
      <header class="border-b border-border pb-6">
        <h1 class="text-2xl font-bold leading-[1.3] tracking-[-0.015em] text-foreground text-balance [overflow-wrap:anywhere] md:text-[2rem]">
          {{ heroTitle || t('nav.about') }}
        </h1>
        <p
          v-if="heroSubtitle"
          class="mt-2 text-sm leading-relaxed text-ink-secondary text-pretty md:text-base"
        >
          {{ heroSubtitle }}
        </p>
      </header>

      <!-- Main Content (rendered only when at least one section has content) -->
      <Card
        v-if="hasIntroduction || hasServices || hasContact"
        class="mt-6 divide-y divide-border p-5 sm:p-8"
      >
        <!-- Introduction -->
        <section v-if="hasIntroduction" class="pb-6 first:pt-0 last:pb-0">
          <p class="whitespace-pre-line text-base leading-[1.75] text-ink-secondary text-pretty [overflow-wrap:anywhere]">
            {{ introductionText }}
          </p>
        </section>

        <!-- Services -->
        <section v-if="hasServices" class="py-6 first:pt-0 last:pb-0">
          <h2
            v-if="servicesTitle"
            class="mb-4 text-xl font-bold leading-[1.3] tracking-[-0.01em] text-foreground"
          >
            {{ servicesTitle }}
          </h2>
          <ul v-if="serviceItems.length" class="grid grid-cols-1 gap-3 md:grid-cols-2">
            <li
              v-for="(service, index) in serviceItems"
              :key="`about-service-${index}`"
              class="flex items-start gap-3 rounded-md border border-border bg-secondary/60 px-4 py-3.5"
            >
              <Check class="mt-0.5 size-[18px] shrink-0 text-leaf" :stroke-width="2" aria-hidden="true" />
              <span class="min-w-0 text-sm leading-relaxed text-foreground [overflow-wrap:anywhere] md:text-base">
                {{ service }}
              </span>
            </li>
          </ul>
        </section>

        <!-- Contact Channels -->
        <section v-if="hasContact" class="pt-6 first:pt-0">
          <h2
            v-if="contactTitle"
            class="mb-3 text-xl font-bold leading-[1.3] tracking-[-0.01em] text-foreground"
          >
            {{ contactTitle }}
          </h2>
          <p
            v-if="contactText"
            class="whitespace-pre-line text-base leading-[1.625] text-ink-secondary text-pretty [overflow-wrap:anywhere]"
            :class="{ 'mb-5': hasContactLinks }"
          >
            {{ contactText }}
          </p>
          <div v-if="hasContactLinks" class="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <a
              v-if="contactConfig?.telegram"
              :href="contactConfig.telegram"
              target="_blank"
              rel="noopener noreferrer"
              class="flex min-h-11 items-center gap-3 rounded-md border border-border bg-secondary px-4 py-3 text-sm font-semibold text-foreground transition-[background-color,border-color,color] duration-[var(--ui-duration-fast)] hover:border-leaf hover:bg-primary-soft hover:text-leaf"
            >
              <svg class="size-5 shrink-0 text-current" fill="currentColor" viewBox="0 0 24 24" aria-hidden="true">
                <path
                  d="M12 0C5.373 0 0 5.373 0 12s5.373 12 12 12 12-5.373 12-12S18.627 0 12 0zm5.894 8.221l-1.97 9.28c-.145.658-.537.818-1.084.508l-3-2.21-1.446 1.394c-.14.18-.357.295-.6.295-.002 0-.003 0-.005 0l.213-3.054 5.56-5.022c.24-.213-.054-.334-.373-.121l-6.869 4.326-2.96-.924c-.64-.203-.658-.64.135-.954l11.566-4.458c.538-.196 1.006.128.832.941z"
                />
              </svg>
              <span class="min-w-0 [overflow-wrap:anywhere]">Telegram</span>
            </a>

            <a
              v-if="contactConfig?.whatsapp"
              :href="contactConfig.whatsapp"
              target="_blank"
              rel="noopener noreferrer"
              class="flex min-h-11 items-center gap-3 rounded-md border border-border bg-secondary px-4 py-3 text-sm font-semibold text-foreground transition-[background-color,border-color,color] duration-[var(--ui-duration-fast)] hover:border-leaf hover:bg-primary-soft hover:text-leaf"
            >
              <svg class="size-5 shrink-0 text-current" fill="currentColor" viewBox="0 0 24 24" aria-hidden="true">
                <path
                  d="M17.472 14.382c-.297-.149-1.758-.867-2.03-.967-.273-.099-.471-.148-.67.15-.197.297-.767.966-.94 1.164-.173.199-.347.223-.644.075-.297-.15-1.255-.463-2.39-1.475-.883-.788-1.48-1.761-1.653-2.059-.173-.297-.018-.458.13-.606.134-.133.298-.347.446-.52.149-.174.198-.298.298-.497.099-.198.05-.371-.025-.52-.075-.149-.669-1.612-.916-2.207-.242-.579-.487-.5-.669-.51-.173-.008-.371-.01-.57-.01-.198 0-.52.074-.792.372-.272.297-1.04 1.016-1.04 2.479 0 1.462 1.065 2.875 1.213 3.074.149.198 2.096 3.2 5.077 4.487.709.306 1.262.489 1.694.625.712.227 1.36.195 1.871.118.571-.085 1.758-.719 2.006-1.413.248-.694.248-1.289.173-1.413-.074-.124-.272-.198-.57-.347m-5.421 7.403h-.004a9.87 9.87 0 01-5.031-1.378l-.361-.214-3.741.982.998-3.648-.235-.374a9.86 9.86 0 01-1.51-5.26c.001-5.45 4.436-9.884 9.888-9.884 2.64 0 5.122 1.03 6.988 2.898a9.825 9.825 0 012.893 6.994c-.003 5.45-4.437 9.884-9.885 9.884m8.413-18.297A11.815 11.815 0 0012.05 0C5.495 0 .16 5.335.157 11.892c0 2.096.547 4.142 1.588 5.945L.057 24l6.305-1.654a11.882 11.882 0 005.683 1.448h.005c6.554 0 11.89-5.335 11.893-11.893a11.821 11.821 0 00-3.48-8.413Z"
                />
              </svg>
              <span class="min-w-0 [overflow-wrap:anywhere]">WhatsApp</span>
            </a>

            <a
              v-if="contactConfig?.email"
              :href="`mailto:${contactConfig.email}`"
              class="flex min-h-11 items-center gap-3 rounded-md border border-border bg-secondary px-4 py-3 text-sm font-semibold text-foreground transition-[background-color,border-color,color] duration-[var(--ui-duration-fast)] hover:border-leaf hover:bg-primary-soft hover:text-leaf"
            >
              <AtSign class="size-5 shrink-0 text-current" :stroke-width="1.75" aria-hidden="true" />
              <span class="min-w-0 [overflow-wrap:anywhere]">{{ t('footer.email') }}</span>
            </a>

            <a
              v-if="contactConfig?.support_url"
              :href="contactConfig.support_url"
              :target="contactConfig.support_url.startsWith('https://') ? '_blank' : undefined"
              rel="noopener noreferrer"
              class="flex min-h-11 items-center gap-3 rounded-md border border-border bg-secondary px-4 py-3 text-sm font-semibold text-foreground transition-[background-color,border-color,color] duration-[var(--ui-duration-fast)] hover:border-leaf hover:bg-primary-soft hover:text-leaf"
            >
              <Headphones class="size-5 shrink-0 text-current" :stroke-width="1.75" aria-hidden="true" />
              <span class="min-w-0 [overflow-wrap:anywhere]">{{ t('footer.supportUrl') }}</span>
            </a>
          </div>
        </section>
      </Card>

      <!-- Empty State when no about content is configured -->
      <EmptyState
        v-else
        variant="soft"
        size="md"
        class="mt-6"
        :title="t('common.noContent')"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { AtSign, Check, Headphones } from 'lucide-vue-next'
import { Card } from '@/components/ui/card'
import EmptyState from '../components/EmptyState.vue'
import { useAbout } from '../composables/useAbout'

const { t } = useI18n()

const {
  contactConfig, heroTitle, heroSubtitle, introductionText, servicesTitle, contactTitle, contactText,
  serviceItems, hasIntroduction, hasServices, hasContactLinks, hasContact,
} = useAbout()
</script>
