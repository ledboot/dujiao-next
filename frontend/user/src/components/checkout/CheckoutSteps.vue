<template>
  <ol
    class="flex items-center list-none rounded-lg border border-border bg-card px-4 py-3.5 shadow-[var(--ui-shadow-1)] sm:px-5 sm:py-4 classic:gap-3 classic:rounded-[14px] classic:border-[var(--yy-edge)] classic:bg-[var(--yy-panel)] classic:p-3 classic:sm:p-3 classic:md:p-4 classic:shadow-[var(--yy-lift)]"
    :aria-label="t('checkoutSteps.label')"
  >
    <template v-for="(step, idx) in steps" :key="step.key">
      <li
        class="flex min-w-0 items-center gap-2.5"
        :class="idx === 0 ? '' : 'flex-1'"
        :aria-current="step.status === 'current' ? 'step' : undefined"
      >
        <div
          v-if="idx > 0"
          aria-hidden="true"
          class="h-0.5 flex-1 rounded-full transition-colors duration-[var(--ui-duration-normal)]"
          :class="step.status !== 'upcoming'
            ? 'bg-primary classic:h-0.5 classic:rounded-full classic:bg-primary'
            : 'bg-border classic:h-0 classic:rounded-none classic:border-t-2 classic:border-dashed classic:border-[var(--yy-rule)] classic:bg-transparent'"
        ></div>
        <div class="flex shrink-0 items-center gap-2">
          <span
            class="flex h-7 w-7 shrink-0 items-center justify-center rounded-full border font-mono text-xs font-bold tabular-nums transition-colors duration-[var(--ui-duration-fast)] classic:text-[13px]"
            :class="step.status === 'current'
              ? 'border-transparent bg-primary text-primary-foreground shadow-[0_0_0_3px_var(--ui-accent-soft)] classic:border-[var(--yy-pine)] classic:bg-[var(--yy-gold)] classic:text-[var(--yy-pine)] classic:shadow-[0_0_0_3px_var(--yy-mint)]'
              : step.status === 'done'
                ? 'border-transparent bg-primary text-primary-foreground'
                : 'border-input bg-card text-muted-foreground classic:border-[var(--yy-control)] classic:bg-[var(--yy-panel)] classic:text-muted-foreground'"
          >
            <Check v-if="step.status === 'done'" class="h-3.5 w-3.5" :stroke-width="2.5" aria-hidden="true" />
            <span v-else>{{ idx + 1 }}</span>
          </span>
          <span
            class="text-sm leading-snug transition-colors duration-[var(--ui-duration-fast)]"
            :class="step.status === 'current'
              ? 'inline font-semibold text-foreground classic:font-bold'
              : step.status === 'done'
                ? 'hidden font-medium text-ink-secondary sm:inline classic:inline classic:sr-only classic:sm:not-sr-only'
                : 'hidden font-medium text-muted-foreground sm:inline classic:inline classic:sr-only classic:sm:not-sr-only'"
          >
            {{ step.label }}
          </span>
        </div>
      </li>
    </template>
  </ol>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Check } from 'lucide-vue-next'

type StepKey = 'cart' | 'checkout' | 'payment'
type StepStatus = 'done' | 'current' | 'upcoming'

const props = withDefaults(
  defineProps<{
    currentStep: StepKey
    stepKeys?: StepKey[]
  }>(),
  {
    stepKeys: () => ['cart', 'checkout', 'payment'],
  },
)

const { t } = useI18n()

const steps = computed(() => {
  const activeIdx = props.stepKeys.indexOf(props.currentStep)
  if (activeIdx < 0 && import.meta.env.DEV) {
    const brandWarn = (globalThis as any).console?.warn?.bind(console)
    brandWarn?.(`[CheckoutSteps] currentStep "${props.currentStep}" not found in stepKeys`, props.stepKeys)
  }
  return props.stepKeys.map((key, idx) => {
    const status: StepStatus = activeIdx < 0
      ? 'upcoming'
      : idx < activeIdx
        ? 'done'
        : idx === activeIdx
          ? 'current'
          : 'upcoming'
    return { key, label: t(`${key}.title`), status }
  })
})
</script>
