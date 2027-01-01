<template>
  <div class="home-page bg-background text-foreground">
    <!-- ==================== LIST MODE ==================== -->
    <template v-if="templateMode === 'list'">
      <!-- True Homepage Compact Brand / Banner Hero (<= 144px min-height) -->
      <section v-if="isTrueHome" class="pt-[76px] md:pt-24">
        <div class="theme-container">
          <div
            class="hero-surface relative overflow-hidden border border-border bg-hero"
            :class="hasHomeAnnouncement ? 'rounded-t-xl rounded-b-none border-b-0' : 'rounded-xl'"
            @touchstart.passive="onBannerTouchStart"
            @touchend.passive="onHeroTouchEnd"
            @focusin="onHeroFocusIn"
            @focusout="onHeroFocusOut"
          >
            <!-- Full 1:1 scenic illustration (matches static HTML prototype) when no banner image -->
            <div
              v-if="bannerLoading || !heroImage"
              class="hero-scenery-wrap pointer-events-none select-none"
              aria-hidden="true"
            >
              <svg
                class="hero-scenery"
                viewBox="0 0 760 260"
                xmlns="http://www.w3.org/2000/svg"
              >
                <defs>
                  <linearGradient id="yy-l-mist" x2="0" y2="1">
                    <stop offset="0%" style="stop-color: var(--hero-sky-top)" />
                    <stop offset="100%" style="stop-color: var(--hero-sky-bottom)" />
                  </linearGradient>
                  <linearGradient id="yy-l-fade">
                    <stop offset="0%" style="stop-color: var(--hero-fade)" />
                    <stop offset="100%" style="stop-color: var(--hero-fade); stop-opacity: 0" />
                  </linearGradient>
                  <pattern id="yy-l-dots" width="4" height="4" patternUnits="userSpaceOnUse">
                    <circle cx="1" cy="1" r="0.7" style="fill: var(--hero-dot)" opacity="0.19" />
                  </pattern>
                  <pattern id="yy-l-furrows" width="9" height="7" patternUnits="userSpaceOnUse" patternTransform="rotate(-23)">
                    <path d="M0 0H10" style="stroke: var(--hero-dot)" stroke-width="2" opacity="0.3" />
                  </pattern>
                  <g id="yy-l-cloud" style="fill: var(--hero-cloud)">
                    <path d="M0 22Q3 14 17 14Q23 1 37 7C48-8 70-3 73 12Q89 10 94 22Z" />
                    <path d="M-7 25h37m24 0h45" style="stroke: var(--hero-cloud)" stroke-width="2" stroke-linecap="round" />
                  </g>
                  <g id="yy-l-fir" style="fill: var(--hero-fir)">
                    <path d="M0 0L-7 24H-4L-11 41H-2V48H2V41H11L4 24H7Z" />
                  </g>
                  <g id="yy-l-tree">
                    <circle r="23" style="fill: var(--hero-tree)" />
                    <circle cx="-14" cy="-6" r="13" style="fill: var(--hero-tree)" />
                    <circle cx="-13" cy="1" r="5" style="fill: var(--hero-fruit)" />
                    <circle cx="5" cy="-13" r="4" style="fill: var(--hero-fruit-hi)" />
                    <circle cx="10" cy="7" r="6" style="fill: var(--hero-fruit-deep)" />
                    <path d="M-12-5q-2-8-10-7 3 7 10 7M10 0q1-7 9-7-1 6-9 7" style="fill: var(--hero-twig)" />
                  </g>
                  <g id="yy-l-leaf">
                    <path d="M0 0Q16-44 63-27Q39 12 0 0" style="fill: var(--hero-leaf)" />
                    <path d="M0 0Q29-19 56-25" style="stroke: var(--hero-leaf-vein)" fill="none" stroke-width="1.5" />
                  </g>
                </defs>
                <path fill="url(#yy-l-mist)" d="M0 0H760V260H0Z" />
                <circle cx="630" cy="116" r="91" style="fill: var(--hero-sun)" />
                <circle cx="630" cy="116" r="91" fill="url(#yy-l-dots)" opacity="0.38" />
                <use href="#yy-l-cloud" transform="translate(346 43) scale(0.73)" />
                <use href="#yy-l-cloud" transform="translate(658 113) scale(1.21)" />
                <use href="#yy-l-cloud" transform="translate(462 144) scale(0.68)" />
                <use href="#yy-l-cloud" transform="translate(702 29) scale(0.49)" />
                <path d="M199 216Q270 202 313 175T412 182Q440 192 490 170T558 165Q595 172 633 149T705 152L760 128V260H199Z" style="fill: var(--hero-hill-1)" />
                <path d="M186 242Q271 187 343 207T473 194T588 197T697 169Q727 143 760 149V260H186Z" style="fill: var(--hero-hill-2)" />
                <path d="M275 260Q358 194 451 214T613 201T760 209V260" style="fill: var(--hero-sand)" />
                <path d="M338 245Q418 204 514 229T681 215L760 220V260H338Z" style="fill: var(--hero-water)" />
                <path d="M484 240h53m-16 7h39m-16-14h46m-203-6h41" style="stroke: var(--hero-shimmer)" stroke-width="2" />
                <path d="M110 260Q271 198 346 220T534 260" style="fill: var(--hero-hill-3)" />
                <path d="M174 260Q346 176 514 260Z" fill="url(#yy-l-furrows)" />
                <path d="M510 260Q628 150 760 184V260Z" style="fill: var(--hero-hill-4)" />
                <path d="M510 260Q628 150 760 184V260Z" fill="url(#yy-l-furrows)" />
                <g transform="translate(591 182)" style="stroke: var(--hero-tower-stroke)" stroke-width="1.7" stroke-linejoin="round">
                  <path d="M-28 32L-15 12H20L32 33Z" style="fill: var(--hero-tower-base)" stroke="none" />
                  <path d="M-4 28L0-18H10L15 28Z" style="fill: var(--hero-tower-body)" />
                  <path d="M-1 3L12-1V7L-2 11Z" style="fill: var(--hero-tower-accent)" stroke="none" />
                  <path d="M-3-18V-29H13V-18Z" style="fill: var(--hero-tower-lantern)" />
                  <path d="M-6-18H16M5-30V-39M5-35L-6-29H16Z" style="fill: var(--hero-tower-roof)" />
                  <path d="M2-27V-20M8-27V-20M5 20V28" />
                  <path d="M-28 30V15H-9V30" style="fill: var(--hero-tower-wall)" />
                  <path d="M-33 16L-21 6H-10L-6 16Z" style="fill: var(--hero-tower-shed-roof)" />
                  <path d="M-20 21V29" />
                </g>
                <use href="#yy-l-fir" transform="translate(630 161) scale(0.8)" />
                <use href="#yy-l-fir" transform="translate(646 146) scale(1.17)" />
                <use href="#yy-l-fir" transform="translate(659 163) scale(0.77)" />
                <g fill="none" style="stroke: var(--hero-trail)" stroke-width="1.7" stroke-linecap="round">
                  <path d="M394 100q8-2 12 4 2-8 10-9m4-5q6-2 8 2 2-6 8-6" />
                </g>
                <path d="M229 201C279 205 378 177 365 139C357 114 313 145 352 165S440 145 494 115" style="stroke: var(--hero-trail)" stroke-width="2" stroke-linecap="round" stroke-dasharray="5 6" fill="none" />
                <path d="M0 0H340V260H0Z" fill="url(#yy-l-fade)" />
                <g class="hero-flight">
                  <g transform="translate(570 95) rotate(-14)" style="stroke: var(--hero-plane-stroke)" stroke-width="2.4" stroke-linejoin="round" stroke-linecap="round">
                    <path d="M-11-17L-57-74Q-61-81-48-81H-22Q-16-81-11-76L46-23Z" style="fill: var(--hero-plane-wing)" />
                    <path d="M-55-74L-40-74M-46-63H-30L0-26" fill="none" stroke-width="1.5" />
                    <path d="M-9-23L-27-47H17L46-23Z" fill="url(#yy-l-dots)" stroke="none" />
                    <path d="M-88-7L-105-42Q-107-47-102-47H-90Q-85-47-82-43L-57-13Z" style="fill: var(--hero-plane-tail)" />
                    <path d="M-101-34H-75L-70-28H-98Z" style="fill: var(--hero-plane-green)" stroke="none" />
                    <path d="M-102-9Q-93-12-70-13L1-20Q15-39 37-39H48Q59-39 70-16L82-14V14Q69 27 32 27C-4 27-60 5-101 2Q-115-1-102-9Z" style="fill: var(--hero-plane-body)" />
                    <path d="M-96-1Q-6 4 23 5L78 6V15Q63 25 35 25Q19 26-26 14L-94 1Z" style="fill: var(--hero-plane-shade)" stroke="none" />
                    <path d="M-95-4L78-3V3H-71Z" style="fill: var(--hero-plane-stripe)" stroke="none" />
                    <path d="M18-21Q27-34 36-34H44V-19H16ZM50-34Q58-32 64-18L50-19Z" style="fill: var(--hero-plane-glass)" />
                    <path d="M32-30L25-23M54-29L59-22" style="stroke: var(--hero-plane-glint)" stroke-width="2" />
                    <path d="M-98-6L-125 6Q-128 9-121 10L-102 11L-73-5Z" style="fill: var(--hero-plane-fin)" />
                    <path d="M-4 3L-89 47Q-96 53-84 56L-58 61Q-50 63-43 60L42 14Q52 7 39 5Z" style="fill: var(--hero-plane-wing-front)" />
                    <path d="M-81 54L-6 16H10M-66 36L-37 43L-33 54M-5 37L-14 31" fill="none" stroke-width="1.5" />
                    <path d="M-58 33L-30 40L-20 34L-48 27Z" style="fill: var(--hero-plane-green)" stroke="none" />
                    <path d="M49 26L58 38M41 27L52 39M-74 6L-77 13" fill="none" stroke-width="3.5" />
                    <circle cx="56" cy="41" r="8" style="fill: var(--hero-plane-wheel)" />
                    <circle cx="56" cy="41" r="3" style="fill: var(--hero-plane-hub)" stroke="none" />
                    <circle cx="-77" cy="14" r="4" style="fill: var(--hero-plane-wheel)" />
                    <path d="M72-16H88Q96-16 96 3T86 21H69Z" style="fill: var(--hero-plane-nose)" />
                    <path d="M79-15L76 20M85-11V-6M84 10V15" fill="none" style="stroke: var(--hero-plane-nose-hi)" stroke-width="2" />
                    <g transform="translate(99 2) rotate(-9)">
                      <ellipse cy="-23" rx="4.1" ry="22" style="fill: var(--hero-plane-prop)" />
                      <ellipse cy="23" rx="4.1" ry="22" style="fill: var(--hero-plane-prop)" />
                      <path d="M11-37Q17-27 15-16M-11 37Q-16 30-15 20" stroke-width="1.7" fill="none" />
                      <path d="M-5-7H3Q19 0 3 7H-5Z" style="fill: var(--hero-plane-body)" />
                    </g>
                    <g transform="translate(-37 -5)">
                      <circle r="12" style="fill: var(--hero-plane-green)" stroke-width="1.6" />
                      <circle r="8.5" style="fill: var(--hero-plane-hub)" stroke="none" />
                      <path d="M0-7V7M-6-3L6 3M6-3L-6 3" style="stroke: var(--hero-plane-shade)" stroke-width="2" />
                    </g>
                  </g>
                </g>
                <path d="M255 260Q320 221 404 247L470 260M543 260Q665 190 760 207V260" style="fill: var(--hero-hill-5)" />
                <use href="#yy-l-tree" transform="translate(343 251) scale(0.8)" />
                <use href="#yy-l-tree" transform="translate(380 254)" />
                <use href="#yy-l-tree" transform="translate(413 264) scale(0.8)" />
                <use href="#yy-l-tree" transform="translate(618 248)" />
                <use href="#yy-l-tree" transform="translate(662 230) scale(1.2)" />
                <use href="#yy-l-tree" transform="translate(694 242) scale(1.5)" />
                <use href="#yy-l-tree" transform="translate(737 200) scale(1.4)" />
                <use href="#yy-l-leaf" transform="translate(754 216) rotate(-85)" />
                <use href="#yy-l-leaf" transform="translate(746 212) rotate(216)" />
                <use href="#yy-l-leaf" transform="translate(723 251) rotate(195) scale(1.4)" />
                <circle cx="750" cy="237" r="32" style="fill: var(--hero-fruit)" />
                <circle cx="750" cy="237" r="32" fill="url(#yy-l-dots)" />
                <path d="M728 226q4-9 13-11" fill="none" style="stroke: var(--hero-fruit-hi)" stroke-width="4" stroke-linecap="round" />
              </svg>
              <span class="hero-text-scrim sm:hidden" />
            </div>

            <!-- Loading Skeleton -->
            <div
              v-if="bannerLoading"
              class="relative z-10 flex min-h-[144px] flex-col justify-center gap-3 p-5 md:p-6"
              aria-hidden="true"
            >
              <div class="h-7 w-2/3 max-w-md theme-skeleton" />
              <div class="h-4 w-1/2 max-w-sm theme-skeleton" />
            </div>

            <!-- Loaded Banner or Brand Hero -->
            <div
              v-else
              class="relative z-10 grid min-h-[144px] grid-cols-1 items-center gap-4 p-5 md:p-6"
              :class="heroImage ? 'lg:grid-cols-[minmax(0,13fr)_minmax(0,7fr)] lg:gap-6' : ''"
            >
              <div class="min-w-0 max-w-2xl space-y-2">
                <div
                  v-if="showHeroBrandLine"
                  class="flex items-center gap-2 text-sm font-semibold text-ink-secondary"
                >
                  <img
                    v-if="brandLogo"
                    :src="brandLogo"
                    alt=""
                    class="h-6 max-w-[120px] shrink-0 object-contain"
                  />
                  <span class="truncate">{{ brandSiteName }}</span>
                </div>

                <h1
                  :key="resolvedHeroTitle"
                  :aria-label="resolvedHeroTitle"
                  class="min-w-0 text-2xl font-bold leading-[1.25] tracking-[-0.015em] text-foreground text-balance [overflow-wrap:anywhere] md:text-[2rem]"
                >
                  <template v-for="token in heroTitleTokens" :key="token.key">
                    <template v-if="token.isSpace">{{ token.text }}</template>
                    <span
                      v-else
                      aria-hidden="true"
                      class="hero-title-char"
                      :style="{ '--i': token.index }"
                    >{{ token.text }}</span>
                  </template>
                </h1>

                <p
                  v-if="resolvedHeroSubtitle"
                  class="hero-headline-sub text-sm leading-relaxed text-ink-secondary text-pretty md:text-base"
                >
                  {{ resolvedHeroSubtitle }}
                </p>

                <div v-if="bannerCount > 0 && hasHeroLink" class="pt-1.5">
                  <Button type="button" size="sm" class="home-hero-cta" @click="goToHeroLink">
                    <span>{{ heroPrimaryButtonText }}</span>
                    <ArrowRight class="size-4" :stroke-width="2" aria-hidden="true" />
                  </Button>
                </div>
              </div>

              <!-- Optional real banner image -->
              <div
                v-if="heroImage"
                class="overflow-hidden rounded-lg bg-card theme-img-edge"
              >
                <Transition name="banner-fade" mode="out-in">
                  <img
                    :key="heroImage"
                    :src="heroImage"
                    :alt="resolvedHeroTitle"
                    loading="eager"
                    decoding="async"
                    class="aspect-[16/9] w-full object-cover"
                  />
                </Transition>
              </div>

              <!-- Multi-banner controls (list mode) -->
              <div
                v-if="bannerCount > 1"
                class="flex flex-wrap items-center justify-between gap-2 pt-1 lg:col-span-full"
              >
                <div class="flex items-center gap-2">
                  <button
                    v-for="(_, bIdx) in banners"
                    :key="`list-dot-${bIdx}`"
                    type="button"
                    data-yy-action="soft"
                    class="inline-flex min-h-11 min-w-11 cursor-pointer items-center justify-center rounded-md"
                    :aria-label="t('common.switchBanner', { n: bIdx + 1 })"
                    :aria-current="bIdx === currentBannerIndex ? 'true' : undefined"
                    @click="onSelectHeroBanner(bIdx)"
                  >
                    <span
                      class="block h-1.5 w-6 origin-center rounded-full transition-[transform,background-color] duration-[var(--ui-duration-panel)] ease-out"
                      :class="bIdx === currentBannerIndex ? 'scale-x-100 bg-primary' : 'scale-x-[0.333] bg-hairline-strong'"
                    />
                  </button>
                </div>
                <div class="flex items-center gap-1.5">
                  <Button
                    type="button"
                    variant="outline"
                    size="icon"
                    data-yy-action="soft"
                    class="bg-card"
                    :aria-label="bannerPaused ? t('classic.resumeBanner') : t('classic.pauseBanner')"
                    :aria-pressed="bannerPaused"
                    @click="toggleBannerPause"
                  >
                    <Play v-if="bannerPaused" class="size-4" :stroke-width="2" aria-hidden="true" />
                    <Pause v-else class="size-4" :stroke-width="2" aria-hidden="true" />
                  </Button>
                  <Button
                    type="button"
                    variant="outline"
                    size="icon"
                    data-yy-action="soft"
                    class="bg-card"
                    :aria-label="t('common.previousBanner')"
                    @click="onPrevHeroBanner"
                  >
                    <ChevronLeft class="size-4" :stroke-width="2" aria-hidden="true" />
                  </Button>
                  <Button
                    type="button"
                    variant="outline"
                    size="icon"
                    data-yy-action="soft"
                    class="bg-card"
                    :aria-label="t('common.nextBanner')"
                    @click="onNextHeroBanner"
                  >
                    <ChevronRight class="size-4" :stroke-width="2" aria-hidden="true" />
                  </Button>
                </div>
              </div>
            </div>
          </div>

          <!-- Attached Real-Data Announcement Bar -->
          <button
            v-if="hasHomeAnnouncement"
            type="button"
            data-yy-action="soft"
            class="flex min-h-11 w-full cursor-pointer items-center gap-2.5 rounded-b-xl border border-border bg-secondary px-4 py-3 text-start text-xs focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring md:px-5 md:text-[13px]"
            @click="openHomeAnnouncement"
          >
            <Megaphone class="size-4 shrink-0 text-leaf" :stroke-width="1.75" aria-hidden="true" />
            <span class="shrink-0 font-bold text-foreground">{{ homeAnnouncementTitle || t('classic.siteAnnouncement') }}</span>
            <span
              v-if="homeAnnouncementExcerpt"
              class="hidden min-w-0 flex-1 truncate border-l border-hairline-strong pl-3 text-ink-secondary sm:inline"
            >
              {{ homeAnnouncementExcerpt }}
            </span>
            <ChevronRight class="ml-auto size-4 shrink-0 text-muted-foreground" :stroke-width="1.75" aria-hidden="true" />
          </button>
        </div>
      </section>

      <!-- Category / Products header when list mode handles /products or /categories/:slug -->
      <section v-else class="pt-[76px] md:pt-24">
        <div class="theme-container">
          <h1 class="text-2xl font-bold leading-[1.3] tracking-[-0.015em] text-foreground text-balance md:text-[2rem]">
            {{ seoCategoryName || t('nav.products') }}
          </h1>
        </div>
      </section>

      <!-- Main List Catalog: Left Categories + Right Product List -->
      <section id="list-catalog" class="pt-5 pb-12 md:pt-6 md:pb-16">
        <div class="theme-container">
          <div class="flex flex-col gap-5 lg:flex-row xl:gap-6">
            <CategorySidebar
              :categories="listCategoryGroups"
              :selected-category="listSelectedCategory"
              :expanded-parent-ids="listExpandedParentIds"
              :show-drawer="listShowFilterDrawer"
              compact
              @select-category="listSelectCategory"
              @toggle-parent="listToggleParentCategory"
              @update:show-drawer="listShowFilterDrawer = $event"
            >
              <!-- Mobile: filter button + shrinkable search on the same row, 44px clear button -->
              <template #mobile-toolbar-right>
                <div class="relative flex items-center">
                  <Search
                    class="pointer-events-none absolute left-3 size-4 text-muted-foreground"
                    :stroke-width="1.75"
                    aria-hidden="true"
                  />
                  <input
                    v-model="listSearchQuery"
                    type="text"
                    class="h-11 w-full min-w-0 rounded-md border border-input bg-card pl-9 pr-11 text-base text-foreground placeholder:text-muted-foreground transition-colors duration-[var(--ui-duration-fast)] hover:border-leaf focus-visible:border-leaf focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-ring sm:text-sm"
                    :placeholder="t('products.searchBoxPlaceholder')"
                    :aria-label="t('products.searchLabel')"
                    @keydown.enter="listOnSearch"
                  />
                  <button
                    v-if="listSearchQuery"
                    type="button"
                    data-yy-action="soft"
                    class="absolute right-0 top-0 flex h-11 w-11 cursor-pointer items-center justify-center rounded-md text-muted-foreground"
                    :aria-label="t('classic.clearSearch')"
                    @click="listClearSearch"
                  >
                    <X class="size-4" :stroke-width="2" aria-hidden="true" />
                  </button>
                </div>
              </template>
            </CategorySidebar>

            <!-- Right: Product List -->
            <section class="min-w-0 flex-1" :aria-busy="listLoading">
              <!-- Desktop Search Bar -->
              <div class="relative mb-5 hidden lg:flex lg:items-center">
                <Search
                  class="pointer-events-none absolute left-3.5 size-4 text-muted-foreground"
                  :stroke-width="1.75"
                  aria-hidden="true"
                />
                <input
                  v-model="listSearchQuery"
                  type="text"
                  class="h-11 w-full rounded-md border border-input bg-card pl-10 pr-11 text-sm text-foreground placeholder:text-muted-foreground transition-colors duration-[var(--ui-duration-fast)] hover:border-leaf focus-visible:border-leaf focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-ring"
                  :placeholder="t('products.searchBoxPlaceholder')"
                  :aria-label="t('products.searchLabel')"
                  @keydown.enter="listOnSearch"
                />
                <button
                  v-if="listSearchQuery"
                  type="button"
                  data-yy-action="soft"
                  class="absolute right-0 top-0 flex h-11 w-11 cursor-pointer items-center justify-center rounded-md text-muted-foreground"
                  :aria-label="t('classic.clearSearch')"
                  @click="listClearSearch"
                >
                  <X class="size-4" :stroke-width="2" aria-hidden="true" />
                </button>
              </div>

              <!-- Loading Skeleton -->
              <div v-if="listLoading" class="space-y-6" aria-hidden="true">
                <div v-for="i in 3" :key="i">
                  <div class="mb-3 flex items-center gap-2">
                    <div class="h-5 w-5 rounded-sm theme-skeleton" />
                    <div class="h-4 w-28 rounded-sm theme-skeleton" />
                  </div>
                  <div class="space-y-2.5">
                    <div
                      v-for="j in 3"
                      :key="j"
                      class="flex items-center gap-3 rounded-lg border border-border bg-card p-3 sm:gap-4 sm:p-3.5"
                    >
                      <div class="size-14 shrink-0 rounded-sm theme-skeleton sm:size-[72px]" />
                      <div class="min-w-0 flex-1 space-y-2">
                        <div class="h-4 w-2/5 rounded-sm theme-skeleton" />
                        <div class="h-3.5 w-1/4 rounded-sm theme-skeleton" />
                      </div>
                      <div class="h-6 w-20 shrink-0 rounded-sm theme-skeleton" />
                    </div>
                  </div>
                </div>
              </div>

              <!-- Grouped Product List -->
              <div v-else-if="listProductGroups.length > 0" class="space-y-6">
                <div v-for="group in listProductGroups" :key="group.categoryId ?? 'uncategorized'">
                  <div class="mb-3 flex items-center gap-2 px-0.5">
                    <span class="h-4 w-1 shrink-0 rounded-full bg-leaf" aria-hidden="true" />
                    <img
                      v-if="group.categoryIcon"
                      :src="getImageUrl(group.categoryIcon)"
                      alt=""
                      loading="lazy"
                      class="size-5 shrink-0 rounded-sm object-cover"
                    />
                    <h2 class="truncate text-sm font-semibold text-foreground sm:text-base">
                      {{ group.categoryName }}
                    </h2>
                    <span class="shrink-0 font-mono text-xs tabular-nums text-muted-foreground">
                      ({{ group.products.length }})
                    </span>
                  </div>

                  <div class="space-y-2.5">
                    <ProductListItem
                      v-for="(product, idx) in group.products"
                      :key="product.id"
                      :product="product"
                      :index="idx"
                      @click="goToProduct"
                      @quick-buy="openQuickBuy"
                    />
                  </div>
                </div>

                <PaginationNav
                  :current-page="listCurrentPage"
                  :total-pages="listTotalPages"
                  :loading="listLoading"
                  compact
                  @change-page="listChangePage"
                />
              </div>

              <!-- Empty State -->
              <EmptyState
                v-else
                variant="soft"
                :icon="(listSearchQuery || listSelectedCategory) ? 'search' : 'package'"
                :title="(listSearchQuery || listSelectedCategory) ? t('products.emptyFiltered') : t('products.empty')"
              >
                <template v-if="listSearchQuery || listSelectedCategory" #action>
                  <Button
                    type="button"
                    variant="outline"
                    @click="listClearSearch(); listSelectCategory(null)"
                  >
                    {{ t('products.clearFilters') }}
                  </Button>
                </template>
              </EmptyState>
            </section>
          </div>
        </div>
      </section>
    </template>

    <!-- ==================== CARD MODE (default) ==================== -->
    <template v-else>
      <!-- Always-present 1:1 HTML Scenic Hero Banner -->
      <section class="pt-[76px] md:pt-24">
        <div class="theme-container">
          <div
            class="hero-surface relative overflow-hidden border border-border bg-hero"
            :class="hasHomeAnnouncement ? 'hero-has-notice rounded-t-[15px] rounded-b-none border-b-0' : 'rounded-[15px]'"
            @touchstart.passive="onBannerTouchStart"
            @touchend.passive="onHeroTouchEnd"
            @focusin="onHeroFocusIn"
            @focusout="onHeroFocusOut"
          >
            <!-- Full 1:1 scenic illustration (yellow propeller plane, loop trail, lighthouse, hills, pomelo orchard) -->
            <div
              v-if="bannerLoading || !heroImage"
              class="hero-scenery-wrap pointer-events-none select-none"
              aria-hidden="true"
            >
              <svg
                class="hero-scenery"
                viewBox="0 0 760 260"
                xmlns="http://www.w3.org/2000/svg"
              >
                <defs>
                  <linearGradient id="yy-c-mist" x2="0" y2="1">
                    <stop offset="0%" style="stop-color: var(--hero-sky-top)" />
                    <stop offset="100%" style="stop-color: var(--hero-sky-bottom)" />
                  </linearGradient>
                  <linearGradient id="yy-c-fade">
                    <stop offset="0%" style="stop-color: var(--hero-fade)" />
                    <stop offset="100%" style="stop-color: var(--hero-fade); stop-opacity: 0" />
                  </linearGradient>
                  <pattern id="yy-c-dots" width="4" height="4" patternUnits="userSpaceOnUse">
                    <circle cx="1" cy="1" r="0.7" style="fill: var(--hero-dot)" opacity="0.19" />
                  </pattern>
                  <pattern id="yy-c-furrows" width="9" height="7" patternUnits="userSpaceOnUse" patternTransform="rotate(-23)">
                    <path d="M0 0H10" style="stroke: var(--hero-dot)" stroke-width="2" opacity="0.3" />
                  </pattern>
                  <g id="yy-c-cloud" style="fill: var(--hero-cloud)">
                    <path d="M0 22Q3 14 17 14Q23 1 37 7C48-8 70-3 73 12Q89 10 94 22Z" />
                    <path d="M-7 25h37m24 0h45" style="stroke: var(--hero-cloud)" stroke-width="2" stroke-linecap="round" />
                  </g>
                  <g id="yy-c-fir" style="fill: var(--hero-fir)">
                    <path d="M0 0L-7 24H-4L-11 41H-2V48H2V41H11L4 24H7Z" />
                  </g>
                  <g id="yy-c-tree">
                    <circle r="23" style="fill: var(--hero-tree)" />
                    <circle cx="-14" cy="-6" r="13" style="fill: var(--hero-tree)" />
                    <circle cx="-13" cy="1" r="5" style="fill: var(--hero-fruit)" />
                    <circle cx="5" cy="-13" r="4" style="fill: var(--hero-fruit-hi)" />
                    <circle cx="10" cy="7" r="6" style="fill: var(--hero-fruit-deep)" />
                    <path d="M-12-5q-2-8-10-7 3 7 10 7M10 0q1-7 9-7-1 6-9 7" style="fill: var(--hero-twig)" />
                  </g>
                  <g id="yy-c-leaf">
                    <path d="M0 0Q16-44 63-27Q39 12 0 0" style="fill: var(--hero-leaf)" />
                    <path d="M0 0Q29-19 56-25" style="stroke: var(--hero-leaf-vein)" fill="none" stroke-width="1.5" />
                  </g>
                </defs>
                <path fill="url(#yy-c-mist)" d="M0 0H760V260H0Z" />
                <circle cx="630" cy="116" r="91" style="fill: var(--hero-sun)" />
                <circle cx="630" cy="116" r="91" fill="url(#yy-c-dots)" opacity="0.38" />
                <use href="#yy-c-cloud" transform="translate(346 43) scale(0.73)" />
                <use href="#yy-c-cloud" transform="translate(658 113) scale(1.21)" />
                <use href="#yy-c-cloud" transform="translate(462 144) scale(0.68)" />
                <use href="#yy-c-cloud" transform="translate(702 29) scale(0.49)" />
                <path d="M199 216Q270 202 313 175T412 182Q440 192 490 170T558 165Q595 172 633 149T705 152L760 128V260H199Z" style="fill: var(--hero-hill-1)" />
                <path d="M186 242Q271 187 343 207T473 194T588 197T697 169Q727 143 760 149V260H186Z" style="fill: var(--hero-hill-2)" />
                <path d="M275 260Q358 194 451 214T613 201T760 209V260" style="fill: var(--hero-sand)" />
                <path d="M338 245Q418 204 514 229T681 215L760 220V260H338Z" style="fill: var(--hero-water)" />
                <path d="M484 240h53m-16 7h39m-16-14h46m-203-6h41" style="stroke: var(--hero-shimmer)" stroke-width="2" />
                <path d="M110 260Q271 198 346 220T534 260" style="fill: var(--hero-hill-3)" />
                <path d="M174 260Q346 176 514 260Z" fill="url(#yy-c-furrows)" />
                <path d="M510 260Q628 150 760 184V260Z" style="fill: var(--hero-hill-4)" />
                <path d="M510 260Q628 150 760 184V260Z" fill="url(#yy-c-furrows)" />
                <g transform="translate(591 182)" style="stroke: var(--hero-tower-stroke)" stroke-width="1.7" stroke-linejoin="round">
                  <path d="M-28 32L-15 12H20L32 33Z" style="fill: var(--hero-tower-base)" stroke="none" />
                  <path d="M-4 28L0-18H10L15 28Z" style="fill: var(--hero-tower-body)" />
                  <path d="M-1 3L12-1V7L-2 11Z" style="fill: var(--hero-tower-accent)" stroke="none" />
                  <path d="M-3-18V-29H13V-18Z" style="fill: var(--hero-tower-lantern)" />
                  <path d="M-6-18H16M5-30V-39M5-35L-6-29H16Z" style="fill: var(--hero-tower-roof)" />
                  <path d="M2-27V-20M8-27V-20M5 20V28" />
                  <path d="M-28 30V15H-9V30" style="fill: var(--hero-tower-wall)" />
                  <path d="M-33 16L-21 6H-10L-6 16Z" style="fill: var(--hero-tower-shed-roof)" />
                  <path d="M-20 21V29" />
                </g>
                <use href="#yy-c-fir" transform="translate(630 161) scale(0.8)" />
                <use href="#yy-c-fir" transform="translate(646 146) scale(1.17)" />
                <use href="#yy-c-fir" transform="translate(659 163) scale(0.77)" />
                <g fill="none" style="stroke: var(--hero-trail)" stroke-width="1.7" stroke-linecap="round">
                  <path d="M394 100q8-2 12 4 2-8 10-9m4-5q6-2 8 2 2-6 8-6" />
                </g>
                <path d="M229 201C279 205 378 177 365 139C357 114 313 145 352 165S440 145 494 115" style="stroke: var(--hero-trail)" stroke-width="2" stroke-linecap="round" stroke-dasharray="5 6" fill="none" />
                <path d="M0 0H340V260H0Z" fill="url(#yy-c-fade)" />
                <g class="hero-flight">
                  <g transform="translate(570 95) rotate(-14)" style="stroke: var(--hero-plane-stroke)" stroke-width="2.4" stroke-linejoin="round" stroke-linecap="round">
                    <path d="M-11-17L-57-74Q-61-81-48-81H-22Q-16-81-11-76L46-23Z" style="fill: var(--hero-plane-wing)" />
                    <path d="M-55-74L-40-74M-46-63H-30L0-26" fill="none" stroke-width="1.5" />
                    <path d="M-9-23L-27-47H17L46-23Z" fill="url(#yy-c-dots)" stroke="none" />
                    <path d="M-88-7L-105-42Q-107-47-102-47H-90Q-85-47-82-43L-57-13Z" style="fill: var(--hero-plane-tail)" />
                    <path d="M-101-34H-75L-70-28H-98Z" style="fill: var(--hero-plane-green)" stroke="none" />
                    <path d="M-102-9Q-93-12-70-13L1-20Q15-39 37-39H48Q59-39 70-16L82-14V14Q69 27 32 27C-4 27-60 5-101 2Q-115-1-102-9Z" style="fill: var(--hero-plane-body)" />
                    <path d="M-96-1Q-6 4 23 5L78 6V15Q63 25 35 25Q19 26-26 14L-94 1Z" style="fill: var(--hero-plane-shade)" stroke="none" />
                    <path d="M-95-4L78-3V3H-71Z" style="fill: var(--hero-plane-stripe)" stroke="none" />
                    <path d="M18-21Q27-34 36-34H44V-19H16ZM50-34Q58-32 64-18L50-19Z" style="fill: var(--hero-plane-glass)" />
                    <path d="M32-30L25-23M54-29L59-22" style="stroke: var(--hero-plane-glint)" stroke-width="2" />
                    <path d="M-98-6L-125 6Q-128 9-121 10L-102 11L-73-5Z" style="fill: var(--hero-plane-fin)" />
                    <path d="M-4 3L-89 47Q-96 53-84 56L-58 61Q-50 63-43 60L42 14Q52 7 39 5Z" style="fill: var(--hero-plane-wing-front)" />
                    <path d="M-81 54L-6 16H10M-66 36L-37 43L-33 54M-5 37L-14 31" fill="none" stroke-width="1.5" />
                    <path d="M-58 33L-30 40L-20 34L-48 27Z" style="fill: var(--hero-plane-green)" stroke="none" />
                    <path d="M49 26L58 38M41 27L52 39M-74 6L-77 13" fill="none" stroke-width="3.5" />
                    <circle cx="56" cy="41" r="8" style="fill: var(--hero-plane-wheel)" />
                    <circle cx="56" cy="41" r="3" style="fill: var(--hero-plane-hub)" stroke="none" />
                    <circle cx="-77" cy="14" r="4" style="fill: var(--hero-plane-wheel)" />
                    <path d="M72-16H88Q96-16 96 3T86 21H69Z" style="fill: var(--hero-plane-nose)" />
                    <path d="M79-15L76 20M85-11V-6M84 10V15" fill="none" style="stroke: var(--hero-plane-nose-hi)" stroke-width="2" />
                    <g transform="translate(99 2) rotate(-9)">
                      <ellipse cy="-23" rx="4.1" ry="22" style="fill: var(--hero-plane-prop)" />
                      <ellipse cy="23" rx="4.1" ry="22" style="fill: var(--hero-plane-prop)" />
                      <path d="M11-37Q17-27 15-16M-11 37Q-16 30-15 20" stroke-width="1.7" fill="none" />
                      <path d="M-5-7H3Q19 0 3 7H-5Z" style="fill: var(--hero-plane-body)" />
                    </g>
                    <g transform="translate(-37 -5)">
                      <circle r="12" style="fill: var(--hero-plane-green)" stroke-width="1.6" />
                      <circle r="8.5" style="fill: var(--hero-plane-hub)" stroke="none" />
                      <path d="M0-7V7M-6-3L6 3M6-3L-6 3" style="stroke: var(--hero-plane-shade)" stroke-width="2" />
                    </g>
                  </g>
                </g>
                <path d="M255 260Q320 221 404 247L470 260M543 260Q665 190 760 207V260" style="fill: var(--hero-hill-5)" />
                <use href="#yy-c-tree" transform="translate(343 251) scale(0.8)" />
                <use href="#yy-c-tree" transform="translate(380 254)" />
                <use href="#yy-c-tree" transform="translate(413 264) scale(0.8)" />
                <use href="#yy-c-tree" transform="translate(618 248)" />
                <use href="#yy-c-tree" transform="translate(662 230) scale(1.2)" />
                <use href="#yy-c-tree" transform="translate(694 242) scale(1.5)" />
                <use href="#yy-c-tree" transform="translate(737 200) scale(1.4)" />
                <use href="#yy-c-leaf" transform="translate(754 216) rotate(-85)" />
                <use href="#yy-c-leaf" transform="translate(746 212) rotate(216)" />
                <use href="#yy-c-leaf" transform="translate(723 251) rotate(195) scale(1.4)" />
                <circle cx="750" cy="237" r="32" style="fill: var(--hero-fruit)" />
                <circle cx="750" cy="237" r="32" fill="url(#yy-c-dots)" />
                <path d="M728 226q4-9 13-11" fill="none" style="stroke: var(--hero-fruit-hi)" stroke-width="4" stroke-linecap="round" />
              </svg>
              <span class="hero-text-scrim sm:hidden" />
            </div>

            <!-- Same-height Loading Skeleton -->
            <div
              v-if="bannerLoading"
              class="relative z-10 flex min-h-[280px] flex-col justify-start gap-3.5 px-5 pt-7 pb-10 sm:min-h-[260px] sm:justify-center md:min-h-[300px] md:px-11 md:py-10 lg:min-h-[328px]"
              aria-hidden="true"
            >
              <div class="h-3 w-48 theme-skeleton" />
              <div class="h-10 w-64 max-w-full theme-skeleton md:h-14" />
              <div class="h-4 w-72 max-w-full theme-skeleton" />
              <div class="pt-2">
                <div class="h-11 w-32 rounded-full theme-skeleton" />
              </div>
            </div>

            <!-- Loaded Hero Content -->
            <div
              v-else
              class="relative z-10 grid min-h-[280px] grid-cols-1 items-start gap-5 px-5 pt-7 pb-10 sm:min-h-[260px] sm:items-center md:min-h-[300px] md:px-11 md:py-10 lg:min-h-[328px]"
              :class="heroImage ? 'lg:grid-cols-[minmax(0,13fr)_minmax(0,7fr)] lg:gap-8' : ''"
            >
              <div class="min-w-0 max-w-[34rem]">
                <div class="hero-byline">
                  <i aria-hidden="true" />
                  <span>{{ heroEyebrowText }}</span>
                </div>

                <h1
                  :key="resolvedHeroTitle"
                  :aria-label="resolvedHeroTitle"
                  class="mt-2.5 mb-1.5 min-w-0 text-[30px] font-extrabold leading-[1.22] tracking-[-0.045em] text-foreground [overflow-wrap:anywhere] sm:text-[38px] md:text-[46px] lg:text-[54px]"
                >
                  <template v-for="token in heroTitleTokens" :key="token.key">
                    <template v-if="token.isSpace">{{ token.text }}</template>
                    <span
                      v-else
                      aria-hidden="true"
                      class="hero-title-char"
                      :style="{ '--i': token.index }"
                    >{{ token.text }}</span>
                  </template>
                </h1>

                <p
                  v-if="resolvedHeroSubtitle"
                  class="hero-headline-sub max-w-xl text-sm font-medium leading-relaxed text-foreground/85 text-pretty md:text-[17px]"
                >
                  {{ resolvedHeroSubtitle }}
                </p>

                <div class="flex flex-wrap items-center gap-3 pt-5">
                  <Button
                    v-if="bannerCount > 0 && hasHeroLink"
                    type="button"
                    size="lg"
                    class="home-hero-cta rounded-full px-6 gap-2.5"
                    @click="goToHeroLink"
                  >
                    <span>{{ heroPrimaryButtonText }}</span>
                    <ArrowRight class="size-4" :stroke-width="2" aria-hidden="true" />
                  </Button>
                  <Button v-else as-child size="lg" class="home-hero-cta rounded-full px-6 gap-2.5">
                    <a href="#featured">
                      <span>{{ t('classic.browseCatalog') }}</span>
                      <ArrowDown class="size-4" :stroke-width="2" aria-hidden="true" />
                    </a>
                  </Button>
                </div>
              </div>

              <!-- Optional real banner image -->
              <div
                v-if="heroImage"
                class="overflow-hidden rounded-lg bg-card theme-img-edge"
              >
                <Transition name="banner-fade" mode="out-in">
                  <img
                    :key="heroImage"
                    :src="heroImage"
                    :alt="resolvedHeroTitle"
                    loading="eager"
                    decoding="async"
                    class="aspect-[16/10] w-full object-cover"
                  />
                </Transition>
              </div>

              <!-- Multi-banner Controls (dots + pause/resume + prev/next, all >= 44px targets) -->
              <div
                v-if="bannerCount > 1"
                class="flex flex-wrap items-center justify-between gap-2 pt-1 lg:col-span-full"
              >
                <div class="flex items-center gap-2">
                  <button
                    v-for="(_, index) in banners"
                    :key="`hero-dot-${index}`"
                    type="button"
                    data-yy-action="soft"
                    class="inline-flex min-h-11 min-w-11 cursor-pointer items-center justify-center rounded-md"
                    :aria-label="t('common.switchBanner', { n: index + 1 })"
                    :aria-current="index === currentBannerIndex ? 'true' : undefined"
                    @click="onSelectHeroBanner(index)"
                  >
                    <span
                      class="block h-1.5 w-6 origin-center rounded-full transition-[transform,background-color] duration-[var(--ui-duration-panel)] ease-out"
                      :class="index === currentBannerIndex ? 'scale-x-100 bg-primary' : 'scale-x-[0.333] bg-hairline-strong'"
                    />
                  </button>
                </div>

                <div class="flex items-center gap-2">
                  <Button
                    type="button"
                    variant="outline"
                    size="icon"
                    data-yy-action="soft"
                    class="bg-card"
                    :aria-label="bannerPaused ? t('classic.resumeBanner') : t('classic.pauseBanner')"
                    :aria-pressed="bannerPaused"
                    @click="toggleBannerPause"
                  >
                    <Play v-if="bannerPaused" class="size-4" :stroke-width="2" aria-hidden="true" />
                    <Pause v-else class="size-4" :stroke-width="2" aria-hidden="true" />
                  </Button>
                  <Button
                    type="button"
                    variant="outline"
                    size="icon"
                    data-yy-action="soft"
                    class="bg-card"
                    :aria-label="t('common.previousBanner')"
                    @click="onPrevHeroBanner"
                  >
                    <ChevronLeft class="size-4" :stroke-width="2" aria-hidden="true" />
                  </Button>
                  <Button
                    type="button"
                    variant="outline"
                    size="icon"
                    data-yy-action="soft"
                    class="bg-card"
                    :aria-label="t('common.nextBanner')"
                    @click="onNextHeroBanner"
                  >
                    <ChevronRight class="size-4" :stroke-width="2" aria-hidden="true" />
                  </Button>
                </div>
              </div>
            </div>
          </div>

          <!-- Attached Real-Data Announcement Bar (visible even if popup was dismissed) -->
          <button
            v-if="hasHomeAnnouncement"
            type="button"
            data-yy-action="soft"
            class="flex min-h-11 w-full cursor-pointer items-center gap-2.5 rounded-b-xl border border-border bg-secondary px-4 py-3 text-start text-xs focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring md:px-5 md:text-[13px]"
            @click="openHomeAnnouncement"
          >
            <Megaphone class="size-4 shrink-0 text-leaf" :stroke-width="1.75" aria-hidden="true" />
            <span class="shrink-0 font-bold text-foreground">{{ homeAnnouncementTitle || t('classic.siteAnnouncement') }}</span>
            <span
              v-if="homeAnnouncementExcerpt"
              class="hidden min-w-0 flex-1 truncate border-l border-hairline-strong pl-3 text-ink-secondary sm:inline"
            >
              {{ homeAnnouncementExcerpt }}
            </span>
            <ChevronRight class="ml-auto size-4 shrink-0 text-muted-foreground" :stroke-width="1.75" aria-hidden="true" />
          </button>
        </div>
      </section>

      <!-- Inline Interactive Catalog Section (filters + sliding-ink category tabs + 3A cards) -->
      <section
        id="featured"
        class="pt-8 md:pt-11"
        :class="latestSectionVisible ? 'pb-8 md:pb-12' : 'pb-12 md:pb-16'"
      >
        <div class="theme-container">
          <!-- Header & Toolbar Row -->
          <div class="mb-3 flex flex-wrap items-center justify-between gap-3">
            <div class="flex min-w-0 items-center gap-2.5">
              <h2 class="theme-section-heading min-w-0 text-xl text-foreground md:text-2xl">
                {{ t('products.allCategories') }}
              </h2>
              <span
                class="inline-flex min-w-8 items-center justify-center rounded-sm bg-primary-soft px-2 py-1 font-mono text-xs font-semibold tabular-nums text-leaf"
                aria-live="polite"
              >
                {{ filteredHomeProducts.length }}
              </span>
            </div>

            <div class="flex w-full items-center sm:w-auto">
              <!-- Search Input (with '/' hotkey hint & 44px clear button) -->
              <div class="relative flex flex-1 items-center sm:w-64 sm:flex-initial">
                <Search
                  class="pointer-events-none absolute left-3 size-4 text-muted-foreground"
                  :stroke-width="1.75"
                  aria-hidden="true"
                />
                <input
                  ref="homeSearchInputRef"
                  v-model="homeSearchQuery"
                  type="search"
                  class="home-search-input h-11 w-full min-w-0 rounded-md border border-input bg-card pl-9 pr-11 text-base text-foreground placeholder:text-muted-foreground transition-colors duration-[var(--ui-duration-fast)] hover:border-leaf focus-visible:border-leaf focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-ring sm:text-sm"
                  :placeholder="t('products.searchPlaceholder')"
                  :aria-label="t('products.searchPlaceholder')"
                  autocomplete="off"
                />
                <kbd
                  v-if="!homeSearchQuery"
                  aria-hidden="true"
                  class="pointer-events-none absolute right-3 hidden h-5 w-5 items-center justify-center rounded-sm border border-border bg-secondary font-mono text-[11px] font-medium text-muted-foreground sm:inline-flex"
                >/</kbd>
                <button
                  v-else
                  type="button"
                  data-yy-action="soft"
                  class="absolute right-0 top-0 flex h-11 w-11 cursor-pointer items-center justify-center rounded-md text-muted-foreground focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-[-2px] focus-visible:outline-ring"
                  :aria-label="t('classic.clearSearch')"
                  @click="clearHomeSearch"
                >
                  <X class="size-4" :stroke-width="2" aria-hidden="true" />
                </button>
              </div>
            </div>
          </div>

          <!-- Category Underline Tab Bar with Sliding Green Ink Indicator -->
          <nav
            v-if="homeCategoryTabs.length > 0"
            ref="homeTabsRef"
            :aria-label="t('classic.categoryTabsLabel')"
            class="no-scrollbar relative mb-5 flex items-center gap-1.5 overflow-x-auto border-b border-border md:mb-6 md:gap-3"
          >
            <button
              :ref="(el) => setTabButtonRef('all', el)"
              type="button"
              data-yy-action="soft"
              :aria-pressed="selectedHomeCategoryId === null"
              class="home-cat-tab relative inline-flex h-11 min-h-11 shrink-0 cursor-pointer items-center whitespace-nowrap rounded-t-[9px] px-[10px] py-0 text-sm leading-[44px] focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-[-2px] focus-visible:outline-ring"
              :class="selectedHomeCategoryId === null
                ? 'font-bold text-leaf'
                : 'font-medium text-ink-secondary'"
              @click="selectedHomeCategoryId = null"
            >
              {{ t('products.allCategories') }}
            </button>
            <button
              v-for="tab in homeCategoryTabs"
              :key="tab.id"
              :ref="(el) => setTabButtonRef(tab.id, el)"
              type="button"
              data-yy-action="soft"
              :aria-pressed="selectedHomeCategoryId === tab.id"
              class="home-cat-tab relative inline-flex h-11 min-h-11 shrink-0 cursor-pointer items-center whitespace-nowrap rounded-t-[9px] px-[10px] py-0 text-sm leading-[44px] focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-[-2px] focus-visible:outline-ring"
              :class="selectedHomeCategoryId === tab.id
                ? 'font-bold text-leaf'
                : 'font-medium text-ink-secondary'"
              @click="selectedHomeCategoryId = tab.id"
            >
              {{ tab.label }}
            </button>
            <span
              v-if="tabInkMeasured"
              class="home-tab-ink"
              :style="tabInkStyle"
              aria-hidden="true"
            />
          </nav>

          <!-- Loading Skeletons (1:1 ticket card proportions) -->
          <div
            v-if="catalogLoading"
            class="grid grid-cols-1 gap-3.5 min-[360px]:grid-cols-2 md:gap-[17px] lg:grid-cols-3"
            aria-hidden="true"
          >
            <div
              v-for="i in 6"
              :key="`home-skel-${i}`"
              class="flex flex-col rounded-[13px] border border-border bg-card p-[15px] pb-0 md:p-5 md:pb-0"
            >
              <div class="flex items-center justify-between gap-2">
                <div class="size-[35px] shrink-0 rounded-[10px] theme-skeleton md:size-[41px]" />
                <div class="h-6 w-20 rounded-[6px] theme-skeleton" />
              </div>
              <div class="mt-3.5 mb-1.5 h-5 w-3/4 rounded-sm theme-skeleton" />
              <div class="mb-3.5 h-3.5 w-2/3 rounded-sm theme-skeleton" />
              <div class="mt-auto border-t border-dashed border-border py-3 flex items-center justify-between gap-2">
                <div class="h-6 w-16 rounded-sm theme-skeleton" />
                <div class="size-[28px] shrink-0 rounded-full theme-skeleton md:size-[32px]" />
              </div>
            </div>
          </div>

          <!-- Filtered 1:1 Ticket Product Grid -->
          <template v-else-if="filteredHomeProducts.length > 0">
            <div class="grid grid-cols-1 gap-3.5 min-[360px]:grid-cols-2 md:gap-[17px] lg:grid-cols-3">
              <ProductCard
                v-for="(product, idx) in filteredHomeProducts"
                :key="product.id"
                :product="product"
                :index="idx"
                @click="goToProduct"
                @quick-buy="openQuickBuy"
              />
            </div>

            <div
              v-if="homeProductsTotal > products.length"
              class="mt-5 flex justify-end"
            >
              <router-link
                to="/products"
                class="theme-link inline-flex min-h-11 items-center gap-1 whitespace-nowrap text-sm font-semibold"
              >
                <span>{{ t('home.featured.viewAll') }}</span>
                <ArrowRight class="size-4 shrink-0" :stroke-width="1.75" aria-hidden="true" />
              </router-link>
            </div>
          </template>

          <EmptyState
            v-else
            variant="soft"
            :icon="hasActiveHomeFilters ? 'search' : 'package'"
            :title="hasActiveHomeFilters ? t('products.emptyFiltered') : t('home.featured.empty')"
          >
            <template v-if="hasActiveHomeFilters" #action>
              <Button
                type="button"
                variant="outline"
                @click="clearAllHomeFilters"
              >
                {{ t('products.clearFilters') }}
              </Button>
            </template>
          </EmptyState>
        </div>
      </section>

      <!-- Latest Updates / Buying Guides: 1:1 flat editorial hairline list -->
      <section v-if="latestSectionVisible" class="pt-2 pb-12 md:pt-4 md:pb-16">
        <div class="theme-container">
          <div class="mb-3.5 flex items-center justify-between gap-3">
            <h2 class="theme-section-heading text-xl text-foreground md:text-2xl">
              {{ t('home.latest.title') }}
            </h2>
            <router-link
              :to="blogEnabled ? '/blog' : '/notice'"
              class="hero-byline guide-byline-link inline-flex min-h-11 items-center rounded-sm transition-colors hover:text-leaf focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
            >
              <i aria-hidden="true" />
              <span>{{ t('classic.guidesEyebrow') }}</span>
            </router-link>
          </div>

          <ul v-if="posts.length > 0" class="guide-list">
            <li v-for="(post, idx) in posts" :key="post.id">
              <router-link
                :to="`/blog/${post.slug}`"
                class="guide-row focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-[-2px] focus-visible:outline-ring"
                :style="{ '--row-i': idx }"
              >
                <span class="guide-num">{{ String(idx + 1).padStart(2, '0') }}</span>
                <span class="guide-title">{{ getLocalizedText(post.title) }}</span>
                <ArrowUpRight class="guide-arrow" :stroke-width="1.75" aria-hidden="true" />
              </router-link>
            </li>
          </ul>

          <EmptyState
            v-else
            variant="soft"
            size="sm"
            icon="order"
            :title="t('blog.empty')"
          />
        </div>
      </section>
    </template>

    <ProductQuickBuy
      v-if="quickBuyProduct"
      :product="quickBuyProduct"
      :visible="quickBuyVisible"
      @update:visible="quickBuyVisible = $event"
    />

    <AnnouncementModal
      v-if="activeAnnouncement"
      :announcement="activeAnnouncement"
      :visible="announcementVisible"
      @update:visible="announcementVisible = $event"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch, type ComponentPublicInstance } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ArrowDown, ArrowRight, ArrowUpRight, ChevronLeft, ChevronRight, Megaphone, Pause, Play, Search, X } from 'lucide-vue-next'
