<template>
  <nav
    class="gooey-nav"
    :class="[
      `gooey-nav--${size}`,
      `gooey-nav--${variant}`,
      {
        'gooey-nav--framed': frame,
        'gooey-nav--wrapped': isWrapped,
      },
    ]"
    :style="themeSpec.cssVars"
    :aria-label="ariaLabel"
  >
    <span v-if="frame" class="gooey-nav__rim" aria-hidden="true" />
    <div ref="stageRef" class="gooey-nav__stage">
      <canvas ref="canvasRef" class="gooey-nav__canvas" aria-hidden="true" />
      <span ref="fallbackRef" class="gooey-nav__fallback" aria-hidden="true" />

      <ul ref="listRef" class="gooey-nav__list">
        <li
          v-for="(item, index) in items"
          :key="item.key"
          class="gooey-nav__item"
          :data-gooey-index="index"
          :data-active="index === activeIndex ? '' : undefined"
        >
          <slot
            v-if="item.slotTrigger"
            name="trigger"
            :item="item"
            :index="index"
            :is-active="index === activeIndex"
            link-class="gooey-nav__link"
          />
          <router-link
            v-else-if="item.to"
            :to="item.to"
            class="gooey-nav__link"
            :aria-current="ariaMode === 'nav' && index === activeIndex ? 'page' : undefined"
            @click="handleItemClick(item, index)"
          >
            <span class="gooey-nav__label">{{ item.label }}</span>
            <ChevronDown
              v-if="item.hasChevron"
              class="gooey-nav__chevron"
              :class="{ 'rotate-180': item.chevronOpen }"
              aria-hidden="true"
            />
          </router-link>
          <a
            v-else-if="item.href"
            :href="item.href"
            :target="item.target"
            rel="noopener noreferrer"
            class="gooey-nav__link"
            @click="handleItemClick(item, index)"
          >
            <span class="gooey-nav__label">{{ item.label }}</span>
            <ChevronDown
              v-if="item.hasChevron"
              class="gooey-nav__chevron"
              :class="{ 'rotate-180': item.chevronOpen }"
              aria-hidden="true"
            />
          </a>
          <button
            v-else
            type="button"
            class="gooey-nav__link"
            :aria-pressed="ariaMode === 'filter' ? (index === activeIndex ? 'true' : 'false') : undefined"
            :aria-current="ariaMode === 'nav' && index === activeIndex ? 'page' : undefined"
            @click="handleItemClick(item, index)"
          >
            <span class="gooey-nav__label">{{ item.label }}</span>
            <ChevronDown
              v-if="item.hasChevron"
              class="gooey-nav__chevron"
              :class="{ 'rotate-180': item.chevronOpen }"
              aria-hidden="true"
            />
          </button>
        </li>
      </ul>

      <ul
        ref="overlayRef"
        class="gooey-nav__list gooey-nav__list--active"
        aria-hidden="true"
      >
        <li
          v-for="item in items"
          :key="`overlay-${item.key}`"
          class="gooey-nav__item"
        >
          <span class="gooey-nav__link">
            <span class="gooey-nav__label">{{ item.label }}</span>
            <ChevronDown
              v-if="item.hasChevron"
              class="gooey-nav__chevron"
              :class="{ 'rotate-180': item.chevronOpen }"
              aria-hidden="true"
            />
          </span>
        </li>
      </ul>
    </div>
  </nav>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { ChevronDown } from 'lucide-vue-next'
import { useTheme } from '../utils/theme'
import {
  buildPillSvgPath,
  clamp01,
  cubicBezier,
  parseColorRgba,
  resolveActiveIndex,
  resolveGooeyTheme,
  travelEase,
  type GooeyNavItem,
  type GooeyNavPalette,
  type GooeyNavVariant,
} from '../utils/gooeyNav'

const MAX_DROPS = 32
const MAX_PILLS = 4
const MARGIN = 52

const VERTEX_SHADER = `#version 300 es
in vec2 aPosition;
void main() {
  gl_Position = vec4(aPosition, 0.0, 1.0);
}
`

