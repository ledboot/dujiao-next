<template>
  <div>
    <PanelHeading :title="t('personalCenter.wallet.title')" :description="t('personalCenter.wallet.subtitle')" :icon="Wallet">
      <template #actions>
        <Badge variant="accent" size="sm">{{ t('personalCenter.tabs.wallet') }}</Badge>
      </template>
    </PanelHeading>

    <Alert v-if="alert" class="mb-5" :variant="pageAlertVariant(alert.level)" :class="pageAlertToneClass(alert.level)">
      <AlertDescription>{{ alert.message }}</AlertDescription>
    </Alert>

    <!-- Classic: full-width deep-pine balance stub + 2 light stat cards below -->
    <div v-if="isClassicUi" class="space-y-[var(--yy-space)]">
      <div class="yunyou-stub">
        <div class="flex items-center justify-between gap-3">
          <span data-yy-label class="inline-flex items-center gap-2 text-xs font-semibold tracking-[0.02em]">
            <Banknote class="h-5 w-5 shrink-0" :stroke-width="1.75" aria-hidden="true" />
            <span>{{ t('personalCenter.wallet.balanceLabel') }}</span>
          </span>
        </div>
        <div
          data-yy-total
          tabindex="0"
          role="region"
          :aria-label="t('personalCenter.wallet.balanceLabel')"
          class="mt-2.5 max-w-full overflow-x-auto rounded-sm font-mono text-[30px] font-[750] leading-[1.2] text-[var(--yy-total)] tabular-nums whitespace-nowrap md:text-[38px]"
        >
          {{ balanceDisplay }}
        </div>
        <div class="yunyou-cut flex flex-col gap-3 md:flex-row md:items-center md:justify-end">
          <Button
            type="button"
            data-yy-action="gold"
            class="min-h-11 w-full md:w-[168px]"
            @click="$emit('go-recharge')"
          >
            {{ t('orders.rechargeEmptyAction') }}
          </Button>
        </div>
      </div>

      <div class="grid grid-cols-1 gap-3 min-[360px]:grid-cols-2 sm:gap-4">
        <StatCard
          :label="t('personalCenter.wallet.transactionsLabel')"
          :value="totalTransactions"
          :icon="ReceiptText"
          tone="info"
          mono
        />
        <StatCard
          :label="t('personalCenter.wallet.currentPageLabel')"
          :value="t('orders.pageInfo', { page: currentPage, total: totalPages })"
          :icon="Layers"
          tone="neutral"
        />
      </div>
    </div>

    <!-- Vault: original 3-card grid preserved untouched -->
    <div v-else class="grid grid-cols-1 gap-3 sm:gap-4 md:grid-cols-3">
      <StatCard
        :label="t('personalCenter.wallet.balanceLabel')"
        :icon="Banknote"
        tone="accent"
        mono
        class="md:col-span-1"
      >
        <template #value>
          <span class="block font-mono text-[1.75rem] font-bold leading-[1.2] tabular-nums whitespace-nowrap text-foreground">
            {{ balanceDisplay }}
          </span>
        </template>
      </StatCard>
      <StatCard
        :label="t('personalCenter.wallet.transactionsLabel')"
        :value="totalTransactions"
        :icon="ReceiptText"
        tone="info"
        mono
      />
      <StatCard
        :label="t('personalCenter.wallet.currentPageLabel')"
        :value="t('orders.pageInfo', { page: currentPage, total: totalPages })"
        :icon="Layers"
        tone="neutral"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Wallet, Banknote, ReceiptText, Layers } from 'lucide-vue-next'
import { getActiveTemplate } from '@/templates/registry'
import { pageAlertVariant, pageAlertToneClass, type PageAlert } from '../../utils/alerts'
import PanelHeading from '../shared/PanelHeading.vue'
import StatCard from '../shared/StatCard.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'

defineProps<{
  alert: PageAlert | null
  balanceDisplay: string
  totalTransactions: number
  currentPage: number
  totalPages: number
}>()

defineEmits<{
  (e: 'go-recharge'): void
}>()

const { t } = useI18n()
const route = useRoute()
const isClassicUi = computed(() => getActiveTemplate() === 'classic' || route.meta.resellerConsole === true)
</script>
