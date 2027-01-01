import openai from '@/assets/brands/openai.svg'
import claude from '@/assets/brands/claude.svg'
import gemini from '@/assets/brands/gemini.svg'
import { getImageUrl } from './image'

export const brandLogos = { gpt: openai, claude, gemini } as const
export type Brand = keyof typeof brandLogos
export type BrandMarkKind = Brand | 'receive-sms' | 'static-ip' | 'agents' | 'fallback'
type ProductHint = {
  slug?: unknown
  title?: unknown
  category?: { slug?: unknown; name?: unknown; icon?: string | null } | null
}
const norm = (v: unknown) => String(v ?? '').normalize('NFKC').trim().toLowerCase()

function classify(slug: string, text: string): BrandMarkKind {
  if (slug.includes('sms')) return 'receive-sms'
  if (slug === 'ip' || slug.includes('static-ip')) return 'static-ip'
  if (/^agents?$/.test(slug) || slug.includes('reseller')) return 'agents'
  if (/^(gpt|chatgpt|openai)$/.test(slug)) return 'gpt'
  if (slug === 'claude' || slug === 'gemini') return slug
  if (/接[码碼]|[验驗][证證][码碼]|receive-sms|\bsms\b/.test(text)) return 'receive-sms'
  if (/[静靜][态態]|住宅\s*ip|\bisp\b|static-ip|proxy/.test(text)) return 'static-ip'
  if (/代理分[销銷]|[网網]站代理|\bagents?\b|\breseller\b/.test(text)) return 'agents'
  if (/claude/.test(text)) return 'claude'
  if (/gemini|google\s*ai/.test(text)) return 'gemini'
  if (/chat[\s-]*gpt|open[\s-]*ai|codex|(?:^|[^a-z0-9])gpt(?![a-z])/.test(text)) return 'gpt'
  return 'fallback'
}

export function resolveBrandLogo(p: ProductHint | null | undefined, localize: (v: unknown) => string) {
  const cat = p?.category
  const read = (v: unknown) => typeof v === 'string' ? v : localize(v)
  const text = [p?.slug, read(p?.title), read(cat?.name)].map(norm).join(' ')
  const kind = classify(norm(cat?.slug), text)
  const brand = kind === 'gpt' || kind === 'claude' || kind === 'gemini' ? kind : null
  const icon = typeof cat?.icon === 'string' ? cat.icon.trim() : ''
  return { kind, brand, logoSrc: brand ? brandLogos[brand] : '', iconSrc: getImageUrl(icon) }
}