const FRAGMENT_SHADER = `#version 300 es
precision highp float;

uniform vec2 uSize;
uniform float uRatio;
uniform vec4 uPills[${MAX_PILLS}];
uniform vec4 uHover;
uniform vec4 uDrops[${MAX_DROPS}];
uniform vec2 uTails[${MAX_DROPS}];
uniform vec3 uTints[${MAX_DROPS}];
uniform int uCount;
uniform float uSmooth;
uniform vec3 uPill;
uniform vec4 uHoverColor;
uniform float uShadow;

out vec4 outColor;

float sdPill(vec2 p, vec4 box) {
  vec2 extent = max(box.zw, vec2(0.0));
  float r = min(extent.x, extent.y);
  vec2 q = abs(p - box.xy) - extent + r;
  return length(max(q, 0.0)) + min(max(q.x, q.y), 0.0) - r;
}

float sdCapsule(vec2 p, vec2 a, vec2 b, float r) {
  vec2 pa = p - a;
  vec2 ba = b - a;
  float h = clamp(dot(pa, ba) / max(dot(ba, ba), 0.0001), 0.0, 1.0);
  return length(pa - ba * h) - r;
}

vec4 blend(vec4 a, vec4 b, float k) {
  float h = clamp(0.5 + 0.5 * (b.w - a.w) / k, 0.0, 1.0);
  return vec4(mix(b.rgb, a.rgb, h), mix(b.w, a.w, h) - k * h * (1.0 - h));
}

vec4 field(vec2 p) {
  vec4 shape = vec4(uPill, 1e5);
  for (int i = 0; i < ${MAX_PILLS}; i++) {
    vec4 pill = uPills[i];
    if (pill.z <= 0.0) continue;
    shape = blend(shape, vec4(uPill, sdPill(p, pill)), uSmooth);
  }
  for (int i = 0; i < ${MAX_DROPS}; i++) {
    if (i >= uCount) break;
    vec4 drop = uDrops[i];
    if (drop.z <= 0.0) continue;
    float d = sdCapsule(p, drop.xy, drop.xy - uTails[i], drop.z);
    if (d > shape.w + uSmooth) continue;
    shape = blend(shape, vec4(uTints[i], d), uSmooth);
  }
  return shape;
}

void main() {
  vec2 p = vec2(gl_FragCoord.x, uSize.y * uRatio - gl_FragCoord.y) / uRatio;
  vec4 shape = field(p);
  float d = shape.w;
  float aa = max(fwidth(d), 0.35);
  float body = clamp(0.5 - d / aa, 0.0, 1.0);

  vec2 grad = vec2(dFdx(d), -dFdy(d));
  vec2 n = length(grad) > 0.0001 ? normalize(grad) : vec2(0.0, 1.0);
  float rim = (1.0 - smoothstep(0.0, 1.6, -d)) * max(0.0, -n.y) * 0.3;
  vec3 fill = mix(shape.rgb, vec3(1.0), rim) * (1.0 - 0.06 * max(0.0, n.y) * (1.0 - smoothstep(0.0, 6.0, -d)));

  float lifted = field(p - vec2(0.0, 3.0)).w;
  float shadow = (1.0 - smoothstep(-3.0, 9.0, lifted)) * uShadow * (1.0 - body);

  float hover = clamp(0.5 - sdPill(p, uHover) / aa, 0.0, 1.0) * uHoverColor.a;

  vec4 color = vec4(0.0, 0.0, 0.0, shadow);
  color = vec4(uHoverColor.rgb * hover, hover) + color * (1.0 - hover);
  color = vec4(fill * body, body) + color * (1.0 - body);
  outColor = color;
}
`

const UNIFORMS = [
  'uSize',
  'uRatio',
  'uPills',
  'uHover',
  'uDrops',
  'uTails',
  'uTints',
  'uCount',
  'uSmooth',
  'uPill',
  'uHoverColor',
  'uShadow',
] as const

type UniformName = (typeof UNIFORMS)[number]

interface Pipeline {
  program: WebGLProgram
  uniforms: Record<UniformName, WebGLUniformLocation | null>
  buffer: WebGLBuffer | null
  position: number
}

interface ItemRect {
  x: number
  y: number
  w: number
  h: number
}

interface PillState {
  mass: number
  scale: number
  velocity: number
  outgoing: number
}

interface DropState {
  x: number
  y: number
  vx: number
  vy: number
  mass: number
  size: number
  given: number
  source: number
  index: number
  leave: number
  start: number
  duration: number
  path: [number, number, number, number, number, number, number, number]
  emerged: number
  absorbed: number
  state: 'waiting' | 'flying' | 'absorbing'
  tint: [number, number, number, number] | null
}

interface EngineHandle {
  go: (index: number, animate?: boolean) => void
  syncLayout: () => void
  refresh: () => void
}

const props = withDefaults(
  defineProps<{
    items: GooeyNavItem[]
    activeKey?: string | null
    variant?: GooeyNavVariant
    size?: 'sm' | 'md'
    ariaLabel?: string
    ariaMode?: 'nav' | 'filter'
    frame?: boolean
    animationTime?: number
    particleCount?: number
    timeVariance?: number
    spread?: number
    gooeyness?: number
    wobble?: number
    hoverEffect?: boolean
  }>(),
  {
    activeKey: null,
    variant: 'catalog',
    size: 'md',
    ariaLabel: undefined,
    ariaMode: 'filter',
    frame: true,
    animationTime: 560,
    particleCount: 14,
    timeVariance: 260,
    spread: 46,
    gooeyness: 0.52,
    wobble: 0.48,
    hoverEffect: true,
  },
)

const emit = defineEmits<{
  select: [item: GooeyNavItem, index: number]
}>()

const { theme } = useTheme()
const isDomDark = ref(
  typeof document !== 'undefined' && document.documentElement.classList.contains('dark'),
)
const palette = computed<GooeyNavPalette>(() =>
  theme.value === 'dark' || isDomDark.value ? 'dark' : 'light',
)
const themeSpec = computed(() => resolveGooeyTheme(palette.value, props.variant))
const activeIndex = computed(() => resolveActiveIndex(props.items, props.activeKey))
const itemsSignature = computed(() =>
  props.items.map((item) => `${item.key}:${item.label}:${Boolean(item.hasChevron)}`).join('|'),
)