import { categoryAPI, postAPI, productAPI } from '../api'
import { buildCategoryGroups, type PublicCategory } from '../utils/category'
import { getImageUrl } from '../utils/image'
import { useLocalized } from '../composables/useProduct'
import { useBannerCarousel } from '../composables/useBannerCarousel'
import { useProductList } from '../composables/useProductList'
import { useProductListGroups } from '../composables/useProductListGroups'
import { usePageSeo } from '../composables/usePageSeo'
import { useAppStore } from '../stores/app'
import ProductCard from '../components/ProductCard.vue'
import ProductListItem from '../components/ProductListItem.vue'
import ProductQuickBuy from '../components/ProductQuickBuy.vue'
import CategorySidebar from '../components/CategorySidebar.vue'
import PaginationNav from '../components/PaginationNav.vue'
import EmptyState from '../components/EmptyState.vue'
import AnnouncementModal from '../components/AnnouncementModal.vue'
import { Button } from '@/components/ui/button'
import { useAnnouncement, type HomeAnnouncement } from '../composables/useAnnouncement'

const router = useRouter()
const route = useRoute()
const { t } = useI18n()
const { getLocalizedText } = useLocalized()
const appStore = useAppStore()

const templateMode = computed(() => appStore.config?.template_mode || 'card')
const isTrueHome = computed(() => route.name === 'home')
const navBuiltin = computed(() => (appStore.config?.nav_config as { builtin?: Record<string, boolean> } | undefined)?.builtin)
const blogEnabled = computed(() => navBuiltin.value?.blog !== false)
const noticeEnabled = computed(() => navBuiltin.value?.notice !== false)
const latestSectionVisible = computed(() => blogEnabled.value || noticeEnabled.value)

