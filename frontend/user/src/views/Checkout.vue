<template>
  <div class="min-h-screen bg-background pt-[76px] pb-12 text-foreground md:pt-24 md:pb-16">
    <div class="theme-container">
      <header class="yunyou-ticket-panel mb-[var(--yy-space)]">
        <div class="yunyou-header-band flex min-h-[104px] flex-col justify-center md:min-h-[120px]">
          <h1 class="min-w-0 text-[24px] font-extrabold leading-[31px] tracking-[-0.02em] text-foreground text-balance [overflow-wrap:anywhere] md:text-[32px] md:leading-[40px]">
            <span class="yunyou-kicker" data-heading>{{ t('checkout.title') }}</span>
          </h1>
          <p class="mt-1.5 text-[14px] leading-[22px] text-ink-secondary text-pretty">{{ t('checkout.subtitle') }}</p>
        </div>
        <span class="yunyou-tape" aria-hidden="true" />
      </header>

      <CheckoutSteps
        class="mb-[var(--yy-space)]"
        current-step="checkout"
        :step-keys="isBuyNowMode ? ['checkout', 'payment'] : ['cart', 'checkout', 'payment']"
      />

      <EmptyState
        v-if="cartItems.length === 0"
        icon="cart"
        :title="t('checkout.empty')"
        :action-label="t('checkout.emptyAction')"
        action-to="/products"
      />

      <div
        v-else
        class="grid grid-cols-1 gap-6 lg:grid-cols-[minmax(0,1fr)_320px] xl:grid-cols-[minmax(0,1fr)_384px] lg:items-start"
      >
        <div class="min-w-0 space-y-[var(--yy-space)]">
          <section class="yunyou-ticket-panel yunyou-segment">
            <h2 class="mb-4 text-[16px] font-bold leading-[22px] text-foreground md:text-[18px] md:leading-[25px]">
              <span class="yunyou-kicker" data-heading>{{ t('checkout.itemsTitle') }}</span>
            </h2>
            <div>
              <div
                v-for="(item, idx) in cartItems"
                :key="cartItemKey(item)"
                :class="[
                  idx > 0 ? 'mt-4 border-t border-dashed border-[var(--yy-rule)] pt-4' : '',
                  itemStockExceeded(item) ? 'rounded-[10px] border border-warning/40 bg-warning-soft p-3' : '',
                ]"
              >
                <div class="flex min-w-0 items-start gap-3">
                  <div class="h-14 w-14 shrink-0 overflow-hidden rounded-[9px] bg-muted theme-img-edge md:h-[72px] md:w-[72px]">
                    <SmartImage
                      :src="checkoutItemImage(item)"
                      :alt="getLocalizedText(item.title)"
                      img-class="h-full w-full object-cover"
                    />
                  </div>
                  <div class="flex min-w-0 flex-1 flex-col gap-2.5 sm:flex-row sm:items-start sm:justify-between sm:gap-4">
                    <div class="min-w-0 flex-1">
                      <router-link
                        :to="`/products/${item.slug}`"
                        class="block text-[15px] font-bold leading-[21px] text-foreground transition-colors duration-[var(--ui-duration-fast)] hover:text-leaf [overflow-wrap:anywhere]"
                      >
                        {{ getLocalizedText(item.title) }}
                      </router-link>
                      <div v-if="itemSkuDisplay(item)" class="mt-1 text-xs leading-[19px] text-muted-foreground [overflow-wrap:anywhere]">
                        {{ t('checkout.skuLabel') }}：{{ itemSkuDisplay(item) }}
                      </div>
                      <div class="mt-1 text-xs leading-[19px] text-ink-secondary">
                        {{ t('checkout.quantityLabel') }}：<span class="font-mono font-semibold tabular-nums">{{ item.quantity }}</span>
                      </div>
                      <div
                        v-if="itemStockHint(item)"
                        class="mt-1 text-xs font-medium leading-[19px]"
                        :class="itemStockExceeded(item) ? 'text-warning' : 'text-muted-foreground'"
                      >
                        {{ itemStockHint(item) }}
                      </div>
                    </div>
                    <div class="flex shrink-0 flex-wrap items-baseline gap-x-2.5 gap-y-0.5 sm:flex-col sm:items-end sm:text-end">
                      <span
                        class="inline-flex items-baseline font-mono tabular-nums whitespace-nowrap"
                        :class="checkoutItemHasPriceDiscount(item) ? 'theme-price-promotion' : 'text-foreground'"
                      >
                        <span class="text-[17px] font-bold leading-[22px]">{{ checkoutItemPriceParts(item).integer }}</span>
                        <span class="text-xs font-semibold">{{ checkoutItemPriceParts(item).decimal }}</span>
                        <span class="ml-1 text-xs font-semibold">{{ checkoutItemCurrency }}</span>
                      </span>
                      <span
                        v-if="checkoutItemHasPriceDiscount(item)"
                        class="font-sans text-xs font-medium text-danger"
                      >
                        {{ t('checkout.discountedPriceLabel') }}
                      </span>
                      <span
                        v-if="checkoutItemHasPriceDiscount(item)"
                        class="theme-price-original inline-flex items-baseline text-xs"
                      >
                        <span>{{ checkoutItemOriginalPriceParts(item).integer }}</span>
                        <span>{{ checkoutItemOriginalPriceParts(item).decimal }}</span>
                        <span class="ml-1">{{ checkoutItemCurrency }}</span>
                      </span>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </section>

          <CheckoutManualForm
            :manual-form-products="manualFormProducts"
            v-model="manualFormData"
            :submit-attempted="submitAttempted"
            :get-manual-field-label="getManualFieldLabel"
            :get-manual-field-placeholder="getManualFieldPlaceholder"
            :manual-field-error="manualFieldError"
          />

          <section class="yunyou-ticket-panel">
            <div v-if="!isResellerTenant" class="yunyou-segment">
              <label for="checkout-coupon-code" class="mb-4 block text-[16px] font-bold leading-[22px] text-foreground md:text-[18px] md:leading-[25px]">
                <span class="yunyou-kicker" data-heading>{{ t('checkout.couponTitle') }}</span>
              </label>
              <Input
                id="checkout-coupon-code"
                v-model="couponCode"
                type="text"
                class="classic:h-auto classic:min-h-[46px] classic:rounded-[9px] classic:border-[var(--yy-control)] classic:px-3 classic:text-base classic:md:text-sm"
                :placeholder="t('checkout.couponPlaceholder')"
              />
            </div>

            <div
              class="yunyou-segment"
              :class="!isResellerTenant ? 'yunyou-cut' : ''"
              :data-notch="!isResellerTenant ? '' : undefined"
            >
              <h2 class="text-[16px] font-bold leading-[22px] text-foreground md:text-[18px] md:leading-[25px]">
                <span class="yunyou-kicker" data-heading>{{ t('checkout.invoiceCardTitle') }}</span>
              </h2>
              <p class="mt-1.5 text-[14px] leading-[22px] text-ink-secondary">{{ t('checkout.invoiceCardHint') }}</p>
              <div role="radiogroup" :aria-label="t('checkout.invoiceCardTitle')" class="mt-4 grid grid-cols-1 gap-2.5">
                <label
                  v-for="option in invoiceOptions"
                  :key="option.value"
                  :data-selected="invoiceType === option.value ? 'true' : undefined"
                  class="yy-option-row flex min-h-11 w-full cursor-pointer items-center gap-2.5 rounded-[10px] border px-3.5 py-2.5 text-sm font-medium transition-colors duration-[var(--ui-duration-fast)]"
                  :class="invoiceType === option.value
                    ? 'border-[var(--yy-leaf)] bg-[var(--yy-mint)] font-semibold text-[var(--yy-ink)] shadow-[inset_0_0_0_1px_var(--yy-leaf)]'
                    : 'border-[var(--yy-control)] bg-[var(--yy-panel)] text-ink-secondary'"
                >
                  <input v-model="invoiceType" type="radio" :value="option.value" class="h-4 w-4 shrink-0 accent-primary" />
                  <span class="min-w-0 [overflow-wrap:anywhere]">{{ t(option.label) }}</span>
                </label>
              </div>
              <div v-if="invoiceRequested" class="mt-4 grid grid-cols-1 gap-4 md:grid-cols-2">
                <div class="min-w-0 space-y-1.5">
                  <label for="checkout-invoice-title" class="block text-[14px] font-semibold leading-[20px] text-foreground">
                    {{ t('checkout.invoiceCompanyLabel') }} <span class="text-danger" aria-hidden="true">*</span>
                  </label>
                  <Input
                    id="checkout-invoice-title"
                    v-model="invoiceTitle"
                    type="text"
                    maxlength="200"
                    class="classic:h-auto classic:min-h-[46px] classic:rounded-[9px] classic:border-[var(--yy-control)] classic:px-3 classic:text-base classic:md:text-sm"
                    :placeholder="t('checkout.invoiceCompanyPlaceholder')"
                  />
                </div>
                <div class="min-w-0 space-y-1.5">
                  <label for="checkout-invoice-tax-no" class="block text-[14px] font-semibold leading-[20px] text-foreground">
                    {{ t('checkout.invoiceTaxNoLabel') }} <span class="text-danger" aria-hidden="true">*</span>
                  </label>
                  <Input
                    id="checkout-invoice-tax-no"
                    v-model="invoiceTaxNo"
                    type="text"
                    maxlength="64"
                    class="classic:h-auto classic:min-h-[46px] classic:rounded-[9px] classic:border-[var(--yy-control)] classic:px-3 classic:text-base classic:md:text-sm"
                    :placeholder="t('checkout.invoiceTaxNoPlaceholder')"
                  />
                </div>
                <div class="min-w-0 space-y-1.5 md:col-span-2">
                  <label for="checkout-invoice-email" class="block text-[14px] font-semibold leading-[20px] text-foreground">
                    {{ t('checkout.invoiceEmailLabel') }} <span class="text-danger" aria-hidden="true">*</span>
                  </label>
                  <Input
                    id="checkout-invoice-email"
                    v-model="invoiceEmail"
                    type="email"
                    maxlength="200"
                    class="classic:h-auto classic:min-h-[46px] classic:rounded-[9px] classic:border-[var(--yy-control)] classic:px-3 classic:text-base classic:md:text-sm"
                    :placeholder="t('checkout.invoiceEmailPlaceholder')"
                  />
                </div>
              </div>
            </div>
          </section>

          <section
            v-if="!userAuthStore.isAuthenticated"
            class="yunyou-ticket-panel yunyou-segment space-y-4"
          >
            <h2 class="text-[16px] font-bold leading-[22px] text-foreground md:text-[18px] md:leading-[25px]">
              <span class="yunyou-kicker" data-heading>{{ t('checkout.modeTitle') }}</span>
            </h2>
            <div class="flex flex-wrap gap-2.5">
              <Button
                type="button"
                variant="outline"
                data-yy-action="pill"
                :aria-pressed="checkoutMode === 'guest'"
                class="rounded-full classic:rounded-full px-4"
                @click="checkoutMode = 'guest'"
              >
                {{ t('checkout.guestPurchase') }}
              </Button>
              <Button
                as-child
                variant="outline"
                data-yy-action="pill"
                class="rounded-full classic:rounded-full px-4"
              >
                <router-link to="/auth/login">
                  {{ t('checkout.memberPurchase') }}
                </router-link>
              </Button>
            </div>

            <div v-if="checkoutMode === 'guest'" class="grid grid-cols-1 gap-4 md:grid-cols-2">
              <div class="min-w-0 space-y-1.5">
                <label for="checkout-guest-email" class="flex items-center gap-1.5 text-[14px] font-semibold leading-[20px] text-foreground">
                  <AtSign class="h-4 w-4 shrink-0 text-muted-foreground" :stroke-width="1.75" aria-hidden="true" />
                  <span>{{ t('classic.guestEmail') }}</span>
                </label>
                <Input
                  id="checkout-guest-email"
                  v-model="guestEmail"
                  type="email"
                  autocomplete="email"
                  class="classic:h-auto classic:min-h-[46px] classic:rounded-[9px] classic:border-[var(--yy-control)] classic:px-3 classic:text-base classic:md:text-sm"
                  :placeholder="t('checkout.guestEmailPlaceholder')"
                  :aria-invalid="guestEmail && !guestEmailValid ? 'true' : undefined"
                  :aria-describedby="guestEmail && !guestEmailValid ? 'checkout-guest-email-error' : undefined"
                />
                <p
                  v-if="guestEmail && !guestEmailValid"
                  id="checkout-guest-email-error"
                  role="alert"
                  class="mt-1.5 text-xs font-medium leading-[19px] text-danger"
                >
                  {{ t('error.email_invalid') }}
                </p>
              </div>
              <div class="min-w-0 space-y-1.5">
                <label for="checkout-guest-password" class="block text-[14px] font-semibold leading-[20px] text-foreground">
                  {{ t('classic.guestPassword') }}
                </label>
                <Input
                  id="checkout-guest-password"
                  v-model="guestPassword"
                  type="password"
                  autocomplete="new-password"
                  class="classic:h-auto classic:min-h-[46px] classic:rounded-[9px] classic:border-[var(--yy-control)] classic:px-3 classic:text-base classic:md:text-sm"
                  :placeholder="t('checkout.guestPasswordPlaceholder')"
                />
              </div>
            </div>

            <div v-if="checkoutMode === 'guest' && guestCaptchaEnabled" class="space-y-1.5">
              <p class="text-[14px] font-semibold leading-[20px] text-foreground">{{ t('auth.common.captchaLabel') }}</p>
              <ImageCaptcha
                v-if="captchaProvider === 'image'"
                ref="guestImageCaptchaRef"
                v-model="guestCaptchaPayload"
                :disabled="submitting"
                @config-stale="handleGuestCaptchaConfigStale"
              />
              <TurnstileCaptcha
                v-else-if="captchaProvider === 'turnstile'"
                ref="guestTurnstileRef"
                v-model="guestTurnstileToken"
                :site-key="guestTurnstileSiteKey"
              />
            </div>

            <div
              v-if="checkoutMode === 'guest'"
              class="rounded-[10px] border border-success/30 bg-success-soft p-4 text-sm text-foreground"
            >
              <p class="font-semibold text-success">{{ t('checkout.guestInstructions.title') }}</p>
              <ul class="mt-2 list-disc space-y-1 pl-5 text-ink-secondary">
                <li>{{ t('checkout.guestInstructions.email') }}</li>
                <li>{{ t('checkout.guestInstructions.password') }}</li>
              </ul>
            </div>
          </section>
        </div>

        <aside
          ref="summaryRef"
          class="min-w-0 space-y-[var(--yy-space)]"
          :class="isSummarySticky ? 'lg:sticky lg:top-24' : ''"
        >
          <div class="yunyou-ticket-panel p-4 md:p-5">
            <p class="rounded-[10px] border border-[var(--yy-edge)] bg-[var(--ui-bg-soft)] p-3 text-xs leading-[19px] text-ink-secondary">
              {{ t('checkout.submitHint') }}
            </p>

            <dl class="mt-4 space-y-[11px] text-sm">
              <div class="flex items-baseline justify-between gap-3">
                <dt class="min-w-0 text-ink-secondary">{{ t('checkout.previewOriginal') }}</dt>
                <dd class="shrink-0 text-end font-mono font-medium tabular-nums whitespace-nowrap text-foreground">
                  {{ formatPrice(previewOriginal, previewCurrency) }}
                </dd>
              </div>
              <template v-if="!isResellerTenant">
                <div class="flex items-baseline justify-between gap-3">
                  <dt class="min-w-0 text-ink-secondary">{{ t('checkout.previewCoupon') }}</dt>
                  <dd
                    class="shrink-0 text-end font-mono font-medium tabular-nums whitespace-nowrap"
                    :class="hasPositiveAmount(previewCoupon) ? 'text-danger' : 'text-foreground'"
                  >
                    {{ formatDiscountPrice(previewCoupon, previewCurrency) }}
                  </dd>
                </div>
                <div class="flex items-baseline justify-between gap-3">
                  <dt class="min-w-0 text-ink-secondary">{{ t('checkout.previewPromotion') }}</dt>
                  <dd
                    class="shrink-0 text-end font-mono font-medium tabular-nums whitespace-nowrap"
                    :class="hasPositiveAmount(previewPromotion) ? 'text-danger' : 'text-foreground'"
                  >
                    {{ formatDiscountPrice(previewPromotion, previewCurrency) }}
                  </dd>
                </div>
                <div class="flex items-baseline justify-between gap-3">
                  <dt class="min-w-0 text-ink-secondary">{{ t('checkout.previewWholesale') }}</dt>
                  <dd
                    class="shrink-0 text-end font-mono font-medium tabular-nums whitespace-nowrap"
                    :class="hasPositiveAmount(previewWholesale) ? 'text-success' : 'text-foreground'"
                  >
                    {{ formatDiscountPrice(previewWholesale, previewCurrency) }}
                  </dd>
                </div>
              </template>
              <div v-if="Number(previewMemberDiscount) > 0" class="flex items-baseline justify-between gap-3">
                <dt class="min-w-0 text-ink-secondary">{{ t('checkout.previewMemberDiscount') }}</dt>
                <dd class="shrink-0 text-end font-mono font-medium tabular-nums whitespace-nowrap text-warning">
                  -{{ formatPrice(previewMemberDiscount, previewCurrency) }}
                </dd>
              </div>
              <div v-if="hasPositiveAmount(checkoutFee)" class="flex items-baseline justify-between gap-3">
                <dt class="min-w-0 text-ink-secondary">{{ t('payment.feeAmountLabel') }}</dt>
                <dd class="shrink-0 text-end font-mono font-medium tabular-nums whitespace-nowrap text-warning">
                  {{ formatPrice(checkoutFee, previewCurrency) }}
                </dd>
              </div>
              <div v-if="invoiceRequested" class="flex items-baseline justify-between gap-3">
                <dt class="min-w-0 text-ink-secondary">{{ t('checkout.invoiceFeeAmount') }}</dt>
                <dd class="shrink-0 text-end font-mono font-medium tabular-nums whitespace-nowrap text-foreground">
                  {{ formatPrice(checkoutTax, previewCurrency) }}
                </dd>
              </div>
            </dl>

            <div v-if="previewLoading || couponRefreshing" role="status" class="mt-3 text-xs leading-[19px] text-muted-foreground">
              {{ previewStatusText }}
            </div>
            <Alert
              v-if="checkoutAlert"
              :variant="pageAlertVariant(checkoutAlert.level)"
              :class="['mt-4', pageAlertToneClass(checkoutAlert.level)]"
            >
              <AlertDescription>{{ checkoutAlert.message }}</AlertDescription>
            </Alert>

            <!-- Payment Channel Selection (always on regular elevated card surface) -->
            <div class="mt-5 border-t border-dashed border-[var(--yy-rule)] pt-5">
              <h3 class="mb-3 text-[15px] font-bold leading-[21px] text-foreground">
                <span class="yunyou-kicker" data-heading>{{ t('checkout.paymentMethod') }}</span>
              </h3>

              <!-- Wallet Balance -->
              <div v-if="showBalanceOption" class="mb-3 rounded-[10px] border border-[var(--yy-edge)] bg-[var(--ui-bg-soft)] p-3.5">
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <div>
                    <div class="text-xs text-muted-foreground">{{ t('payment.walletBalanceLabel') }}</div>
                    <div class="mt-0.5 font-mono text-sm font-semibold tabular-nums whitespace-nowrap text-foreground">
                      {{ walletLoading ? t('common.loading') : formatPrice(walletBalance, previewCurrency) }}
                    </div>
                  </div>
                  <label class="inline-flex min-h-11 cursor-pointer items-center gap-2 text-sm font-medium text-foreground">
                    <input v-model="useBalance" type="checkbox" class="h-4 w-4 shrink-0 accent-primary" :disabled="walletOnlyPayment" />
                    <span>{{ t('payment.useBalance') }}</span>
                  </label>
                </div>
                <div v-if="walletOnlyPayment" class="mt-2 text-xs font-medium text-warning">
                  {{ t('payment.walletOnlyHint') }}
                </div>
                <div v-if="useBalance" class="mt-2 space-y-1 text-xs text-ink-secondary">
                  <div class="flex items-baseline justify-between gap-3">
                    <span>{{ t('payment.walletDeductLabel') }}</span>
                    <span class="font-mono font-medium tabular-nums whitespace-nowrap text-foreground">{{ expectedWalletPaidDisplay }}</span>
                  </div>
                  <div v-if="!walletOnlyPayment" class="flex items-baseline justify-between gap-3">
                    <span>{{ t('payment.onlinePayLabel') }}</span>
                    <span class="font-mono font-medium tabular-nums whitespace-nowrap text-foreground">{{ expectedOnlinePayDisplay }}</span>
                  </div>
                  <div v-if="walletOnlyPayment && expectedOnlinePayCents > 0" class="font-medium text-warning">
                    {{ t('payment.walletInsufficientHint') }}
                  </div>
                </div>
              </div>

              <!-- Channel Grid (hidden in wallet-only mode) -->
              <template v-if="!walletOnlyPayment">
                <div
                  v-if="requiresOnlineChannel && paymentChannels.length > 0"
                  class="grid grid-cols-[repeat(auto-fit,minmax(min(100%,168px),1fr))] gap-[10px]"
                >
                  <button
                    v-for="channel in paymentChannels"
                    :key="channel.id"
                    type="button"
                    data-yy-action="choice"
                    :disabled="isChannelDisabledForAmount(channel)"
                    :aria-pressed="selectedChannelId === channel.id && !isChannelDisabledForAmount(channel)"
                    :title="isChannelDisabledForAmount(channel) ? channelAmountLimitHint(channel) : ''"
                    @click="handleSelectChannel(channel)"
                    class="relative min-h-[76px] w-full cursor-pointer rounded-[10px] p-[14px] pr-9 text-left [-webkit-tap-highlight-color:transparent]"
                  >
                    <span
                      v-if="selectedChannelId === channel.id && !isChannelDisabledForAmount(channel)"
                      class="pointer-events-none absolute top-2 right-2 inline-flex size-5 items-center justify-center rounded-full bg-primary text-primary-foreground"
                      aria-hidden="true"
                    >
                      <Check class="h-3.5 w-3.5 shrink-0" :stroke-width="2.25" />
                    </span>
                    <div class="flex min-w-0 items-center gap-2.5">
                      <img
                        v-if="channel.icon"
                        :src="getImageUrl(channel.icon)"
                        alt=""
                        aria-hidden="true"
                        loading="lazy"
                        class="h-7 w-7 shrink-0 rounded-sm object-contain"
                      />
                      <div class="min-w-0 text-[14px] font-[650] leading-[20px] text-inherit [overflow-wrap:anywhere]">
                        {{ channel.name }}
                      </div>
                    </div>
                    <div v-if="channel.fee_policy === 'customer_surcharge'" class="mt-1.5 space-y-0.5 text-[12px] font-medium leading-[18px] text-warning">
                      <div>{{ t('payment.feeLabel') }}：<span class="font-mono tabular-nums">{{ formatChannelFeeRate(channel) }}</span></div>
                      <div>{{ t('payment.fixedFeeLabel') }}：<span class="font-mono tabular-nums">{{ formatChannelFixedFee(channel) }}</span></div>
                    </div>
                    <div v-if="isChannelDisabledForAmount(channel)" class="mt-1.5 text-[12px] font-medium leading-[18px] text-warning">
                      {{ channelAmountLimitHint(channel) }}
                    </div>
                  </button>
                </div>
                <div v-else-if="requiresOnlineChannel && paymentChannels.length === 0" class="rounded-[10px] border border-[var(--yy-edge)] bg-[var(--ui-bg-soft)] px-3 py-2.5 text-xs text-ink-secondary">
                  {{ t('checkout.noPaymentChannels') }}
                </div>
              </template>
              <div v-if="!requiresOnlineChannel" class="mt-2 rounded-[10px] border border-success/30 bg-success-soft px-3 py-2 text-xs font-medium text-success">
                {{ t('checkout.walletCoversAll') }}
              </div>
            </div>
          </div>

          <!-- Deep Pine Standalone Summary Stub & Primary CTA -->
          <div class="yunyou-stub">
            <div class="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1">
              <h2 class="min-w-0 text-[16px] font-bold leading-[22px] text-[var(--yy-light)]">
                <span class="yunyou-kicker" data-heading>{{ t('checkout.submitTitle') }}</span>
              </h2>
              <span data-yy-label class="shrink-0 font-mono text-xs font-semibold tabular-nums whitespace-nowrap">
                {{ t('cart.itemsCount') }}：{{ totalItems }}
              </span>
            </div>

            <div class="yunyou-cut" data-notch>
              <div class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1.5">
                <span data-yy-label class="text-sm font-medium">{{ t('checkout.previewTotal') }}</span>
                <div
                  tabindex="0"
                  role="region"
                  :aria-label="t('checkout.previewTotal')"
                  class="max-w-full overflow-x-auto rounded-sm"
                >
                  <span data-yy-total class="whitespace-nowrap">
                    {{ formatPrice(checkoutPayableTotal, previewCurrency) }}
                  </span>
                </div>
              </div>
              <Button
                type="button"
                size="lg"
                data-yy-action="gold"
                class="yy-submit"
                :disabled="!canSubmit"
                @click="handleSubmit"
              >
                {{ submitting ? t('checkout.submitting') : t('checkout.submitButton') }}
              </Button>
            </div>
          </div>
        </aside>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from 'vue'