const stageRef = ref<HTMLElement | null>(null)
const canvasRef = ref<HTMLCanvasElement | null>(null)
const listRef = ref<HTMLElement | null>(null)
const overlayRef = ref<HTMLElement | null>(null)
const fallbackRef = ref<HTMLElement | null>(null)
const isWrapped = ref(false)

let engine: EngineHandle | null = null
let classObserver: MutationObserver | null = null
let reducedMotionQuery: MediaQueryList | null = null
let reducedMotionHandler: ((event: MediaQueryListEvent) => void) | null = null
let cleanupEngine: (() => void) | null = null
let reducedMotion = false
let disposed = false

const handleItemClick = (item: GooeyNavItem, index: number) => {
  emit('select', item, index)
}

const getSettings = () => ({
  animationTime: props.animationTime,
  particleCount: props.particleCount,
  timeVariance: props.timeVariance,
  spread: props.spread,
  gooeyness: props.gooeyness,
  wobble: props.wobble,
  hoverEffect: props.hoverEffect,
  pillRgb: parseColorRgba(themeSpec.value.pillColor),
  tints: themeSpec.value.dropletColors.map(parseColorRgba),
  hoverRgb: parseColorRgba(themeSpec.value.hoverColor),
  shadow: themeSpec.value.shadow,
})

const compileShader = (gl: WebGL2RenderingContext, type: number, source: string) => {
  const shader = gl.createShader(type)
  if (!shader) return null
  gl.shaderSource(shader, source)
  gl.compileShader(shader)
  if (!gl.getShaderParameter(shader, gl.COMPILE_STATUS)) {
    gl.deleteShader(shader)
    return null
  }
  return shader
}

const buildPipeline = (gl: WebGL2RenderingContext): Pipeline | null => {
  const vert = compileShader(gl, gl.VERTEX_SHADER, VERTEX_SHADER)
  const frag = compileShader(gl, gl.FRAGMENT_SHADER, FRAGMENT_SHADER)
  if (!vert || !frag) {
    if (vert) gl.deleteShader(vert)
    if (frag) gl.deleteShader(frag)
    return null
  }
  const program = gl.createProgram()
  if (!program) {
    gl.deleteShader(vert)
    gl.deleteShader(frag)
    return null
  }
  gl.attachShader(program, vert)
  gl.attachShader(program, frag)
  gl.linkProgram(program)
  gl.deleteShader(vert)
  gl.deleteShader(frag)
  if (!gl.getProgramParameter(program, gl.LINK_STATUS)) {
    gl.deleteProgram(program)
    return null
  }
  const uniforms = Object.fromEntries(
    UNIFORMS.map((name) => [name, gl.getUniformLocation(program, name)]),
  ) as Record<UniformName, WebGLUniformLocation | null>
  const buffer = gl.createBuffer()
  gl.bindBuffer(gl.ARRAY_BUFFER, buffer)
  gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1, -1, 1, -1, -1, 1, 1, 1]), gl.STATIC_DRAW)
  return {
    program,
    uniforms,
    buffer,
    position: gl.getAttribLocation(program, 'aPosition'),
  }
}

