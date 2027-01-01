<template>
  <div class="min-h-screen bg-background pt-[76px] pb-12 text-foreground md:pt-24 md:pb-16">
    <div class="theme-container">
      <header class="mb-6">
        <h1 class="text-2xl font-bold tracking-[-0.015em] leading-[1.3] text-foreground text-balance [overflow-wrap:anywhere] md:text-[2rem]">
          {{ t('checkout.title') }}
        </h1>
        <p class="mt-1.5 text-sm text-ink-secondary text-pretty">{{ t('checkout.subtitle') }}</p>
      </header>

      <CheckoutSteps
        class="mb-6"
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
        <div class="min-w-0 space-y-6">
          <section class="rounded-lg border border-border bg-card p-5 text-card-foreground shadow-[var(--ui-shadow-1)] md:p-6">
            <h2 class="mb-4 text-lg font-bold text-foreground">{{ t('checkout.itemsTitle') }}</h2>
            <div class="space-y-3">
              <div
                v-for="item in cartItems"
                :key="cartItemKey(item)"
                class="rounded-md border p-4"
                :class="itemStockExceeded(item)
                  ? 'border-warning/40 bg-warning-soft'
                  : 'border-border bg-secondary'"
              >
                <div class="flex min-w-0 items-start gap-3.5">
                  <div class="h-14 w-14 shrink-0 overflow-hidden rounded-sm bg-muted theme-img-edge sm:h-20 sm:w-20 sm:rounded-md">
                    <SmartImage
                      :src="checkoutItemImage(item)"
                      :alt="getLocalizedText(item.title)"
                      img-class="h-full w-full object-cover"
                    />
                  </div>
                  <div class="min-w-0 flex-1">
                    <router-link
                      :to="`/products/${item.slug}`"
                      class="block font-semibold leading-[1.4] text-foreground transition-colors duration-[var(--ui-duration-fast)] hover:text-leaf [overflow-wrap:anywhere]"
                    >
                      {{ getLocalizedText(item.title) }}
                    </router-link>
                    <div class="mt-1 text-xs text-ink-secondary">
                      {{ t('checkout.quantityLabel') }}：<span class="font-mono font-semibold tabular-nums">{{ item.quantity }}</span>
                    </div>
                    <div v-if="itemSkuDisplay(item)" class="mt-1 text-xs text-muted-foreground [overflow-wrap:anywhere]">
                      {{ t('checkout.skuLabel') }}：{{ itemSkuDisplay(item) }}
                    </div>
                    <div
                      v-if="itemStockHint(item)"
                      class="mt-1 text-xs font-medium"
                      :class="itemStockExceeded(item) ? 'text-warning' : 'text-muted-foreground'"
                    >
                      {{ itemStockHint(item) }}
                    </div>
                    <div class="mt-2.5 flex flex-wrap items-baseline gap-x-3 gap-y-1">
                      <span
                        class="inline-flex items-baseline font-mono tabular-nums whitespace-nowrap"
                        :class="checkoutItemHasPriceDiscount(item) ? 'theme-price-promotion' : 'text-foreground'"
                      >
                        <span class="text-xl font-bold leading-none">{{ checkoutItemPriceParts(item).integer }}</span>
                        <span class="text-xs font-semibold">{{ checkoutItemPriceParts(item).decimal }}</span>
                        <span class="ml-1 text-xs font-semibold">{{ checkoutItemCurrency }}</span>
                        <span v-if="checkoutItemHasPriceDiscount(item)" class="ml-1.5 font-sans text-xs font-medium">
                          {{ t('checkout.discountedPriceLabel') }}
                        </span>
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

          <section v-if="!isResellerTenant" class="rounded-lg border border-border bg-card p-5 text-card-foreground shadow-[var(--ui-shadow-1)] md:p-6">
            <label for="checkout-coupon-code" class="mb-3 block text-lg font-bold text-foreground">
              {{ t('checkout.couponTitle') }}
            </label>
            <Input
              id="checkout-coupon-code"
              v-model="couponCode"
              type="text"
              :placeholder="t('checkout.couponPlaceholder')"
            />
          </section>

          <section class="rounded-lg border border-border bg-card p-5 text-card-foreground shadow-[var(--ui-shadow-1)] md:p-6">
            <h2 class="text-lg font-bold text-foreground">{{ t('checkout.invoiceCardTitle') }}</h2>
            <p class="mt-1.5 text-sm text-ink-secondary">{{ t('checkout.invoiceCardHint') }}</p>
            <div role="radiogroup" :aria-label="t('checkout.invoiceCardTitle')" class="mt-4 flex flex-wrap gap-2.5">
              <label
                v-for="option in invoiceOptions"
                :key="option.value"
                class="inline-flex min-h-11 cursor-pointer items-center gap-2 rounded-md border px-3.5 py-2 text-sm font-medium transition-colors duration-[var(--ui-duration-fast)]"
                :class="invoiceType === option.value
                  ? 'border-leaf bg-primary-soft text-foreground shadow-[inset_0_0_0_1px_var(--ui-leaf)]'
                  : 'border-border bg-card text-ink-secondary hover:border-hairline-strong hover:bg-secondary'"
              >
                <input v-model="invoiceType" type="radio" :value="option.value" class="h-4 w-4 shrink-0 accent-primary" />
                <span>{{ t(option.label) }}</span>
              </label>
            </div>
            <div v-if="invoiceRequested" class="mt-4 grid grid-cols-1 gap-4 md:grid-cols-2">
              <div class="min-w-0 space-y-2">
                <label for="checkout-invoice-title" class="block text-sm font-semibold text-foreground">
                  {{ t('checkout.invoiceCompanyLabel') }} <span class="text-danger" aria-hidden="true">*</span>
                </label>
                <Input
                  id="checkout-invoice-title"
                  v-model="invoiceTitle"
                  type="text"
                  maxlength="200"
                  :placeholder="t('checkout.invoiceCompanyPlaceholder')"
                />
              </div>
              <div class="min-w-0 space-y-2">
                <label for="checkout-invoice-tax-no" class="block text-sm font-semibold text-foreground">
                  {{ t('checkout.invoiceTaxNoLabel') }} <span class="text-danger" aria-hidden="true">*</span>
                </label>
                <Input
                  id="checkout-invoice-tax-no"
                  v-model="invoiceTaxNo"
                  type="text"
                  maxlength="64"
                  :placeholder="t('checkout.invoiceTaxNoPlaceholder')"
                />
              </div>
              <div class="min-w-0 space-y-2 md:col-span-2">
                <label for="checkout-invoice-email" class="block text-sm font-semibold text-foreground">
                  {{ t('checkout.invoiceEmailLabel') }} <span class="text-danger" aria-hidden="true">*</span>
                </label>
                <Input
                  id="checkout-invoice-email"
                  v-model="invoiceEmail"
                  type="email"
                  maxlength="200"
                  :placeholder="t('checkout.invoiceEmailPlaceholder')"
                />
              </div>
            </div>
          </section>

          <section
            v-if="!userAuthStore.isAuthenticated"
            class="space-y-4 rounded-lg border border-border bg-card p-5 text-card-foreground shadow-[var(--ui-shadow-1)] md:p-6"
          >
            <h2 class="text-lg font-bold text-foreground">{{ t('checkout.modeTitle') }}</h2>
            <div class="flex flex-wrap gap-3">
              <Button
                type="button"
                :variant="checkoutMode === 'guest' ? 'default' : 'outline'"
                @click="checkoutMode = 'guest'"
              >
                {{ t('checkout.guestPurchase') }}
              </Button>
              <Button as-child variant="outline">
                <router-link to="/auth/login">
                  {{ t('checkout.memberPurchase') }}
                </router-link>
              </Button>
            </div>

            <div v-if="checkoutMode === 'guest'" class="grid grid-cols-1 gap-4 md:grid-cols-2">
              <div class="min-w-0 space-y-2">
                <label for="checkout-guest-email" class="flex items-center gap-1.5 text-sm font-semibold text-foreground">
                  <AtSign class="h-4 w-4 shrink-0 text-muted-foreground" :stroke-width="1.75" aria-hidden="true" />
                  <span>{{ t('classic.guestEmail') }}</span>
                </label>
                <Input
                  id="checkout-guest-email"
                  v-model="guestEmail"
                  type="email"
                  autocomplete="email"
                  :placeholder="t('checkout.guestEmailPlaceholder')"
                  :aria-invalid="guestEmail && !guestEmailValid ? 'true' : undefined"
                  :aria-describedby="guestEmail && !guestEmailValid ? 'checkout-guest-email-error' : undefined"
                />
                <p
                  v-if="guestEmail && !guestEmailValid"
                  id="checkout-guest-email-error"
                  role="alert"
                  class="mt-1.5 text-xs font-medium text-danger"
                >
                  {{ t('error.email_invalid') }}
                </p>
              </div>
              <div class="min-w-0 space-y-2">
                <label for="checkout-guest-password" class="block text-sm font-semibold text-foreground">
                  {{ t('classic.guestPassword') }}
                </label>
                <Input
                  id="checkout-guest-password"
                  v-model="guestPassword"
                  type="password"
                  autocomplete="new-password"
                  :placeholder="t('checkout.guestPasswordPlaceholder')"
                />
              </div>
            </div>

            <div v-if="checkoutMode === 'guest' && guestCaptchaEnabled" class="space-y-2">
              <p class="text-sm font-semibold text-foreground">{{ t('auth.common.captchaLabel') }}</p>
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
              class="rounded-md border border-success/30 bg-success-soft p-4 text-sm text-foreground"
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
          class="min-w-0 overflow-hidden rounded-lg border border-border bg-card text-card-foreground shadow-[var(--ui-shadow-1)]"
          :class="isSummarySticky ? 'lg:sticky lg:top-24' : ''"
        >
          <div class="p-5 md:p-6">
            <h2 class="text-lg font-bold text-foreground">{{ t('checkout.submitTitle') }}</h2>
            <p class="mt-2 rounded-md border border-border bg-secondary p-3 text-xs leading-relaxed text-ink-secondary">
              {{ t('checkout.submitHint') }}
            </p>

            <dl class="mt-4 space-y-3 text-sm">
              <div class="flex items-baseline justify-between gap-4">
                <dt class="min-w-0 text-ink-secondary">{{ t('cart.itemsCount') }}</dt>
                <dd class="shrink-0 text-end font-mono font-semibold tabular-nums whitespace-nowrap text-foreground">
                  {{ totalItems }}
                </dd>
              </div>
              <div class="flex items-baseline justify-between gap-4">
                <dt class="min-w-0 text-ink-secondary">{{ t('checkout.previewOriginal') }}</dt>
                <dd class="shrink-0 text-end font-mono font-medium tabular-nums whitespace-nowrap text-foreground">
                  {{ formatPrice(previewOriginal, previewCurrency) }}
                </dd>
              </div>
              <template v-if="!isResellerTenant">
                <div class="flex items-baseline justify-between gap-4">
                  <dt class="min-w-0 text-ink-secondary">{{ t('checkout.previewCoupon') }}</dt>
                  <dd
                    class="shrink-0 text-end font-mono font-medium tabular-nums whitespace-nowrap"
                    :class="hasPositiveAmount(previewCoupon) ? 'text-danger' : 'text-foreground'"
                  >
                    {{ formatDiscountPrice(previewCoupon, previewCurrency) }}
                  </dd>
                </div>
                <div class="flex items-baseline justify-between gap-4">
                  <dt class="min-w-0 text-ink-secondary">{{ t('checkout.previewPromotion') }}</dt>
                  <dd
                    class="shrink-0 text-end font-mono font-medium tabular-nums whitespace-nowrap"
                    :class="hasPositiveAmount(previewPromotion) ? 'text-danger' : 'text-foreground'"
                  >
                    {{ formatDiscountPrice(previewPromotion, previewCurrency) }}
                  </dd>
                </div>
                <div class="flex items-baseline justify-between gap-4">
                  <dt class="min-w-0 text-ink-secondary">{{ t('checkout.previewWholesale') }}</dt>
                  <dd
                    class="shrink-0 text-end font-mono font-medium tabular-nums whitespace-nowrap"
                    :class="hasPositiveAmount(previewWholesale) ? 'text-success' : 'text-foreground'"
                  >
                    {{ formatDiscountPrice(previewWholesale, previewCurrency) }}
                  </dd>
                </div>
              </template>
              <div v-if="Number(previewMemberDiscount) > 0" class="flex items-baseline justify-between gap-4">
                <dt class="min-w-0 text-ink-secondary">{{ t('checkout.previewMemberDiscount') }}</dt>
                <dd class="shrink-0 text-end font-mono font-medium tabular-nums whitespace-nowrap text-warning">
                  -{{ formatPrice(previewMemberDiscount, previewCurrency) }}
                </dd>
              </div>
              <div v-if="hasPositiveAmount(checkoutFee)" class="flex items-baseline justify-between gap-4">
                <dt class="min-w-0 text-ink-secondary">{{ t('payment.feeAmountLabel') }}</dt>
                <dd class="shrink-0 text-end font-mono font-medium tabular-nums whitespace-nowrap text-warning">
                  {{ formatPrice(checkoutFee, previewCurrency) }}
                </dd>
              </div>
              <div v-if="invoiceRequested" class="flex items-baseline justify-between gap-4">
                <dt class="min-w-0 text-ink-secondary">{{ t('checkout.invoiceFeeAmount') }}</dt>
                <dd class="shrink-0 text-end font-mono font-medium tabular-nums whitespace-nowrap text-foreground">
                  {{ formatPrice(checkoutTax, previewCurrency) }}
                </dd>
              </div>
            </dl>

            <div v-if="previewLoading || couponRefreshing" role="status" class="mt-3 text-xs text-muted-foreground">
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
            <div class="mt-5 border-t border-border pt-5">
              <h3 class="mb-3 text-sm font-bold text-foreground">{{ t('checkout.paymentMethod') }}</h3>

              <!-- Wallet Balance -->
              <div v-if="showBalanceOption" class="mb-3 rounded-md border border-border bg-secondary p-3.5">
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
                  class="grid grid-cols-1 gap-2.5 sm:grid-cols-2 lg:grid-cols-1 xl:grid-cols-2"
                >
                  <button
                    v-for="channel in paymentChannels"
                    :key="channel.id"
                    type="button"
                    :disabled="isChannelDisabledForAmount(channel)"
                    :aria-pressed="selectedChannelId === channel.id && !isChannelDisabledForAmount(channel)"
                    :title="isChannelDisabledForAmount(channel) ? channelAmountLimitHint(channel) : ''"
                    @click="handleSelectChannel(channel)"
                    class="min-h-12 w-full rounded-md border p-3 text-left transition-[background-color,border-color,box-shadow] duration-[var(--ui-duration-fast)] [-webkit-tap-highlight-color:transparent] focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-ring disabled:cursor-not-allowed disabled:border-input disabled:bg-muted disabled:text-muted-foreground"
                    :class="selectedChannelId === channel.id && !isChannelDisabledForAmount(channel)
                      ? 'border-leaf bg-primary-soft shadow-[inset_0_0_0_1px_var(--ui-leaf)]'
                      : 'border-border bg-card hover:border-hairline-strong hover:bg-secondary'"
                  >
                    <div class="flex items-start justify-between gap-2">
                      <div class="flex min-w-0 items-center gap-2">
                        <img
                          v-if="channel.icon"
                          :src="getImageUrl(channel.icon)"
                          alt=""
                          aria-hidden="true"
                          loading="lazy"
                          class="h-5 w-5 shrink-0 rounded-sm object-contain"
                        />
                        <div class="min-w-0 text-sm font-semibold leading-snug text-foreground [overflow-wrap:anywhere]">
                          {{ channel.name }}
                        </div>
                      </div>
                      <Check
                        v-if="selectedChannelId === channel.id && !isChannelDisabledForAmount(channel)"
                        class="mt-0.5 h-4 w-4 shrink-0 text-leaf"
                        :stroke-width="2.25"
                        aria-hidden="true"
                      />
                    </div>
                    <div v-if="channel.fee_policy === 'customer_surcharge'" class="mt-1.5 space-y-0.5 text-xs font-medium text-warning">
                      <div>{{ t('payment.feeLabel') }}：<span class="font-mono tabular-nums">{{ formatChannelFeeRate(channel) }}</span></div>
                      <div>{{ t('payment.fixedFeeLabel') }}：<span class="font-mono tabular-nums">{{ formatChannelFixedFee(channel) }}</span></div>
                    </div>
                    <div v-if="isChannelDisabledForAmount(channel)" class="mt-1.5 text-xs font-medium text-warning">
                      {{ channelAmountLimitHint(channel) }}
                    </div>
                  </button>
                </div>
                <div v-else-if="requiresOnlineChannel && paymentChannels.length === 0" class="rounded-md border border-border bg-secondary px-3 py-2.5 text-xs text-ink-secondary">
                  {{ t('checkout.noPaymentChannels') }}
                </div>
              </template>
              <div v-if="!requiresOnlineChannel" class="mt-2 rounded-md border border-success/30 bg-success-soft px-3 py-2 text-xs font-medium text-success">
                {{ t('checkout.walletCoversAll') }}
              </div>
            </div>
          </div>

          <!-- Deep Pine Final Payable Total & Primary CTA -->
          <div class="bg-summary p-5 text-on-summary md:p-6">
            <div class="theme-dashed-divider-summary mb-4" aria-hidden="true"></div>
            <div class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1.5">
              <span class="text-sm font-medium text-on-summary">{{ t('checkout.previewTotal') }}</span>
              <div
                tabindex="0"
                role="region"
                :aria-label="t('checkout.previewTotal')"
                class="max-w-full overflow-x-auto rounded-sm focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-warm"
              >
                <span class="font-mono text-2xl font-bold tabular-nums whitespace-nowrap text-warm">
                  {{ formatPrice(checkoutPayableTotal, previewCurrency) }}
                </span>
              </div>
            </div>
            <Button
              type="button"
              size="lg"
              class="mt-5 w-full border-transparent bg-warm font-semibold text-warm-foreground hover:bg-warm-hover classic:[&:not(:disabled):not([aria-disabled=true])]:active:bg-warm-active classic:focus-visible:outline-warm classic:focus-visible:outline-solid disabled:border-input disabled:bg-muted disabled:text-muted-foreground"
              :disabled="!canSubmit"
              @click="handleSubmit"
            >
              {{ submitting ? t('checkout.submitting') : t('checkout.submitButton') }}
            </Button>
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
