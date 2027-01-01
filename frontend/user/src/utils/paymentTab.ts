export interface CheckoutPaymentHandoff {
  order: { order_no: string; status: string; expires_at?: string }
  payment: { channel_id: number | null; pay_url: string; [key: string]: unknown }
}

// Keep the click-created tab and payment result across SPA navigation, in memory only.
// Only the matching order may consume either, once.
let reserved: { orderNo: string; tab: Window; checkout?: CheckoutPaymentHandoff } | null = null

const SAFE_CSS_COLOR_RE = /^(#[0-9a-fA-F]{3,8}|rgba?\([0-9.,%\s/]+\)|hsla?\([0-9.,%\s/a-z]+\))$/

const readSafeColor = (style: CSSStyleDeclaration | null, prop: string, fallback: string): string => {
  const value = style?.getPropertyValue(prop).trim() || ''
  return SAFE_CSS_COLOR_RE.test(value) ? value : fallback
}

const resolvePaymentTabTheme = () => {
  const defaults = {
    bg: '#FCFBF4',
    text: '#103F38',
    border: '#D4DFD4',
    accent: '#103F38',
    onAccent: '#FFFFFF',
    focusRing: '#14765C',
  }
  try {
    if (typeof window === 'undefined' || typeof window.getComputedStyle !== 'function') return defaults
    const target = document.body || document.documentElement
    if (!target) return defaults
    const computed = window.getComputedStyle(target)
    return {
      bg: readSafeColor(computed, '--ui-bg-page', defaults.bg),
      text: readSafeColor(computed, '--ui-text-primary', defaults.text),
      border: readSafeColor(computed, '--ui-border', defaults.border),
      accent: readSafeColor(computed, '--ui-accent', defaults.accent),
      onAccent: readSafeColor(computed, '--ui-text-on-accent', defaults.onAccent),
      focusRing: readSafeColor(computed, '--ui-focus-ring', defaults.focusRing),
    }
  } catch {
    return defaults
  }
}

export const openPaymentTab = (message: string): Window | null => {
  const tab = window.open('', '_blank')
  if (!tab) return null
  tab.opener = null
  try {
    const theme = resolvePaymentTabTheme()
    const doc = tab.document
    doc.title = message
    doc.documentElement.lang = document.documentElement.lang
    const style = doc.createElement('style')
    style.textContent = `
      body { margin: 0; min-height: 100vh; display: grid; place-items: center;
        background: ${theme.bg}; color: ${theme.text}; font: 16px/1.625 system-ui, -apple-system, sans-serif; }
      main { max-width: 420px; padding: 24px; text-align: center; }
      p { margin: 0 0 18px; }
      .spinner { width: 32px; height: 32px; margin: 0 auto 20px; border: 3px solid ${theme.border};
        border-top-color: ${theme.accent}; border-radius: 50%; animation: spin 0.96s linear infinite; }
      button:focus-visible { outline: 2px solid ${theme.focusRing}; outline-offset: 3px; }
      @keyframes spin { to { transform: rotate(360deg); } }
      @media (prefers-reduced-motion: reduce) { .spinner { animation: none; } }
    `
    const main = doc.createElement('main')
    main.setAttribute('role', 'status')
    const spinner = doc.createElement('div')
    spinner.className = 'spinner'
    spinner.setAttribute('aria-hidden', 'true')
    const text = doc.createElement('p')
    text.textContent = message
    main.append(spinner, text)
    doc.head.append(style)
    doc.body.replaceChildren(main)
  } catch { /* Rendering must not prevent checkout when browser document access fails. */ }
  return tab
}

// Return to the original payment page for retry; never submit a second order here.
export const showPaymentTabError = (tab: Window | null, message: string, returnLabel: string) => {
  if (!tab || tab.closed) return
  try {
    const theme = resolvePaymentTabTheme()
    const doc = tab.document
    doc.title = message
    const main = doc.createElement('main')
    main.setAttribute('role', 'alert')
    const text = doc.createElement('p')
    text.textContent = message
    const back = doc.createElement('button')
    back.textContent = returnLabel
    back.style.cssText = `min-height:44px;padding:10px 20px;border:0;border-radius:10px;background:${theme.accent};color:${theme.onAccent};font:600 14px/1.4 system-ui,-apple-system,sans-serif;cursor:pointer`
    back.addEventListener('click', () => { window.focus(); tab.close() })
    main.append(text, back)
    doc.body.replaceChildren(main)
  } catch { tab.close() }
}

export const handoffPaymentTab = (orderNo: string, tab: Window, checkout?: CheckoutPaymentHandoff) => {
  reserved?.tab.close()
  reserved = { orderNo, tab, checkout }
}

export const takeCheckoutPayment = (orderNo: string): CheckoutPaymentHandoff | null => {
  if (!reserved || reserved.orderNo !== orderNo) return null
  const checkout = reserved.checkout
  reserved.checkout = undefined
  if (!checkout || reserved.tab.closed || checkout.order.order_no !== orderNo || !checkout.payment.pay_url) return null
  return checkout
}

export const takePaymentTab = (orderNo: string): Window | null => {
  if (!reserved || reserved.orderNo !== orderNo) return null
  const tab = reserved.tab
  reserved = null
  return tab.closed ? null : tab
}
