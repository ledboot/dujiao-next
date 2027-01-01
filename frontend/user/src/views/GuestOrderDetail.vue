<template>
  <div class="min-h-screen bg-background pt-[76px] pb-12 text-foreground md:pt-24 md:pb-16">
    <div class="theme-container">
      <header class="mb-6 flex flex-wrap items-start justify-between gap-4">
        <div class="min-w-0">
          <h1 class="text-2xl font-bold tracking-[-0.015em] leading-[1.3] text-foreground text-balance [overflow-wrap:anywhere] md:text-[2rem]">
            {{ t('guestOrderDetail.title') }}
          </h1>
          <p class="mt-1.5 text-sm text-ink-secondary text-pretty">{{ t('guestOrderDetail.subtitle') }}</p>
        </div>
        <router-link
          to="/guest/orders"
          class="theme-link inline-flex min-h-11 shrink-0 items-center text-sm font-medium"
        >
          {{ t('guestOrderDetail.backSearch') }}
        </router-link>
      </header>

      <!-- State 1: Auth -->
      <section
        v-if="viewState === 'auth'"
        class="max-w-[448px] rounded-lg border border-border bg-card p-5 text-card-foreground shadow-[var(--ui-shadow-1)] md:p-6"
      >
        <h2 class="text-lg font-bold text-foreground">{{ t('guestOrderDetail.authTitle') }}</h2>
        <p class="mt-1.5 text-sm text-ink-secondary text-pretty">{{ t('guestOrderDetail.authHint') }}</p>
        <form class="mt-5 space-y-4" @submit.prevent="handleAuthSubmit">
          <div class="space-y-2">
            <label for="guest-detail-email" class="flex items-center gap-1.5 text-sm font-semibold text-foreground">
              <AtSign class="h-4 w-4 shrink-0 text-muted-foreground" :stroke-width="1.75" aria-hidden="true" />
              <span>{{ t('classic.guestEmail') }}</span>
            </label>
            <Input
              id="guest-detail-email"
              v-model="auth.email"
              type="email"
              autocomplete="email"
              :placeholder="t('guestOrders.emailPlaceholder')"
            />
          </div>
          <div class="space-y-2">
            <label for="guest-detail-password" class="block text-sm font-semibold text-foreground">
              {{ t('classic.guestPassword') }}
            </label>
            <Input
              id="guest-detail-password"
              v-model="auth.order_password"
              type="password"
              autocomplete="current-password"
              :placeholder="t('guestOrders.passwordPlaceholder')"
            />
          </div>
          <Alert v-if="authError" variant="destructive">
            <AlertDescription>{{ authError }}</AlertDescription>
          </Alert>
          <div class="flex flex-wrap items-center gap-3 pt-1">
            <Button type="submit" class="w-full font-semibold sm:w-auto">
              {{ t('guestOrderDetail.authSubmit') }}
            </Button>
            <Button type="button" variant="ghost" size="sm" class="text-ink-secondary hover:text-foreground" @click="clearAuth">
              {{ t('guestOrderDetail.authClear') }}
            </Button>
          </div>
        </form>
      </section>

      <!-- State 2: Loading -->
      <div v-else-if="viewState === 'loading'" aria-busy="true" class="space-y-6">
        <div class="space-y-4 rounded-lg border border-border bg-card p-5 shadow-[var(--ui-shadow-1)] md:p-6">
          <div class="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
            <div class="space-y-2">
              <div class="h-3.5 w-20 rounded-sm theme-skeleton" aria-hidden="true"></div>
              <div class="h-5 w-56 rounded-sm theme-skeleton" aria-hidden="true"></div>
            </div>
            <div class="h-7 w-24 rounded-sm theme-skeleton" aria-hidden="true"></div>
          </div>
        </div>
        <div class="grid grid-cols-1 gap-6 lg:grid-cols-[minmax(0,1fr)_320px] xl:grid-cols-[minmax(0,1fr)_384px]">
          <div class="h-44 rounded-lg border border-border bg-card p-5 shadow-[var(--ui-shadow-1)]">
            <div class="h-5 w-32 rounded-sm theme-skeleton" aria-hidden="true"></div>
            <div class="mt-4 h-24 w-full rounded-md theme-skeleton" aria-hidden="true"></div>
          </div>
          <div class="h-44 rounded-lg border border-border bg-card p-5 shadow-[var(--ui-shadow-1)]">
            <div class="h-5 w-28 rounded-sm theme-skeleton" aria-hidden="true"></div>
            <div class="mt-4 space-y-2.5">
              <div class="h-4 w-full rounded-sm theme-skeleton" aria-hidden="true"></div>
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
      <div v-else-if="viewState === 'detail' && order" class="space-y-6">
        <!-- Order Header Bar -->
        <section class="rounded-lg border border-border bg-card p-5 text-card-foreground shadow-[var(--ui-shadow-1)] md:p-6">
          <div class="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
            <div class="min-w-0">
              <div class="flex flex-wrap items-center gap-2.5">
                <Badge :variant="statusVariant(order.status)" size="sm">
                  {{ statusLabel(order.status) }}
                </Badge>
                <span class="text-xs font-medium text-muted-foreground">{{ t('orders.orderNo') }}</span>
              </div>
              <div class="mt-2 font-mono text-base font-bold text-foreground min-w-0 max-w-full [overflow-wrap:anywhere] md:text-lg">
                <bdi>{{ order.order_no }}</bdi>
              </div>
              <div class="mt-1.5 text-xs text-ink-secondary">
                {{ t('orderDetail.createdAtLabel') }}：<span class="font-mono tabular-nums whitespace-nowrap">{{ formatDate(order.created_at) }}</span>
              </div>
            </div>

            <div class="flex flex-col gap-3 border-t border-border pt-4 md:items-end md:border-t-0 md:pt-0">
              <div class="flex flex-col items-start md:items-end">
                <span class="text-xs font-medium text-muted-foreground">
                  {{ t(order.paid_at ? 'orderDetail.amountTotal' : 'orderDetail.amountPayable') }}
                </span>
                <span class="mt-0.5 font-mono text-2xl font-bold tabular-nums whitespace-nowrap text-foreground">
                  {{ formatMoney(orderDisplayAmount(order), order.currency) }}
                </span>
              </div>
              <div v-if="order.status === 'pending_payment'" class="flex flex-wrap items-center gap-2.5">
                <Button type="button" :disabled="checkingPayment" @click="goToPayment">
                  {{ t('orders.payNow') }}
                </Button>
              </div>
            </div>
          </div>
        </section>

        <!-- Main Two-Column Content -->
        <div class="grid grid-cols-1 gap-6 lg:grid-cols-[minmax(0,1fr)_320px] xl:grid-cols-[minmax(0,1fr)_384px] lg:items-start">
          <div class="min-w-0 space-y-6">
            <!-- Child Orders -->
            <section
              v-if="order.children && order.children.length > 0"
              class="rounded-lg border border-border bg-card p-5 text-card-foreground shadow-[var(--ui-shadow-1)] md:p-6"
            >
              <h2 class="mb-4 text-lg font-bold text-foreground">{{ t('orderDetail.childOrdersTitle') }}</h2>
              <div class="space-y-4">
                <article
                  v-for="child in order.children"
                  :key="child.id"
                  class="rounded-md border border-border bg-secondary p-4 md:p-5"
                >
                  <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                    <div class="min-w-0">
                      <div class="text-sm font-semibold text-foreground [overflow-wrap:anywhere]">
                        {{ t('orderDetail.childOrderNo') }}：<bdi class="font-mono">{{ child.order_no }}</bdi>
                      </div>
                      <div class="mt-1 text-xs text-ink-secondary">
                        {{ t('orderDetail.childOrderAmount') }}：<span class="font-mono font-semibold tabular-nums whitespace-nowrap text-foreground">{{ formatMoney(orderDisplayAmount(child), child.currency || order.currency) }}</span>
                      </div>
                    </div>
                    <Badge :variant="statusVariant(resolvedChildStatus(child))" size="sm" class="self-start sm:self-auto">
                      {{ statusLabel(resolvedChildStatus(child)) }}
                    </Badge>
                  </div>

                  <div class="mt-4 rounded-md border border-border bg-card p-4">
                    <OrderAmountDetails :order="child" :fallback-currency="order.currency" />
                  </div>

                  <div class="mt-5">
                    <h3 class="mb-3 text-sm font-semibold text-foreground">{{ t('orderDetail.childItemsTitle') }}</h3>
                    <div v-if="child.items && child.items.length" class="divide-y divide-border rounded-md border border-border bg-card px-4">
                      <div
                        v-for="(item, cidx) in child.items"
                        :key="cidx"
                        class="flex flex-col gap-3 py-4 text-sm text-ink-secondary sm:flex-row sm:items-start sm:justify-between sm:gap-4"
                      >
                        <div class="flex min-w-0 items-start gap-3">
                          <div class="h-14 w-14 shrink-0 overflow-hidden rounded-sm bg-muted theme-img-edge sm:h-16 sm:w-16 sm:rounded-md">
                            <SmartImage
                              :src="orderItemImage(item)"
                              :alt="getLocalizedText(item.title)"
                              img-class="h-full w-full object-cover"
                            />
                          </div>
                          <div class="min-w-0">
                            <div class="font-semibold text-foreground [overflow-wrap:anywhere]">{{ getLocalizedText(item.title) }}</div>
                            <div class="mt-1 text-xs text-ink-secondary">
                              {{ t('orderDetail.quantityLabel') }}：<span class="font-mono tabular-nums">{{ item.quantity }}</span>
                            </div>
                            <div v-if="orderItemSkuText(item)" class="mt-1 text-xs text-muted-foreground [overflow-wrap:anywhere]">
                              {{ t('orderDetail.itemSkuLabel') }}：{{ orderItemSkuText(item) }}
                            </div>
                            <div class="mt-1 text-xs text-muted-foreground">
                              {{ t('orderDetail.itemFulfillmentLabel') }}：{{ fulfillmentTypeLabelText(item.fulfillment_type) }}
                            </div>
                            <div v-if="item.tags && item.tags.length" class="mt-2 flex flex-wrap gap-1.5">
                              <Badge v-for="(tag, index) in item.tags" :key="index" variant="neutral" size="xs">{{ tag }}</Badge>
                            </div>
                            <div
                              v-if="manualSubmissionRows(item.manual_form_submission, item.manual_form_schema_snapshot).length"
                              class="mt-3 rounded-md border border-border bg-secondary p-3 text-xs text-ink-secondary"
                            >
                              <div class="mb-2 font-semibold text-foreground">{{ t('orderDetail.manualSubmissionTitle') }}</div>
                              <div
                                v-for="row in manualSubmissionRows(item.manual_form_submission, item.manual_form_schema_snapshot)"
                                :key="row.key"
                                class="mb-1 last:mb-0 [overflow-wrap:anywhere]"
                              >
                                <span class="font-medium text-foreground">{{ row.label }}</span>：<span>{{ row.value }}</span>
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

                  <div class="mt-5">
                    <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
                      <h3 class="text-sm font-semibold text-foreground">{{ t('orderDetail.childFulfillmentTitle') }}</h3>
                      <Button
                        v-if="child.fulfillment?.status === 'delivered'"
                        type="button"
                        variant="outline"
                        size="sm"
                        :class="fulfillmentCopied ? 'border-success/40 bg-success-soft text-success hover:bg-success-soft' : ''"
                        @click="handleCopyFulfillment(child.fulfillment)"
                      >
                        <Check v-if="fulfillmentCopied" class="h-4 w-4" :stroke-width="2" aria-hidden="true" />
                        <Copy v-else class="h-4 w-4" :stroke-width="1.75" aria-hidden="true" />
                        <span>{{ fulfillmentCopied ? t('orderDetail.fulfillmentCopied') : t('orderDetail.fulfillmentCopy') }}</span>
                      </Button>
                    </div>
                    <div v-if="child.fulfillment" class="space-y-2">
                      <div class="flex flex-wrap gap-x-4 gap-y-1 text-sm text-ink-secondary">
                        <span>{{ t('orderDetail.fulfillmentType') }}：<strong class="font-medium text-foreground">{{ fulfillmentTypeLabelText(child.fulfillment.type) }}</strong></span>
                        <span>{{ t('orderDetail.fulfillmentStatus') }}：<strong class="font-medium text-foreground">{{ fulfillmentStatusLabelText(child.fulfillment.status) }}</strong></span>
                      </div>
                      <div v-if="isFulfillmentTruncated(child.fulfillment)" class="mt-3 space-y-2.5">
                        <div class="flex flex-wrap items-center justify-between gap-2">
                          <span class="text-sm text-ink-secondary">{{ t('orderDetail.fulfillmentTotalLines', { count: child.fulfillment.payload_line_count }) }}</span>
                          <Button
                            type="button"
                            variant="default"
                            size="sm"
                            :disabled="fulfillmentDownloading"
                            @click="handleDownloadFulfillment(child.order_no || order.order_no)"
                          >
                            <Download class="h-4 w-4" :stroke-width="1.75" aria-hidden="true" />
                            <span>{{ fulfillmentDownloading ? t('orderDetail.fulfillmentDownloading') : t('orderDetail.fulfillmentDownload') }}</span>
                          </Button>
                        </div>
                        <div class="rounded-md border border-warning/35 bg-warning-soft px-3 py-2 text-xs font-medium text-warning">
                          {{ t('orderDetail.fulfillmentTruncatedHint') }}
                        </div>
                        <div class="max-h-48 overflow-y-auto rounded-md border border-border bg-card p-4 font-mono text-sm text-foreground whitespace-pre-wrap [overflow-wrap:anywhere] select-text">
                          {{ child.fulfillment.payload }}
                        </div>
                      </div>
                      <div
                        v-else-if="fulfillmentDeliveryLines(child.fulfillment).length"
                        class="mt-3 space-y-1 rounded-md border border-border bg-card p-4 font-mono text-sm text-foreground [overflow-wrap:anywhere] select-text"
                      >
                        <div v-for="(line, index) in fulfillmentDeliveryLines(child.fulfillment)" :key="`child-fulfillment-${child.id}-${index}`">{{ line }}</div>
                      </div>
                      <div
                        v-else-if="child.fulfillment.payload"
                        class="mt-3 rounded-md border border-border bg-card p-4 font-mono text-sm text-foreground whitespace-pre-wrap [overflow-wrap:anywhere] select-text"
                      >
                        {{ child.fulfillment.payload }}
                      </div>
                      <div v-if="child.fulfillment.status === 'delivered' && instructionBlocks(child.items).length" class="mt-4 space-y-3">
                        <div
                          v-for="(block, bi) in instructionBlocks(child.items)"
                          :key="`guest-child-inst-${child.id}-${bi}`"
                          class="rounded-md border border-info/30 bg-info-soft p-4"
                        >
                          <div class="mb-2 flex items-center gap-2 text-sm font-semibold text-info">
                            <Info class="h-4 w-4 shrink-0" :stroke-width="2" aria-hidden="true" />
                            <span>{{ t('orderDetail.instructionsTitle') }}</span>
                          </div>
                          <div class="theme-prose prose prose-sm max-w-none [overflow-wrap:anywhere]" v-html="block.html"></div>
                        </div>
                      </div>
                    </div>
                    <div v-else class="text-sm text-muted-foreground">{{ t('orderDetail.childFulfillmentEmpty') }}</div>
                  </div>
                </article>
              </div>
            </section>

            <!-- Top-Level Fulfillment -->
            <section
              v-if="order.fulfillment"
              class="rounded-lg border border-border bg-card p-5 text-card-foreground shadow-[var(--ui-shadow-1)] md:p-6"
            >
              <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
                <h2 class="text-lg font-bold text-foreground">{{ t('orderDetail.fulfillmentTitle') }}</h2>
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
                    :class="fulfillmentCopied ? 'border-success/40 bg-success-soft text-success hover:bg-success-soft' : ''"
                    @click="handleCopyFulfillment(order.fulfillment)"
                  >
                    <Check v-if="fulfillmentCopied" class="h-4 w-4" :stroke-width="2" aria-hidden="true" />
                    <Copy v-else class="h-4 w-4" :stroke-width="1.75" aria-hidden="true" />
                    <span>{{ fulfillmentCopied ? t('orderDetail.fulfillmentCopied') : t('orderDetail.fulfillmentCopy') }}</span>
                  </Button>
                </div>
              </div>
              <div class="flex flex-wrap gap-x-4 gap-y-1 text-sm text-ink-secondary">
                <span>{{ t('orderDetail.fulfillmentType') }}：<strong class="font-medium text-foreground">{{ fulfillmentTypeLabelText(order.fulfillment.type) }}</strong></span>
                <span>{{ t('orderDetail.fulfillmentStatus') }}：<strong class="font-medium text-foreground">{{ fulfillmentStatusLabelText(order.fulfillment.status) }}</strong></span>
              </div>
              <div v-if="isFulfillmentTruncated(order.fulfillment)" class="mt-4 space-y-2.5">
                <div class="text-sm text-ink-secondary">{{ t('orderDetail.fulfillmentTotalLines', { count: order.fulfillment.payload_line_count }) }}</div>
                <div class="rounded-md border border-warning/35 bg-warning-soft px-3 py-2 text-xs font-medium text-warning">
                  {{ t('orderDetail.fulfillmentTruncatedHint') }}
                </div>
                <div class="max-h-64 overflow-y-auto rounded-md border border-border bg-secondary p-4 font-mono text-sm text-foreground whitespace-pre-wrap [overflow-wrap:anywhere] select-text">
                  {{ order.fulfillment.payload }}
                </div>
              </div>
              <div
                v-else-if="fulfillmentDeliveryLines(order.fulfillment).length"
                class="mt-4 space-y-1 rounded-md border border-border bg-secondary p-4 font-mono text-sm text-foreground [overflow-wrap:anywhere] select-text"
              >
                <div v-for="(line, index) in fulfillmentDeliveryLines(order.fulfillment)" :key="`fulfillment-${order.order_no || 'order'}-${index}`">{{ line }}</div>
              </div>
              <div
                v-else
                class="mt-4 rounded-md border border-border bg-secondary p-4 font-mono text-sm text-foreground whitespace-pre-wrap [overflow-wrap:anywhere] select-text"
              >
                {{ order.fulfillment.payload }}
              </div>
              <div v-if="order.fulfillment.status === 'delivered' && instructionBlocks(order.items).length" class="mt-4 space-y-3">
                <div
                  v-for="(block, bi) in instructionBlocks(order.items)"
                  :key="`guest-order-inst-${bi}`"
                  class="rounded-md border border-info/30 bg-info-soft p-4"
                >
                  <div class="mb-2 flex items-center gap-2 text-sm font-semibold text-info">
                    <Info class="h-4 w-4 shrink-0" :stroke-width="2" aria-hidden="true" />
                    <span>{{ t('orderDetail.instructionsTitle') }}</span>
                  </div>
                  <div class="theme-prose prose prose-sm max-w-none [overflow-wrap:anywhere]" v-html="block.html"></div>
                </div>
              </div>
            </section>

            <!-- Top-Level Order Items -->
            <section class="rounded-lg border border-border bg-card p-5 text-card-foreground shadow-[var(--ui-shadow-1)] md:p-6">
              <h2 class="mb-4 text-lg font-bold text-foreground">{{ t('orderDetail.itemsTitle') }}</h2>
              <div v-if="order.items && order.items.length > 0" class="divide-y divide-border">
                <div
                  v-for="(item, idx) in order.items"
                  :key="idx"
                  class="flex flex-col gap-3 py-4 first:pt-0 last:pb-0 sm:flex-row sm:items-start sm:justify-between sm:gap-4"
                >
                  <div class="flex min-w-0 items-start gap-3.5">
                    <div class="h-14 w-14 shrink-0 overflow-hidden rounded-sm bg-muted theme-img-edge sm:h-16 sm:w-16 sm:rounded-md">
                      <SmartImage
                        :src="orderItemImage(item)"
                        :alt="getLocalizedText(item.title)"
                        img-class="h-full w-full object-cover"
                      />
                    </div>
                    <div class="min-w-0">
                      <div class="font-semibold text-foreground [overflow-wrap:anywhere]">{{ getLocalizedText(item.title) }}</div>
                      <div class="mt-1 text-xs text-ink-secondary">
                        {{ t('orderDetail.quantityLabel') }}：<span class="font-mono tabular-nums">{{ item.quantity }}</span>
                      </div>
                      <div v-if="orderItemSkuText(item)" class="mt-1 text-xs text-muted-foreground [overflow-wrap:anywhere]">
                        {{ t('orderDetail.itemSkuLabel') }}：{{ orderItemSkuText(item) }}
                      </div>
                      <div class="mt-1 text-xs text-muted-foreground">
                        {{ t('orderDetail.itemFulfillmentLabel') }}：{{ fulfillmentTypeLabelText(item.fulfillment_type) }}
                      </div>
                      <div v-if="item.tags && item.tags.length" class="mt-2 flex flex-wrap gap-1.5">
                        <Badge v-for="(tag, index) in item.tags" :key="index" variant="neutral" size="xs">{{ tag }}</Badge>
                      </div>
                      <div
                        v-if="manualSubmissionRows(item.manual_form_submission, item.manual_form_schema_snapshot).length"
                        class="mt-3 rounded-md border border-border bg-secondary p-3 text-xs text-ink-secondary"
                      >
                        <div class="mb-2 font-semibold text-foreground">{{ t('orderDetail.manualSubmissionTitle') }}</div>
                        <div
                          v-for="row in manualSubmissionRows(item.manual_form_submission, item.manual_form_schema_snapshot)"
                          :key="row.key"
                          class="mb-1 last:mb-0 [overflow-wrap:anywhere]"
                        >
                          <span class="font-medium text-foreground">{{ row.label }}</span>：<span>{{ row.value }}</span>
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
            </section>

            <!-- Refund Records -->
            <section
              v-if="showRefundRecordsCard"
              class="rounded-lg border border-border bg-card p-5 text-card-foreground shadow-[var(--ui-shadow-1)] md:p-6"
            >
              <h2 class="mb-4 text-lg font-bold text-foreground">{{ t('orderDetail.refundRecordsTitle') }}</h2>
              <div
                v-if="refundRecords.length > 0"
                tabindex="0"
                role="region"
                :aria-label="t('orderDetail.refundRecordsTitle')"
                class="overflow-x-auto rounded-md border border-border"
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
            </section>
          </div>

          <!-- Right Sidebar: Amount Details & Timeline -->
          <aside
            ref="summaryRef"
            class="min-w-0 space-y-6"
            :class="isSummarySticky ? 'lg:sticky lg:top-24' : ''"
          >
            <section class="rounded-lg border border-border bg-card p-5 text-card-foreground shadow-[var(--ui-shadow-1)] md:p-6">
              <h2 class="mb-4 text-lg font-bold text-foreground">{{ t('orderDetail.amountTitle') }}</h2>
              <div
                tabindex="0"
                role="region"
                :aria-label="t('orderDetail.amountTitle')"
                class="max-w-full overflow-x-auto rounded-sm focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
              >
                <OrderAmountDetails :order="order" />
              </div>
            </section>

            <section
              v-if="showTimeCard"
              class="rounded-lg border border-border bg-card p-5 text-card-foreground shadow-[var(--ui-shadow-1)] md:p-6"
            >
              <h2 class="mb-4 text-lg font-bold text-foreground">{{ t('orderDetail.timeTitle') }}</h2>
              <dl class="space-y-3 text-sm">
                <div class="flex items-baseline justify-between gap-4">
                  <dt class="text-ink-secondary">{{ t('orderDetail.createdAtLabel') }}</dt>
                  <dd class="shrink-0 text-end font-mono text-xs tabular-nums whitespace-nowrap text-foreground">
                    {{ formatDate(order.created_at) }}
                  </dd>
                </div>
                <div v-if="order.paid_at" class="flex items-baseline justify-between gap-4">
                  <dt class="text-ink-secondary">{{ t('orderDetail.paidAtLabel') }}</dt>
                  <dd class="shrink-0 text-end font-mono text-xs tabular-nums whitespace-nowrap text-foreground">
                    {{ formatDate(order.paid_at) }}
                  </dd>
                </div>
                <div v-if="order.expires_at" class="flex items-baseline justify-between gap-4">
                  <dt class="text-ink-secondary">{{ t('orderDetail.expiresAtLabel') }}</dt>
                  <dd class="shrink-0 text-end font-mono text-xs tabular-nums whitespace-nowrap text-foreground">
                    {{ formatDate(order.expires_at) }}
                  </dd>
                </div>
                <div v-if="order.canceled_at" class="flex items-baseline justify-between gap-4">
                  <dt class="text-ink-secondary">{{ t('orderDetail.canceledAtLabel') }}</dt>
                  <dd class="shrink-0 text-end font-mono text-xs tabular-nums whitespace-nowrap text-foreground">
                    {{ formatDate(order.canceled_at) }}
                  </dd>
                </div>
              </dl>
            </section>
          </aside>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from 'vue'
import OrderAmountDetails from '../components/order/OrderAmountDetails.vue'
import { orderDisplayAmount } from '../utils/orderAmounts'
import { AtSign, Copy, Check, Download, Info } from 'lucide-vue-next'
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

const summaryRef = ref<HTMLElement | null>(null)
const isSummarySticky = ref(false)
let summaryResizeObserver: ResizeObserver | null = null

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
  summaryResizeObserver?.disconnect()
  summaryResizeObserver = null
  window.removeEventListener('resize', updateSummarySticky)
})
</script>
