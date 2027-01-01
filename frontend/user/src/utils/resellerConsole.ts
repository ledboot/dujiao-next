import type { ResellerManagementSnapshotData } from '../api'

export type ResellerModuleKey =
  | 'apply'
  | 'dashboard'
  | 'domains'
  | 'site'
  | 'announcements'
  | 'products'
  | 'orders'
  | 'finance'
  | 'ledger'
  | 'withdraws'

export type ResellerConsoleModuleState = {
  visible: boolean
  enabled: boolean
  reason?: string
}

export type ResellerConsoleState = {
  opened: boolean
  profileStatus: 'not_opened' | 'pending_review' | 'active' | 'rejected' | 'disabled' | 'unknown'
  canApply: boolean
  modules: Record<ResellerModuleKey, ResellerConsoleModuleState>
}

const activeModules: ResellerModuleKey[] = [
  'dashboard',
  'domains',
  'site',
  'announcements',
  'products',
  'orders',
  'finance',
  'ledger',
  'withdraws',
]

const pathModuleMap: Record<string, ResellerModuleKey> = {
  apply: 'apply',
  domains: 'domains',
  site: 'site',
  announcements: 'announcements',
  products: 'products',
  orders: 'orders',
  finance: 'finance',
  ledger: 'ledger',
  withdraws: 'withdraws',
}

export const getResellerConsoleState = (snapshot?: ResellerManagementSnapshotData | null): ResellerConsoleState => {
  const status = snapshot?.profile?.status || (snapshot?.opened ? 'unknown' : 'not_opened')
  const profileStatus = status as ResellerConsoleState['profileStatus']
  const canApply = snapshot?.can_apply === true
  const modules = {} as Record<ResellerModuleKey, ResellerConsoleModuleState>

  modules.apply = { visible: true, enabled: canApply || profileStatus !== 'active' }
  for (const key of activeModules) {
    modules[key] = {
      visible: true,
      enabled: profileStatus === 'active',
      reason: profileStatus === 'active' ? undefined : profileStatus,
    }
  }

  return {
    opened: snapshot?.opened === true,
    profileStatus,
    canApply,
    modules,
  }
}

export const resolveResellerConsoleModule = (path: string): ResellerModuleKey => {
  const cleanPath = String(path || '').split(/[?#]/)[0]?.replace(/\/+$/, '') || '/reseller'
  if (cleanPath === '/reseller') return 'dashboard'
  const segment = cleanPath.replace(/^\/reseller\/?/, '').split('/')[0] || ''
  return pathModuleMap[segment] || 'dashboard'
}

export const canRenderResellerConsoleModule = (
  path: string,
  state: ResellerConsoleState,
) => {
  const module = resolveResellerConsoleModule(path)
  if (module === 'apply' || module === 'dashboard') return true
  return state.modules[module]?.enabled === true
}

export const formatResellerConsoleDate = (raw?: string | null) => {
  if (!raw) return '-'
  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) return raw
  return date.toLocaleString()
}

export const formatResellerConsoleAmount = (amount?: string | number | null, currency?: string | null) => {
  if (amount === undefined || amount === null || amount === '') return '-'
  const num = typeof amount === 'number' ? amount : Number(amount)
  let value: string
  if (Number.isFinite(num)) {
    const decimals = (String(amount).split('.')[1] || '').length
    value = num.toLocaleString('en-US', {
      minimumFractionDigits: 2,
      maximumFractionDigits: Math.max(2, Math.min(decimals, 8)),
    })
  } else {
    value = String(amount)
  }
  return currency ? `${value} ${currency}` : value
}

export const resellerAmountSign = (amount?: string | number | null): 'positive' | 'negative' | 'zero' => {
  const num = typeof amount === 'number' ? amount : Number(amount)
  if (!Number.isFinite(num) || num === 0) return 'zero'
  return num > 0 ? 'positive' : 'negative'
}

export const resellerProfitStatusKey = (status?: string) => {
  if (status === 'credited') return 'credited'
  if (status === 'pending') return 'pending'
  if (status === 'unavailable') return 'unavailable'
  return 'unknown'
}

export const resellerOrderStatusTone = (status?: string) => {
  if (status === 'paid' || status === 'completed' || status === 'delivered') return 'success'
  if (status === 'pending_payment') return 'warning'
  if (status === 'refunded' || status === 'partially_refunded' || status === 'canceled') return 'neutral'
  return 'info'
}

// 纯 CSS/SVG 可视化共用调色板（明暗主题均可读）
export const RESELLER_CHART_PALETTE = [
  'var(--ui-chart-1)',
  'var(--ui-chart-2)',
  'var(--ui-chart-3)',
  'var(--ui-chart-4)',
  'var(--ui-chart-5)',
  'var(--ui-chart-6)',
  'var(--ui-chart-7)',
  'var(--ui-chart-8)',
]

export const resellerOrderStatusColor = (status?: string): string => {
  switch (status) {
    case 'paid':
      return 'var(--ui-chart-2)'
    case 'completed':
      return 'var(--ui-chart-1)'
    case 'delivered':
      return 'var(--ui-chart-4)'
    case 'pending_payment':
      return 'var(--ui-chart-3)'
    case 'partially_refunded':
      return 'var(--ui-chart-7)'
    case 'refunded':
      return 'var(--ui-chart-5)'
    case 'canceled':
      return 'var(--ui-chart-8)'
    default:
      return 'var(--ui-chart-6)'
  }
}

export const resellerCurrencyColor = (index: number): string =>
  RESELLER_CHART_PALETTE[index % RESELLER_CHART_PALETTE.length] ?? 'var(--ui-chart-1)'
