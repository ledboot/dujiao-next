<template>
  <span
    role="img"
    :aria-label="label"
    :title="label"
    class="yy-pay-icon inline-flex size-[26px] shrink-0 items-center justify-center overflow-hidden rounded-[25%] sm:size-8"
  >
    <img
      v-if="safeIconUrl && !iconFailed"
      :src="safeIconUrl"
      alt=""
      class="yy-pay-icon-graphic size-full bg-white p-[3px] object-contain"
      loading="lazy"
      decoding="async"
      @error="iconFailed = true"
    />
    <svg
      v-else
      viewBox="0 0 32 32"
      aria-hidden="true"
      focusable="false"
      class="yy-pay-icon-graphic size-full"
    >
      <template v-if="kind === 'alipay'">
        <rect width="32" height="32" rx="8" fill="#0866C2" />
        <path
          d="M6 9H26 M16 5V14 M8 14H23Q19 23 6 26 M10 17Q16 24 26 26"
          fill="none"
          stroke="#FFFFFF"
          stroke-width="2.4"
          stroke-linecap="round"
          stroke-linejoin="round"
        />
      </template>

      <template v-else-if="kind === 'wechat'">
        <rect width="32" height="32" rx="8" fill="#087849" />
        <ellipse cx="13" cy="13" rx="10" ry="8" fill="#FFFFFF" />
        <polygon points="6,17 5,22 11,19" fill="#FFFFFF" />
        <circle cx="9" cy="12" r="1" fill="#087849" />
        <circle cx="16" cy="12" r="1" fill="#087849" />
        <polygon points="22,25 27,28 26,23" fill="#FFFFFF" />
        <ellipse cx="21" cy="20" rx="8" ry="6.5" fill="#FFFFFF" stroke="#087849" stroke-width="1.5" />
        <circle cx="18" cy="19" r="1" fill="#087849" />
        <circle cx="24" cy="19" r="1" fill="#087849" />
      </template>

      <template v-else-if="kind === 'usdt'">
        <rect width="32" height="32" rx="8" fill="#087969" />
        <path d="M7 7H25V11H18V25H14V11H7Z" fill="#FFFFFF" />
        <ellipse cx="16" cy="16" rx="12" ry="3" fill="none" stroke="#FFFFFF" stroke-width="1.5" />
      </template>

      <template v-else-if="kind === 'card'">
        <rect width="32" height="32" rx="8" fill="#103F38" />
        <rect
          x="5"
          y="8"
          width="22"
          height="16"
          rx="3"
          fill="none"
          stroke="#FFFFFF"
          stroke-width="2"
          stroke-linejoin="round"
        />
        <path
          d="M5 13H27 M9 20H14"
          fill="none"
          stroke="#FFFFFF"
          stroke-width="2"
          stroke-linecap="round"
        />
      </template>

      <template v-else-if="kind === 'paypal'">
        <rect width="32" height="32" rx="8" fill="#003087" />
        <path
          fill="#FFFFFF"
          fill-rule="evenodd"
          d="M8 26L12 6H20C30 6 27 20 17 20H14L13 26Z M15 16H18C22 16 23 10 19 10H16Z"
        />
      </template>

      <template v-else-if="kind === 'qqpay'">
        <rect width="32" height="32" rx="8" fill="#15649E" />
        <ellipse cx="16" cy="16" rx="8" ry="11" fill="#FFFFFF" />
        <path
          d="M9 15L5 22 M23 15L27 22 M10 26H14 M18 26H22"
          fill="none"
          stroke="#FFFFFF"
          stroke-width="2"
          stroke-linecap="round"
          stroke-linejoin="round"
        />
        <circle cx="13" cy="12" r="1.2" fill="#15649E" />
        <circle cx="19" cy="12" r="1.2" fill="#15649E" />
        <path
          d="M10 17Q16 20 22 17"
          fill="none"
          stroke="#15649E"
          stroke-width="1.8"
          stroke-linecap="round"
        />
      </template>

      <template v-else>
        <rect width="32" height="32" rx="8" fill="#FFCC43" />
        <rect
          x="5"
          y="8"
          width="22"
          height="17"
          rx="3"
          fill="none"
          stroke="#103F38"
          stroke-width="2"
          stroke-linejoin="round"
        />
        <path
          d="M25 14H19a3 3 0 0 0 0 6H25"
          fill="none"
          stroke="#103F38"
          stroke-width="2"
          stroke-linecap="round"
          stroke-linejoin="round"
        />
        <circle cx="20" cy="17" r="1" fill="#103F38" />
      </template>
    </svg>
    <span class="yy-pay-icon-hc-label">{{ label }}</span>
  </span>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { resolveSafePaymentIconUrl, type PaymentIconKind } from '../../utils/footerPaymentIcons'

const props = defineProps<{
  kind: PaymentIconKind
  label: string
  icon?: string
}>()

const iconFailed = ref(false)

watch(
  () => props.icon,
  () => {
    iconFailed.value = false
  },
)

const safeIconUrl = computed(() => resolveSafePaymentIconUrl(props.icon))
</script>

<style scoped>
.yy-pay-icon-hc-label {
  display: none;
}

@media (forced-colors: active) {
  .yy-pay-icon {
    width: auto;
    height: auto;
    overflow: visible;
    border-radius: 0;
  }

  .yy-pay-icon-graphic {
    display: none;
  }

  .yy-pay-icon-hc-label {
    display: inline;
    font-size: 0.75rem;
    font-weight: 600;
    line-height: 1.4;
    overflow-wrap: anywhere;
  }
}
</style>