import { AtSign, Check } from 'lucide-vue-next'
import { useI18n } from 'vue-i18n'
import { pageAlertVariant, pageAlertToneClass } from '../utils/alerts'
import ImageCaptcha from '../components/captcha/ImageCaptcha.vue'
import TurnstileCaptcha from '../components/captcha/TurnstileCaptcha.vue'
import CheckoutManualForm from '../components/checkout/CheckoutManualForm.vue'
import EmptyState from '../components/EmptyState.vue'
import SmartImage from '../components/SmartImage.vue'
import CheckoutSteps from '../components/checkout/CheckoutSteps.vue'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { useCheckout } from '../composables/useCheckout'

const { t } = useI18n()

const {
  userAuthStore, getLocalizedText, formatPrice, getImageUrl,
  isBuyNowMode, cartItems, totalItems, cartItemKey, checkoutItemImage, itemSkuDisplay,
  itemStockExceeded, itemStockHint,
  checkoutItemCurrency, checkoutItemPriceParts, checkoutItemOriginalPriceParts, checkoutItemHasPriceDiscount,
  manualFormProducts, manualFormData, submitAttempted, getManualFieldLabel, getManualFieldPlaceholder, manualFieldError,
  couponCode, isResellerTenant,
  checkoutMode, guestEmail, guestPassword, guestEmailValid,
  guestCaptchaEnabled, captchaProvider, guestCaptchaPayload, guestTurnstileToken, guestTurnstileSiteKey,
  guestImageCaptchaRef, guestTurnstileRef, handleGuestCaptchaConfigStale,
  invoiceType, invoiceTitle, invoiceTaxNo, invoiceEmail, invoiceRequested, checkoutFee, checkoutTax, checkoutPayableTotal,
  previewCurrency, previewOriginal, previewCoupon, previewPromotion, previewWholesale, previewMemberDiscount,
  previewLoading, couponRefreshing, previewStatusText, hasPositiveAmount, formatDiscountPrice, checkoutAlert,
  showBalanceOption, walletLoading, walletBalance, useBalance, walletOnlyPayment,
  expectedWalletPaidDisplay, expectedOnlinePayDisplay, expectedOnlinePayCents,
  requiresOnlineChannel, paymentChannels, selectedChannelId, isChannelDisabledForAmount, channelAmountLimitHint,
  handleSelectChannel, formatChannelFeeRate, formatChannelFixedFee,
  submitting, canSubmit, handleSubmit,
} = useCheckout()

const invoiceOptions = [
  { value: '', label: 'checkout.invoiceNone' },
  { value: 'general', label: 'checkout.invoiceGeneral' },
  { value: 'special', label: 'checkout.invoiceSpecial' },
]

// 这两个引用仅通过模板字符串 ref 绑定（刷新/重置逻辑在 composable 内），
// vue-tsc 不将字符串模板 ref 计为使用，这里显式标记避免 noUnusedLocals 误报。
void guestImageCaptchaRef
void guestTurnstileRef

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

<style scoped>
.yy-option-row:not([data-selected="true"]):hover {
  border-color: var(--yy-leaf);
  background-color: var(--ui-bg-soft);
}
</style>
