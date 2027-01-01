<template>
  <div
    class="yunyou-ticket-panel rounded-2xl border border-border bg-card p-5 shadow-sm sm:p-6 classic:rounded-[14px] classic:border-[var(--yy-edge)] classic:bg-[var(--yy-panel)] classic:p-[var(--yy-block)_var(--yy-pad)] classic:sm:p-[var(--yy-block)_var(--yy-pad)] classic:shadow-[var(--yy-lift)]"
  >
    <PanelHeading :title="t('personalCenter.wallet.detailTitle')" :icon="ReceiptText">
      <template #actions>
        <Button type="button" variant="outline" size="sm" data-yy-action="soft" @click="$emit('refresh')">
          {{ t('orders.filters.refresh') }}
        </Button>
      </template>
    </PanelHeading>

    <div v-if="loading" class="space-y-3" aria-busy="true">
      <div v-for="idx in 3" :key="idx" aria-hidden="true" class="theme-skeleton h-16 rounded-md border border-border"></div>
    </div>
    <div v-else-if="transactions.length === 0" class="rounded-md border border-dashed border-hairline-strong px-4 py-6 text-center text-sm text-ink-secondary classic:rounded-[10px] classic:border-[var(--yy-rule)]">
      {{ t('personalCenter.wallet.empty') }}
    </div>
    <template v-else>
      <!-- Mobile record cards -->
      <div class="space-y-3 md:hidden">
        <article
          v-for="item in transactions"
          :key="item.id"
          class="rounded-md border border-border bg-card p-4 classic:rounded-[10px] classic:border-[var(--yy-edge)] classic:p-[14px]"
        >
          <div class="flex items-start justify-between gap-3">
            <div class="min-w-0">
              <div class="flex flex-wrap items-center gap-2">
                <Badge size="sm" :variant="directionVariant(item.direction)">
                  <ArrowDownLeft v-if="item.direction === 'in'" class="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
                  <ArrowUpRight v-else-if="item.direction === 'out'" class="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
                  <span>{{ directionLabel(item.direction) }}</span>
                </Badge>
                <span class="text-xs font-medium text-ink-secondary">{{ transactionTypeLabel(item.type) }}</span>
              </div>
              <p class="mt-1.5 font-mono text-xs tabular-nums text-muted-foreground">{{ formatDate(item.created_at) }}</p>
            </div>
            <div
              class="shrink-0 text-end font-mono text-sm font-bold tabular-nums whitespace-nowrap"
              :class="item.direction === 'in' ? 'text-success' : 'text-danger'"
            >
              {{ signedAmount(item.direction, item.amount, item.currency) }}
            </div>
          </div>
          <div class="mt-3 flex flex-wrap items-center justify-between gap-2 border-t border-border pt-2.5 text-xs classic:border-dashed classic:border-[var(--yy-rule)]">
            <span class="text-muted-foreground">{{ t('personalCenter.wallet.table.balanceAfter') }}</span>
            <span class="font-mono font-semibold tabular-nums whitespace-nowrap text-foreground">
              {{ formatMoney(item.balance_after, item.currency) }}
            </span>
          </div>
          <p v-if="item.remark" class="mt-1.5 text-xs text-ink-secondary [overflow-wrap:anywhere]">{{ item.remark }}</p>
        </article>
      </div>

      <!-- Desktop table -->
      <div class="hidden overflow-x-auto rounded-md border border-border md:block classic:rounded-[10px] classic:border-[var(--yy-edge)]">
        <Table>
          <TableHeader>
            <TableRow class="bg-secondary/60 classic:min-h-10 classic:border-b classic:border-[var(--yy-edge)] classic:bg-secondary classic:hover:bg-secondary">
              <TableHead class="px-4 classic:h-10 classic:px-3.5 classic:py-2 classic:text-[12px] classic:leading-[18px] classic:font-semibold classic:text-ink-secondary">
                {{ t('personalCenter.wallet.table.createdAt') }}
              </TableHead>
              <TableHead class="px-4 classic:h-10 classic:px-3.5 classic:py-2 classic:text-[12px] classic:leading-[18px] classic:font-semibold classic:text-ink-secondary">
                {{ t('personalCenter.wallet.table.type') }}
              </TableHead>
              <TableHead class="px-4 classic:h-10 classic:px-3.5 classic:py-2 classic:text-[12px] classic:leading-[18px] classic:font-semibold classic:text-ink-secondary">
                {{ t('personalCenter.wallet.table.direction') }}
              </TableHead>
              <TableHead class="px-4 text-end classic:h-10 classic:px-3.5 classic:py-2 classic:text-end classic:text-[12px] classic:leading-[18px] classic:font-semibold classic:text-ink-secondary">
                {{ t('personalCenter.wallet.table.amount') }}
              </TableHead>
              <TableHead class="px-4 text-end classic:h-10 classic:px-3.5 classic:py-2 classic:text-end classic:text-[12px] classic:leading-[18px] classic:font-semibold classic:text-ink-secondary">
                {{ t('personalCenter.wallet.table.balanceAfter') }}
              </TableHead>
              <TableHead class="px-4 classic:h-10 classic:px-3.5 classic:py-2 classic:text-[12px] classic:leading-[18px] classic:font-semibold classic:text-ink-secondary">
                {{ t('personalCenter.wallet.table.remark') }}
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow
              v-for="item in transactions"
              :key="item.id"
              class="classic:min-h-[52px] classic:border-b classic:border-dashed classic:border-[var(--yy-rule)] classic:last:border-b-0 classic:hover:bg-secondary/40"
            >
              <TableCell class="px-4 font-mono text-xs tabular-nums whitespace-nowrap text-muted-foreground classic:px-3.5 classic:py-3 classic:text-[13px] classic:leading-[21px]">
                {{ formatDate(item.created_at) }}
              </TableCell>
              <TableCell class="px-4 text-sm text-ink-secondary classic:px-3.5 classic:py-3 classic:text-[13px] classic:leading-[21px]">
                {{ transactionTypeLabel(item.type) }}
              </TableCell>
              <TableCell class="px-4 classic:px-3.5 classic:py-3">
                <Badge size="sm" :variant="directionVariant(item.direction)">
                  <ArrowDownLeft v-if="item.direction === 'in'" class="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
                  <ArrowUpRight v-else-if="item.direction === 'out'" class="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
                  <span>{{ directionLabel(item.direction) }}</span>
                </Badge>
              </TableCell>
              <TableCell
                class="px-4 text-end font-mono text-sm font-semibold tabular-nums whitespace-nowrap classic:px-3.5 classic:py-3 classic:text-[13px] classic:leading-[21px]"
                :class="item.direction === 'in' ? 'text-success' : 'text-danger'"
              >
                {{ signedAmount(item.direction, item.amount, item.currency) }}
              </TableCell>
              <TableCell class="px-4 text-end font-mono text-sm tabular-nums whitespace-nowrap text-foreground classic:px-3.5 classic:py-3 classic:text-[13px] classic:leading-[21px]">
                {{ formatMoney(item.balance_after, item.currency) }}
              </TableCell>
              <TableCell class="px-4 text-xs text-ink-secondary [overflow-wrap:anywhere] classic:px-3.5 classic:py-3 classic:text-[13px] classic:leading-[21px]">
                {{ item.remark || '-' }}
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>
    </template>

    <div v-if="totalPages > 1" class="mt-6 flex flex-wrap items-center justify-center gap-3">
      <Button variant="outline" size="sm" data-yy-action="soft" :disabled="currentPage <= 1" @click="$emit('changePage', currentPage - 1)">
        {{ t('orders.prevPage') }}
      </Button>
      <span class="rounded-md border border-border bg-secondary px-4 py-2 font-mono text-sm tabular-nums text-ink-secondary classic:rounded-[9px] classic:border-[var(--yy-edge)]" aria-live="polite">
        {{ t('orders.pageInfo', { page: currentPage, total: totalPages }) }}
      </span>
      <Button variant="outline" size="sm" data-yy-action="soft" :disabled="currentPage >= totalPages" @click="$emit('changePage', currentPage + 1)">
        {{ t('orders.nextPage') }}
      </Button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ArrowDownLeft, ArrowUpRight, ReceiptText } from 'lucide-vue-next'