onMounted(() => {
  const stage = stageRef.value
  const canvas = canvasRef.value
  const list = listRef.value
  const overlay = overlayRef.value
  const fallback = fallbackRef.value
  if (!stage || !canvas || !list || !overlay || !fallback) return

  disposed = false
  isDomDark.value = document.documentElement.classList.contains('dark')
  if (typeof MutationObserver !== 'undefined') {
    classObserver = new MutationObserver(() => {
      isDomDark.value = document.documentElement.classList.contains('dark')
    })
    classObserver.observe(document.documentElement, {
      attributes: true,
      attributeFilter: ['class'],
    })
  }

  if (typeof window.matchMedia === 'function') {
    reducedMotionQuery = window.matchMedia('(prefers-reduced-motion: reduce)')
    reducedMotion = reducedMotionQuery.matches
    reducedMotionHandler = (event: MediaQueryListEvent) => {
      reducedMotion = event.matches
      if (reducedMotion) {
        engine?.go(activeIndex.value, false)
      }
    }
    reducedMotionQuery.addEventListener('change', reducedMotionHandler)
  }

  let gl: WebGL2RenderingContext | null = null
  let pipeline: Pipeline | null = null
  try {
    gl = canvas.getContext('webgl2', {
      alpha: true,
      premultipliedAlpha: true,
      antialias: false,
    })
    pipeline = gl ? buildPipeline(gl) : null
  } catch {
    gl = null
    pipeline = null
  }

  let contextLost = !pipeline
  const syncRenderSurface = () => {
    const useCanvas = !contextLost && Boolean(pipeline && gl)
    fallback.style.display = useCanvas ? 'none' : 'block'
    canvas.style.display = useCanvas ? 'block' : 'none'
  }
  syncRenderSurface()

  const view = { width: 0, height: 0 }
  let rects: ItemRect[] = []
  let target = -1
  const pills = new Map<number, PillState>()
  const drops: DropState[] = []
  const hover = { x: 0, y: 0, w: 0, h: 0, alpha: 0, index: -1 }
  const pillData = new Float32Array(MAX_PILLS * 4)
  const dropData = new Float32Array(MAX_DROPS * 4)
  const tailData = new Float32Array(MAX_DROPS * 2)
  const tintData = new Float32Array(MAX_DROPS * 3)
  let raf = 0
  let last = 0

  const measure = () => {
    const box = stage.getBoundingClientRect()
    const ratio = Math.min(window.devicePixelRatio || 1, 2)
    view.width = box.width
    view.height = box.height
    const outerWidth = box.width + MARGIN * 2
    const outerHeight = box.height + MARGIN * 2
    canvas.style.left = `${-MARGIN}px`
    canvas.style.top = `${-MARGIN}px`
    canvas.style.width = `${outerWidth}px`
    canvas.style.height = `${outerHeight}px`
    const width = Math.max(1, Math.round(outerWidth * ratio))
    const height = Math.max(1, Math.round(outerHeight * ratio))
    if (canvas.width !== width || canvas.height !== height) {
      canvas.width = width
      canvas.height = height
    }
    rects = Array.from(list.children).map((child) => {
      const rect = child.getBoundingClientRect()
      return {
        x: rect.left - box.left,
        y: rect.top - box.top,
        w: rect.width,
        h: rect.height,
      }
    })

    if (rects.length > 1) {
      let minY = Infinity
      let maxY = -Infinity
      for (const rect of rects) {
        if (rect.y < minY) minY = rect.y
        if (rect.y > maxY) maxY = rect.y
      }
      isWrapped.value = maxY - minY > 6
    } else {
      isWrapped.value = false
    }
  }

  const trace = (
    boxes: Array<{ cx: number; cy: number; hw: number; hh: number }>,
    blobs: Array<{ x: number; y: number; r: number; tx: number; ty: number }>,
    smooth: number,
  ) => {
    const field = (x: number, y: number) => {
      let d = 1e5
      const merge = (value: number) => {
        const h = clamp01(0.5 + (0.5 * (value - d)) / smooth)
        d = value + (d - value) * h - smooth * h * (1 - h)
      }
      for (const box of boxes) {
        const r = Math.min(box.hw, box.hh)
        const qx = Math.abs(x - box.cx) - box.hw + r
        const qy = Math.abs(y - box.cy) - box.hh + r
        merge(Math.hypot(Math.max(qx, 0), Math.max(qy, 0)) + Math.min(Math.max(qx, qy), 0) - r)
      }
      for (const blob of blobs) {
        const px = x - blob.x
        const py = y - blob.y
        const bx = -blob.tx
        const by = -blob.ty
        const span = bx * bx + by * by
        const h = span > 0.0001 ? clamp01((px * bx + py * by) / span) : 0
        const value = Math.hypot(px - bx * h, py - by * h) - blob.r
        if (value > d + smooth) continue
        merge(value)
      }
      return d
    }

    const step = 2
    const parts: string[] = []
    for (let y = 0; y < view.height; y += 1) {
      const cy = y + 0.5
      let previous = field(0, cy)
      let start: number | null = previous < 0 ? 0 : null
      for (let x = step; x <= view.width + step; x += step) {
        const value = field(Math.min(x, view.width), cy)
        if ((previous < 0) !== (value < 0)) {
          const cross = x - step + (step * previous) / (previous - value)
          if (value < 0) start = cross
          else if (start !== null) {
            parts.push(`M${start.toFixed(1)},${y}H${cross.toFixed(1)}V${y + 1}H${start.toFixed(1)}Z`)
            start = null
          }
        }
        previous = value
      }
      if (start !== null) {
        parts.push(`M${start.toFixed(1)},${y}H${view.width}V${y + 1}H${start.toFixed(1)}Z`)
      }
    }
    return parts.join('')
  }

  const getPill = (index: number): PillState => {
    let state = pills.get(index)
    if (!state) {
      state = { mass: 0, scale: 0, velocity: 0, outgoing: 0 }
      pills.set(index, state)
    }
    return state
  }

  const shape = (index: number, amount: number): ItemRect | null => {
    const rect = rects[index]
    if (!rect || amount <= 0.002) return null
    const h = rect.h * Math.min(1.08, 0.42 + 0.58 * Math.sqrt(Math.max(0, amount)))
    const w = Math.max(h, rect.w * Math.max(0, amount) ** 0.75)
    return {
      x: rect.x + rect.w / 2 - w / 2,
      y: rect.y + rect.h / 2 - h / 2,
      w,
      h,
    }
  }

  const plan = (drop: DropState, index: number, now: number, fresh: boolean) => {
    const s = getSettings()
    const rect = rects[index]
    if (!rect) return
    const reach = Math.max(0, s.spread)
    const ex = rect.x + rect.w / 2 + (Math.random() - 0.5) * rect.w * 0.45
    const ey = rect.y + rect.h / 2 + (Math.random() - 0.5) * rect.h * 0.2
    const base = Math.max(0.15, s.animationTime / 1000)
    const variance = (Math.random() - 0.5) * (Math.max(0, s.timeVariance) / 1000)
    const duration = Math.max(0.15, base * (0.62 + Math.random() * 0.32) + variance * 0.6)
    const out = Math.random() * Math.PI * 2
    const into = Math.random() * Math.PI * 2
    const burst = reach * (0.7 + Math.random() * 0.6)
    const swing = reach * (0.55 + Math.random() * 0.55)
    const carry = Math.min(duration / 3, 0.12)
    drop.index = index
    drop.start = now
    drop.duration = duration
    drop.path = [
      drop.x,
      drop.y,
      fresh ? drop.x + Math.cos(out) * burst * 1.6 : drop.x + drop.vx * carry,
      fresh ? drop.y + Math.sin(out) * burst * 1.6 : drop.y + drop.vy * carry,
      ex + Math.cos(into) * swing * 1.5,
      ey + Math.sin(into) * swing * 1.5,
      ex,
      ey,
    ]
  }

  const emitDrops = (from: number, to: number, now: number) => {
    const s = getSettings()
    const source = pills.get(from)
    const rect = rects[from]
    if (!source || !rect || !rects[to]) return
    const available = source.mass - source.outgoing
    if (available <= 0.002) return
    const room = MAX_DROPS - drops.length
    const count = Math.min(room, Math.max(1, Math.round(Math.max(1, s.particleCount) * available)))
    if (count <= 0) return
    const windowSec = Math.max(0.15, s.animationTime / 1000) * 0.16
    for (let i = 0; i < count; i += 1) {
      const mass = available / count
      source.outgoing += mass
      drops.push({
        x: rect.x + rect.w / 2 + (Math.random() - 0.5) * rect.w * 0.6,
        y: rect.y + rect.h / 2 + (Math.random() - 0.5) * rect.h * 0.3,
        vx: 0,
        vy: 0,
        mass,
        size: 0.8 + Math.random() * 0.4,
        given: 0,
        source: from,
        index: to,
        leave: now + Math.random() * windowSec * 1000,
        start: now,
        duration: 0.3,
        path: [0, 0, 0, 0, 0, 0, 0, 0],
        emerged: 0,
        absorbed: 0,
        state: 'waiting',
        tint: s.tints.length ? (s.tints[Math.floor(Math.random() * s.tints.length)] ?? null) : null,
      })
    }
  }

  const render = () => {
    const s = getSettings()
    const baseHeight = (target >= 0 ? rects[target]?.h : undefined) ?? rects[0]?.h ?? 36
    const smooth = baseHeight * (0.18 + 0.5 * clamp01(s.gooeyness))
    const boxes: Array<{ cx: number; cy: number; hw: number; hh: number }> = []
    const blobs: Array<{
      x: number
      y: number
      r: number
      tx: number
      ty: number
      tint: [number, number, number, number] | null
    }> = []

    for (const [index, state] of pills) {
      const box = shape(index, state.scale)
      if (box) {
        boxes.push({
          cx: box.x + box.w / 2,
          cy: box.y + box.h / 2,
          hw: box.w / 2,
          hh: box.h / 2,
        })
      }
    }

    for (const drop of drops) {
      if (drop.state === 'waiting') continue
      const radius = 0.26 * baseHeight * drop.size * Math.min(drop.emerged, 1 - drop.absorbed)
      if (radius <= 0.05) continue
      const speed = Math.hypot(drop.vx, drop.vy)
      const length = Math.min(radius * 1.1, speed * 0.018)
      blobs.push({
        x: drop.x,
        y: drop.y,
        r: radius,
        tx: speed > 0.01 ? (drop.vx / speed) * length : 0,
        ty: speed > 0.01 ? (drop.vy / speed) * length : 0,
        tint: drop.tint,
      })
    }

    if (boxes.length === 0 && blobs.length === 0) {
      overlay.style.clipPath = 'inset(100%)'
      overlay.style.visibility = 'hidden'
    } else if (boxes.length === 1 && blobs.length === 0) {
      const box = boxes[0]!
      overlay.style.clipPath = `path('${buildPillSvgPath(
        box.cx - box.hw,
        box.cy - box.hh,
        box.hw * 2,
        box.hh * 2,
      )}')`
      overlay.style.visibility = 'visible'
    } else {
      overlay.style.clipPath = `path('${trace(boxes, blobs, smooth) || 'M0,0Z'}')`
      overlay.style.visibility = 'visible'
    }

    if (contextLost || !pipeline || !gl) {
      const box = target >= 0 ? shape(target, 1) : null
      if (box) {
        fallback.style.transform = `translate(${box.x.toFixed(2)}px, ${box.y.toFixed(2)}px)`
        fallback.style.width = `${box.w}px`
        fallback.style.height = `${box.h}px`
        fallback.style.opacity = '1'
      } else {
        fallback.style.opacity = '0'
      }
      return
    }

    let slot = 0
    for (const box of boxes) {
      if (slot >= MAX_PILLS) break
      pillData[slot * 4] = box.cx + MARGIN
      pillData[slot * 4 + 1] = box.cy + MARGIN
      pillData[slot * 4 + 2] = box.hw
      pillData[slot * 4 + 3] = box.hh
      slot += 1
    }
    pillData.fill(0, slot * 4)

    let count = 0
    for (const blob of blobs) {
      if (count >= MAX_DROPS) break
      dropData[count * 4] = blob.x + MARGIN
      dropData[count * 4 + 1] = blob.y + MARGIN
      dropData[count * 4 + 2] = blob.r
      dropData[count * 4 + 3] = 0
      tailData[count * 2] = blob.tx
      tailData[count * 2 + 1] = blob.ty
      const tint = blob.tint || s.pillRgb
      tintData[count * 3] = tint[0]
      tintData[count * 3 + 1] = tint[1]
      tintData[count * 3 + 2] = tint[2]
      count += 1
    }

    const { program, uniforms, buffer, position } = pipeline
    gl.viewport(0, 0, canvas.width, canvas.height)
    gl.clearColor(0, 0, 0, 0)
    gl.clear(gl.COLOR_BUFFER_BIT)
    gl.useProgram(program)
    gl.bindBuffer(gl.ARRAY_BUFFER, buffer)
    gl.enableVertexAttribArray(position)
    gl.vertexAttribPointer(position, 2, gl.FLOAT, false, 0, 0)
    gl.uniform2f(uniforms.uSize, view.width + MARGIN * 2, view.height + MARGIN * 2)
    gl.uniform1f(uniforms.uRatio, canvas.width / Math.max(1, view.width + MARGIN * 2))
    gl.uniform4fv(uniforms.uPills, pillData)
    gl.uniform4f(
      uniforms.uHover,
      hover.x + MARGIN,
      hover.y + MARGIN,
      hover.w / 2,
      hover.h / 2,
    )
    gl.uniform4fv(uniforms.uDrops, dropData)
    gl.uniform2fv(uniforms.uTails, tailData)
    gl.uniform3fv(uniforms.uTints, tintData)
    gl.uniform1i(uniforms.uCount, count)
    gl.uniform1f(uniforms.uSmooth, smooth)
    gl.uniform3f(uniforms.uPill, s.pillRgb[0], s.pillRgb[1], s.pillRgb[2])
    gl.uniform4f(
      uniforms.uHoverColor,
      s.hoverRgb[0],
      s.hoverRgb[1],
      s.hoverRgb[2],
      s.hoverRgb[3] * hover.alpha,
    )
    gl.uniform1f(uniforms.uShadow, s.shadow)
    gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4)
  }

  const frameStep = (now: number) => {
    raf = 0
    if (disposed) return
    const s = getSettings()
    const dt = Math.min(0.05, (now - last) / 1000 || 0)
    last = now
    const emergeTime = 0.09
    const absorbTime = 0.12

    for (let i = drops.length - 1; i >= 0; i -= 1) {
      const drop = drops[i]!
      if (drop.state === 'waiting') {
        if (now < drop.leave) continue
        drop.state = 'flying'
        plan(drop, drop.index, now, true)
      }
      if (drop.state === 'flying') {
        drop.emerged = Math.min(1, drop.emerged + dt / emergeTime)
        const source = pills.get(drop.source)
        if (source && drop.given < drop.mass) {
          const step = Math.min(drop.mass * (dt / emergeTime), drop.mass - drop.given)
          source.mass = Math.max(0, source.mass - step)
          source.outgoing = Math.max(0, source.outgoing - step)
          drop.given += step
        }
        const t = clamp01((now - drop.start) / 1000 / drop.duration)
        const eased = travelEase(t)
        const [x0, y0, x1, y1, x2, y2, x3, y3] = drop.path
        const x = cubicBezier(x0, x1, x2, x3, eased)
        const y = cubicBezier(y0, y1, y2, y3, eased)
        if (dt > 0) {
          drop.vx = (x - drop.x) / dt
          drop.vy = (y - drop.y) / dt
        }
        drop.x = x
        drop.y = y
        if (t >= 1) drop.state = 'absorbing'
      }
      if (drop.state === 'absorbing') {
        const step = Math.min(1 - drop.absorbed, dt / absorbTime)
        drop.absorbed += step
        drop.vx *= 0.8
        drop.vy *= 0.8
        const host = getPill(drop.index)
        host.mass = Math.min(1, host.mass + drop.mass * step)
        if (drop.absorbed >= 1) drops.splice(i, 1)
      }
    }

    const zeta = reducedMotion ? 1 : 1 - 0.72 * clamp01(s.wobble)
    const omega = 26
    const steps = Math.max(1, Math.ceil(dt / (1 / 240)))
    const h = dt / steps
    for (const [index, state] of pills) {
      for (let n = 0; n < steps; n += 1) {
        state.velocity +=
          (omega * omega * (state.mass - state.scale) - 2 * zeta * omega * state.velocity) * h
        state.scale += state.velocity * h
      }
      if (
        index !== target &&
        state.mass <= 0.002 &&
        state.outgoing <= 0.002 &&
        Math.abs(state.scale) < 0.004
      ) {
        pills.delete(index)
      }
    }

    if (hover.index >= 0 && rects[hover.index]) {
      const rect = rects[hover.index]!
      const k = 1 - Math.exp(-dt / 0.06)
      hover.x += (rect.x + rect.w / 2 - hover.x) * k
      hover.y += (rect.y + rect.h / 2 - hover.y) * k
      hover.w += (rect.w - hover.w) * k
      hover.h += (rect.h - hover.h) * k
    }
    const hoverGoal = s.hoverEffect && hover.index >= 0 && hover.index !== target ? 1 : 0
    hover.alpha += (hoverGoal - hover.alpha) * (1 - Math.exp(-dt / 0.08))

    render()

    const host = target >= 0 ? pills.get(target) : null
    const resting =
      drops.length === 0 &&
      (target < 0
        ? pills.size === 0
        : pills.size === 1 &&
          Boolean(host) &&
          Math.abs((host?.mass ?? 0) - (host?.scale ?? 0)) < 0.0008 &&
          Math.abs(host?.velocity ?? 0) < 0.004)
    const hoverRect = rects[hover.index]
    const hovering =
      Math.abs(hoverGoal - hover.alpha) > 0.003 ||
      Boolean(
        hoverRect &&
          Math.abs(hoverRect.x + hoverRect.w / 2 - hover.x) +
            Math.abs(hoverRect.w - hover.w) >
            0.1,
      )

    if (!resting || hovering) {
      raf = requestAnimationFrame(frameStep)
    } else {
      if (host) {
        host.mass = 1
        host.scale = 1
        host.velocity = 0
      }
      hover.alpha = hoverGoal
      render()
    }
  }

  const wake = () => {
    if (raf || disposed) return
    last = performance.now()
    raf = requestAnimationFrame(frameStep)
  }

  const settle = (index: number) => {
    pills.clear()
    drops.length = 0
    if (index < 0 || !rects[index]) {
      target = -1
      overlay.style.visibility = 'hidden'
      overlay.style.clipPath = 'inset(100%)'
      fallback.style.opacity = '0'
      if (!contextLost && pipeline && gl) {
        gl.viewport(0, 0, canvas.width, canvas.height)
        gl.clearColor(0, 0, 0, 0)
        gl.clear(gl.COLOR_BUFFER_BIT)
      }
      render()
      return
    }
    target = index
    const state = getPill(index)
    state.mass = 1
    state.scale = 1
    state.velocity = 0
    render()
  }

  const go = (index: number, animate = true) => {
    if (index === target) return
    if (index < 0 || !rects[index] || !animate || reducedMotion || target < 0) {
      settle(index)
      return
    }
    const now = performance.now()
    target = index
    getPill(index)
    for (const drop of drops) {
      drop.index = index
      if (drop.state === 'flying') plan(drop, index, now, false)
      if (drop.state === 'absorbing') {
        drop.state = 'flying'
        drop.mass *= 1 - drop.absorbed
        drop.absorbed = 0
        plan(drop, index, now, false)
      }
    }
    for (const from of [...pills.keys()]) {
      if (from !== index) emitDrops(from, index, now)
    }
    wake()
  }

  const onContextLost = (event: Event) => {
    event.preventDefault()
    contextLost = true
    syncRenderSurface()
    render()
  }

  const onPointerOver = (event: PointerEvent) => {
    const eventTarget = event.target instanceof HTMLElement ? event.target : null
    const item = eventTarget?.closest('[data-gooey-index]')
    if (!(item instanceof HTMLElement) || !list.contains(item)) return
    const index = Number(item.dataset.gooeyIndex)
    const rect = rects[index]
    if (!rect) return
    if (hover.alpha < 0.01) {
      hover.x = rect.x + rect.w / 2
      hover.y = rect.y + rect.h / 2
      hover.w = rect.w
      hover.h = rect.h
    }
    hover.index = index
    wake()
  }

  const onPointerLeave = () => {
    hover.index = -1
    wake()
  }

  canvas.addEventListener('webglcontextlost', onContextLost)
  list.addEventListener('pointerover', onPointerOver)
  list.addEventListener('pointerleave', onPointerLeave)

  let resizeObserver: ResizeObserver | null = null
  if (typeof ResizeObserver !== 'undefined') {
    resizeObserver = new ResizeObserver(() => {
      if (disposed) return
      measure()
      if (drops.length === 0) {
        settle(activeIndex.value)
      } else {
        render()
      }
    })
    resizeObserver.observe(stage)
    resizeObserver.observe(list)
  }

  measure()
  settle(activeIndex.value)
  void document.fonts?.ready?.then(() => {
    if (disposed) return
    measure()
    if (drops.length === 0) settle(activeIndex.value)
  })

  engine = {
    go: (index: number, animate = true) => go(index, animate),
    syncLayout: () => {
      measure()
      if (drops.length === 0) settle(activeIndex.value)
      else render()
    },
    refresh: () => {
      render()
      wake()
    },
  }

  cleanupEngine = () => {
    cancelAnimationFrame(raf)
    raf = 0
    resizeObserver?.disconnect()
    resizeObserver = null
    canvas.removeEventListener('webglcontextlost', onContextLost)
    list.removeEventListener('pointerover', onPointerOver)
    list.removeEventListener('pointerleave', onPointerLeave)
    if (gl && pipeline) {
      if (pipeline.buffer) gl.deleteBuffer(pipeline.buffer)
      gl.deleteProgram(pipeline.program)
    }
  }
})

