<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import type { Diagram } from '../../../bindings/github.com/toblu96/taktwin/internal/modhelp'

// A timing diagram of a module's help: what it did while its signals were switched, recorded from
// the module itself. What the PLC switches is grey, what it reads teal, as in the diagrams of the
// function blocks, and a way, a speed or a voltage blue, with how far it goes beside it. While the
// module shows it, a line runs along at the time it is at.
const props = defineProps<{ diagram: Diagram; name: (pin: string) => string; at?: number | null }>()

const BIT = 16
const LEVEL = 30
const GAP = 12

const box = ref<HTMLElement | null>(null)
const width = ref(292)
let sizes: ResizeObserver | undefined
onMounted(() => {
  sizes = new ResizeObserver(([e]) => (width.value = Math.min(460, Math.max(200, Math.floor(e.contentRect.width)))))
  if (box.value) sizes.observe(box.value)
})
onBeforeUnmount(() => sizes?.disconnect())

const f = (n: number) => Math.round(n * 10) / 10
const short = (text: string) => (text.length > 18 ? `${text.slice(0, 17)}…` : text)

const drawn = computed(() => {
  const d = props.diagram
  const labels = (d.rows ?? []).map((r) => short(r.pin ? props.name(r.pin) : r.label))
  const left = Math.max(44, 10 + 6.7 * Math.max(...labels.map((l) => l.length)))
  const x = (t: number) => left + (t / d.span) * (width.value - left - 2)
  let y = 6
  const rows = (d.rows ?? []).map((r, i) => {
    const points = (r.points ?? []).map(([t = 0, v = 0]) => ({ t, v }))
    const top = y
    const bottom = y + (r.level ? LEVEL : BIT)
    const max = Math.max(r.level ? 0 : 1, ...points.map((p) => p.v))
    const min = Math.min(0, ...points.map((p) => p.v))
    const at = (v: number) => f(bottom - ((v - min) / (max - min || 1)) * (bottom - top))
    let line = `M${f(x(0))} ${at(points[0]?.v ?? 0)}`
    for (const p of points.slice(1)) line += r.level ? `L${f(x(p.t))} ${at(p.v)}` : `H${f(x(p.t))}V${at(p.v)}`
    line += `H${f(x(d.span))}`
    y = bottom + GAP
    return {
      label: labels[i],
      line,
      fill: `${line}V${at(0)}H${f(x(0))}Z`,
      colour: r.level ? 'text-[var(--t-code-keyword)]' : r.output ? 'text-muted' : 'text-focus',
      text: r.level ? (top + bottom) / 2 + 9 : bottom - 4,
      // How far it goes stands over its name.
      most: r.level ? { y: (top + bottom) / 2 - 3, text: `${min < 0 && max > 0 ? '±' : ''}${Math.round(Math.max(max, -min) * 10) / 10}${r.pin ? ' V' : ''}` } : null,
    }
  })
  const axis = y - 4
  const every = d.span > 24 ? 5 : d.span > 9 ? 2 : 1
  const ticks = Array.from({ length: Math.ceil(d.span / every) - 1 }, (_, i) => f(x((i + 1) * every)))
  return { rows, axis, ticks, every, left, right: f(x(d.span)), height: axis + 18, x }
})
const described = computed(
  () => `Timing diagram: ${(props.diagram.rows ?? []).map((r) => (r.pin ? props.name(r.pin) : r.label)).join(', ')} over ${props.diagram.span} s. ${props.diagram.caption}`,
)
</script>

<template>
  <figure ref="box" class="m-0">
    <svg :width="width" :height="drawn.height" :viewBox="`0 0 ${width} ${drawn.height}`" class="block font-mono text-2xs" role="img" :aria-label="described">
      <g v-for="(r, i) in drawn.rows" :key="i" :class="r.colour">
        <path :d="r.fill" fill="currentColor" fill-opacity="0.14" />
        <path :d="r.line" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round" />
        <text :x="drawn.left - 8" :y="r.text" text-anchor="end" class="fill-muted">{{ r.label }}</text>
        <text v-if="r.most" :x="drawn.left - 8" :y="r.most.y" text-anchor="end" class="fill-muted">{{ r.most.text }}</text>
      </g>
      <path :d="`M${drawn.left} ${drawn.axis}H${drawn.right}${drawn.ticks.map((t) => `M${t} ${drawn.axis}v4`).join('')}`" class="stroke-faint" />
      <text v-if="drawn.ticks.length" :x="drawn.ticks[0]" :y="drawn.axis + 14" text-anchor="middle" class="fill-muted">{{ drawn.every }} s</text>
      <path v-if="at !== null && at !== undefined" :d="`M${f(drawn.x(Math.min(at, diagram.span)))} 2V${drawn.axis}`" class="stroke-fg" stroke-width="1" />
    </svg>
    <figcaption class="mt-1.5 text-xs/[17px] text-muted">{{ diagram.caption }}</figcaption>
  </figure>
</template>