import PanelHeading from '../shared/PanelHeading.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'

defineProps<{
  loading: boolean
  transactions: Array<{
    id: number
    created_at: string
    type: string
    direction: string
    amount: string
    currency: string
    balance_after: string
    remark: string
  }>
  currentPage: number
  totalPages: number
}>()

defineEmits<{
  (e: 'refresh'): void
  (e: 'changePage', page: number): void
}>()

const { t } = useI18n()

const formatMoney = (amount?: string, currency?: string) => {
  if (amount === null || amount === undefined || amount === '') return '-'
  if (currency === null || currency === undefined || currency === '') {
    return String(amount)
  }
  return `${amount} ${currency}`
}

const formatDate = (raw?: string) => {
  if (!raw) return '-'
  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) return raw
  return date.toLocaleString()
}

const directionLabel = (direction?: string) => {
  if (direction === 'in') return t('personalCenter.wallet.directionIn')
  if (direction === 'out') return t('personalCenter.wallet.directionOut')
  return direction || '-'
}

const directionVariant = (direction?: string): 'success' | 'danger' | 'warning' => {
  if (direction === 'in') return 'success'
  if (direction === 'out') return 'danger'
  return 'warning'
}

const transactionTypeLabel = (type?: string) => {
  const key = `personalCenter.wallet.types.${type || ''}`
  const translated = t(key)
  if (translated === key) return type || '-'
  return translated
}

const signedAmount = (direction: string, amount?: string, currency?: string) => {
  const base = formatMoney(amount, currency)
  if (base === '-') return base
  if (direction === 'out') return `-${base}`
  return `+${base}`
}
</script>