watch(activeIndex, (nextIndex) => {
  engine?.go(nextIndex, true)
})

watch(itemsSignature, async () => {
  await nextTick()
  if (disposed) return
  engine?.syncLayout()
})

watch(
  [
    palette,
    () => props.variant,
    () => props.gooeyness,
    () => props.size,
    () => props.frame,
  ],
  () => {
    engine?.refresh()
  },
)

onUnmounted(() => {
  disposed = true
  classObserver?.disconnect()
  classObserver = null
  if (reducedMotionQuery && reducedMotionHandler) {
    reducedMotionQuery.removeEventListener('change', reducedMotionHandler)
  }
  reducedMotionQuery = null
  reducedMotionHandler = null
  cleanupEngine?.()
  cleanupEngine = null
  engine = null
})
</script>

<style scoped>
.gooey-nav {
  --gn-pad: 4px;
  --gn-gap: 4px;
  --gn-font: 14px;
  --gn-x: 16px;
  --gn-min-h: 44px;
  position: relative;
  display: inline-flex;
  max-width: 100%;
  font-size: var(--gn-font);
  line-height: 1.25;
  isolation: isolate;
}

@media (min-width: 768px) {
  .gooey-nav {
    --gn-min-h: 38px;
  }
}

.gooey-nav--sm {
  --gn-pad: 4px;
  --gn-gap: 2px;
  --gn-font: 13.5px;
  --gn-x: 14px;
}

