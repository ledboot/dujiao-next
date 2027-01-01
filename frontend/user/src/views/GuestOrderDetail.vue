<template>
  <div class="min-h-screen bg-background pt-[76px] pb-12 text-foreground md:pt-24 md:pb-16">
    <div class="theme-container">
      <div class="mb-4 flex items-center justify-between gap-3 md:mb-6">
        <router-link
          to="/guest/orders"
          data-yy-action="soft"
          class="inline-flex min-h-11 items-center gap-1.5 rounded-[10px] px-2.5 text-sm font-semibold text-leaf"
        >
          <ArrowLeft class="size-4 shrink-0" :stroke-width="2" aria-hidden="true" />
          <span>{{ t('guestOrderDetail.backSearch') }}</span>
        </router-link>
      </div>

      <!-- Standalone Page Header (auth / loading / empty states only) -->
      <header v-if="viewState !== 'detail' || !order" class="yunyou-ticket-panel mb-[var(--yy-space)]">
        <div class="yunyou-header-band">
          <h1 class="text-[24px] font-extrabold leading-[31px] tracking-[-0.02em] text-foreground text-balance [overflow-wrap:anywhere] md:text-[32px] md:leading-[40px]">
            <span class="yunyou-kicker" data-heading>{{ t('guestOrderDetail.title') }}</span>
          </h1>
          <p class="mt-1.5 text-sm leading-[22px] text-ink-secondary text-pretty">{{ t('guestOrderDetail.subtitle') }}</p>
        </div>
        <span class="yunyou-tape" aria-hidden="true" />
      </header>

      <!-- State 1: Auth -->
      <section v-if="viewState === 'auth'" class="yunyou-ticket-panel max-w-[448px]">
        <div class="yunyou-segment">
          <h2 class="text-[16px] font-bold leading-[22px] text-foreground md:text-[18px] md:leading-[25px]">
            <span class="yunyou-kicker" data-heading>{{ t('guestOrderDetail.authTitle') }}</span>
          </h2>
          <p class="mt-1.5 text-sm leading-[22px] text-ink-secondary text-pretty">{{ t('guestOrderDetail.authHint') }}</p>
          <form class="mt-5 space-y-4" @submit.prevent="handleAuthSubmit">
            <div class="space-y-1.5">
              <label for="guest-detail-email" class="flex items-center gap-1.5 text-sm font-semibold leading-5 text-foreground">
                <AtSign class="h-4 w-4 shrink-0 text-muted-foreground" :stroke-width="1.75" aria-hidden="true" />
                <span>{{ t('classic.guestEmail') }}</span>
              </label>
              <Input
                id="guest-detail-email"
                v-model="auth.email"
                type="email"
                autocomplete="email"
                class="classic:h-auto classic:min-h-[46px] classic:rounded-[9px] classic:px-3 classic:text-base classic:md:text-sm"
                :placeholder="t('guestOrders.emailPlaceholder')"
              />
            </div>
            <div class="space-y-1.5">
              <label for="guest-detail-password" class="block text-sm font-semibold leading-5 text-foreground">
                {{ t('classic.guestPassword') }}
              </label>
              <Input
                id="guest-detail-password"
                v-model="auth.order_password"
                type="password"
                autocomplete="current-password"
                class="classic:h-auto classic:min-h-[46px] classic:rounded-[9px] classic:px-3 classic:text-base classic:md:text-sm"
                :placeholder="t('guestOrders.passwordPlaceholder')"
              />
            </div>
            <Alert v-if="authError" variant="destructive">
              <AlertDescription>{{ authError }}</AlertDescription>
            </Alert>
            <div class="flex flex-wrap items-center gap-3 border-t border-dashed border-[var(--yy-rule)] pt-4">
              <Button type="submit" class="w-full font-semibold sm:w-auto">
                {{ t('guestOrderDetail.authSubmit') }}
              </Button>
              <Button type="button" variant="ghost" size="sm" data-yy-action="soft" class="text-ink-secondary" @click="clearAuth">
                {{ t('guestOrderDetail.authClear') }}
              </Button>
            </div>
          </form>
        </div>
      </section>

      <!-- State 2: Loading -->
      <div v-else-if="viewState === 'loading'" aria-busy="true" class="space-y-[var(--yy-space)]">
        <div class="yunyou-ticket-panel">
          <div class="yunyou-segment space-y-4">
            <div class="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
              <div class="space-y-2">
                <div class="h-3.5 w-20 rounded-sm theme-skeleton" aria-hidden="true"></div>
                <div class="h-5 w-56 rounded-sm theme-skeleton" aria-hidden="true"></div>
              </div>
              <div class="h-8 w-28 rounded-sm theme-skeleton" aria-hidden="true"></div>
            </div>
          </div>
        </div>
        <div class="grid grid-cols-1 gap-[var(--yy-space)] lg:grid-cols-[minmax(0,1fr)_320px] xl:grid-cols-[minmax(0,1fr)_384px] lg:gap-6">
          <div class="yunyou-ticket-panel">
            <div class="yunyou-segment">
              <div class="h-5 w-32 rounded-sm theme-skeleton" aria-hidden="true"></div>
              <div class="mt-4 h-24 w-full rounded-[10px] theme-skeleton" aria-hidden="true"></div>
            </div>
          </div>
          <div class="yunyou-ticket-panel">
            <div class="yunyou-segment space-y-2.5">
              <div class="h-5 w-28 rounded-sm theme-skeleton" aria-hidden="true"></div>
              <div class="mt-4 h-4 w-full rounded-sm theme-skeleton" aria-hidden="true"></div>
              <div class="h-4 w-full rounded-sm theme-skeleton" aria-hidden="true"></div>
            </div>
          </div>
        </div>
      </div>

      <!-- State 3: Empty -->
      <EmptyState
        v-else-if="viewState === 'empty'"
        icon="alert"
        :title="t('guestOrderDetail.notFound')"
        :action-label="t('guestOrderDetail.backSearch')"
        action-to="/guest/orders"
      />

      <!-- State 4: Detail -->
      <div v-else-if="viewState === 'detail' && order" class="space-y-[var(--yy-space)]">
        <!-- Unified Receipt Header -->
        <header class="yunyou-ticket-panel">
          <div class="yunyou-header-band">
            <div class="grid grid-cols-1 gap-4 md:grid-cols-[minmax(0,1fr)_auto] md:items-end md:gap-4">
              <div class="min-w-0">
                <div class="flex flex-wrap items-center gap-2.5">
                  <h1 class="text-[24px] font-extrabold leading-[31px] tracking-[-0.02em] text-foreground text-balance [overflow-wrap:anywhere] md:text-[32px] md:leading-[40px]">
                    <span class="yunyou-kicker" data-heading>{{ t('guestOrderDetail.title') }}</span>
                  </h1>
                  <Badge :variant="statusVariant(order.status)" size="sm" class="classic:min-h-[26px] classic:rounded-full classic:px-2.5">
                    {{ statusLabel(order.status) }}
                  </Badge>
                </div>
                <p class="mt-1.5 text-sm leading-[22px] text-ink-secondary text-pretty">{{ t('guestOrderDetail.subtitle') }}</p>
                <div class="mt-3 flex flex-wrap items-center gap-2">
                  <span class="text-xs font-semibold text-ink-secondary">{{ t('orders.orderNo') }}</span>
                  <bdi class="min-w-0 max-w-full font-mono text-base font-bold tabular-nums text-foreground [overflow-wrap:anywhere] md:text-lg">{{ order.order_no }}</bdi>
                  <button
                    v-if="hasOrderNo(order.order_no)"
                    type="button"
                    data-yy-action="soft"
                    class="inline-flex h-11 w-11 shrink-0 items-center justify-center rounded-[10px] border border-border bg-card text-ink-secondary"
                    :aria-label="t('footer.copyValueAria', { label: t('orders.orderNo') })"
                    @click="handleCopyOrderNo('parent', order.order_no)"
                  >
                    <Check v-if="copiedNoKey === 'parent'" class="size-[18px] text-success" :stroke-width="2" aria-hidden="true" />
                    <Copy v-else class="size-[18px]" :stroke-width="1.75" aria-hidden="true" />
                  </button>
                  <span role="status" :class="copyFeedbackClass('parent')">
                    {{ copyFeedbackText('parent') }}
                  </span>
                </div>
                <div class="mt-1.5 text-xs leading-[19px] text-ink-secondary">
                  {{ t('orderDetail.createdAtLabel') }}：<span class="font-mono tabular-nums whitespace-nowrap">{{ formatDate(order.created_at) }}</span>
                </div>
              </div>

              <div class="flex min-w-0 max-w-full flex-col items-start border-t border-dashed border-[var(--yy-rule)] pt-3 md:items-end md:border-t-0 md:pt-0">
                <span class="text-xs font-semibold text-ink-secondary">
                  {{ t(order.paid_at ? 'orderDetail.amountTotal' : 'orderDetail.amountPayable') }}
                </span>
                <div
                  tabindex="0"
                  role="region"
                  :aria-label="t(order.paid_at ? 'orderDetail.amountTotal' : 'orderDetail.amountPayable')"
                  class="mt-1 max-w-full overflow-x-auto rounded-sm"
                >
                  <span class="font-mono text-[28px] font-[750] leading-[1.2] tabular-nums whitespace-nowrap text-foreground md:text-[36px]">
                    {{ formatMoney(orderDisplayAmount(order), order.currency) }}
                  </span>
                </div>
              </div>
            </div>
          </div>
          <span class="yunyou-tape" aria-hidden="true" />
        </header>

        <!-- Main Two-Column Content -->
        <div class="grid grid-cols-1 gap-[var(--yy-space)] lg:grid-cols-[minmax(0,1fr)_320px] xl:grid-cols-[minmax(0,1fr)_384px] lg:items-start lg:gap-6">
          <template v-for="pane in layoutPanes" :key="pane">
            <div v-if="pane === 'main'" class="min-w-0 space-y-[var(--yy-space)] lg:col-start-1 lg:row-start-1">
              <!-- Top-Level Fulfillment (elevated before items) -->
              <section v-if="order.fulfillment" class="yunyou-ticket-panel">
                <div class="yunyou-segment">
                  <div class="flex flex-wrap items-center justify-between gap-3">
                    <h2 class="text-[18px] font-bold leading-[25px] text-foreground">
                      <span class="yunyou-kicker" data-heading>{{ t('orderDetail.fulfillmentTitle') }}</span>
                    </h2>
                    <div class="flex flex-wrap items-center gap-2">
                      <Button
                        v-if="isFulfillmentTruncated(order.fulfillment)"
                        type="button"
                        variant="default"
                        size="sm"
                        :disabled="fulfillmentDownloading"
                        @click="handleDownloadFulfillment(order.order_no)"
                      >
                        <Download class="h-4 w-4" :stroke-width="1.75" aria-hidden="true" />
                        <span>{{ fulfillmentDownloading ? t('orderDetail.fulfillmentDownloading') : t('orderDetail.fulfillmentDownload') }}</span>
                      </Button>
                      <Button
                        v-if="order.fulfillment.status === 'delivered' && !isFulfillmentTruncated(order.fulfillment)"
                        type="button"
                        variant="outline"
                        size="sm"
                        data-yy-action="soft"
                        :class="fulfillmentCopied ? 'border-success/40 bg-success-soft text-success hover:bg-success-soft classic:border-success/40 classic:bg-success-soft classic:text-success classic:hover:bg-success-soft' : ''"
                        @click="handleCopyFulfillment(order.fulfillment)"
                      >
                        <Check v-if="fulfillmentCopied" class="h-4 w-4" :stroke-width="2" aria-hidden="true" />
                        <Copy v-else class="h-4 w-4" :stroke-width="1.75" aria-hidden="true" />
                        <span>{{ fulfillmentCopied ? t('orderDetail.fulfillmentCopied') : t('orderDetail.fulfillmentCopy') }}</span>
                      </Button>
                    </div>
                  </div>
                  <div class="mt-2.5 flex flex-wrap gap-x-4 gap-y-1 text-[13px] leading-[19px] text-ink-secondary">
                    <span>{{ t('orderDetail.fulfillmentType') }}：<strong class="font-semibold text-foreground">{{ fulfillmentTypeLabelText(order.fulfillment.type) }}</strong></span>
                    <span>{{ t('orderDetail.fulfillmentStatus') }}：<strong class="font-semibold text-foreground">{{ fulfillmentStatusLabelText(order.fulfillment.status) }}</strong></span>
                  </div>
                  <div v-if="isFulfillmentTruncated(order.fulfillment)" class="mt-4 space-y-2.5">
                    <div class="text-sm font-medium text-ink-secondary">{{ t('orderDetail.fulfillmentTotalLines', { count: order.fulfillment.payload_line_count }) }}</div>
                    <div class="rounded-[10px] border border-warning/35 bg-warning-soft px-3.5 py-2.5 text-xs font-medium text-warning">
                      {{ t('orderDetail.fulfillmentTruncatedHint') }}
                    </div>
                    <div class="yunyou-code-vault">
                      <div
                        data-yy-code
                        tabindex="0"
                        role="region"
                        :aria-label="t('orderDetail.fulfillmentTitle')"
                        class="max-h-64 overflow-y-auto"
                      >{{ order.fulfillment.payload }}</div>
                    </div>
                  </div>
                  <div
                    v-else-if="fulfillmentDeliveryLines(order.fulfillment).length"
                    class="yunyou-code-vault mt-4"
                  >
                    <div data-yy-code class="space-y-1 [white-space:normal]">
                      <div
                        v-for="(line, index) in fulfillmentDeliveryLines(order.fulfillment)"
                        :key="`fulfillment-${order.order_no || 'order'}-${index}`"
                        class="whitespace-pre-wrap"
                      >{{ line }}</div>
                    </div>
                  </div>
                  <div
                    v-else-if="order.fulfillment.payload"
                    class="yunyou-code-vault mt-4"
                  >
                    <div data-yy-code>{{ order.fulfillment.payload }}</div>
                  </div>
                  <div v-if="order.fulfillment.status === 'delivered' && instructionBlocks(order.items).length" class="mt-3 space-y-3">
                    <div
                      v-for="(block, bi) in instructionBlocks(order.items)"
                      :key="`guest-order-inst-${bi}`"
                      class="rounded-[10px] border border-info/30 bg-info-soft p-4"
                    >
                      <div class="mb-2 flex items-center gap-2 text-sm font-semibold text-info">
                        <Info class="h-4 w-4 shrink-0" :stroke-width="2" aria-hidden="true" />
                        <span>{{ t('orderDetail.instructionsTitle') }}</span>
                      </div>
                      <div class="theme-prose prose prose-sm max-w-none [overflow-wrap:anywhere]" v-html="block.html"></div>
                    </div>
                  </div>
                </div>
              </section>

              <!-- Child Orders -->
              <section
                v-if="order.children && order.children.length > 0"
                class="yunyou-ticket-panel"
              >
                <div class="yunyou-segment pb-0">
                  <h2 class="text-[16px] font-bold leading-[22px] text-foreground md:text-[18px] md:leading-[25px]">
                    <span class="yunyou-kicker" data-heading>{{ t('orderDetail.childOrdersTitle') }}</span>
                  </h2>
                </div>
                <article
                  v-for="(child, childIdx) in order.children"
                  :key="child.id"
                  class="yunyou-segment"
                  :class="Number(childIdx) > 0 ? 'yunyou-cut' : ''"
                  :data-notch="Number(childIdx) > 0 ? '' : undefined"
                >
                  <!-- Child Order Header -->
                  <div class="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
                    <div class="min-w-0 space-y-1.5">
                      <div class="flex flex-wrap items-center gap-2">
                        <h3 class="text-base font-bold leading-[22px] text-foreground">{{ t('orderDetail.childOrderNo') }}</h3>
                        <Badge :variant="statusVariant(resolvedChildStatus(child))" size="sm" class="classic:min-h-[26px] classic:rounded-full classic:px-2.5">
                          {{ statusLabel(resolvedChildStatus(child)) }}
                        </Badge>
                      </div>
                      <div class="flex flex-wrap items-center gap-2">
                        <bdi
                          :id="childOrderNoId(child, childIdx)"
                          class="min-w-0 max-w-full font-mono text-sm font-semibold tabular-nums text-foreground [overflow-wrap:anywhere]"
                        >{{ child.order_no }}</bdi>
                        <button
                          v-if="hasOrderNo(child.order_no)"
                          type="button"
                          data-yy-action="soft"
                          class="inline-flex h-11 w-11 shrink-0 items-center justify-center rounded-[10px] border border-border bg-card text-ink-secondary"
                          :aria-label="t('footer.copyValueAria', { label: t('orderDetail.childOrderNo') })"
                          :aria-describedby="childOrderNoId(child, childIdx)"
                          @click="handleCopyOrderNo(childCopyKey(child, childIdx), child.order_no)"
                        >
                          <Check v-if="copiedNoKey === childCopyKey(child, childIdx)" class="size-[18px] text-success" :stroke-width="2" aria-hidden="true" />
                          <Copy v-else class="size-[18px]" :stroke-width="1.75" aria-hidden="true" />
                        </button>
                        <span role="status" :class="copyFeedbackClass(childCopyKey(child, childIdx))">
                          {{ copyFeedbackText(childCopyKey(child, childIdx)) }}
                        </span>
                      </div>
                    </div>
                    <div class="shrink-0 sm:text-end">
                      <div class="text-xs font-medium text-muted-foreground">{{ t('orderDetail.childOrderAmount') }}</div>
                      <div class="mt-0.5 font-mono text-base font-bold tabular-nums whitespace-nowrap text-foreground">
                        {{ formatMoney(orderDisplayAmount(child), child.currency || order.currency) }}
                      </div>
                    </div>
                  </div>

                  <!-- Child Fulfillment (elevated right after child header, before child items) -->
                  <div class="mt-4">
                    <div class="flex flex-wrap items-center justify-between gap-2">
                      <h4 class="text-[18px] font-bold leading-[25px] text-foreground">{{ t('orderDetail.childFulfillmentTitle') }}</h4>
                      <div class="flex flex-wrap items-center gap-2">
                        <Button
                          v-if="child.fulfillment && isFulfillmentTruncated(child.fulfillment)"
                          type="button"
                          variant="default"
                          size="sm"
                          :disabled="fulfillmentDownloading"
                          @click="handleDownloadFulfillment(child.order_no || order.order_no)"
                        >
                          <Download class="h-4 w-4" :stroke-width="1.75" aria-hidden="true" />
                          <span>{{ fulfillmentDownloading ? t('orderDetail.fulfillmentDownloading') : t('orderDetail.fulfillmentDownload') }}</span>
                        </Button>
                        <Button
                          v-if="child.fulfillment?.status === 'delivered' && !isFulfillmentTruncated(child.fulfillment)"
                          type="button"
                          variant="outline"
                          size="sm"
                          data-yy-action="soft"
                          :class="fulfillmentCopied ? 'border-success/40 bg-success-soft text-success hover:bg-success-soft classic:border-success/40 classic:bg-success-soft classic:text-success classic:hover:bg-success-soft' : ''"
                          @click="handleCopyFulfillment(child.fulfillment)"
                        >
                          <Check v-if="fulfillmentCopied" class="h-4 w-4" :stroke-width="2" aria-hidden="true" />
                          <Copy v-else class="h-4 w-4" :stroke-width="1.75" aria-hidden="true" />
                          <span>{{ fulfillmentCopied ? t('orderDetail.fulfillmentCopied') : t('orderDetail.fulfillmentCopy') }}</span>
                        </Button>
                      </div>
                    </div>
                    <div v-if="child.fulfillment" class="mt-2 space-y-2.5">
                      <div class="flex flex-wrap gap-x-4 gap-y-1 text-[13px] leading-[19px] text-ink-secondary">
                        <span>{{ t('orderDetail.fulfillmentType') }}：<strong class="font-semibold text-foreground">{{ fulfillmentTypeLabelText(child.fulfillment.type) }}</strong></span>
                        <span>{{ t('orderDetail.fulfillmentStatus') }}：<strong class="font-semibold text-foreground">{{ fulfillmentStatusLabelText(child.fulfillment.status) }}</strong></span>
                      </div>
                      <div v-if="isFulfillmentTruncated(child.fulfillment)" class="space-y-2.5">
                        <div class="text-sm font-medium text-ink-secondary">{{ t('orderDetail.fulfillmentTotalLines', { count: child.fulfillment.payload_line_count }) }}</div>
                        <div class="rounded-[10px] border border-warning/35 bg-warning-soft px-3.5 py-2.5 text-xs font-medium text-warning">
                          {{ t('orderDetail.fulfillmentTruncatedHint') }}
                        </div>
                        <div class="yunyou-code-vault">
                          <div
                            data-yy-code
                            tabindex="0"
                            role="region"
                            :aria-label="t('orderDetail.childFulfillmentTitle')"
                            class="max-h-48 overflow-y-auto"
                          >{{ child.fulfillment.payload }}</div>
                        </div>
                      </div>
                      <div
                        v-else-if="fulfillmentDeliveryLines(child.fulfillment).length"
                        class="yunyou-code-vault"
                      >
                        <div data-yy-code class="space-y-1 [white-space:normal]">
                          <div
                            v-for="(line, index) in fulfillmentDeliveryLines(child.fulfillment)"
                            :key="`child-fulfillment-${child.id}-${index}`"
                            class="whitespace-pre-wrap"
                          >{{ line }}</div>
                        </div>
                      </div>
                      <div
                        v-else-if="child.fulfillment.payload"
                        class="yunyou-code-vault"
                      >
                        <div data-yy-code>{{ child.fulfillment.payload }}</div>
                      </div>
                      <div v-if="child.fulfillment.status === 'delivered' && instructionBlocks(child.items).length" class="mt-3 space-y-3">
                        <div
                          v-for="(block, bi) in instructionBlocks(child.items)"
                          :key="`guest-child-inst-${child.id}-${bi}`"
                          class="rounded-[10px] border border-info/30 bg-info-soft p-4"
                        >
                          <div class="mb-2 flex items-center gap-2 text-sm font-semibold text-info">
                            <Info class="h-4 w-4 shrink-0" :stroke-width="2" aria-hidden="true" />
                            <span>{{ t('orderDetail.instructionsTitle') }}</span>
                          </div>
                          <div class="theme-prose prose prose-sm max-w-none [overflow-wrap:anywhere]" v-html="block.html"></div>
                        </div>
                      </div>
                    </div>
                    <div v-else class="mt-2 text-sm text-muted-foreground">{{ t('orderDetail.childFulfillmentEmpty') }}</div>
                  </div>

                  <!-- Child Items -->
                  <div class="mt-5 border-t border-dashed border-[var(--yy-rule)] pt-4">
                    <h4 class="mb-3 text-sm font-bold text-foreground">{{ t('orderDetail.childItemsTitle') }}</h4>
                    <div v-if="child.items && child.items.length" class="divide-y divide-dashed divide-[var(--yy-rule)]">
                      <div
                        v-for="(item, cidx) in child.items"
                        :key="cidx"
                        class="flex flex-col gap-3 py-3.5 first:pt-0 last:pb-0 text-sm text-ink-secondary sm:flex-row sm:items-start sm:justify-between sm:gap-4"
                      >
                        <div class="flex min-w-0 items-start gap-3">
                          <div class="h-14 w-14 shrink-0 overflow-hidden rounded-[9px] bg-muted theme-img-edge sm:h-16 sm:w-16">
                            <SmartImage
                              :src="orderItemImage(item)"
                              :alt="getLocalizedText(item.title)"
                              img-class="h-full w-full object-cover"
                            />
                          </div>
                          <div class="min-w-0">
                            <div class="font-semibold text-foreground [overflow-wrap:anywhere]">{{ getLocalizedText(item.title) }}</div>
                            <div class="mt-1 flex flex-wrap gap-x-3 gap-y-0.5 text-xs text-ink-secondary">
                              <span>{{ t('orderDetail.quantityLabel') }}：<span class="font-mono tabular-nums">{{ item.quantity }}</span></span>
                              <span v-if="orderItemSkuText(item)" class="text-muted-foreground [overflow-wrap:anywhere]">{{ t('orderDetail.itemSkuLabel') }}：{{ orderItemSkuText(item) }}</span>
                            </div>
                            <div class="mt-1 text-xs text-muted-foreground">
                              {{ t('orderDetail.itemFulfillmentLabel') }}：{{ fulfillmentTypeLabelText(item.fulfillment_type) }}
                            </div>
                            <div v-if="item.tags && item.tags.length" class="mt-2 flex flex-wrap gap-1.5">
                              <Badge v-for="(tag, index) in item.tags" :key="index" variant="neutral" size="xs">{{ tag }}</Badge>
                            </div>
                            <div
                              v-if="manualSubmissionRows(item.manual_form_submission, item.manual_form_schema_snapshot).length"
                              class="mt-3 rounded-[10px] border border-border bg-secondary p-3 text-xs text-ink-secondary"
                            >
                              <div class="mb-2 font-semibold text-foreground">{{ t('orderDetail.manualSubmissionTitle') }}</div>
                              <div class="grid grid-cols-1 gap-x-4 gap-y-1.5 sm:grid-cols-2">
                                <div
                                  v-for="row in manualSubmissionRows(item.manual_form_submission, item.manual_form_schema_snapshot)"
                                  :key="row.key"
                                  class="[overflow-wrap:anywhere]"
                                >
                                  <span class="font-medium text-foreground">{{ row.label }}</span>：<span>{{ row.value }}</span>
                                </div>
                              </div>
                            </div>
                          </div>
                        </div>
                        <div class="shrink-0 space-y-1 text-start text-xs text-ink-secondary sm:text-end">
                          <div>
                            {{ t('orderDetail.unitPriceLabel') }}：<span class="font-mono tabular-nums whitespace-nowrap text-foreground">{{ formatMoney(item.original_unit_price, order.currency) }}</span>
                          </div>
                          <div>
                            {{ t('orderDetail.totalPriceLabel') }}：<span class="font-mono tabular-nums whitespace-nowrap text-foreground">{{ formatMoney(item.original_total_price, order.currency) }}</span>
                          </div>
                          <div v-if="hasDiscountAmount(item.coupon_discount_amount)">
                            {{ t('orderDetail.couponDiscountLabel') }}：<span class="font-mono tabular-nums whitespace-nowrap text-danger">{{ formatDiscountMoney(item.coupon_discount_amount, order.currency) }}</span>
                          </div>
                          <div v-if="hasDiscountAmount(item.promotion_discount_amount)">
                            {{ t('orderDetail.promotionDiscountLabel') }}：<span class="font-mono tabular-nums whitespace-nowrap text-danger">{{ formatDiscountMoney(item.promotion_discount_amount, order.currency) }}</span>
                          </div>
                          <div v-if="hasDiscountAmount(item.member_discount_amount)">
                            {{ t('orderDetail.memberDiscountLabel') }}：<span class="font-mono tabular-nums whitespace-nowrap text-warning">{{ formatDiscountMoney(item.member_discount_amount, order.currency) }}</span>
                          </div>
                          <div v-if="hasItemDiscount(item)" class="font-medium text-danger">
                            {{ t('orderDetail.itemDiscountTotalLabel') }}：<span class="font-mono tabular-nums whitespace-nowrap">{{ formatItemDiscountTotal(item, order.currency) }}</span>
                          </div>
                          <div class="pt-0.5 text-sm font-semibold text-foreground">
                            {{ t('orderDetail.itemPaidAmountLabel') }}：<span class="font-mono tabular-nums whitespace-nowrap">{{ formatItemPaidAmount(item, order.currency) }}</span>
                          </div>
                        </div>
                      </div>
                    </div>
                    <div v-else class="text-sm text-muted-foreground">{{ t('orderDetail.noItems') }}</div>
                  </div>

                  <!-- Child Amount Breakdown (light surface) -->
                  <div class="mt-4 rounded-[10px] border border-border bg-secondary p-3.5 md:p-4">
                    <OrderAmountDetails :order="child" :fallback-currency="order.currency" />
                  </div>
                </article>
              </section>

              <!-- Top-Level Order Items -->
              <section class="yunyou-ticket-panel">
                <div class="yunyou-segment">
                  <h2 class="mb-4 text-[16px] font-bold leading-[22px] text-foreground md:text-[18px] md:leading-[25px]">
                    <span class="yunyou-kicker" data-heading>{{ t('orderDetail.itemsTitle') }}</span>
                  </h2>
                  <div v-if="order.items && order.items.length > 0" class="divide-y divide-dashed divide-[var(--yy-rule)]">
                    <div
                      v-for="(item, idx) in order.items"
                      :key="idx"
                      class="flex flex-col gap-3 py-4 first:pt-0 last:pb-0 sm:flex-row sm:items-start sm:justify-between sm:gap-4"
                    >
                      <div class="flex min-w-0 items-start gap-3.5">
                        <div class="h-14 w-14 shrink-0 overflow-hidden rounded-[9px] bg-muted theme-img-edge sm:h-16 sm:w-16">
                          <SmartImage
                            :src="orderItemImage(item)"
                            :alt="getLocalizedText(item.title)"
                            img-class="h-full w-full object-cover"
                          />
                        </div>
                        <div class="min-w-0">
                          <div class="font-semibold text-foreground [overflow-wrap:anywhere]">{{ getLocalizedText(item.title) }}</div>
                          <div class="mt-1 flex flex-wrap gap-x-3 gap-y-0.5 text-xs text-ink-secondary">
                            <span>{{ t('orderDetail.quantityLabel') }}：<span class="font-mono tabular-nums">{{ item.quantity }}</span></span>
                            <span v-if="orderItemSkuText(item)" class="text-muted-foreground [overflow-wrap:anywhere]">{{ t('orderDetail.itemSkuLabel') }}：{{ orderItemSkuText(item) }}</span>
                          </div>
                          <div class="mt-1 text-xs text-muted-foreground">
                            {{ t('orderDetail.itemFulfillmentLabel') }}：{{ fulfillmentTypeLabelText(item.fulfillment_type) }}
                          </div>
                          <div v-if="item.tags && item.tags.length" class="mt-2 flex flex-wrap gap-1.5">
                            <Badge v-for="(tag, index) in item.tags" :key="index" variant="neutral" size="xs">{{ tag }}</Badge>
                          </div>
                          <div
                            v-if="manualSubmissionRows(item.manual_form_submission, item.manual_form_schema_snapshot).length"
                            class="mt-3 rounded-[10px] border border-border bg-secondary p-3 text-xs text-ink-secondary"
                          >
                            <div class="mb-2 font-semibold text-foreground">{{ t('orderDetail.manualSubmissionTitle') }}</div>
                            <div class="grid grid-cols-1 gap-x-4 gap-y-1.5 sm:grid-cols-2">
                              <div
                                v-for="row in manualSubmissionRows(item.manual_form_submission, item.manual_form_schema_snapshot)"
                                :key="row.key"
                                class="[overflow-wrap:anywhere]"
                              >
                                <span class="font-medium text-foreground">{{ row.label }}</span>：<span>{{ row.value }}</span>
                              </div>
                            </div>
                          </div>
                        </div>
                      </div>
                      <div class="shrink-0 space-y-1 text-start text-xs text-ink-secondary sm:text-end">
                        <div>
                          {{ t('orderDetail.unitPriceLabel') }}：<span class="font-mono tabular-nums whitespace-nowrap text-foreground">{{ formatMoney(item.original_unit_price, order.currency) }}</span>
                        </div>
                        <div>
                          {{ t('orderDetail.totalPriceLabel') }}：<span class="font-mono tabular-nums whitespace-nowrap text-foreground">{{ formatMoney(item.original_total_price, order.currency) }}</span>
                        </div>
                        <div v-if="hasDiscountAmount(item.coupon_discount_amount)">
                          {{ t('orderDetail.couponDiscountLabel') }}：<span class="font-mono tabular-nums whitespace-nowrap text-danger">{{ formatDiscountMoney(item.coupon_discount_amount, order.currency) }}</span>
                        </div>
                        <div v-if="hasDiscountAmount(item.promotion_discount_amount)">
                          {{ t('orderDetail.promotionDiscountLabel') }}：<span class="font-mono tabular-nums whitespace-nowrap text-danger">{{ formatDiscountMoney(item.promotion_discount_amount, order.currency) }}</span>
                        </div>
                        <div v-if="hasDiscountAmount(item.wholesale_discount_amount)">
                          {{ t('orderDetail.wholesaleDiscountLabel') }}：<span class="font-mono tabular-nums whitespace-nowrap text-success">{{ formatDiscountMoney(item.wholesale_discount_amount, order.currency) }}</span>
                        </div>
                        <div v-if="hasDiscountAmount(item.member_discount_amount)">
                          {{ t('orderDetail.memberDiscountLabel') }}：<span class="font-mono tabular-nums whitespace-nowrap text-warning">{{ formatDiscountMoney(item.member_discount_amount, order.currency) }}</span>
                        </div>
                        <div v-if="hasItemDiscount(item)" class="font-medium text-danger">
                          {{ t('orderDetail.itemDiscountTotalLabel') }}：<span class="font-mono tabular-nums whitespace-nowrap">{{ formatItemDiscountTotal(item, order.currency) }}</span>
                        </div>
                        <div class="pt-0.5 text-sm font-semibold text-foreground">
                          {{ t('orderDetail.itemPaidAmountLabel') }}：<span class="font-mono tabular-nums whitespace-nowrap">{{ formatItemPaidAmount(item, order.currency) }}</span>
                        </div>
                      </div>
                    </div>
                  </div>
                  <div v-else class="text-sm text-muted-foreground">{{ t('orderDetail.noItems') }}</div>
                </div>
              </section>

              <!-- Refund Records -->
              <section v-if="showRefundRecordsCard" class="yunyou-ticket-panel">
                <div class="yunyou-segment">
                  <h2 class="mb-4 text-[16px] font-bold leading-[22px] text-foreground md:text-[18px] md:leading-[25px]">
                    <span class="yunyou-kicker" data-heading>{{ t('orderDetail.refundRecordsTitle') }}</span>
                  </h2>
                  <div
                    v-if="refundRecords.length > 0"
                    tabindex="0"
                    role="region"
                    :aria-label="t('orderDetail.refundRecordsTitle')"
                    class="overflow-x-auto rounded-[10px] border border-border"
                  >
                    <Table>
                      <TableHeader>
                        <TableRow class="bg-secondary">
                          <TableHead class="px-4">{{ t('orderDetail.refundRecordTime') }}</TableHead>
                          <TableHead class="px-4 text-end">{{ t('orderDetail.refundRecordAmount') }}</TableHead>
                          <TableHead class="px-4">{{ t('orderDetail.refundRecordReason') }}</TableHead>
                        </TableRow>
                      </TableHeader>
                      <TableBody>
                        <TableRow v-for="(record, idx) in refundRecords" :key="`refund-record-row-${idx}`">
                          <TableCell class="px-4 font-mono text-xs tabular-nums whitespace-nowrap text-ink-secondary">
                            {{ formatDate(record.created_at) }}
                          </TableCell>
                          <TableCell class="px-4 text-end font-mono text-sm font-semibold tabular-nums whitespace-nowrap text-foreground">
                            {{ formatMoney(record.amount, record.currency || order.currency) }}
                          </TableCell>
                          <TableCell class="px-4 text-xs text-ink-secondary whitespace-pre-wrap [overflow-wrap:anywhere]">
                            {{ refundReasonText(record.remark) }}
                          </TableCell>
                        </TableRow>
                      </TableBody>
                    </Table>
                  </div>
                  <div v-else class="text-sm text-muted-foreground">{{ t('orderDetail.refundRecordsEmpty') }}</div>
                </div>
              </section>
            </div>

            <!-- Right Sidebar: Deep-Pine Amount Stub & Timeline (no cancel or account controls for guests) -->
            <aside
              v-else
              :ref="setSummaryRef"
              class="min-w-0 space-y-[var(--yy-space)] lg:col-start-2 lg:row-start-1"
              :class="isSummarySticky ? 'lg:sticky lg:top-24' : ''"
            >
              <section class="yunyou-stub">
                <h2 class="mb-4 text-[16px] font-bold leading-[22px] md:text-[18px] md:leading-[25px]">
                  <span class="yunyou-kicker" data-heading>{{ t('orderDetail.amountTitle') }}</span>
                </h2>
                <div
                  tabindex="0"
                  role="region"
                  :aria-label="t('orderDetail.amountTitle')"
                  class="max-w-full overflow-x-auto rounded-sm"
                >
                  <OrderAmountDetails :order="order" />
                </div>
                <div v-if="order.status === 'pending_payment'" class="yunyou-cut pt-0" data-notch>
                  <Button
                    type="button"
                    data-yy-action="gold"
                    class="yy-submit"
                    :disabled="checkingPayment"
                    @click="goToPayment"
                  >
                    {{ t('orders.payNow') }}
                  </Button>
                </div>
              </section>

              <section v-if="showTimeCard" class="yunyou-ticket-panel">
                <div class="yunyou-segment">
                  <h2 class="mb-4 text-[16px] font-bold leading-[22px] text-foreground md:text-[18px] md:leading-[25px]">
                    <span class="yunyou-kicker" data-heading>{{ t('orderDetail.timeTitle') }}</span>
                  </h2>
                  <dl class="space-y-[11px] text-sm">
                    <div class="flex items-baseline justify-between gap-3">
                      <dt class="min-w-0 text-[13px] leading-[19px] text-ink-secondary">{{ t('orderDetail.createdAtLabel') }}</dt>
                      <dd class="shrink-0 text-end font-mono text-xs tabular-nums whitespace-nowrap text-foreground">
                        {{ formatDate(order.created_at) }}
                      </dd>
                    </div>
                    <div v-if="order.paid_at" class="flex items-baseline justify-between gap-3">
                      <dt class="min-w-0 text-[13px] leading-[19px] text-ink-secondary">{{ t('orderDetail.paidAtLabel') }}</dt>
                      <dd class="shrink-0 text-end font-mono text-xs tabular-nums whitespace-nowrap text-foreground">
                        {{ formatDate(order.paid_at) }}
                      </dd>
                    </div>
                    <div v-if="order.expires_at" class="flex items-baseline justify-between gap-3">
                      <dt class="min-w-0 text-[13px] leading-[19px] text-ink-secondary">{{ t('orderDetail.expiresAtLabel') }}</dt>
                      <dd class="shrink-0 text-end font-mono text-xs tabular-nums whitespace-nowrap text-foreground">
                        {{ formatDate(order.expires_at) }}
                      </dd>
                    </div>
                    <div v-if="order.canceled_at" class="flex items-baseline justify-between gap-3">
                      <dt class="min-w-0 text-[13px] leading-[19px] text-ink-secondary">{{ t('orderDetail.canceledAtLabel') }}</dt>
                      <dd class="shrink-0 text-end font-mono text-xs tabular-nums whitespace-nowrap text-foreground">
                        {{ formatDate(order.canceled_at) }}
                      </dd>
                    </div>
                  </dl>
                </div>
              </section>
            </aside>
          </template>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, useId, watch, type ComponentPublicInstance } from 'vue'