// ==================== Dynamic Brand Copy (Zero hardcoded fallback brands) ====================
const brandSiteName = computed(() => {
  const raw = appStore.config?.brand?.site_name
  return typeof raw === 'string' ? raw.trim() : ''
})

const brandSiteDescription = computed(() => {
  const raw = appStore.config?.brand?.site_description
  if (!raw) return ''
  if (typeof raw === 'string') return raw.trim()
  return getLocalizedText(raw)?.trim() || ''
})

const brandLogo = computed(() => {
  const raw = String(appStore.config?.brand?.site_logo || '').trim()
  return raw ? getImageUrl(raw) : ''
})

// ==================== Shared State ====================
const products = ref<any[]>([])
const homeProductsTotal = ref(0)
const catalogLoading = ref(true)
const homeCategories = ref<PublicCategory[]>([])
const selectedHomeCategoryId = ref<number | null>(null)
const homeSearchQuery = ref('')
const homeSearchInputRef = ref<HTMLInputElement | null>(null)
const homeTabsRef = ref<HTMLElement | null>(null)
const tabButtonEls = new Map<number | 'all', HTMLElement>()
const tabInkMeasured = ref(false)
const tabInkStyle = ref<Record<string, string>>({})
let tabsResizeObserver: ResizeObserver | null = null