@media (min-width: 768px) {
  .gooey-nav--sm {
    --gn-min-h: 36px;
  }
}

.gooey-nav--navbar {
  --gn-min-h: 36px;
  --gn-x: 14px;
  --gn-font: 14px;
}

@media (min-width: 1280px) {
  .gooey-nav--navbar {
    --gn-x: 16px;
  }
}

.gooey-nav--framed {
  padding: var(--gn-pad);
  border-radius: 999px;
  background: var(--gn-frame);
  box-shadow: var(--gn-frame-shadow);
  -webkit-backdrop-filter: blur(16px) saturate(1.4);
  backdrop-filter: blur(16px) saturate(1.4);
}

.gooey-nav--framed.gooey-nav--wrapped {
  border-radius: 20px;
}

.gooey-nav__stage {
  position: relative;
  max-width: 100%;
}

.gooey-nav__canvas {
  position: absolute;
  top: 0;
  left: 0;
  pointer-events: none;
}

.gooey-nav__fallback {
  position: absolute;
  top: 0;
  left: 0;
  display: none;
  opacity: 0;
  border-radius: 999px;
  background: var(--gn-pill);
  pointer-events: none;
  transition:
    transform 260ms cubic-bezier(0.22, 1, 0.36, 1),
    width 260ms cubic-bezier(0.22, 1, 0.36, 1),
    height 260ms cubic-bezier(0.22, 1, 0.36, 1),
    opacity 160ms ease;
}