import OrderAmountDetails from '../components/order/OrderAmountDetails.vue'
import { orderDisplayAmount } from '../utils/orderAmounts'
import { copyText } from '@/utils/clipboard'
import { ArrowLeft, AtSign, Copy, Check, Download, Info } from 'lucide-vue-next'
import { useI18n } from 'vue-i18n'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import EmptyState from '../components/EmptyState.vue'
import SmartImage from '../components/SmartImage.vue'
import { useGuestOrderDetail } from '../composables/useGuestOrderDetail'

const { t } = useI18n()
const uid = useId()

const {
  goToPayment, checkingPayment,
  order, authError, auth, viewState, handleAuthSubmit, clearAuth,
  fulfillmentDownloading, handleDownloadFulfillment,
  statusLabel, statusVariant, fulfillmentTypeLabelText, fulfillmentStatusLabelText,
  formatDate, getLocalizedText, formatMoney, formatDiscountMoney, hasDiscountAmount,
  refundReasonText, showRefundRecordsCard, refundRecords, showTimeCard,
  orderItemImage, orderItemSkuText, manualSubmissionRows,
  hasItemDiscount, formatItemDiscountTotal, formatItemPaidAmount, resolvedChildStatus,
  fulfillmentDeliveryLines, instructionBlocks, isFulfillmentTruncated,
  fulfillmentCopied, handleCopyFulfillment,
} = useGuestOrderDetail()