const posts = ref<any[]>([])
const quickBuyProduct = ref<any>(null)
const quickBuyVisible = ref(false)

const { shouldShow } = useAnnouncement()
const activeAnnouncement = ref<HomeAnnouncement | null>(null)
const announcementVisible = ref(false)

const stripHtml = (html: string): string => {
  if (!html) return ''
  return html
    .replace(/<[^>]*>/g, ' ')
    .replace(/&nbsp;/gi, ' ')
    .replace(/&amp;/gi, '&')
    .replace(/&lt;/gi, '<')
    .replace(/&gt;/gi, '>')
    .replace(/&quot;/gi, '"')
    .replace(/&#39;/gi, "'")
    .replace(/\s+/g, ' ')
    .trim()
}

const homeAnnouncement = computed(() => appStore.config?.announcement as HomeAnnouncement | undefined)
const homeAnnouncementTitle = computed(() =>
  homeAnnouncement.value ? (getLocalizedText(homeAnnouncement.value.title)?.trim() || '') : '',
)
const homeAnnouncementExcerpt = computed(() =>
  homeAnnouncement.value ? stripHtml(getLocalizedText(homeAnnouncement.value.content) || '') : '',
)
const hasHomeAnnouncement = computed(() =>
  Boolean(homeAnnouncement.value && (homeAnnouncementTitle.value || homeAnnouncementExcerpt.value)),
)

const openHomeAnnouncement = () => {
  if (!homeAnnouncement.value) return
  activeAnnouncement.value = homeAnnouncement.value
  announcementVisible.value = true
}

const setTabButtonRef = (key: number | 'all', el: Element | ComponentPublicInstance | null) => {
  const domEl = el instanceof HTMLElement ? el : ((el as ComponentPublicInstance | null)?.$el as HTMLElement | undefined)
  if (domEl instanceof HTMLElement) {
    tabButtonEls.set(key, domEl)
  } else {
    tabButtonEls.delete(key)
  }
}

const updateTabInk = () => {
  const activeKey: number | 'all' = selectedHomeCategoryId.value === null ? 'all' : selectedHomeCategoryId.value
  const activeEl = tabButtonEls.get(activeKey)
  if (!homeTabsRef.value || !activeEl) {
    tabInkMeasured.value = false
    return
  }
  const width = activeEl.offsetWidth
  const left = activeEl.offsetLeft
  if (width <= 0) {
    tabInkMeasured.value = false
    return
  }
  tabInkStyle.value = {
    width: `${width}px`,
    transform: `translate3d(${left}px, 0, 0)`,
  }
  tabInkMeasured.value = true
}

const homeCategoryTabs = computed(() =>
  buildCategoryGroups(homeCategories.value).map((group) => ({
    id: group.id,
    label: getLocalizedText(group.name),
    matchIds: new Set<number>([
      group.id,
      ...group.children.map((child) => child.id),
    ]),
  })),
)

const hasActiveHomeFilters = computed(() =>
  selectedHomeCategoryId.value !== null ||
  Boolean(homeSearchQuery.value.trim()),
)

const filteredHomeProducts = computed(() => {
  const q = homeSearchQuery.value.trim().toLowerCase()
  const activeTab = selectedHomeCategoryId.value === null
    ? null
    : homeCategoryTabs.value.find((tab) => tab.id === selectedHomeCategoryId.value) || null

  return products.value.filter((product) => {
    if (activeTab) {
      const catId = Number(product?.category_id || product?.category?.id || 0)
      if (!activeTab.matchIds.has(catId)) return false
    }
    if (q) {
      const title = String(getLocalizedText(product?.title) || '').toLowerCase()
      const desc = String(getLocalizedText(product?.description) || '').toLowerCase()
      const catName = String(getLocalizedText(product?.category?.name) || '').toLowerCase()
      const tags = Array.isArray(product?.tags) ? product.tags.join(' ').toLowerCase() : ''
      if (!title.includes(q) && !desc.includes(q) && !catName.includes(q) && !tags.includes(q)) {
        return false
      }
    }
    return true
  })
})

const clearHomeSearch = () => {
  homeSearchQuery.value = ''
  homeSearchInputRef.value?.focus()
}

const clearAllHomeFilters = () => {
  selectedHomeCategoryId.value = null
  homeSearchQuery.value = ''
}

const onWindowKeydown = (e: KeyboardEvent) => {
  if (templateMode.value !== 'card') return
  if (e.key !== '/' || e.ctrlKey || e.metaKey || e.altKey) return
  const target = e.target as HTMLElement | null
  if (
    target &&
    (target.tagName === 'INPUT' ||
      target.tagName === 'TEXTAREA' ||
      target.tagName === 'SELECT' ||
      target.isContentEditable)
  ) {
    return
  }
  if (!homeSearchInputRef.value) return
  e.preventDefault()
  homeSearchInputRef.value.focus()
}

watch(
  [selectedHomeCategoryId, homeCategoryTabs, () => appStore.locale],
  async () => {
    await nextTick()
    updateTabInk()
  },
  { flush: 'post' },
)

watch(
  homeTabsRef,
  (el) => {
    tabsResizeObserver?.disconnect()
    tabsResizeObserver = null
    if (el && typeof ResizeObserver !== 'undefined') {
      tabsResizeObserver = new ResizeObserver(() => updateTabInk())
      tabsResizeObserver.observe(el)
    }
    void nextTick().then(updateTabInk)
  },
  { flush: 'post' },
)

const openQuickBuy = (product: any) => {
  quickBuyProduct.value = product
  quickBuyVisible.value = true
}

// ==================== Banner Carousel & Reduced Motion ====================
const {
  banners,
  bannerLoading,
  currentBannerIndex,
  bannerCount,
  heroBanner,
  heroImage,
  hasHeroLink,
  heroPrimaryButtonText,
  loadBanners,
  handleNextHeroBanner,
  handlePrevHeroBanner,
  selectHeroBanner,
  goToHeroLink,
  onBannerTouchStart,
  onBannerTouchEnd,
  stopHeroAutoPlay,
} = useBannerCarousel()

const bannerLocalizedTitle = computed(() =>
  heroBanner.value ? (getLocalizedText(heroBanner.value.title)?.trim() || '') : '',
)

const bannerLocalizedSubtitle = computed(() =>
  heroBanner.value ? (getLocalizedText(heroBanner.value.subtitle)?.trim() || '') : '',
)

const heroEyebrowText = computed(() =>
  brandSiteName.value
    ? `${brandSiteName.value} · ${t('classic.heroEyebrow')}`
    : t('classic.heroEyebrow'),
)

const resolvedHeroTitle = computed(() => {
  if (bannerCount.value > 0 && bannerLocalizedTitle.value) {
    return bannerLocalizedTitle.value
  }
  if (brandSiteName.value) {
    if (/会员|會員|代充|top-?up|subscription/i.test(brandSiteName.value)) {
      return brandSiteName.value
    }
    return t('classic.heroTitleWithBrand', { site: brandSiteName.value })
  }
  return brandSiteDescription.value || t('nav.products')
})

const heroTitleTokens = computed(() => {
  const parts = resolvedHeroTitle.value.match(/AI|./gu) || []
  let idx = 0
  return parts.map((text, pos) => {
    if (text === ' ') {
      return { key: `space-${pos}`, text, isSpace: true, index: 0 }
    }
    return { key: `char-${pos}-${text}`, text, isSpace: false, index: idx++ }
  })
})

const resolvedHeroSubtitle = computed(() => {
  if (bannerCount.value > 0 && bannerLocalizedSubtitle.value && bannerLocalizedSubtitle.value !== resolvedHeroTitle.value) {
    return bannerLocalizedSubtitle.value
  }
  if (brandSiteDescription.value && brandSiteDescription.value !== resolvedHeroTitle.value) {
    return brandSiteDescription.value
  }
  return ''
})

const showHeroBrandLine = computed(() =>
  Boolean((brandLogo.value || brandSiteName.value) && brandSiteName.value !== resolvedHeroTitle.value),
)

const prefersReducedMotion = ref(false)
const userPaused = ref(false)
const heroFocusWithin = ref(false)
const bannerPaused = computed(() => userPaused.value || prefersReducedMotion.value)
let reducedMotionQuery: MediaQueryList | null = null

const shouldStopHeroAutoPlay = () =>
  heroFocusWithin.value || userPaused.value || prefersReducedMotion.value

const enforceHeroAutoPlayPolicy = () => {
  if (shouldStopHeroAutoPlay()) {
    stopHeroAutoPlay()
  }
}

const syncReducedMotion = () => {
  prefersReducedMotion.value = Boolean(reducedMotionQuery?.matches)
  enforceHeroAutoPlayPolicy()
}

const onNextHeroBanner = () => {
  handleNextHeroBanner()
  enforceHeroAutoPlayPolicy()
}

const onPrevHeroBanner = () => {
  handlePrevHeroBanner()
  enforceHeroAutoPlayPolicy()
}

const onSelectHeroBanner = (index: number) => {
  selectHeroBanner(index)
  enforceHeroAutoPlayPolicy()
}

const onHeroTouchEnd = (e: TouchEvent) => {
  onBannerTouchEnd(e)
  enforceHeroAutoPlayPolicy()
}

const toggleBannerPause = () => {
  if (prefersReducedMotion.value) {
    userPaused.value = true
    stopHeroAutoPlay()
    return
  }
  if (userPaused.value) {
    userPaused.value = false
    if (!shouldStopHeroAutoPlay() && bannerCount.value > 1) {
      selectHeroBanner(currentBannerIndex.value)
    } else {
      stopHeroAutoPlay()
    }
  } else {
    userPaused.value = true
    stopHeroAutoPlay()
  }
}

const onHeroFocusIn = () => {
  heroFocusWithin.value = true
  if (bannerCount.value > 1) {
    stopHeroAutoPlay()
  }
}

const onHeroFocusOut = (e: FocusEvent) => {
  const container = e.currentTarget as HTMLElement | null
  const nextTarget = e.relatedTarget as Node | null
  if (container && nextTarget && container.contains(nextTarget)) {
    heroFocusWithin.value = true
    return
  }
  heroFocusWithin.value = false
  if (!shouldStopHeroAutoPlay() && bannerCount.value > 1) {
    selectHeroBanner(currentBannerIndex.value)
  }
}

// ==================== List Mode ====================
const {
  loading: listLoading,
  products: listProducts,
  selectedCategory: listSelectedCategory,
  searchQuery: listSearchQuery,
  currentPage: listCurrentPage,
  totalPages: listTotalPages,
  showFilterDrawer: listShowFilterDrawer,
  expandedParentIds: listExpandedParentIds,
  categoryGroups: listCategoryGroups,
  categoryMap: listCategoryMap,
  selectCategory: listSelectCategory,
  toggleParentCategory: listToggleParentCategory,
  changePage: listChangePage,
  clearSearch: listClearSearch,
  onSearch: listOnSearch,
  initialize: listInitialize,
  cleanup: listCleanup,
} = useProductList({ pageSize: 20, homeRouteName: 'home' })

const listProductGroups = useProductListGroups(listProducts, listCategoryMap)

// ==================== SEO ====================
const seoCategoryName = computed(() => {
  if (!listSelectedCategory.value) return ''
  const cat = listCategoryMap.value.get(listSelectedCategory.value)
  return cat ? getLocalizedText(cat.name) : ''
})
usePageSeo({
  canonicalPath: () => route.path,
  title: () => {
    if (route.name === 'category-products') {
      return seoCategoryName.value || t('nav.products')
    }
    if (route.name === 'products') return t('nav.products')
    return undefined
  },
})

// ==================== Card Mode ====================
const goToProduct = (slug: string) => {
  router.push(`/products/${slug}`)
}

const loadFeaturedProducts = async () => {
  catalogLoading.value = true
  try {
    const response = await productAPI.list({ page: 1, page_size: 50 })
    const rows = response.data.data || []
    products.value = rows
    const total = Number(response.data.pagination?.total)
    homeProductsTotal.value = Number.isFinite(total) ? total : rows.length
  } catch (error) {
    console.error('Failed to load products:', error)
  } finally {
    catalogLoading.value = false
  }
}

const loadHomeCategories = async () => {
  try {
    const response = await categoryAPI.list()
    homeCategories.value = response.data.data || []
  } catch (error) {
    console.error('Failed to load categories:', error)
  }
}

const loadLatestPosts = async () => {
  if (!latestSectionVisible.value) return
  try {
    const params: Record<string, unknown> = { page: 1, page_size: 5 }
    if (blogEnabled.value && !noticeEnabled.value) params.type = 'blog'
    if (!blogEnabled.value && noticeEnabled.value) params.type = 'notice'
    const response = await postAPI.list(params)
    posts.value = response.data.data || []
  } catch (error) {
    console.error('Failed to load posts:', error)
  }
}

// ==================== Lifecycle ====================
const showAnnouncementIfNeeded = () => {
  const announcement = appStore.config?.announcement as HomeAnnouncement | undefined
  if (announcement && shouldShow(announcement)) {
    activeAnnouncement.value = announcement
    announcementVisible.value = true
  }
}

let isHomeMounted = false

onMounted(async () => {
  isHomeMounted = true
  window.addEventListener('keydown', onWindowKeydown)
  window.addEventListener('resize', updateTabInk, { passive: true })

  if (typeof window !== 'undefined' && typeof window.matchMedia === 'function') {
    reducedMotionQuery = window.matchMedia('(prefers-reduced-motion: reduce)')
    syncReducedMotion()
    reducedMotionQuery.addEventListener?.('change', syncReducedMotion)
  }

  void document.fonts?.ready?.then(() => {
    if (isHomeMounted) updateTabInk()
  })

  const loadHeroBanners = async () => {
    await loadBanners()
    enforceHeroAutoPlayPolicy()
  }

  await appStore.loadConfig()
  if (templateMode.value === 'list') {
    catalogLoading.value = false
    await Promise.all([loadHeroBanners(), listInitialize()])
  } else {
    await Promise.all([loadHeroBanners(), loadHomeCategories(), loadFeaturedProducts(), loadLatestPosts()])
  }
  await nextTick()
  updateTabInk()
  enforceHeroAutoPlayPolicy()
  showAnnouncementIfNeeded()
})

onUnmounted(() => {
  isHomeMounted = false
  window.removeEventListener('keydown', onWindowKeydown)
  window.removeEventListener('resize', updateTabInk)
  tabsResizeObserver?.disconnect()
  tabsResizeObserver = null
  reducedMotionQuery?.removeEventListener?.('change', syncReducedMotion)
  stopHeroAutoPlay()
  listCleanup()
})
</script>

<style scoped>
/* 1:1 HTML Scenic Hero Banner Palette (Light & Dark) */
.hero-surface {
  --hero-sky-top: #cceee6;
  --hero-sky-bottom: #f7f5d2;
  --hero-fade: #cceee6;
  --hero-dot: #18463d;
  --hero-sun: #ffe288;
  --hero-cloud: #fffef1;
  --hero-hill-1: #a0d4b8;
  --hero-hill-2: #66b59b;
  --hero-sand: #f6f2cd;
  --hero-water: #93d8cb;
  --hero-shimmer: #fffdda;
  --hero-hill-3: #3b9479;
  --hero-hill-4: #32846a;
  --hero-hill-5: #175f4d;
  --hero-fir: #185b4e;
  --hero-tree: #135849;
  --hero-twig: #91be70;
  --hero-fruit: #ffcc43;
  --hero-fruit-hi: #ffe47f;
  --hero-fruit-deep: #ffbe25;
  --hero-leaf: #0c5142;
  --hero-leaf-vein: #62a775;
  --hero-trail: #22755e;
  --hero-tower-stroke: #1b6454;
  --hero-tower-base: #fff9dc;
  --hero-tower-body: #fff8db;
  --hero-tower-accent: #e97d46;
  --hero-tower-lantern: #ffe683;
  --hero-tower-roof: #e47841;
  --hero-tower-wall: #fff7ce;
  --hero-tower-shed-roof: #ee9255;
  --hero-plane-stroke: #123f38;
  --hero-plane-wing: #ffcb39;
  --hero-plane-tail: #ffc533;
  --hero-plane-body: #ffce3c;
  --hero-plane-wing-front: #ffcf40;
  --hero-plane-shade: #f1a322;
  --hero-plane-stripe: #fff8df;
  --hero-plane-green: #14765c;
  --hero-plane-glass: #164d48;
  --hero-plane-glint: #87c6ae;
  --hero-plane-fin: #fff2be;
  --hero-plane-wheel: #163e37;
  --hero-plane-hub: #fff5d9;
  --hero-plane-nose: #176453;
  --hero-plane-nose-hi: #ffedb1;
  --hero-plane-prop: #174b42;
  isolation: isolate;
  background-color: var(--hero-sky-top);
}

.dark .hero-surface {
  --hero-sky-top: #112620;
  --hero-sky-bottom: #1a332a;
  --hero-fade: #112620;
  --hero-dot: #091813;
  --hero-sun: #4e4219;
  --hero-cloud: #213c33;
  --hero-hill-1: #18362d;
  --hero-hill-2: #153128;
  --hero-sand: #223b31;
  --hero-water: #194439;
  --hero-shimmer: #4f7a6d;
  --hero-hill-3: #112a22;
  --hero-hill-4: #0e241d;
  --hero-hill-5: #0b1c17;
  --hero-fir: #164336;
  --hero-tree: #143f33;
  --hero-twig: #3f7d60;
  --hero-fruit: #d9ad3b;
  --hero-fruit-hi: #ffe08b;
  --hero-fruit-deep: #c99628;
  --hero-leaf: #1c6b54;
  --hero-leaf-vein: #59b392;
  --hero-trail: #3fa686;
  --hero-tower-stroke: #0a1f19;
  --hero-tower-base: #2a473e;
  --hero-tower-body: #d8d3be;
  --hero-tower-accent: #c96838;
  --hero-tower-lantern: #ffd45c;
  --hero-tower-roof: #bf5d30;
  --hero-tower-wall: #cfc9b0;
  --hero-tower-shed-roof: #c9733d;
  --hero-plane-stroke: #0a1e19;
  --hero-plane-wing: #e5b83b;
  --hero-plane-tail: #dfb033;
  --hero-plane-body: #e8bd42;
  --hero-plane-wing-front: #e8bd42;
  --hero-plane-shade: #be861f;
  --hero-plane-stripe: #efe8c9;
  --hero-plane-green: #1d8f70;
  --hero-plane-glass: #123b36;
  --hero-plane-glint: #66c4a4;
  --hero-plane-fin: #e4d7a4;
  --hero-plane-wheel: #0f2924;
  --hero-plane-hub: #efe8c9;
  --hero-plane-nose: #175c4b;
  --hero-plane-nose-hi: #e8daa0;
  --hero-plane-prop: #123d34;
}

.hero-surface::after {
  content: '';
  position: absolute;
  inset: auto 0 0;
  z-index: 20;
  display: block;
  height: 6px;
  pointer-events: none;
  background: repeating-linear-gradient(
    -55deg,
    #fffef5 0 8px,
    #167461 8px 17px,
    #fffef5 17px 25px,
    #ffc83f 25px 34px
  );
}

.dark .hero-surface::after {
  background: repeating-linear-gradient(
    -55deg,
    #101e1a 0 8px,
    #2cc498 8px 17px,
    #101e1a 17px 25px,
    #ffd45c 25px 34px
  );
}

.hero-byline {
  display: flex;
  align-items: center;
  gap: 9px;
  font-family: var(--ui-mono, ui-monospace, monospace);
  font-size: 10px;
  font-weight: 700;
  line-height: 1.2;
  letter-spacing: 1.6px;
  text-transform: uppercase;
  color: #1e6956;
}

.dark .hero-byline {
  color: #66ddb5;
}

.hero-byline i {
  display: block;
  flex: none;
  width: 29px;
  height: 8px;
  transform: skew(-31deg);
  background: repeating-linear-gradient(
    90deg,
    currentColor 0 6px,
    transparent 6px 10px
  );
}

.hero-scenery-wrap {
  position: absolute;
  inset: 0;
  z-index: 0;
  overflow: hidden;
}

.hero-scenery {
  position: absolute;
  right: 0;
  bottom: 0;
  height: 100%;
  width: auto;
  max-width: none;
}

@media (min-width: 900px) {
  .hero-scenery {
    height: 100%;
    width: auto;
    min-width: 0;
    bottom: 0;
  }
}

@media (max-width: 660px) {
  .hero-scenery {
    height: 92%;
    right: -28px;
  }
}

@media (max-width: 540px) {
  .hero-scenery {
    bottom: 0;
    right: -19px;
    height: auto;
    width: 149%;
  }
}

@media (min-width: 401px) and (max-width: 540px) {
  .hero-scenery {
    width: 132%;
    bottom: -10px;
  }
}

.hero-text-scrim {
  position: absolute;
  inset: 0;
  background: linear-gradient(
    180deg,
    var(--hero-fade) 0%,
    rgba(204, 238, 230, 0.88) 44%,
    rgba(204, 238, 230, 0) 78%
  );
}

.dark .hero-text-scrim {
  background: linear-gradient(
    180deg,
    var(--hero-fade) 0%,
    rgba(17, 38, 32, 0.86) 44%,
    rgba(17, 38, 32, 0) 78%
  );
}

.hero-title-char {
  display: inline-block;
}

@keyframes hero-ink-in {
  from {
    opacity: 0;
    transform: translateY(0.47em);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@keyframes hero-takeoff {
  from {
    opacity: 0.35;
    transform: translate(-26px, 10px);
  }
  to {
    opacity: 1;
    transform: translate(0, 0);
  }
}

@media (prefers-reduced-motion: no-preference) {
  .hero-title-char {
    animation: hero-ink-in 0.53s cubic-bezier(0.22, 1, 0.36, 1) calc(var(--i, 0) * 46ms) backwards;
  }

  .hero-headline-sub {
    animation: hero-ink-in 0.5s cubic-bezier(0.22, 1, 0.36, 1) 0.2s backwards;
  }

  .hero-flight {
    animation: hero-takeoff 0.86s cubic-bezier(0.22, 1, 0.36, 1) backwards;
  }
}

.guide-list {
  list-style: none;
  margin: 0;
  padding: 0;
}

.guide-row {
  display: flex;
  align-items: center;
  gap: 16px;
  width: 100%;
  min-height: 48px;
  padding: 14px 3px;
  border-top: 1px solid var(--ui-border);
  color: var(--ui-text-primary);
  text-decoration: none;
  transition: color 160ms ease-out;
}

.guide-list li:last-child .guide-row {
  border-bottom: 1px solid var(--ui-border);
}

.guide-row:hover,
.guide-row:focus-visible {
  color: var(--ui-leaf);
}

.guide-row:hover .guide-title {
  text-decoration: underline;
  text-underline-offset: 4px;
}

.guide-num {
  flex: none;
  font-family: var(--ui-mono, ui-monospace, monospace);
  font-size: 12px;
  line-height: 1.6;
  font-variant-numeric: tabular-nums;
  color: #537365;
}

.dark .guide-num {
  color: #7ca899;
}

.guide-title {
  min-width: 0;
  flex: 1;
  font-size: 14px;
  line-height: 1.55;
  font-weight: 550;
  overflow-wrap: anywhere;
}

@media (min-width: 768px) {
  .guide-title {
    font-size: 14.5px;
  }
}

.guide-arrow {
  margin-left: auto;
  width: 17px;
  height: 17px;
  flex: none;
  color: var(--ui-text-secondary);
  transition: transform 160ms ease-out, color 160ms ease-out;
}

.guide-row:hover .guide-arrow,
.guide-row:focus-visible .guide-arrow {
  color: var(--ui-leaf);
  transform: translate(2px, -2px);
}

@media (max-width: 540px) {
  .guide-row {
    gap: 11px;
    padding: 12px 2px;
  }
}

.home-search-input::-webkit-search-cancel-button {
  display: none;
}

.home-hero-cta:hover {
  background-color: var(--ui-accent-hover);
}

.home-hero-cta:active {
  background-color: var(--ui-accent-active);
}

.home-cat-tab:hover {
  background-color: var(--yy-mint);
  color: var(--yy-leaf);
  box-shadow: inset 0 0 0 1px var(--yy-leaf);
}

.home-tab-ink {
  position: absolute;
  left: 0;
  bottom: 0;
  height: 3px;
  border-radius: 9999px;
  background-color: var(--ui-leaf, var(--ui-accent));
  pointer-events: none;
  transition:
    transform var(--ui-duration-panel, 220ms) var(--ui-ease-out, cubic-bezier(0.16, 1, 0.3, 1)),
    width var(--ui-duration-panel, 220ms) var(--ui-ease-out, cubic-bezier(0.16, 1, 0.3, 1));
}

.no-scrollbar {
  scrollbar-width: none;
}
.no-scrollbar::-webkit-scrollbar {
  display: none;
}

@media (prefers-reduced-motion: reduce) {
  .home-hero-cta:hover {
  background-color: var(--ui-accent-hover);
}

.home-hero-cta:active {
  background-color: var(--ui-accent-active);
}

.home-cat-tab:hover {
  background-color: var(--yy-mint);
  color: var(--yy-leaf);
  box-shadow: inset 0 0 0 1px var(--yy-leaf);
}

.home-tab-ink {
    transition: none;
  }
}

.banner-fade-enter-active,
.banner-fade-leave-active {
  transition: opacity var(--ui-duration-normal, 160ms) var(--ui-ease-out, cubic-bezier(0.16, 1, 0.3, 1));
}
.banner-fade-enter-from,
.banner-fade-leave-to {
  opacity: 0;
}
</style>