.gooey-nav__list {
  position: relative;
  display: flex;
  flex-wrap: wrap;
  gap: var(--gn-gap);
  margin: 0;
  padding: 0;
  list-style: none;
}

.gooey-nav__list--active {
  position: absolute;
  inset: 0;
  color: var(--gn-active-ink);
  visibility: hidden;
  clip-path: inset(100%);
  pointer-events: none;
}

.gooey-nav__item {
  display: flex;
  max-width: 100%;
}

.gooey-nav :deep(.gooey-nav__link) {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-height: var(--gn-min-h);
  max-width: 100%;
  padding: 0 var(--gn-x);
  border: 0;
  border-radius: 999px;
  background: none;
  color: var(--gn-muted);
  font: inherit;
  font-weight: 600;
  text-decoration: none;
  white-space: nowrap;
  cursor: pointer;
  transition: color 180ms ease;
  -webkit-tap-highlight-color: transparent;
}

.gooey-nav__list--active :deep(.gooey-nav__link) {
  color: inherit;
}

.gooey-nav__item[data-active] :deep(.gooey-nav__link) {
  color: var(--gn-ink);
}

.gooey-nav :deep(.gooey-nav__link:focus-visible) {
  outline: 2px solid var(--ui-focus-ring);
  outline-offset: 2px;
}

