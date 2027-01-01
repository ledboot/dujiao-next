<template>
  <div
    class="yunyou-ticket-panel rounded-2xl border border-border bg-card p-5 shadow-sm sm:p-6 classic:rounded-[14px] classic:border-[var(--yy-edge)] classic:bg-[var(--yy-panel)] classic:p-[var(--yy-block)_var(--yy-pad)] classic:sm:p-[var(--yy-block)_var(--yy-pad)] classic:shadow-[var(--yy-lift)]"
  >
    <div class="mb-4 flex flex-wrap items-baseline justify-between gap-2 classic:border-b classic:border-dashed classic:border-[var(--yy-rule)] classic:pb-3">
      <h3 class="text-lg font-bold text-foreground classic:text-[18px] classic:leading-[25px]">
        <span class="yunyou-kicker" data-heading>{{ t('personalCenter.security.loginLogsTitle') }}</span>
      </h3>
      <span class="text-xs text-muted-foreground">{{ t('personalCenter.security.loginLogsTip') }}</span>
    </div>
    <div v-if="loading" class="rounded-md border border-border px-4 py-6 text-center text-sm text-ink-secondary classic:rounded-[10px] classic:border-[var(--yy-edge)]" role="status">
      {{ t('personalCenter.security.loginLogsLoading') }}
    </div>
    <div v-else-if="logs.length === 0" class="rounded-md border border-dashed border-hairline-strong px-4 py-6 text-center text-sm text-ink-secondary classic:rounded-[10px] classic:border-[var(--yy-rule)]">
      {{ t('personalCenter.security.loginLogsEmpty') }}
    </div>
    <template v-else>
      <div class="space-y-3 md:hidden">
        <article
          v-for="item in logs"
          :key="item.id"
          class="rounded-md border border-border bg-card p-3.5 classic:rounded-[10px] classic:border-[var(--yy-edge)] classic:p-[14px]"
        >
          <div class="flex items-center justify-between gap-2">
            <span class="font-mono text-xs tabular-nums text-muted-foreground">{{ formatDate(item.created_at) }}</span>
            <Badge size="sm" :variant="loginStatusVariant(item.status)">
              {{ loginStatusLabel(item.status) }}
            </Badge>
          </div>
          <div class="mt-2 flex flex-wrap items-baseline justify-between gap-2 text-xs">
            <span class="text-muted-foreground">{{ t('personalCenter.security.loginLogsIp') }}</span>
            <span class="font-mono text-foreground [overflow-wrap:anywhere]">{{ item.client_ip || '-' }}</span>
          </div>
          <div v-if="item.fail_reason" class="mt-1.5 text-xs text-danger [overflow-wrap:anywhere]">
            {{ t('personalCenter.security.loginLogsReason') }}：{{ loginReasonLabel(item.fail_reason) }}
          </div>
        </article>
      </div>

      <div class="hidden overflow-x-auto rounded-md border border-border md:block classic:rounded-[10px] classic:border-[var(--yy-edge)]">
        <Table>
          <TableHeader>
            <TableRow class="bg-secondary/60 classic:min-h-10 classic:border-b classic:border-[var(--yy-edge)] classic:bg-secondary classic:hover:bg-secondary">
              <TableHead class="px-4 classic:h-10 classic:px-3.5 classic:py-2 classic:text-[12px] classic:leading-[18px] classic:font-semibold classic:text-ink-secondary">
                {{ t('personalCenter.security.loginLogsTime') }}
              </TableHead>
              <TableHead class="px-4 classic:h-10 classic:px-3.5 classic:py-2 classic:text-[12px] classic:leading-[18px] classic:font-semibold classic:text-ink-secondary">
                {{ t('personalCenter.security.loginLogsStatus') }}
              </TableHead>
              <TableHead class="px-4 classic:h-10 classic:px-3.5 classic:py-2 classic:text-[12px] classic:leading-[18px] classic:font-semibold classic:text-ink-secondary">
                {{ t('personalCenter.security.loginLogsIp') }}
              </TableHead>
              <TableHead class="px-4 classic:h-10 classic:px-3.5 classic:py-2 classic:text-[12px] classic:leading-[18px] classic:font-semibold classic:text-ink-secondary">
                {{ t('personalCenter.security.loginLogsReason') }}
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow
              v-for="item in logs"
              :key="item.id"
              class="classic:min-h-[52px] classic:border-b classic:border-dashed classic:border-[var(--yy-rule)] classic:last:border-b-0 classic:hover:bg-secondary/40"
            >
              <TableCell class="px-4 font-mono text-xs tabular-nums whitespace-nowrap text-muted-foreground classic:px-3.5 classic:py-3 classic:text-[13px] classic:leading-[21px]">
                {{ formatDate(item.created_at) }}
              </TableCell>
              <TableCell class="px-4 classic:px-3.5 classic:py-3">
                <Badge size="sm" :variant="loginStatusVariant(item.status)">
                  {{ loginStatusLabel(item.status) }}
                </Badge>
              </TableCell>
              <TableCell class="px-4 font-mono text-xs text-ink-secondary [overflow-wrap:anywhere] classic:px-3.5 classic:py-3 classic:text-[13px] classic:leading-[21px]">
                {{ item.client_ip || '-' }}
              </TableCell>
              <TableCell class="px-4 text-xs text-ink-secondary [overflow-wrap:anywhere] classic:px-3.5 classic:py-3 classic:text-[13px] classic:leading-[21px]">
                {{ loginReasonLabel(item.fail_reason) }}
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { UserLoginLogItem } from '../../api/types'
import { Badge } from '@/components/ui/badge'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'

const { t } = useI18n()

defineProps<{
  loading: boolean
  logs: UserLoginLogItem[]
}>()

const loginStatusLabel = (status?: string) => {
  const normalized = (status || '').trim() || 'failed'
  return t(`personalCenter.security.loginLogsStatusMap.${normalized}`)
}

const loginStatusVariant = (status?: string): 'success' | 'danger' => {
  return (status || '').trim() === 'success' ? 'success' : 'danger'
}

const loginReasonLabel = (reason?: string) => {
  const normalized = (reason || '').trim()
  if (!normalized) return '-'
  const key = `personalCenter.security.loginLogsReasonMap.${normalized}`
  const translated = t(key)
  return translated === key ? normalized : translated
}

const formatDate = (raw?: string | null) => {
  if (!raw) return ''
  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) return raw
  return date.toLocaleString()
}
</script>