const layoutPanes = computed<Array<'main' | 'summary'>>(() =>
  order.value?.status === 'pending_payment' ? ['summary', 'main'] : ['main', 'summary'],
)

const copiedNoKey = ref<string | null>(null)
const copyNoErrorKey = ref<string | null>(null)
let copyNoTimer: ReturnType<typeof setTimeout> | null = null
let copyNoRequestSeq = 0

const hasOrderNo = (value: unknown) => String(value ?? '').trim().length > 0
const childOrderNoId = (child: any, index: string | number) => `${uid}-child-order-no-${child?.id ?? index}`
const childCopyKey = (child: any, index: string | number) => `child-${child?.id ?? index}`

const resetOrderNoCopyState = () => {
  copyNoRequestSeq += 1
  if (copyNoTimer) {
    clearTimeout(copyNoTimer)
    copyNoTimer = null
  }
  copiedNoKey.value = null
  copyNoErrorKey.value = null
}

const handleCopyOrderNo = async (key: string, rawValue: unknown) => {
  const value = String(rawValue ?? '').trim()
  if (!value) return
  const seq = ++copyNoRequestSeq
  if (copyNoTimer) {
    clearTimeout(copyNoTimer)
    copyNoTimer = null
  }
  copiedNoKey.value = null
  copyNoErrorKey.value = null
  try {
    await copyText(value)
    if (seq !== copyNoRequestSeq) return
    copiedNoKey.value = key
    copyNoTimer = setTimeout(() => {
      if (seq !== copyNoRequestSeq) return
      copiedNoKey.value = null
      copyNoTimer = null
    }, 1500)
  } catch {
    if (seq !== copyNoRequestSeq) return
    copyNoErrorKey.value = key
  }
}

