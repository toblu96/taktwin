<script setup lang="ts">
import { computed } from 'vue'
import type { Diagram } from '../../../bindings/github.com/toblu96/taktwin/st/models'

// A timing diagram of the help: how a function block's outputs follow its inputs over time, as
// the compiler recorded it by running the block. Inputs are grey, outputs teal, and times and
// counts blue, with the value they are compared with as a dashed line.
const props = defineProps<{ diagram: Diagram; name: string }>()

const X0 = 40
const X1 = 346
const BOOL_H = 20
const LEVEL_H = 36
const GAP = 16

interface Drawn {
  pin: string
  colour: string
  top: number
  bottom: number
  line: string
  fill: string
  label: number
  ref?: { y: number; name: string }
  values: { x: number; y: number; text: string }[]
}

const x = (t: number) => X0 + (t / props.diagram.span) * (X1 - X0)
const f = (n: number) => Math.round(n * 10) / 10

const layout = computed(() => {
  const d = props.diagram
  const rows: Drawn[] = []
  let y = 8
  for (const r of d.rows ?? []) {
    const pts = r.points ?? []
    const level = r.kind !== 'bool'
    const top = y
    const bottom = y + (level ? LEVEL_H : BOOL_H)
    const max = Math.max(1, r.max ?? 1)
    const yv = (v: number) => (level ? bottom - (v / max) * LEVEL_H : v ? top : bottom)
    let path = `M${X0} ${f(yv(pts[0]?.v ?? 0))}`
    const values: Drawn['values'] = []
    pts.forEach((p, i) => {
      if (i === 0) return
      const prev = pts[i - 1]
      if (r.kind === 'time' && p.v > prev.v) path += `L${f(x(p.t))} ${f(yv(p.v))}`
      else path += `H${f(x(p.t))}V${f(yv(p.v))}`
    })
    path += `H${X1}`
    if (r.kind === 'count')
      pts.forEach((p, i) => {
        const to = pts[i + 1]?.t ?? d.span
        if (p.v !== 0) values.push({ x: f((x(p.t) + x(to)) / 2), y: f(yv(p.v) - 4), text: String(p.v) })
      })
    rows.push({
      pin: r.pin,
      colour: r.dir === 'out' && !level ? 'text-focus' : level ? 'text-[var(--t-code-keyword)]' : 'text-muted',
      top,
      bottom,
      line: path,
      fill: `${path}V${bottom}H${X0}Z`,
      label: bottom - 6,
      ref: r.line ? { y: f(yv(r.lineAt ?? 0)), name: r.line } : undefined,
      values,
    })
    y = bottom + GAP
  }
  const axis = y - GAP + 8
  const marks = d.marks ?? []
  const spans = marks
    .filter((m) => m.kind === 'span')
    .map((m) => {
      const a = x(m.from ?? 0)
      const b = x(m.to ?? 0)
      // A label wider than its span stands after it.
      const fits = (m.label ?? '').length * 6.4 < b - a
      return { a: f(a), b: f(b), label: m.label ?? '', lx: f(fits ? (a + b) / 2 : b + 6), anchor: fits ? 'middle' : 'start' }
    })
  const ticks = marks.some((m) => m.kind === 'ticks') && d.cycle > 0 ? Array.from({ length: Math.floor(d.span / d.cycle) - 1 }, (_, i) => f(x((i + 1) * d.cycle))) : []
  const bands = marks.filter((m) => m.kind === 'band').map((m) => ({ a: f(x(m.from ?? 0)), b: f(x(m.to ?? 0)) }))
  const notes = marks.filter((m) => m.kind === 'note').map((m) => ({ x: f(x(m.from ?? 0)), label: m.label ?? '' }))
  const height = axis + (spans.length || notes.length ? 34 : 6)
  return { rows, axis, spans, ticks, bands, notes, height }
})

const description = computed(() => `Timing diagram of ${props.name}: ${(props.diagram.rows ?? []).map((r) => r.pin).join(', ')} over time. ${props.diagram.caption}`)
</script>

<template>
  <figure class="m-0">
    <svg :viewBox="`0 0 360 ${layout.height}`" class="block w-full max-w-[460px] font-mono text-[10.5px]" role="img" :aria-label="description">
      <rect v-for="(b, i) in layout.bands" :key="`b${i}`" :x="b.a" y="2" :width="b.b - b.a" :height="layout.axis - 4" class="fill-[var(--t-code-number)]" fill-opacity="0.12" />
      <g v-for="r in layout.rows" :key="r.pin" :class="r.colour">
        <template v-if="r.ref">
          <path :d="`M${X0} ${r.ref.y}H${X1}`" class="stroke-faint" stroke-dasharray="3 3" />
          <text x="34" :y="r.ref.y + 4" text-anchor="end" class="fill-faint">{{ r.ref.name }}</text>
        </template>
        <path :d="r.fill" fill="currentColor" fill-opacity="0.14" />
        <path :d="r.line" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round" />
        <text x="34" :y="r.label" text-anchor="end" class="fill-muted" :font-size="r.pin.length > 4 ? 9 : undefined">{{ r.pin }}</text>
        <text v-for="(v, i) in r.values" :key="i" :x="v.x" :y="v.y" text-anchor="middle" fill="currentColor" font-size="9.5">{{ v.text }}</text>
      </g>
      <path :d="`M${X0} ${layout.axis}H${X1}`" class="stroke-line" />
      <path v-if="layout.ticks.length" :d="layout.ticks.map((t) => `M${t} ${layout.axis}v5`).join('')" class="stroke-faint" />
      <g v-for="(s, i) in layout.spans" :key="`s${i}`">
        <path :d="`M${s.a} ${layout.axis + 6}V${layout.axis + 18}M${s.a} ${layout.axis + 12}H${s.b}M${s.b} ${layout.axis + 6}V${layout.axis + 18}`" class="stroke-faint" />
        <text :x="s.lx" :y="layout.axis + 28" :text-anchor="s.anchor" class="fill-muted">{{ s.label }}</text>
      </g>
      <g v-for="(n, i) in layout.notes" :key="`n${i}`">
        <path :d="`M${n.x} 4V${layout.axis}`" class="stroke-control" stroke-dasharray="2 3" />
        <text :x="n.x + 6" :y="layout.axis + 28" class="fill-faint font-sans">{{ n.label }}</text>
      </g>
    </svg>
    <figcaption class="mt-1.5 text-xs/[17px] text-muted">{{ diagram.caption }}</figcaption>
  </figure>
</template>
