import test from 'node:test'
import assert from 'node:assert/strict'
import {
  buildPillSvgPath,
  clamp01,
  cubicBezier,
  parseColorRgba,
  resolveActiveIndex,
  resolveGooeyTheme,
  travelEase,
  type GooeyNavPalette,
  type GooeyNavVariant,
} from '../src/utils/gooeyNav.ts'

function relativeLuminance(rgb: [number, number, number]): number {
  const toLinear = (channel: number) =>
    channel <= 0.03928 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4
  const [r, g, b] = rgb.map(toLinear) as [number, number, number]
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}

function contrastRatio(hexA: string, hexB: string): number {
  const a = parseColorRgba(hexA)
  const b = parseColorRgba(hexB)
  const l1 = relativeLuminance([a[0], a[1], a[2]])
  const l2 = relativeLuminance([b[0], b[1], b[2]])
  const lighter = Math.max(l1, l2)
  const darker = Math.min(l1, l2)
  return (lighter + 0.05) / (darker + 0.05)
}

test('parseColorRgba parses hex3, hex6, rgba, and falls back on invalid values', () => {
  const pine = parseColorRgba('#103F38')
  assert.ok(Math.abs(pine[0] - 0x10 / 255) < 1e-6)
  assert.ok(Math.abs(pine[1] - 0x3f / 255) < 1e-6)
  assert.ok(Math.abs(pine[2] - 0x38 / 255) < 1e-6)
  assert.equal(pine[3], 1)

  assert.deepEqual(parseColorRgba('#fff'), [1, 1, 1, 1])

  const hover = parseColorRgba('rgba(20, 118, 92, 0.10)')
  assert.ok(Math.abs(hover[0] - 20 / 255) < 1e-6)
  assert.ok(Math.abs(hover[1] - 118 / 255) < 1e-6)
  assert.ok(Math.abs(hover[2] - 92 / 255) < 1e-6)
  assert.ok(Math.abs(hover[3] - 0.1) < 1e-6)

  assert.deepEqual(parseColorRgba('not-a-color'), [1, 1, 1, 1])
})

test('resolveActiveIndex handles matching, missing, null, and undefined keys', () => {
  const items = [{ key: 'home' }, { key: 'products' }, { key: 'blog' }]
  assert.equal(resolveActiveIndex(items, 'products'), 1)
  assert.equal(resolveActiveIndex(items, 'missing'), -1)
  assert.equal(resolveActiveIndex(items, null), -1)
  assert.equal(resolveActiveIndex(items, undefined), -1)
})

test('buildPillSvgPath returns empty string for non-positive dimensions and valid M...Z path otherwise', () => {
  assert.equal(buildPillSvgPath(0, 0, 0, 36), '')
  assert.equal(buildPillSvgPath(0, 0, 80, 0.4), '')
  const path = buildPillSvgPath(4, 2, 92, 36)
  assert.ok(path.startsWith('M'))
  assert.ok(path.endsWith('Z'))
  assert.ok(path.includes('A18,18'))
})

test('clamp01, travelEase, and cubicBezier satisfy boundary and clamping invariants', () => {
  assert.equal(clamp01(-0.5), 0)
  assert.equal(clamp01(0.42), 0.42)
  assert.equal(clamp01(1.8), 1)

  assert.equal(travelEase(-1), 0)
  assert.equal(travelEase(0), 0)
  assert.equal(travelEase(0.5), 0.5)
  assert.equal(travelEase(1), 1)
  assert.equal(travelEase(2), 1)

  assert.equal(cubicBezier(0, 0.25, 0.75, 1, 0), 0)
  assert.equal(cubicBezier(0, 0.25, 0.75, 1, 0.5), 0.5)
  assert.equal(cubicBezier(0, 0.25, 0.75, 1, 1), 1)
})

test('resolveGooeyTheme exposes WCAG >= 4.5 contrast and pomelo gold droplets across all variants', () => {
  const palettes: GooeyNavPalette[] = ['light', 'dark']
  const variants: GooeyNavVariant[] = ['navbar', 'catalog', 'subtle']

  for (const palette of palettes) {
    for (const variant of variants) {
      const spec = resolveGooeyTheme(palette, variant)
      assert.equal(spec.cssVars['--gn-pill'], spec.pillColor)
      assert.equal(spec.cssVars['--gn-active-ink'], spec.activeTextColor)
      assert.ok(spec.dropletColors.length >= 3)
      const expectedGold = palette === 'dark' ? '#FFD45C' : '#FFCC43'
      assert.ok(
        spec.dropletColors.includes(expectedGold),
        `expected ${palette}/${variant} dropletColors to include ${expectedGold}`,
      )
      const ratio = contrastRatio(spec.activeTextColor, spec.pillColor)
      assert.ok(
        ratio >= 4.5,
        `expected ${palette}/${variant} contrast ratio >= 4.5, got ${ratio.toFixed(2)}`,
      )
    }
  }
})