const copyFeedbackText = (key: string) => {
  if (copiedNoKey.value === key) return t('payment.copied')
  if (copyNoErrorKey.value === key) return t('payment.copyFailed')
  return ''
}

const copyFeedbackClass = (key: string) => {
  if (copiedNoKey.value === key) {
    return 'inline-flex items-center rounded-sm bg-success-soft px-2 py-0.5 text-xs font-semibold text-success'
  }
  if (copyNoErrorKey.value === key) {
    return 'inline-flex items-center rounded-sm border border-danger/30 bg-danger-soft px-2 py-0.5 text-xs font-semibold text-danger'
  }
  return 'sr-only'
}

watch(
  () => [viewState.value, order.value?.order_no],
  () => {
    resetOrderNoCopyState()
  },
)

const summaryRef = ref<HTMLElement | null>(null)
const isSummarySticky = ref(false)
let summaryResizeObserver: ResizeObserver | null = null

const setSummaryRef = (el: Element | ComponentPublicInstance | null) => {
  summaryRef.value = el instanceof HTMLElement ? el : null
}

const updateSummarySticky = () => {
  if (typeof window === 'undefined' || !summaryRef.value) {
    isSummarySticky.value = false
    return
  }
  const height = summaryRef.value.getBoundingClientRect().height
  isSummarySticky.value = height > 0 && height + 96 + 24 <= window.innerHeight
}

watch(
  summaryRef,
  (el) => {
    summaryResizeObserver?.disconnect()
    summaryResizeObserver = null
    if (el && typeof ResizeObserver !== 'undefined') {
      summaryResizeObserver = new ResizeObserver(updateSummarySticky)
      summaryResizeObserver.observe(el)
    }
    updateSummarySticky()
  },
  { flush: 'post' },
)

onMounted(() => {
  window.addEventListener('resize', updateSummarySticky, { passive: true })
  updateSummarySticky()
})

onUnmounted(() => {
  resetOrderNoCopyState()
  summaryResizeObserver?.disconnect()
  summaryResizeObserver = null
  window.removeEventListener('resize', updateSummarySticky)
})
</script>
