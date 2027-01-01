export type PaymentIconKind = 'alipay' | 'wechat' | 'usdt' | 'card' | 'paypal' | 'qqpay' | 'other'

export interface FooterPaymentItem {
  key: string
  kind: PaymentIconKind
  label: string
  icon: string
}

export interface PaymentIconUrlOptions {
  currentOrigin?: string
  apiBaseUrl?: string
}

const GENERIC_CHANNEL_TYPES = new Set([
  '',
  'official',
  'epay',
  'gateway',
  'online',
  'default',
  'other',
  'mola',
  '502v2',
  'tokenpay',
])

const getDefaultApiBaseUrl = (): string => {
  try {
    return String(import.meta.env.VITE_API_BASE_URL || '').trim()
  } catch {
    return ''
  }
}

const getDefaultCurrentOrigin = (): string => {
  return typeof window !== 'undefined' ? window.location.origin : ''
}

const hasAllowedUploadPath = (pathname: string, apiBasePath: string): boolean => {
  const prefixes = apiBasePath ? [`${apiBasePath}/uploads/`, '/uploads/'] : ['/uploads/']
  for (const prefix of prefixes) {
    if (pathname.startsWith(prefix)) {
      const rest = pathname.slice(prefix.length)
      return rest.length > 0 && !rest.endsWith('/')
    }
  }
  return false
}

/**
 * Resolve and validate a payment channel icon URL.
 * Accepts only same-origin or configured-API-origin URLs whose normalized
 * pathname resides under `/uploads/` with a non-empty file segment.
 */
export function resolveSafePaymentIconUrl(
  raw?: string | null,
  opts?: PaymentIconUrlOptions,
): string {
  const trimmed = String(raw || '').trim()
  if (!trimmed) return ''
  // Reject protocol-relative URLs, dangerous schemes, backslashes, control chars, or encoded traversal/separators.
  if (
    trimmed.startsWith('//') ||
    /^(javascript|vbscript|data):/i.test(trimmed) ||
    /[\\\u0000-\u001f\u007f]/.test(trimmed) ||
    /%2e%2e|%2f|%5c/i.test(trimmed)
  ) {
    return ''
  }

  const currentOrigin = String(opts?.currentOrigin ?? getDefaultCurrentOrigin()).trim()
  const apiBase = String(opts?.apiBaseUrl ?? getDefaultApiBaseUrl()).trim()
  const isAbsolute = /^https?:\/\//i.test(trimmed)

  if (!currentOrigin && !apiBase && isAbsolute) {
    return ''
  }

  const normalizedApiBase = apiBase.replace(/\/+$/, '')
  const resolved = isAbsolute
    ? trimmed
    : `${normalizedApiBase}${trimmed.startsWith('/') ? trimmed : `/${trimmed}`}`

  const fallbackBase = currentOrigin || 'http://localhost'
  let parsed: URL
  try {
    parsed = new URL(resolved, fallbackBase)
  } catch {
    return ''
  }

  if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
    return ''
  }

  const allowedOrigins = new Set<string>()
  if (currentOrigin) {
    try {
      allowedOrigins.add(new URL(currentOrigin).origin)
    } catch {
      return ''
    }
  }

  let apiBasePath = ''
  if (normalizedApiBase) {
    try {
      const apiUrl = new URL(normalizedApiBase, fallbackBase)
      allowedOrigins.add(apiUrl.origin)
      apiBasePath = apiUrl.pathname.replace(/\/+$/, '')
      if (apiBasePath === '/') apiBasePath = ''
    } catch {
      // Ignore unparseable API base URL.
    }
  }

  if (allowedOrigins.size > 0 && !allowedOrigins.has(parsed.origin)) {
    return ''
  }

  if (!hasAllowedUploadPath(parsed.pathname, apiBasePath)) {
    return ''
  }

  return currentOrigin || normalizedApiBase ? parsed.href : `${parsed.pathname}${parsed.search}`
}

const classifyKind = (channelType: string, providerType: string): PaymentIconKind | null => {
  // Explicit channel_type matching takes precedence over provider_type.
  if (channelType === 'alipay') return 'alipay'
  if (channelType === 'wechat' || channelType === 'wxpay') return 'wechat'
  if (
    channelType === 'usdt' ||
    channelType === 'bepusdt' ||
    channelType === 'epusdt' ||
    /^usdt([._\-\s]|$)/.test(channelType)
  ) {
    return 'usdt'
  }
  if (channelType === 'card' || channelType === 'stripe') return 'card'
  if (channelType === 'paypal') return 'paypal'
  if (channelType === 'qqpay') return 'qqpay'

  // Only inspect provider_type when channel_type is blank or a generic gateway label.
  if (GENERIC_CHANNEL_TYPES.has(channelType)) {
    if (providerType.includes('alipay')) return 'alipay'
    if (providerType.includes('wechat') || providerType.includes('wxpay')) return 'wechat'
    if (
      providerType.includes('epusdt') ||
      providerType.includes('bepusdt') ||
      /(^|[._\-\s])usdt([._\-\s]|$)/.test(providerType)
    ) {
      return 'usdt'
    }
    if (providerType.includes('stripe')) return 'card'
    if (providerType.includes('paypal')) return 'paypal'
    if (providerType.includes('qqpay')) return 'qqpay'
  }

  return null
}

/**
 * Deduplicate and normalize public payment channels into footer icon entries.
 * Preserves first-seen order; subsequent duplicates backfill the first valid upload icon.
 */
export function buildFooterPaymentItems(
  channels: unknown,
  labelForKind: (kind: Exclude<PaymentIconKind, 'other'>) => string,
  urlOpts?: PaymentIconUrlOptions,
): FooterPaymentItem[] {
  if (!Array.isArray(channels)) return []
  const byKey = new Map<string, FooterPaymentItem>()

  for (const ch of channels) {
    if (!ch || typeof ch !== 'object') continue
    const record = ch as Record<string, unknown>
    const channelType = String(record.channel_type || '').trim().toLowerCase()
    const providerType = String(record.provider_type || '').trim().toLowerCase()
    const rawName = String(record.name || '').trim()
    const safeIcon = resolveSafePaymentIconUrl(
      typeof record.icon === 'string' ? record.icon : '',
      urlOpts,
    )

    const kind = classifyKind(channelType, providerType)
    let item: FooterPaymentItem | null = null
    if (kind && kind !== 'other') {
      item = { key: kind, kind, label: labelForKind(kind), icon: safeIcon }
    } else {
      const fallbackId = (rawName || channelType || providerType).toLowerCase()
      if (fallbackId) {
        item = {
          key: `other:${fallbackId}`,
          kind: 'other',
          label: rawName || channelType || providerType,
          icon: safeIcon,
        }
      }
    }

    if (!item) continue
    const existing = byKey.get(item.key)
    if (!existing) {
      byKey.set(item.key, item)
    } else if (!existing.icon && item.icon) {
      existing.icon = item.icon
    }
  }

  return Array.from(byKey.values())
}