.gooey-nav :deep(.gooey-nav__label) {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}

.gooey-nav :deep(.gooey-nav__chevron) {
  width: 16px;
  height: 16px;
  flex: none;
  transition: transform var(--ui-duration-fast) ease-out;
}

.gooey-nav__rim {
  position: absolute;
  inset: 0;
  border-radius: inherit;
  box-shadow:
    inset 0 0 0 1px var(--gn-frame-edge),
    inset 0 1px 0 var(--gn-frame-highlight);
  pointer-events: none;
}

@media (hover: hover) {
  .gooey-nav :deep(.gooey-nav__link:hover) {
    color: var(--gn-ink);
  }
}

@media (prefers-reduced-motion: reduce) {
  .gooey-nav__fallback,
  .gooey-nav :deep(.gooey-nav__link),
  .gooey-nav :deep(.gooey-nav__chevron) {
    transition: none;
  }
}

@media (forced-colors: active) {
  .gooey-nav__canvas,
  .gooey-nav__fallback,
  .gooey-nav__list--active {
    display: none !important;
  }

  .gooey-nav--framed {
    border: 1px solid ButtonText;
    box-shadow: none;
    background: Canvas;
  }

  .gooey-nav :deep(.gooey-nav__link) {
    color: ButtonText;
  }

  .gooey-nav__item[data-active] :deep(.gooey-nav__link) {
    background: Highlight;
    color: HighlightText;
  }
}
</style>
