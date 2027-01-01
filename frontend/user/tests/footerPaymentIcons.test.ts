import test from 'node:test'
import assert from 'node:assert/strict'
import {
  buildFooterPaymentItems,
  resolveSafePaymentIconUrl,
  type PaymentIconKind,
} from '../src/utils/footerPaymentIcons.ts'

const labels: Record<Exclude<PaymentIconKind, 'other'>, string> = {
  alipay: '支付宝',
  wechat: '微信支付',
  usdt: 'USDT',
  card: '银行卡',
  paypal: 'PayPal',
  qqpay: 'QQ钱包',
}
const labelForKind = (kind: Exclude<PaymentIconKind, 'other'>) => labels[kind]

test('classifies bepusdt, epusdt, and dotted/hyphenated/underscored USDT channel types as usdt', () => {
  for (const channel_type of ['bepusdt', 'epusdt', 'usdt', 'usdt.trc20', 'usdt-trc20', 'usdt_erc20', ' USDT.TRC20 ']) {
    const items = buildFooterPaymentItems([{ channel_type, provider_type: 'custom', name: channel_type }], labelForKind)
    assert.equal(items.length, 1, `expected 1 item for ${channel_type}`)
    assert.equal(items[0].kind, 'usdt', `expected usdt for ${channel_type}`)
    assert.equal(items[0].key, 'usdt')
    assert.equal(items[0].label, 'USDT')
  }
})

test('does not misclassify usdc, trx, or generic crypto as usdt even with bepusdt provider', () => {
  const items = buildFooterPaymentItems(
    [
      { channel_type: 'usdc-trc20', provider_type: 'bepusdt', name: 'USDC' },
      { channel_type: 'usdc', provider_type: 'epusdt', name: 'USD Coin' },
      { channel_type: 'trx', provider_type: 'bepusdt', name: 'TRX' },
      { channel_type: 'crypto', provider_type: 'tokenpay', name: 'Crypto' },
      { channel_type: 'crypto', provider_type: 'bepusdt', name: 'Crypto BEP' },
      { channel_type: 'crypto', provider_type: 'epusdt', name: 'Crypto EP' },
    ],
    labelForKind,
  )
  assert.deepEqual(
    items.map((item) => ({ key: item.key, kind: item.kind, label: item.label })),
    [
      { key: 'other:usdc', kind: 'other', label: 'USDC' },
      { key: 'other:usd coin', kind: 'other', label: 'USD Coin' },
      { key: 'other:trx', kind: 'other', label: 'TRX' },
      { key: 'other:crypto', kind: 'other', label: 'Crypto' },
      { key: 'other:crypto bep', kind: 'other', label: 'Crypto BEP' },
      { key: 'other:crypto ep', kind: 'other', label: 'Crypto EP' },
    ],
  )
})

test('classifies known payment channel aliases and skips nameless invalid records', () => {
  const items = buildFooterPaymentItems(
    [
      null,
      { channel_type: '', provider_type: '', name: '   ' },
      { channel_type: 'alipay', provider_type: 'mola', name: '支付宝(5%)' },
      { channel_type: 'wxpay', provider_type: 'official', name: '微信' },
      { channel_type: 'stripe', provider_type: 'official', name: 'Stripe' },
      { channel_type: 'paypal', provider_type: 'paypal', name: 'PayPal' },
      { channel_type: 'qqpay', provider_type: 'epay', name: 'QQ' },
      { channel_type: 'epay', provider_type: 'alipay', name: '易支付' },
    ],
    labelForKind,
  )
  assert.deepEqual(items.map((i) => i.kind), ['alipay', 'wechat', 'card', 'paypal', 'qqpay'])
})

test('preserves first-seen order and backfills valid upload icon when earlier duplicate icon is invalid', () => {
  const opts = { currentOrigin: 'https://shop.example', apiBaseUrl: '' }
  const items = buildFooterPaymentItems(
    [
      { channel_type: 'alipay', name: 'A1', icon: '/uploads/../health' },
      { channel_type: 'wechat', name: 'W1', icon: '/health' },
      { channel_type: 'alipay', name: 'A2', icon: 'https://evil.example/uploads/a.png' },
      { channel_type: 'alipay', name: 'A3', icon: '/uploads/common/alipay.png' },
      { channel_type: 'alipay', name: 'A4', icon: '/uploads/common/second.png' },
    ],
    labelForKind,
    opts,
  )
  assert.equal(items.length, 2)
  assert.equal(items[0].kind, 'alipay')
  assert.equal(items[0].icon, 'https://shop.example/uploads/common/alipay.png')
  assert.equal(items[1].kind, 'wechat')
  assert.equal(items[1].icon, '')
})

test('resolveSafePaymentIconUrl enforces origin allowlist and normalized /uploads/ prefix', () => {
  const opts = { currentOrigin: 'https://shop.example', apiBaseUrl: '' }
  assert.equal(resolveSafePaymentIconUrl('/uploads/common/a.png', opts), 'https://shop.example/uploads/common/a.png')
  assert.equal(resolveSafePaymentIconUrl('https://shop.example/uploads/a.png', opts), 'https://shop.example/uploads/a.png')

  const apiOpts = { currentOrigin: 'https://shop.example', apiBaseUrl: 'https://api.example/sub' }
  assert.equal(resolveSafePaymentIconUrl('/uploads/icon.png', apiOpts), 'https://api.example/sub/uploads/icon.png')
  assert.equal(resolveSafePaymentIconUrl('https://api.example/uploads/icon.png', apiOpts), 'https://api.example/uploads/icon.png')
  assert.equal(resolveSafePaymentIconUrl('https://api.example/sub/health', apiOpts), '')

  const relApiOpts = { currentOrigin: 'https://shop.example', apiBaseUrl: '/api-sub' }
  assert.equal(resolveSafePaymentIconUrl('/uploads/icon.png', relApiOpts), 'https://shop.example/api-sub/uploads/icon.png')
  assert.equal(resolveSafePaymentIconUrl('/api-sub/health', relApiOpts), '')

  for (const bad of [
    '',
    '   ',
    '/health',
    '/favicon.ico',
    '/api/v1/public/config',
    '/uploads/',
    '/uploads/../health',
    '/uploads/%2e%2e/health',
    '/uploads/common\\evil.png',
    'https://evil.example/uploads/a.png',
    '//evil.example/uploads/a.png',
    'javascript:alert(1)',
    'data:image/svg+xml,<svg/>',
    'https://shop.example/uploads/../api/v1/public/config',
  ]) {
    assert.equal(resolveSafePaymentIconUrl(bad, opts), '', `expected rejection for ${bad}`)
  }
})
