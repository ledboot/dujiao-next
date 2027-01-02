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
      class="yy-pay-icon-graphic size-full bg-white p-[2px] object-contain"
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
        <rect width="32" height="32" fill="#FFFFFF" />
        <g transform="translate(-0.14 0) scale(1.345)">
          <path
            fill="#1677FF"
            d="M19.695 15.07c3.426 1.158 4.203 1.22 4.203 1.22V3.846c0-2.124-1.705-3.845-3.81-3.845H3.914C1.808.001.102 1.722.102 3.846v16.31c0 2.123 1.706 3.845 3.813 3.845h16.173c2.105 0 3.81-1.722 3.81-3.845v-.157s-6.19-2.602-9.315-4.119c-2.096 2.602-4.8 4.181-7.607 4.181-4.75 0-6.361-4.19-4.112-6.949.49-.602 1.324-1.175 2.617-1.497 2.025-.502 5.247.313 8.266 1.317a16.796 16.796 0 0 0 1.341-3.302H5.781v-.952h4.799V6.975H4.77v-.953h5.81V3.591s0-.409.411-.409h2.347v2.84h5.744v.951h-5.744v1.704h4.69a19.453 19.453 0 0 1-1.986 5.06c1.424.52 2.702 1.011 3.654 1.333m-13.81-2.032c-.596.06-1.71.325-2.321.869-1.83 1.608-.735 4.55 2.968 4.55 2.151 0 4.301-1.388 5.99-3.61-2.403-1.182-4.438-2.028-6.637-1.809"
          />
        </g>
      </template>

      <template v-else-if="kind === 'wechat'">
        <rect width="32" height="32" rx="8" fill="#07C160" />
        <g transform="translate(4.6 4.6) scale(0.95)">
          <path
            fill="#FFFFFF"
            d="M8.691 2.188C3.891 2.188 0 5.476 0 9.53c0 2.212 1.17 4.203 3.002 5.55a.59.59 0 0 1 .213.665l-.39 1.48c-.019.07-.048.141-.048.213 0 .163.13.295.29.295a.326.326 0 0 0 .167-.054l1.903-1.114a.864.864 0 0 1 .717-.098 10.16 10.16 0 0 0 2.837.403c.276 0 .543-.027.811-.05-.857-2.578.157-4.972 1.932-6.446 1.703-1.415 3.882-1.98 5.853-1.838-.576-3.583-4.196-6.348-8.596-6.348zM5.785 5.991c.642 0 1.162.529 1.162 1.18a1.17 1.17 0 0 1-1.162 1.178A1.17 1.17 0 0 1 4.623 7.17c0-.651.52-1.18 1.162-1.18zm5.813 0c.642 0 1.162.529 1.162 1.18a1.17 1.17 0 0 1-1.162 1.178 1.17 1.17 0 0 1-1.162-1.178c0-.651.52-1.18 1.162-1.18zm5.34 2.867c-1.797-.052-3.746.512-5.28 1.786-1.72 1.428-2.687 3.72-1.78 6.22.942 2.453 3.666 4.229 6.884 4.229.826 0 1.622-.12 2.361-.336a.722.722 0 0 1 .598.082l1.584.926a.272.272 0 0 0 .14.047c.134 0 .24-.111.24-.247 0-.06-.023-.12-.038-.177l-.327-1.233a.582.582 0 0 1-.023-.156.49.49 0 0 1 .201-.398C23.024 18.48 24 16.82 24 14.98c0-3.21-2.931-5.837-6.656-6.088V8.89c-.135-.01-.27-.027-.407-.03zm-2.53 3.274c.535 0 .969.44.969.982a.976.976 0 0 1-.969.983.976.976 0 0 1-.969-.983c0-.542.434-.982.97-.982zm4.844 0c.535 0 .969.44.969.982a.976.976 0 0 1-.969.983.976.976 0 0 1-.969-.983c0-.542.434-.982.969-.982z"
          />
        </g>
      </template>

      <template v-else-if="kind === 'usdt'">
        <rect width="32" height="32" rx="8" fill="#26A17B" />
        <g transform="translate(0.16 1.11) scale(1.32)">
          <path
            fill="#FFFFFF"
            fill-rule="evenodd"
            d="M19.4658 10.6604c0-.8068-2.5515-1.4799-5.9473-1.6369V7.195h4.186V4.4055H6.3076V7.195h4.1852v1.8286c-3.4018.1562-5.9601.83-5.9601 1.6376 0 .8075 2.5583 1.4806 5.9601 1.6376v5.8618h3.025v-5.8639c3.394-.1563 5.948-.8295 5.948-1.6363zm-.712-.1428c0 .6251-2.2379 1.1483-5.2381 1.2812l.0028.0007c-.0848.0064-.5233.0325-1.5012.0325-.7778 0-1.33-.0233-1.5237-.0325-3.0059-.1322-5.2495-.6555-5.2495-1.2819s2.2436-1.149 5.2495-1.2834v2.0442c.1965.0142.7594.0474 1.5372.0474.9334 0 1.4008-.0389 1.4849-.0466V9.2356c2.9994.1337 5.2381.657 5.2381 1.282z"
          />
        </g>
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
