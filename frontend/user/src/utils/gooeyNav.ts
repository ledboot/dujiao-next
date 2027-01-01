export interface GooeyNavItem {
  key: string
  label: string
  to?: string
  href?: string
  target?: string
  /** Renders item through the #trigger scoped slot in interactive list while keeping identical geometry in active-text overlay */
  slotTrigger?: boolean
  /** Renders a trailing chevron icon (used by Navbar overflow "More" trigger) */
  hasChevron?: boolean
  /** Rotates trailing chevron 180deg when popover is open */
  chevronOpen?: boolean
}

export type GooeyNavVariant = 'navbar' | 'catalog' | 'subtle'
export type GooeyNavPalette = 'light' | 'dark'

export interface GooeyThemeSpec {
  cssVars: Record<string, string>
  pillColor: string
  activeTextColor: string
  hoverColor: string
  shadow: number
  dropletColors: string[]
}

export function resolveGooeyTheme(
  palette: GooeyNavPalette,
  variant: GooeyNavVariant,
): GooeyThemeSpec {
  if (palette === 'dark') {
    if (variant === 'subtle') {
      const pillColor = '#66DDB5'
      const activeTextColor = '#0B1512'
      return {
        pillColor,
        activeTextColor,
        hoverColor: 'rgba(102, 221, 181, 0.14)',
        shadow: 0.28,
        dropletColors: ['#66DDB5', '#2CC498', '#90DBD1', '#FFD45C'],
        cssVars: {
          '--gn-frame': 'rgba(22, 57, 47, 0.72)',
          '--gn-frame-edge': 'rgba(102, 221, 181, 0.18)',
          '--gn-frame-highlight': 'rgba(244, 241, 230, 0.07)',
          '--gn-frame-shadow':
            '0 10px 24px -14px rgba(0, 8, 6, 0.65), 0 2px 6px -3px rgba(0, 8, 6, 0.36)',
          '--gn-ink': '#F4F1E6',
          '--gn-muted': '#B8C8C0',
          '--gn-pill': pillColor,
          '--gn-active-ink': activeTextColor,
        },
      }
    }

    const pillColor = '#2CC498'
    const activeTextColor = '#0B1512'
    return {
      pillColor,
      activeTextColor,
      hoverColor: 'rgba(102, 221, 181, 0.13)',
      shadow: 0.36,
      dropletColors: ['#2CC498', '#66DDB5', '#23AC85', '#FFD45C'],
      cssVars: {
        '--gn-frame':
          variant === 'catalog' ? 'rgba(23, 42, 36, 0.94)' : 'rgba(23, 42, 36, 0.84)',
        '--gn-frame-edge': 'rgba(102, 221, 181, 0.16)',
        '--gn-frame-highlight': 'rgba(244, 241, 230, 0.08)',
        '--gn-frame-shadow':
          '0 16px 32px -16px rgba(0, 8, 6, 0.74), 0 4px 10px -4px rgba(0, 8, 6, 0.45)',
        '--gn-ink': '#F4F1E6',
        '--gn-muted': '#A4B9AE',
        '--gn-pill': pillColor,
        '--gn-active-ink': activeTextColor,
      },
    }
  }

  if (variant === 'subtle') {
    const pillColor = '#14765C'
    const activeTextColor = '#FFFFFF'
    return {
      pillColor,
      activeTextColor,
      hoverColor: 'rgba(16, 63, 56, 0.08)',
      shadow: 0.14,
      dropletColors: ['#14765C', '#103F38', '#228F70', '#FFCC43'],
      cssVars: {
        '--gn-frame': 'rgba(227, 243, 233, 0.72)',
        '--gn-frame-edge': 'rgba(20, 118, 92, 0.16)',
        '--gn-frame-highlight': 'rgba(255, 255, 255, 0.90)',
        '--gn-frame-shadow':
          '0 6px 16px -12px rgba(16, 63, 56, 0.18), 0 1px 4px -2px rgba(16, 63, 56, 0.08)',
        '--gn-ink': '#103F38',
        '--gn-muted': '#36584E',
        '--gn-pill': pillColor,
        '--gn-active-ink': activeTextColor,
      },
    }
  }

  const pillColor = '#103F38'
  const activeTextColor = '#FCFBF4'
  return {
    pillColor,
    activeTextColor,
    hoverColor: 'rgba(20, 118, 92, 0.10)',
    shadow: 0.18,
    dropletColors: ['#103F38', '#14765C', '#1D8A6B', '#FFCC43'],
    cssVars: {
      '--gn-frame':
        variant === 'catalog' ? 'rgba(236, 241, 230, 0.94)' : 'rgba(232, 241, 232, 0.80)',
      '--gn-frame-edge': 'rgba(16, 63, 56, 0.13)',
      '--gn-frame-highlight': 'rgba(255, 255, 255, 0.92)',
      '--gn-frame-shadow':
        '0 10px 24px -16px rgba(16, 63, 56, 0.24), 0 2px 6px -3px rgba(16, 63, 56, 0.10)',
      '--gn-ink': '#103F38',
      '--gn-muted': '#3D5E55',
      '--gn-pill': pillColor,
      '--gn-active-ink': activeTextColor,
    },
  }
}

export function parseColorRgba(value: string): [number, number, number, number] {
  const match = /^#?([0-9a-f]{3}|[0-9a-f]{6})$/i.exec(String(value).trim())
  if (match && match[1]) {
    const hex =
      match[1].length === 3 ? match[1].replace(/./g, (digit) => digit + digit) : match[1]
    return [
      parseInt(hex.slice(0, 2), 16) / 255,
      parseInt(hex.slice(2, 4), 16) / 255,
      parseInt(hex.slice(4, 6), 16) / 255,
      1,
    ]
  }
  const rgba = /rgba?\(([^)]+)\)/i.exec(String(value))
  if (rgba && rgba[1]) {
    const parts = rgba[1].split(',').map((part) => parseFloat(part))
    if (parts.length >= 3 && parts.slice(0, 3).every((n) => Number.isFinite(n))) {
      const alpha = parts[3]
      return [
        (parts[0] as number) / 255,
        (parts[1] as number) / 255,
        (parts[2] as number) / 255,
        alpha !== undefined && Number.isFinite(alpha) ? alpha : 1,
      ]
    }
  }
  return [1, 1, 1, 1]
}

export function clamp01(value: number): number {
  return Math.min(1, Math.max(0, value))
}

export function travelEase(t: number): number {
  const x = clamp01(t)
  return x < 0.5 ? 4 * x * x * x : 1 - (-2 * x + 2) ** 3 / 2
}

export function cubicBezier(a: number, b: number, c: number, d: number, t: number): number {
  const u = 1 - t
  return u * u * u * a + 3 * u * u * t * b + 3 * u * t * t * c + t * t * t * d
}

export function buildPillSvgPath(x: number, y: number, w: number, h: number): string {
  if (w <= 0.5 || h <= 0.5) return ''
  const r = Math.min(w, h) / 2
  return `M${x + r},${y}H${x + w - r}A${r},${r} 0 0 1 ${x + w},${y + r}V${y + h - r}A${r},${r} 0 0 1 ${x + w - r},${y + h}H${x + r}A${r},${r} 0 0 1 ${x},${y + h - r}V${y + r}A${r},${r} 0 0 1 ${x + r},${y}Z`
}

export function resolveActiveIndex(
  items: readonly { key: string }[],
  activeKey: string | null | undefined,
): number {
  if (activeKey === null || activeKey === undefined) return -1
  return items.findIndex((item) => item.key === activeKey)
}
