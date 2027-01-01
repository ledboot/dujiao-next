<template>
  <div class="min-h-screen bg-background pt-[76px] pb-12 text-foreground md:pt-24 md:pb-16">
    <div class="theme-container">
      <header class="yunyou-ticket-panel mb-[var(--yy-space)]">
        <div class="yunyou-header-band flex min-h-[104px] flex-wrap items-center justify-between gap-4 md:min-h-[120px]">
          <div class="min-w-0">
            <h1 class="min-w-0 text-[24px] font-extrabold leading-[31px] tracking-[-0.02em] text-foreground text-balance [overflow-wrap:anywhere] md:text-[32px] md:leading-[40px]">
              <span class="yunyou-kicker" data-heading>{{ t('payment.title') }}</span>
            </h1>
            <p class="mt-1.5 text-[14px] leading-[22px] text-ink-secondary text-pretty">{{ t('payment.subtitle') }}</p>
          </div>
          <router-link
            :to="backLink"
            data-yy-action="soft"
            class="inline-flex min-h-11 shrink-0 items-center rounded-[10px] px-3 text-sm font-semibold text-leaf transition-colors"
          >
            {{ t('payment.backToOrders') }}
          </router-link>
        </div>
        <span class="yunyou-tape" aria-hidden="true" />
      </header>

      <CheckoutSteps class="mb-[var(--yy-space)]" current-step="payment" />

      <PaymentCountdown
        v-if="showCountdown && !orderExpired && !orderCanceled"
        class="mb-[var(--yy-space)]"
        :text="countdownText"
        :expired="countdownExpired"
      />

      <!-- Loading Skeleton -->
      <div v-if="loading" aria-busy="true" class="space-y-[var(--yy-space)]">
        <div class="yunyou-ticket-panel yunyou-segment space-y-4">
          <div class="flex items-center justify-between gap-4">
            <div class="space-y-2">
              <div class="h-5 w-40 rounded-sm theme-skeleton" aria-hidden="true"></div>
              <div class="h-3.5 w-56 rounded-sm theme-skeleton" aria-hidden="true"></div>
            </div>
            <div class="h-7 w-24 rounded-sm theme-skeleton" aria-hidden="true"></div>
          </div>
          <div class="grid grid-cols-1 gap-6 border-t border-dashed border-[var(--yy-rule)] pt-4 lg:grid-cols-[minmax(0,1fr)_320px] xl:grid-cols-[minmax(0,1fr)_384px]">
            <div class="space-y-3">
              <div class="mx-auto h-[224px] w-[224px] rounded-[12px] theme-skeleton lg:mx-0" aria-hidden="true"></div>
              <div class="h-3.5 w-48 rounded-sm theme-skeleton" aria-hidden="true"></div>
            </div>
            <div class="space-y-3">
              <div class="h-4 w-24 rounded-sm theme-skeleton" aria-hidden="true"></div>
              <div class="h-4 w-32 rounded-sm theme-skeleton" aria-hidden="true"></div>
              <div class="h-4 w-28 rounded-sm theme-skeleton" aria-hidden="true"></div>
            </div>
          </div>
        </div>
      </div>

      <!-- Guest Auth Form -->
      <section
        v-else-if="showGuestAuthForm"
        class="yunyou-ticket-panel yunyou-segment max-w-[448px]"
      >
        <h2 class="text-[16px] font-bold leading-[22px] text-foreground md:text-[18px] md:leading-[25px]">
          <span class="yunyou-kicker" data-heading>{{ t('payment.guestAuthTitle') }}</span>
        </h2>
        <p class="mt-1.5 text-[14px] leading-[22px] text-ink-secondary text-pretty">{{ t('payment.guestAuthHint') }}</p>
        <form class="mt-4 space-y-4" @submit.prevent="handleGuestAuthSubmit">
          <div class="grid grid-cols-1 gap-4">
            <div class="min-w-0 space-y-1.5">
              <label for="payment-guest-email" class="flex items-center gap-1.5 text-[14px] font-semibold leading-[20px] text-foreground">
                <AtSign class="h-4 w-4 shrink-0 text-muted-foreground" :stroke-width="1.75" aria-hidden="true" />
                <span>{{ t('classic.guestEmail') }}</span>
              </label>
              <Input
                id="payment-guest-email"
                v-model="guestAuth.email"
                type="email"
                autocomplete="email"
                class="classic:h-auto classic:min-h-[46px] classic:rounded-[9px] classic:border-[var(--yy-control)] classic:px-3 classic:text-base classic:md:text-sm"
                :placeholder="t('guestOrders.emailPlaceholder')"
              />
            </div>
            <div class="min-w-0 space-y-1.5">
              <label for="payment-guest-password" class="block text-[14px] font-semibold leading-[20px] text-foreground">
                {{ t('classic.guestPassword') }}
              </label>
              <Input
                id="payment-guest-password"
                v-model="guestAuth.order_password"
                type="password"
                autocomplete="current-password"
                class="classic:h-auto classic:min-h-[46px] classic:rounded-[9px] classic:border-[var(--yy-control)] classic:px-3 classic:text-base classic:md:text-sm"
                :placeholder="t('guestOrders.passwordPlaceholder')"
              />
            </div>
          </div>
          <Alert v-if="guestAuthError" variant="destructive">
            <AlertDescription>{{ guestAuthError }}</AlertDescription>
          </Alert>
          <Button type="submit" class="min-h-[46px] w-full font-semibold sm:w-auto">
            {{ t('payment.guestAuthSubmit') }}
          </Button>
        </form>
      </section>

      <!-- Order Not Found -->
      <EmptyState
        v-else-if="!order"
        icon="alert"
        :title="t('payment.orderNotFound')"
        :action-label="t('payment.backToOrders')"
        :action-to="backLink"
      />

      <!-- Result View (QR / Redirect) -->
      <div v-else-if="showResultView" class="space-y-[var(--yy-space)]">
        <section class="yunyou-ticket-panel yunyou-segment">
          <div class="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
            <div class="min-w-0">
              <h2 class="text-[18px] font-bold leading-[25px] text-foreground text-balance">
                <span class="yunyou-kicker" data-heading>{{ paymentResultTitle }}</span>
              </h2>
              <p class="mt-1.5 text-[14px] leading-[22px] text-ink-secondary text-pretty">{{ paymentGuideTip }}</p>
              <div class="mt-2 text-xs leading-[19px] text-muted-foreground">
                {{ t('payment.methodLabel') }}：<span class="font-semibold text-foreground">{{ resultChannelName }}</span>
              </div>
            </div>
            <div class="flex flex-wrap items-center gap-2.5">
              <Button type="button" variant="outline" data-yy-action="soft" :disabled="loading" @click="handleRefresh">
                {{ t('payment.refreshStatus') }}
              </Button>
              <Button type="button" variant="secondary" data-yy-action="soft" @click="handleChangePaymentMethod">
                {{ t('payment.changeMethod') }}
              </Button>
            </div>
          </div>
        </section>

        <div class="grid grid-cols-1 gap-6 lg:grid-cols-[minmax(0,1fr)_320px] xl:grid-cols-[minmax(0,1fr)_384px] lg:items-start">
          <div class="min-w-0 space-y-[var(--yy-space)]">
            <div
              v-if="showQRCode"
              class="yunyou-ticket-panel yunyou-segment flex flex-col items-center justify-center text-center"
            >
              <CryptoPaymentDetailsCard
                v-if="hasCryptoPaymentDetails"
                class="mb-5"
                :details="cryptoPaymentDetails"
                :wallet-address="cryptoWalletAddress"
                :copied="walletAddressCopied"
                @copy="handleCopyWalletAddress"
              />
              <div class="mb-4 text-sm font-semibold text-foreground">{{ paymentGuideTitle }}</div>
              <div class="mx-auto flex aspect-square w-[min(100%,200px)] items-center justify-center rounded-[12px] border border-[var(--yy-edge)] bg-white p-3 shadow-[0_0_0_4px_var(--yy-mint)] sm:w-[min(100%,224px)]">
                <img :src="qrImageUrl" :alt="t('classic.paymentQr')" class="h-full w-full object-contain" />
              </div>
              <div v-if="qrUsingPayLinkFallback" class="mt-4 text-xs leading-[19px] text-ink-secondary">
                {{ t('payment.qrFallbackHint') }}
              </div>
              <Pay502AmountNotice v-if="showPay502AmountNotice" :amount="payableAmountDisplay" />
              <CryptoPaymentNotice v-if="showQRCode && hasCryptoPaymentDetails" />
            </div>

            <div v-else class="space-y-[var(--yy-space)]">
              <div class="yunyou-stub">
                <div data-yy-label class="text-sm font-medium">{{ t('payment.openPayLink') }}</div>
                <div class="yunyou-cut" data-notch>
                  <div class="flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-center">
                    <Button
                      type="button"
                      variant="default"
                      size="lg"
                      data-yy-action="gold"
                      class="w-full sm:w-auto"
                      :disabled="payLinkDisabled"
                      @click="handleOpenPayLink"
                    >
                      <ExternalLink class="h-4 w-4" aria-hidden="true" />
                      {{ t('payment.openPayLink') }}
                    </Button>
                    <Button
                      type="button"
                      variant="outline"
                      size="lg"
                      data-yy-action="inverse"
                      class="w-full sm:w-auto"
                      :disabled="payLinkDisabled"
                      @click="handleCopyPayLink"
                    >
                      <Copy class="h-4 w-4" aria-hidden="true" />
                      {{ t('payment.copyPayLink') }}
                    </Button>
                  </div>
                </div>
              </div>

              <div
                v-if="copied || openedPayWindow || showTelegramPayHint"
                class="yunyou-ticket-panel yunyou-segment space-y-2 text-xs leading-[19px]"
              >
                <div v-if="copied" role="status" class="font-semibold text-success">
                  {{ t('payment.copied') }}
                </div>
                <div v-if="openedPayWindow" role="status" class="font-medium text-success">
                  {{ payLinkOpenedTip }}
                </div>
                <div v-if="showTelegramPayHint" class="text-ink-secondary">
                  {{ t('payment.telegramExternalHint') }}
                </div>
              </div>
            </div>
          </div>

          <div class="min-w-0 space-y-[var(--yy-space)]">
            <div class="yunyou-ticket-panel p-4 md:p-5">
              <div class="text-xs font-medium text-muted-foreground">{{ t('payment.orderNo') }}</div>
              <div class="mt-1 min-w-0 max-w-full font-mono text-sm font-semibold text-foreground [overflow-wrap:anywhere]">
                <bdi>{{ order.order_no }}</bdi>
              </div>
              <div class="mt-3 space-y-2 border-t border-dashed border-[var(--yy-rule)] pt-3 text-xs">
                <div class="flex items-baseline justify-between gap-3">
                  <span class="text-muted-foreground">{{ t('payment.orderStatus') }}</span>
                  <span class="font-semibold text-foreground">{{ statusLabel(order.status) }}</span>
                </div>
                <div class="flex items-baseline justify-between gap-3">
                  <span class="text-muted-foreground">{{ t('payment.methodLabel') }}</span>
                  <span class="text-end font-semibold text-foreground [overflow-wrap:anywhere]">{{ resultChannelName }}</span>
                </div>
              </div>
            </div>

            <PaymentAmountBreakdown
              :order="order"
              :payment-result="paymentResult"
              :customer-fee-applied="customerFeeApplied"
              :customer-fee-amount-display="customerFeeAmountDisplay"
              :payable-amount-display="payableAmountDisplay"
              :wallet-paid-display="paymentWalletPaidDisplay"
              :online-pay-display="paymentOnlinePayDisplay"
              :polling-active="pollingActive"
              :format-money="formatMoney"
              :format-discount-money="formatDiscountMoney"
              :has-discount-amount="hasDiscountAmount"
            />

            <div
              v-if="paymentResult.expires_at"
              class="yunyou-ticket-panel px-4 py-3 text-xs leading-[19px] text-ink-secondary"
            >
              {{ t('payment.expiresAt') }}：<span class="font-mono font-medium tabular-nums whitespace-nowrap text-foreground">{{ formatDate(paymentResult.expires_at) }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Expired or Canceled View -->
      <div v-else-if="orderExpired || orderCanceled" class="space-y-[var(--yy-space)]">
        <section class="yunyou-ticket-panel">
          <div class="yunyou-segment">
            <div class="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
              <div class="min-w-0">
                <div class="flex flex-wrap items-center gap-2.5">
                  <h2 class="text-[18px] font-bold leading-[25px] text-foreground">
                    <span class="yunyou-kicker" data-heading>{{ orderCanceled ? t('payment.orderCanceled') : t('payment.orderExpired') }}</span>
                  </h2>
                  <Badge :variant="orderCanceled ? 'neutral' : 'danger'" size="sm">
                    {{ statusLabel(order.status) }}
                  </Badge>
                </div>
                <p class="mt-2 font-mono text-sm text-ink-secondary [overflow-wrap:anywhere]">
                  <bdi>{{ order.order_no }}</bdi>
                </p>
                <div
                  v-if="order.created_at || order.expires_at"
                  class="mt-1.5 flex flex-wrap gap-x-4 gap-y-1 text-xs leading-[19px] text-muted-foreground [overflow-wrap:anywhere]"
                >
                  <span v-if="order.created_at">
                    {{ t('orderDetail.createdAtLabel') }}：<span class="font-mono tabular-nums">{{ formatDate(order.created_at) }}</span>
                  </span>
                  <span v-if="order.expires_at">
                    {{ t('payment.expiresAt') }}：<span class="font-mono tabular-nums">{{ formatDate(order.expires_at) }}</span>
                  </span>
                </div>
              </div>
              <div class="flex flex-wrap items-center gap-2">
                <Button as-child variant="outline" data-yy-action="soft" class="font-semibold">
                  <router-link :to="backLink">
                    {{ t('payment.backToOrders') }}
                  </router-link>
                </Button>
              </div>
            </div>
          </div>
          <div class="yunyou-segment yunyou-cut" data-notch>
            <dl class="grid grid-cols-1 gap-3 text-sm sm:grid-cols-2 lg:grid-cols-4">
              <div class="rounded-[10px] border border-[var(--yy-edge)] bg-[var(--ui-bg-soft)] p-3.5">
                <dt class="text-xs font-medium text-muted-foreground">{{ t('payment.orderNo') }}</dt>
                <dd class="mt-1 font-mono text-sm font-semibold text-foreground [overflow-wrap:anywhere]">
                  <bdi>{{ order.order_no }}</bdi>
                </dd>
              </div>
              <div
                class="rounded-[10px] border p-3.5"
                :class="orderCanceled
                  ? 'border-[var(--yy-edge)] bg-[var(--ui-bg-soft)]'
                  : 'border-danger/35 bg-danger-soft'"
              >
                <dt class="text-xs font-medium" :class="orderCanceled ? 'text-muted-foreground' : 'text-danger'">
                  {{ t('payment.orderStatus') }}
                </dt>
                <dd class="mt-1 font-semibold" :class="orderCanceled ? 'text-foreground' : 'text-danger'">
                  {{ statusLabel(order.status) }}
                </dd>
              </div>
              <div class="rounded-[10px] border border-[var(--yy-edge)] bg-[var(--ui-bg-soft)] p-3.5">
                <dt class="text-xs font-medium text-muted-foreground">{{ t('orderDetail.amountPayable') }}</dt>
                <dd class="mt-1 font-mono font-semibold tabular-nums whitespace-nowrap text-foreground">
                  {{ formatMoney(orderPayableAmount(order), order.currency) }}
                </dd>
              </div>
              <div class="rounded-[10px] border border-[var(--yy-edge)] bg-[var(--ui-bg-soft)] p-3.5">
                <dt class="text-xs font-medium text-muted-foreground">{{ t('orderDetail.amountTotal') }}</dt>
                <dd class="mt-1 font-mono font-semibold tabular-nums whitespace-nowrap text-foreground">
                  {{ formatMoney(orderPaidAmount(order), order.currency) }}
                </dd>
              </div>
            </dl>
          </div>
        </section>
      </div>

      <!-- Normal Cashier View -->
      <div
        v-else
        class="grid grid-cols-1 gap-6 lg:grid-cols-[minmax(0,1fr)_320px] xl:grid-cols-[minmax(0,1fr)_384px] lg:items-start"
      >
        <div class="min-w-0 space-y-[var(--yy-space)]">
          <!-- Order Info & Amount Breakdown -->
          <section class="yunyou-ticket-panel">
            <div class="yunyou-segment">
              <h2 class="mb-4 text-[16px] font-bold leading-[22px] text-foreground md:text-[18px] md:leading-[25px]">
                <span class="yunyou-kicker" data-heading>{{ t('payment.orderInfo') }}</span>
              </h2>
              <div class="flex flex-col gap-4 md:flex-row md:items-start md:justify-between">
                <div class="min-w-0">
                  <div class="text-xs font-medium text-muted-foreground">{{ t('payment.orderNo') }}</div>
                  <div class="mt-1 font-mono text-base font-bold text-foreground [overflow-wrap:anywhere]">
                    <bdi>{{ order.order_no }}</bdi>
                  </div>
                  <div class="mt-2 text-xs leading-[19px] text-ink-secondary [overflow-wrap:anywhere]">
                    {{ t('orderDetail.createdAtLabel') }}：<span class="font-mono tabular-nums whitespace-nowrap">{{ formatDate(order.created_at) }}</span>
                  </div>
                  <div v-if="order.expires_at" class="mt-1 text-xs leading-[19px] text-ink-secondary [overflow-wrap:anywhere]">
                    {{ t('payment.expiresAt') }}：<span class="font-mono tabular-nums whitespace-nowrap">{{ formatDate(order.expires_at) }}</span>
                  </div>
                </div>
                <div class="w-full rounded-[10px] border border-[var(--yy-edge)] bg-[var(--ui-bg-soft)] p-4 md:w-auto md:min-w-[260px]">
                  <div class="text-xs font-medium text-muted-foreground md:text-end">{{ t('payment.payableAmountLabel') }}</div>
                  <div class="mt-1 font-mono text-2xl font-bold tabular-nums whitespace-nowrap text-foreground md:text-end">
                    {{ payableAmountDisplay }}
                  </div>
                  <dl class="mt-3 space-y-2 border-t border-dashed border-[var(--yy-rule)] pt-3 text-xs">
                    <div class="flex items-baseline justify-between gap-4">
                      <dt class="text-ink-secondary">{{ t('orderDetail.amountSubtotal') }}</dt>
                      <dd class="font-mono font-semibold tabular-nums whitespace-nowrap text-foreground">
                        {{ formatMoney(orderSubtotalAmount(order), order.currency) }}
                      </dd>
                    </div>
                    <div v-if="showBalanceOption && useBalance" class="flex items-baseline justify-between gap-4">
                      <dt class="text-ink-secondary">{{ t('payment.walletDeductLabel') }}</dt>
                      <dd class="font-mono font-medium tabular-nums whitespace-nowrap text-foreground">
                        {{ expectedWalletPaidDisplay }}
                      </dd>
                    </div>
                    <div v-if="showBalanceOption && useBalance" class="flex items-baseline justify-between gap-4">
                      <dt class="text-ink-secondary">{{ t('payment.onlinePayLabel') }}</dt>
                      <dd class="font-mono font-medium tabular-nums whitespace-nowrap text-foreground">
                        {{ expectedOnlinePayDisplay }}
                      </dd>
                    </div>
                    <div class="flex items-baseline justify-between gap-4 border-t border-dashed border-[var(--yy-rule)] pt-2">
                      <dt class="text-ink-secondary">{{ t('payment.orderStatus') }}</dt>
                      <dd class="font-semibold text-foreground">{{ statusLabel(order.status) }}</dd>
                    </div>
                  </dl>
                </div>
              </div>
            </div>

            <div class="yunyou-segment yunyou-cut" data-notch>
              <dl class="space-y-[11px] text-sm">
                <div class="flex items-baseline justify-between gap-3">
                  <dt class="min-w-0 text-ink-secondary">{{ t('orderDetail.amountOriginal') }}</dt>
                  <dd class="shrink-0 font-mono font-medium tabular-nums whitespace-nowrap text-foreground">
                    {{ formatMoney(order.original_amount, order.currency) }}
                  </dd>
                </div>
                <div class="flex items-baseline justify-between gap-3">
                  <dt class="min-w-0 text-ink-secondary">{{ t('orderDetail.amountDiscount') }}</dt>
                  <dd
                    class="shrink-0 font-mono font-medium tabular-nums whitespace-nowrap"
                    :class="hasDiscountAmount(order.discount_amount) ? 'text-danger' : 'text-foreground'"
                  >
                    {{ formatDiscountMoney(order.discount_amount, order.currency) }}
                  </dd>
                </div>
                <div class="flex items-baseline justify-between gap-3">
                  <dt class="min-w-0 text-ink-secondary">{{ t('orderDetail.promotionDiscountLabel') }}</dt>
                  <dd
                    class="shrink-0 font-mono font-medium tabular-nums whitespace-nowrap"
                    :class="hasDiscountAmount(order.promotion_discount_amount) ? 'text-danger' : 'text-foreground'"
                  >
                    {{ formatDiscountMoney(order.promotion_discount_amount, order.currency) }}
                  </dd>
                </div>
                <div
                  v-if="hasDiscountAmount(order.wholesale_discount_amount)"
                  class="flex items-baseline justify-between gap-3 rounded-[10px] border border-success/30 bg-success-soft px-3 py-2"
                >
                  <dt class="min-w-0 font-medium text-success">{{ t('orderDetail.amountWholesaleDiscount') }}</dt>
                  <dd class="shrink-0 font-mono font-semibold tabular-nums whitespace-nowrap text-success">
                    {{ formatDiscountMoney(order.wholesale_discount_amount, order.currency) }}
                  </dd>
                </div>
              </dl>

              <div v-if="pollingActive" role="status" class="mt-3 text-xs leading-[19px] text-ink-secondary">
                {{ t('payment.pollingHint') }}
              </div>
            </div>
          </section>

          <!-- Order Items -->
          <section
            v-if="orderItems.length"
            class="yunyou-ticket-panel yunyou-segment"
          >
            <h2 class="mb-4 text-[16px] font-bold leading-[22px] text-foreground md:text-[18px] md:leading-[25px]">
              <span class="yunyou-kicker" data-heading>{{ t('payment.itemsTitle') }}</span>
            </h2>
            <div class="text-sm">
              <div
                v-for="(item, idx) in orderItems"
                :key="idx"
                class="flex flex-col gap-2 py-[14px] first:pt-0 last:pb-0 md:flex-row md:items-center md:justify-between"
                :class="Number(idx) > 0 ? 'border-t border-dashed border-[var(--yy-rule)]' : ''"
              >
                <div class="min-w-0">
                  <div class="text-[15px] font-bold leading-[21px] text-foreground [overflow-wrap:anywhere]">{{ getLocalizedText(item.title) }}</div>
                  <div class="mt-1 text-xs leading-[19px] text-ink-secondary">
                    {{ t('orderDetail.quantityLabel') }}：<span class="font-mono tabular-nums">{{ item.quantity }}</span>
                    <span class="mx-2 text-border">|</span>
                    {{ t('orderDetail.itemFulfillmentLabel') }}：{{ fulfillmentTypeLabelText(item.fulfillment_type) }}
                  </div>
                  <div v-if="orderItemSkuText(item)" class="mt-1 text-xs leading-[19px] text-muted-foreground [overflow-wrap:anywhere]">
                    {{ t('orderDetail.itemSkuLabel') }}：{{ orderItemSkuText(item) }}
                  </div>
                </div>
                <div class="shrink-0 text-xs text-ink-secondary md:text-end">
                  {{ t('orderDetail.totalPriceLabel') }}：<span class="font-mono text-sm font-semibold tabular-nums whitespace-nowrap text-foreground">{{ formatMoney(item.total_price, order.currency) }}</span>
                </div>
              </div>
            </div>
          </section>

          <!-- Payment Channels & Wallet Balance -->
          <section class="yunyou-ticket-panel yunyou-segment">
            <h2 class="mb-4 text-[16px] font-bold leading-[22px] text-foreground md:text-[18px] md:leading-[25px]">
              <span class="yunyou-kicker" data-heading>{{ t('payment.channelTitle') }}</span>
            </h2>
            <div v-if="!configReady" class="text-sm text-muted-foreground">
              {{ t('common.loading') }}
            </div>
            <div v-else>
              <div
                v-if="showBalanceOption"
                class="mb-4 rounded-[10px] border border-[var(--yy-edge)] bg-[var(--ui-bg-soft)] p-4"
              >
                <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                  <div>
                    <div class="text-xs text-muted-foreground">{{ t('payment.walletBalanceLabel') }}</div>
                    <div class="mt-1 font-mono text-base font-bold tabular-nums whitespace-nowrap text-foreground">
                      {{ walletLoading ? t('common.loading') : walletBalanceDisplay }}
                    </div>
                  </div>
                  <label class="inline-flex min-h-11 cursor-pointer items-center gap-2 text-sm font-medium text-foreground">
                    <input v-model="useBalance" type="checkbox" class="h-4 w-4 shrink-0 accent-primary" :disabled="walletOnlyPayment" />
                    <span>{{ t('payment.useBalance') }}</span>
                  </label>
                </div>
                <div v-if="walletOnlyPayment" class="mt-2.5 text-xs font-medium text-warning">
                  {{ t('payment.walletOnlyHint') }}
                </div>
                <div v-if="useBalance" class="mt-2.5 space-y-1 text-xs text-ink-secondary">
                  <div>
                    {{ t('payment.walletDeductLabel') }}：<span class="font-mono font-semibold tabular-nums whitespace-nowrap text-foreground">{{ expectedWalletPaidDisplay }}</span>
                  </div>
                  <div v-if="!walletOnlyPayment">
                    {{ t('payment.onlinePayLabel') }}：<span class="font-mono font-semibold tabular-nums whitespace-nowrap text-foreground">{{ expectedOnlinePayDisplay }}</span>
                  </div>
                  <div v-if="walletOnlyPayment && expectedOnlinePayCents > 0" class="font-medium text-warning">
                    {{ t('payment.walletInsufficientHint') }}
                  </div>
                </div>
              </div>

              <div
                v-if="cachedPayment"
                class="mb-4 space-y-2.5 rounded-[10px] border border-warning/40 bg-warning-soft p-4 text-sm text-foreground"
              >
                <div class="font-bold text-warning">{{ t('payment.cachedTitle') }}</div>
                <div class="text-ink-secondary">
                  {{ t('payment.cachedHint', { channel: cachedChannelName }) }}
                </div>
                <div class="flex flex-wrap items-center gap-3 pt-1">
                  <Button type="button" variant="outline" size="sm" data-yy-action="soft" class="font-semibold" @click="restoreCachedPayment">
                    {{ t('payment.useCached') }}
                  </Button>
                  <span class="text-xs text-ink-secondary">
                    {{ t('payment.cachedCreateHint') }}
                  </span>
                </div>
              </div>

              <PaymentChannelSelector
                v-if="!walletOnlyPayment"
                :channels="channels"
                :model-value="selectedChannelId"
                :show-balance-option="showBalanceOption"
                :is-channel-disabled-for-amount="isChannelDisabledForAmount"
                :channel-amount-limit-hint="channelAmountLimitHint"
                @update:model-value="selectedChannelId = $event"
              />
            </div>
          </section>

          <!-- Inline Payment Result -->
          <section
            v-if="paymentResult"
            class="yunyou-ticket-panel yunyou-segment"
          >
            <h2 class="mb-4 text-[16px] font-bold leading-[22px] text-foreground md:text-[18px] md:leading-[25px]">
              <span class="yunyou-kicker" data-heading>{{ t('payment.infoTitle') }}</span>
            </h2>
            <dl class="space-y-2 text-sm text-ink-secondary">
              <div>{{ t('payment.methodLabel') }}：<span class="font-medium text-foreground">{{ resultChannelName }}</span></div>
              <div>{{ t('payment.interactionLabel') }}：<span class="font-medium text-foreground">{{ interactionLabel }}</span></div>
              <div v-if="paymentResult.expires_at">
                {{ t('payment.expiresAt') }}：<span class="font-mono tabular-nums whitespace-nowrap text-foreground">{{ formatDate(paymentResult.expires_at) }}</span>
              </div>
            </dl>

            <div
              v-if="showQRCode && hasCryptoPaymentDetails"
              class="mt-5 flex flex-col items-center rounded-[12px] border border-[var(--yy-edge)] bg-[var(--ui-bg-soft)] p-4 text-center sm:p-6"
            >
              <CryptoPaymentDetailsCard
                class="mb-5"
                :details="cryptoPaymentDetails"
                :wallet-address="cryptoWalletAddress"
                :copied="walletAddressCopied"
                @copy="handleCopyWalletAddress"
              />
              <div class="mb-1 text-sm font-semibold text-foreground">{{ paymentGuideTitle }}</div>
              <div class="mb-4 text-xs text-ink-secondary">{{ paymentGuideTip }}</div>
              <div class="mx-auto flex aspect-square w-[min(100%,200px)] items-center justify-center rounded-[12px] border border-[var(--yy-edge)] bg-white p-3 shadow-[0_0_0_4px_var(--yy-mint)] sm:w-[min(100%,224px)]">
                <img :src="qrImageUrl" :alt="t('classic.paymentQr')" class="h-full w-full object-contain" />
              </div>
              <div v-if="qrUsingPayLinkFallback" class="mt-4 text-xs text-ink-secondary">
                {{ t('payment.qrFallbackHint') }}
              </div>
              <Pay502AmountNotice v-if="showPay502AmountNotice" :amount="payableAmountDisplay" />
              <CryptoPaymentNotice />
              <div v-if="paymentResult.pay_url" class="mt-4 flex flex-wrap items-center justify-center gap-2.5">
                <Button type="button" variant="outline" size="sm" data-yy-action="soft" class="font-semibold" :disabled="payLinkDisabled" @click="handleCopyPayLink">
                  <Copy class="h-4 w-4" aria-hidden="true" />
                  {{ t('payment.copyPayLink') }}
                </Button>
                <span v-if="copied" role="status" class="text-xs font-semibold text-success">{{ t('payment.copied') }}</span>
              </div>
            </div>
            <div v-else-if="showQRCode" class="mt-5 grid grid-cols-1 items-center gap-6 md:grid-cols-[auto_minmax(0,1fr)]">
              <div class="mx-auto flex aspect-square w-[min(100%,200px)] items-center justify-center rounded-[12px] border border-[var(--yy-edge)] bg-white p-3 shadow-[0_0_0_4px_var(--yy-mint)] sm:w-[min(100%,224px)] md:mx-0">
                <img :src="qrImageUrl" :alt="t('classic.paymentQr')" class="h-full w-full object-contain" />
              </div>
              <div class="min-w-0 space-y-3 text-sm text-ink-secondary">
                <div class="font-semibold text-foreground">{{ paymentGuideTitle }}</div>
                <div>{{ paymentGuideTip }}</div>
                <div v-if="qrUsingPayLinkFallback" class="text-xs text-muted-foreground">
                  {{ t('payment.qrFallbackHint') }}
                </div>
                <Pay502AmountNotice v-if="showPay502AmountNotice" :amount="payableAmountDisplay" />
                <div v-if="paymentResult.pay_url" class="flex flex-wrap items-center gap-2.5 pt-2">
                  <Button type="button" variant="outline" size="sm" data-yy-action="soft" class="font-semibold" :disabled="payLinkDisabled" @click="handleCopyPayLink">
                    <Copy class="h-4 w-4" aria-hidden="true" />
                    {{ t('payment.copyPayLink') }}
                  </Button>
                  <span v-if="copied" role="status" class="text-xs font-semibold text-success">{{ t('payment.copied') }}</span>
                </div>
              </div>
            </div>

            <div v-if="showPayLink" class="mt-6 flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-center">
              <Button type="button" variant="default" size="lg" class="w-full font-semibold sm:w-auto" :disabled="payLinkDisabled" @click="handleOpenPayLink">
                <ExternalLink class="h-4 w-4" aria-hidden="true" />
                {{ t('payment.openPayLink') }}
              </Button>
              <Button type="button" variant="outline" size="lg" data-yy-action="soft" class="w-full font-semibold sm:w-auto" :disabled="payLinkDisabled" @click="handleCopyPayLink">
                <Copy class="h-4 w-4" aria-hidden="true" />
                {{ t('payment.copyPayLink') }}
              </Button>
              <div v-if="showTelegramPayHint" class="text-xs text-ink-secondary">
                {{ t('payment.telegramExternalHint') }}
              </div>
            </div>
          </section>
        </div>

        <!-- Sticky Action Sidebar -->
        <aside
          ref="summaryRef"
          class="min-w-0 space-y-[var(--yy-space)]"
          :class="isSummarySticky ? 'lg:sticky lg:top-24' : ''"
        >
          <div class="yunyou-ticket-panel p-4 md:p-5">
            <h2 class="mb-4 text-[16px] font-bold leading-[22px] text-foreground md:text-[18px] md:leading-[25px]">
              <span class="yunyou-kicker" data-heading>{{ t('payment.actionTitle') }}</span>
            </h2>
            <Alert
              v-if="paymentAlert"
              :variant="pageAlertVariant(paymentAlert.level)"
              :class="['mb-4', pageAlertToneClass(paymentAlert.level)]"
            >
              <AlertDescription>{{ paymentAlert.message }}</AlertDescription>
            </Alert>

            <div
              v-if="selectedChannel"
              class="rounded-[10px] border border-success/30 bg-success-soft p-3 text-xs font-semibold text-success"
            >
              {{ t('payment.methodLabel') }}：{{ selectedChannelName }}
            </div>
            <div
              v-else-if="!requiresOnlineChannel && !orderExpired && !orderCanceled"
              class="rounded-[10px] border border-success/30 bg-success-soft p-3 text-xs font-semibold text-success"
            >
              {{ t('payment.walletPayOnly') }}
            </div>
            <div
              v-else-if="walletOnlyPayment && expectedOnlinePayCents > 0 && !orderExpired && !orderCanceled"
              class="rounded-[10px] border border-warning/35 bg-warning-soft p-3 text-xs font-medium text-warning"
            >
              {{ t('payment.walletInsufficientHint') }}
            </div>
            <div
              v-else-if="!walletOnlyPayment && requiresOnlineChannel && !orderExpired && !orderCanceled"
              class="rounded-[10px] border border-warning/35 bg-warning-soft p-3 text-xs font-medium text-warning"
            >
              {{ t('payment.selectChannelError') }}
            </div>
          </div>

          <div class="yunyou-stub">
            <div class="min-w-0">
              <span class="yunyou-kicker">
                {{ selectedChannel ? selectedChannelName : (!requiresOnlineChannel ? t('payment.walletPayOnly') : t('payment.actionTitle')) }}
              </span>
            </div>

            <div class="yunyou-cut" data-notch>
              <div class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1.5">
                <span data-yy-label class="text-sm font-medium">{{ t('payment.payableAmountLabel') }}</span>
                <div
                  tabindex="0"
                  role="region"
                  :aria-label="t('payment.payableAmountLabel')"
                  class="max-w-full overflow-x-auto rounded-sm"
                >
                  <span data-yy-total class="whitespace-nowrap">
                    {{ payableAmountDisplay }}
                  </span>
                </div>
              </div>
              <Button
                type="button"
                size="lg"
                data-yy-action="gold"
                class="yy-submit"
                :disabled="!canSubmitPayment"
                @click="handlePayment"
              >
                {{ submitting ? t('payment.submitting') : t('payment.submitButton') }}
              </Button>
            </div>
          </div>

          <div class="yunyou-ticket-panel p-3.5 md:p-4">
            <Button
              type="button"
              variant="outline"
              size="lg"
              data-yy-action="soft"
              class="w-full font-semibold"
              :disabled="loading"
              @click="handleRefresh"
            >
              {{ t('payment.refreshStatus') }}
            </Button>
          </div>
        </aside>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from 'vue'
import { orderPaidAmount, orderPayableAmount, orderSubtotalAmount } from '../utils/orderAmounts'
import Pay502AmountNotice from '@/components/payment/Pay502AmountNotice.vue'
import CryptoPaymentDetailsCard from '@/components/payment/CryptoPaymentDetailsCard.vue'
import CryptoPaymentNotice from '@/components/payment/CryptoPaymentNotice.vue'
import { useI18n } from 'vue-i18n'
import { AtSign, Copy, ExternalLink } from 'lucide-vue-next'
import { pageAlertVariant, pageAlertToneClass } from '../utils/alerts'
import PaymentAmountBreakdown from '../components/payment/PaymentAmountBreakdown.vue'
import PaymentCountdown from '../components/payment/PaymentCountdown.vue'
import PaymentChannelSelector from '../components/payment/PaymentChannelSelector.vue'
import EmptyState from '../components/EmptyState.vue'
import CheckoutSteps from '../components/checkout/CheckoutSteps.vue'
import { Input } from '@/components/ui/input'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { usePayment } from '../composables/usePayment'

const { t } = useI18n()

const {
  loading, submitting, order, paymentResult, selectedChannelId, copied, walletAddressCopied,
  openedPayWindow, cachedPayment, guestAuth, guestAuthError, walletLoading, useBalance,
  backLink, showGuestAuthForm, walletOnlyPayment, showBalanceOption, configReady, channels,
  selectedChannel, selectedChannelName, cachedChannelName, resultChannelName, interactionLabel,
  paymentResultTitle, paymentGuideTitle, paymentGuideTip, showPayLink, showTelegramPayHint, payLinkOpenedTip,
  cryptoWalletAddress, cryptoPaymentDetails, hasCryptoPaymentDetails, qrUsingPayLinkFallback, showQRCode, showPay502AmountNotice, qrImageUrl,
  orderExpired, orderCanceled, paymentAlert, countdownExpired, countdownText, showCountdown, showResultView, pollingActive, orderItems,
  customerFeeApplied, customerFeeAmountDisplay, payableAmountDisplay, walletBalanceDisplay,
  expectedWalletPaidDisplay, expectedOnlinePayDisplay, expectedOnlinePayCents, requiresOnlineChannel,
  paymentWalletPaidDisplay, paymentOnlinePayDisplay, isChannelDisabledForAmount, channelAmountLimitHint, canSubmitPayment,
  formatDate, statusLabel, formatMoney, hasDiscountAmount, formatDiscountMoney, getLocalizedText, orderItemSkuText, fulfillmentTypeLabelText,
  handleCopyPayLink,
  payLinkDisabled, handleCopyWalletAddress, handleOpenPayLink, restoreCachedPayment, handleChangePaymentMethod,
  handlePayment, handleGuestAuthSubmit, handleRefresh,
} = usePayment()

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
