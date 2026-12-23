/*
  Takt and Twin, Taktwin's logo and mascot, as a drawing that can move.

  Takt, in amber, is the real machine: its body is one clock pulse, low, high, low. Twin, the teal
  ghost behind it, is its digital copy and does everything one beat later. Every logo, icon and
  mood in branding/ comes from this file, so change a shape here and run `node branding/build.mjs`.

  It has no dependencies and works in a browser and in Node:

    import { mount } from './mascot.js'
    const mascot = mount(element, { mood: 'idle' })
    mascot.set('happy')
    mascot.stop()

  A viewer who asks for reduced motion sees a still picture of each mood.
*/

/** The moods, with what each one means in the app. */
export const MOODS = {
  idle: 'Waiting for a program',
  running: 'The PLC is running',
  happy: 'The check passed',
  angry: 'A fault, or the check failed',
  playful: 'Loading, or an empty page',
  asleep: 'Stopped or disconnected',
}

/** How long one beat, one takt, lasts in milliseconds. */
export const BEAT = 560

/** The beat at which each mood makes its best still picture. */
export const STILL = { rest: 0, idle: 2.5, running: 0.6, happy: 0.45, angry: 0.75, playful: 3.55, asleep: 1.5 }

/** The colours of the brand's drawing. The app's own come from frontend/src/ui/theme.css. */
export const COLOURS = {
  takt: { top: '#ffe09a', front: '#f5b83d', side: '#c9861a', eye: '#15181a', glint: '#ffffff' },
  twin: { top: '#3d7a72', front: '#28544f', side: '#1d3f3c', line: '#4ec5b2', eye: '#a5efe2' },
  fault: { top: '#ffb8a0', front: '#ee7350', side: '#ab4128' },
  faultTwin: { top: '#7a453f', front: '#54302c', side: '#3f2523', line: '#f2766b', eye: '#ffc3bb' },
  asleepTwin: { top: '#2f5752', front: '#22423f', side: '#1a3230', line: '#3b8176', eye: '#5fa99d' },
  plate: ['#343a40', '#15181a'],
  sleep: '#c5ccd1',
}

const COS = Math.cos(Math.PI / 6)
const FOOT = 38
const HEAD = 166
/** Where the pulse rises and falls along the body: foot, head, foot. */
const PULSE = [38, 158, 196]

const clamp = (x) => Math.min(1, Math.max(0, x))
const ease = (x) => clamp(x) * clamp(x) * (3 - 2 * clamp(x))
const wrap = (a, b) => ((a % b) + b) % b
const bump = (x, from, to) => (x > from && x < to ? Math.sin((Math.PI * (x - from)) / (to - from)) : 0)
const num = (v) => String(Math.round(v * 10) / 10)

function blend(a, b, k) {
  if (!k || a === b) return a
  const at = (hex, i) => parseInt(hex.slice(i, i + 2), 16)
  return '#' + [1, 3, 5].map((i) => Math.round(at(a, i) + (at(b, i) - at(a, i)) * k).toString(16).padStart(2, '0')).join('')
}

const blendAll = (a, b, k) => Object.fromEntries(Object.keys(a).map((key) => [key, blend(a[key], b[key] ?? a[key], k)]))

/*
  A pose: shift sideways, lift off the ground, head height, eyes (kind, how open, where they look),
  and how much of the fault and the sleep colours it has.
*/
const pose = (p) => ({ shift: 0, lift: 0, head: HEAD, eyes: 'open', open: 1, look: 0, fault: 0, sleep: 0, ...p })

const blink = (c, at) => 1 - 0.92 * bump(c, at, at + 0.36)

/** What Takt does in a mood at a beat. Twin does the same, one beat later. */
function act(mood, beat) {
  const step = wrap(beat, 2)
  switch (mood) {
    case 'idle': {
      // Breathes, blinks, and looks over at Twin now and then.
      const c = wrap(beat, 8)
      return pose({ head: HEAD + 4 * Math.sin((Math.PI * beat) / 2), open: blink(c, 5) * blink(c, 5.5), look: ease((c - 1.5) * 4) - ease((c - 4) * 4) })
    }
    case 'running': {
      // A square wave: up for one beat, down for one, with a small overshoot at each edge.
      const up = step < 1 ? ease(step / 0.2) : 1 - ease((step - 1) / 0.2)
      return pose({ head: 116 + 64 * up + 9 * bump(step, 0.12, 0.42) - 7 * bump(step, 1.12, 1.42), open: 0.74 + 0.26 * up })
    }
    case 'happy':
      // Crouches, jumps, and lands softly.
      return pose({ lift: 46 * bump(step, 0.1, 0.92), head: HEAD - 22 * bump(step, 1.72, 2) + 12 * bump(step, 0.05, 0.6) - 30 * bump(step, 0.9, 1.3), eyes: 'happy' })
    case 'angry': {
      // Trembles, then stamps.
      const c = wrap(beat, 4)
      return pose({ shift: c < 2.4 ? 3.5 * Math.sin(beat * 31) * ease(c * 3) : 0, lift: 16 * bump(c, 2.7, 3.05), head: 150 - 20 * bump(c, 3.02, 3.4), eyes: 'angry', fault: 1 })
    }
    case 'asleep':
      return pose({ head: 136 + 8 * Math.sin((Math.PI * beat) / 3), eyes: 'closed', sleep: 1 })
    default:
      return pose({})
  }
}

/** Playful is the one mood with two parts: Twin hides, Takt looks for it, and is surprised. */
function hideAndSeek(twin, beat) {
  const c = wrap(beat, 10)
  if (c >= 5) return act('happy', twin ? c - 1 : c)
  if (twin) {
    const head = HEAD - 116 * (ease(c / 0.5) - ease((c - 3) / 0.18)) + 12 * bump(c, 3.1, 3.5)
    return pose({ head, lift: 32 * bump(c, 3, 3.7), eyes: head < 105 ? 'none' : c > 3 ? 'happy' : 'open' })
  }
  const look = 1.3 * (ease((c - 0.8) * 5) - 2 * ease((c - 1.7) * 5) + ease((c - 2.6) * 5))
  return c < 3.15 ? pose({ look, open: blink(c, 1.6) }) : pose({ eyes: 'wide', lift: 34 * bump(c, 3.15, 3.95), head: HEAD + 8 * bump(c, 3.15, 3.6) })
}

function poses(mood, beat) {
  if (mood === 'rest') return [pose({ look: 0.7 }), pose({})]
  if (mood === 'playful') return [hideAndSeek(false, beat), hideAndSeek(true, beat)]
  return [act(mood, beat), act(mood, beat - 1)]
}

/** A pose between two others, for changing mood without a jump. The eyes change in a blink. */
function between(a, b, k) {
  const out = { ...(k < 0.5 ? a : b) }
  for (const key of ['shift', 'lift', 'head', 'look', 'fault', 'sleep']) out[key] = a[key] + (b[key] - a[key]) * ease(k)
  out.open *= Math.abs(1 - 2 * k)
  return out
}

class Pen {
  constructor(x, y, scale) {
    Object.assign(this, { x, y, scale, shapes: [] })
  }
  at(x, y, z) {
    return [this.x + this.scale * (x - y) * COS, this.y + this.scale * ((x + y) / 2 - z)]
  }
  add(d, fill, stroke = 'none', width = 0, opacity = 1) {
    this.shapes.push({ d, fill, stroke, width: Math.round(width * 10) / 10, opacity })
  }
  face(points, fill, stroke, width) {
    const d = points.map((p, i) => (i ? 'L' : 'M') + this.at(...p).map(num).join(' ')).join('') + 'Z'
    this.add(d, fill, stroke ?? fill, width * this.scale)
  }
  line(points, stroke, width) {
    this.add(points.map((p, i) => (i ? 'L' : 'M') + this.at(...p).map(num).join(' ')).join(''), 'none', stroke, width * this.scale)
  }
  /** The pulse as a wireframe with see-through faces, from the back to the front. */
  body(p, x, y0, y1, c, width) {
    const parts = [
      [0, PULSE[0], FOOT],
      [PULSE[0], PULSE[1], p.head],
      [PULSE[1], PULSE[2], FOOT],
    ].map(([a, b, h]) => [a + x + p.shift, b + x + p.shift, h])
    const z = p.lift
    const outline = [[parts[0][0], y1, z]]
    parts.forEach(([a, b, h], i) => {
      const next = parts[i + 1]?.[2] ?? 0
      this.face([[a, y0, h + z], [b, y0, h + z], [b, y1, h + z], [a, y1, h + z]], c.top, c.line, width)
      if (h > next) this.face([[b, y0, next + z], [b, y1, next + z], [b, y1, h + z], [b, y0, h + z]], c.side, c.line, width)
      outline.push([a, y1, h + z], [b, y1, h + z])
    })
    outline.push([parts[2][1], y1, z])
    this.face(outline, c.front, c.line, width)
  }
  /**
   * The pulse as one solid block without outlines. Its faces meet exactly at the edges they share,
   * and only its outer corners are round: where two faces meet at one, each has half of the curve.
   */
  solid(p, x, y0, y1, c, round) {
    // The block is as big as its faces would be with an outline this wide around them.
    const grow = round / Math.sqrt(3)
    const [back, front, ground] = [y0 - grow, y1 + grow, p.lift - grow]
    const at = [-grow, PULSE[0] - grow, PULSE[1] + grow, PULSE[2] + grow].map((v) => v + x + p.shift)
    const tops = [FOOT, p.head, FOOT].map((h) => h + p.lift + grow)
    const faces = []
    const outline = [[at[0], front, ground]]
    tops.forEach((h, i) => {
      const [a, b, next] = [at[i], at[i + 1], tops[i + 1] ?? ground]
      faces.push({ fill: c.top, points: [[a, back, h], [b, back, h], [b, front, h], [a, front, h]] })
      if (h > next) faces.push({ fill: c.side, points: [[b, back, next], [b, front, next], [b, front, h], [b, back, h]] })
      outline.push([a, front, h], [b, front, h])
    })
    outline.push([at[3], front, ground])
    faces.push({ fill: c.front, points: outline })
    for (const face of faces) face.points = face.points.map((q) => this.at(...q))

    // An edge that two faces have is inside the block, one that a single face has is on its outside.
    const name = (q) => q.map(num).join(' ')
    const edges = new Map()
    for (const { points, fill } of faces)
      points.forEach((from, i) => {
        const to = points[(i + 1) % points.length]
        const key = [name(from), name(to)].sort().join('|')
        edges.set(key, { from, to, fill, faces: (edges.get(key)?.faces ?? 0) + 1 })
      })
    const towards = (from, to, by) => {
      const length = Math.hypot(to[0] - from[0], to[1] - from[1])
      return [from[0] + ((to[0] - from[0]) * by) / length, from[1] + ((to[1] - from[1]) * by) / length]
    }
    const middle = (a, b) => [(a[0] + b[0]) / 2, (a[1] + b[1]) / 2]
    // Where the curve of an outer corner begins and ends, or nothing for a corner that stays sharp:
    // one inside the block, or one where the outline turns inwards.
    const corner = (q) => {
      const ends = [...edges.values()].flatMap((e) => (name(e.from) === name(q) ? [{ ...e, to: e.to }] : name(e.to) === name(q) ? [{ ...e, to: e.from }] : []))
      const outer = ends.filter((e) => e.faces === 1)
      const inner = ends.filter((e) => e.faces > 1)
      if (outer.length !== 2 || inner.length > 1) return null
      const [u, v] = outer.map((e) => towards([0, 0], [e.to[0] - q[0], e.to[1] - q[1]], 1))
      if (inner.length) {
        const w = towards([0, 0], [inner[0].to[0] - q[0], inner[0].to[1] - q[1]], 1)
        if (w[0] * (u[0] + v[0]) + w[1] * (u[1] + v[1]) < 0.5) return null
      }
      return outer.map((e) => towards(q, e.to, Math.min(round * this.scale, Math.hypot(e.to[0] - q[0], e.to[1] - q[1]) / 2)))
    }
    // A thin line under each inner edge, so that nothing behind the block shines through the seam.
    for (const e of edges.values()) if (e.faces > 1) this.add(`M${name(towards(e.from, e.to, 5))}L${name(towards(e.to, e.from, 5))}`, 'none', e.fill, 2)
    for (const { points, fill } of faces) {
      let d = ''
      points.forEach((q, i) => {
        const before = points[(i + points.length - 1) % points.length]
        const after = points[(i + 1) % points.length]
        const to = (r) => (d += (d ? 'L' : 'M') + name(r))
        const curve = corner(q)
        if (!curve) return to(q)
        const outside = (r) => edges.get([name(q), name(r)].sort().join('|')).faces === 1
        // The end of the curve that lies on this face's edge towards a neighbour.
        const on = (r) => curve.find((k) => Math.abs((k[0] - q[0]) * (r[1] - q[1]) - (k[1] - q[1]) * (r[0] - q[0])) < 0.01 * Math.hypot(r[0] - q[0], r[1] - q[1]))
        const top = middle(middle(curve[0], q), middle(q, curve[1]))
        if (outside(before) && outside(after)) {
          to(on(before))
          d += `Q${name(q)} ${name(on(after))}`
        } else if (outside(before)) {
          to(on(before))
          d += `Q${name(middle(on(before), q))} ${name(top)}`
        } else {
          to(top)
          d += `Q${name(middle(q, on(after)))} ${name(on(after))}`
        }
      })
      this.add(d + 'Z', fill)
    }
  }
  /** A pair of eyes on the front of the head, at two places along it. */
  eyes(p, x, y, places, c, size) {
    if (p.eyes === 'none') return
    places.forEach((place, i) => {
      const [cx, cy] = this.at(x + p.shift + place, y, p.lift + p.head - 55)
      this.eye(p, cx + p.look * 7 * size, cy, i ? 1 : -1, c, size)
    })
  }
  eye(p, x, y, side, c, k) {
    const px = (u) => num(x + u * k)
    const py = (v) => num(y + v * k)
    if (p.eyes === 'happy' && p.open > 0.5) return this.add(`M${px(-14)} ${py(9)}Q${px(0)} ${py(-25)} ${px(14)} ${py(9)}`, 'none', c.eye, 10.5 * k)
    if (p.eyes === 'closed') return this.add(`M${px(-13)} ${py(0)}Q${px(0)} ${py(14)} ${px(13)} ${py(0)}`, 'none', c.eye, 8.5 * k)
    if (p.eyes === 'angry' && p.open > 0.5) {
      const s = -side
      return this.add(`M${px(-s * 12)} ${py(-20)}L${px(s * 13)} ${py(-3)}V${py(14)}Q${px(0)} ${py(24)} ${px(-s * 12)} ${py(14)}Z`, c.eye, c.eye, 5 * k)
    }
    const wide = p.eyes === 'wide'
    const w = (wide ? 34 : 27) * k
    const h = Math.max(7 * k, (wide ? 58 : 54) * k * p.open)
    const r = Math.min(w, h) / 2
    this.pill(x - w / 2, y - h / 2, w, h, r, c.eye)
    if (c.glint && p.open > 0.6) this.pill(x + w * 0.02 + p.look * 2 * k, y - h * 0.37, w * 0.4, w * 0.4, w * 0.2, c.glint)
  }
  pill(x, y, w, h, r, fill) {
    const [a, b, q] = [num(x + r), num(x + w - r), num(r)]
    this.add(`M${a} ${num(y)}H${b}A${q} ${q} 0 0 1 ${num(x + w)} ${num(y + r)}V${num(y + h - r)}A${q} ${q} 0 0 1 ${b} ${num(y + h)}H${a}A${q} ${q} 0 0 1 ${num(x)} ${num(y + h - r)}V${num(y + r)}A${q} ${q} 0 0 1 ${a} ${num(y)}Z`, fill)
  }
  sleep(beat, x, y) {
    for (const i of [0, 1]) {
      const q = wrap(beat / 5 + i / 2, 1)
      const k = 0.7 + q * 0.8
      this.add(`M${num(x + q * 34)} ${num(y - q * 58)}h${num(18 * k)}l${num(-18 * k)} ${num(20 * k)}h${num(18 * k)}`, 'none', COLOURS.sleep, 6, Math.round(Math.sin(Math.PI * q) * 100) / 100)
    }
  }
}

function paint([takt, twin], { small = false, eyes = true, only, beat = 0, asleep = false } = {}) {
  if (!eyes) [takt, twin] = [takt, twin].map((p) => ({ ...p, eyes: 'none' }))
  const c = COLOURS
  const ghost = blendAll(blendAll(c.twin, c.faultTwin, twin.fault), c.asleepTwin, twin.sleep)
  const solid = { ...c.takt, ...blendAll({ top: c.takt.top, front: c.takt.front, side: c.takt.side }, c.fault, takt.fault) }
  // The small drawing is closer and bolder, for 32 pixels and below, where thin lines blur.
  const pen = small ? new Pen(203, 230, 1.3) : new Pen(197, 234, 1.16)
  if (only !== 'takt') {
    const [x, y0, y1] = small ? [44, 4, 62] : [60, -14, 48]
    pen.body(twin, x, y0, y1, ghost, small ? 20 : 13)
    if (small) pen.eyes(twin, x, y1, [120], ghost, 1.5)
    else pen.eyes(twin, x, y1, [80, 130], ghost, 1.14)
  }
  if (only !== 'twin') {
    pen.solid(takt, small ? -4 : -8, 84, 148, solid, small ? 5 : 6)
    pen.eyes(takt, small ? -4 : -8, 148, small ? [68, 128] : [72, 124], small ? { ...solid, glint: undefined } : solid, small ? 1.5 : 1.18)
  }
  if (asleep) pen.sleep(beat, 236, 84)
  return pen.shapes
}

/**
 * The drawing of a mood at a beat, as shapes on a 512 by 512 field, from the back to the front.
 * `rest` is the logo itself. Options: `small` for 32 pixels and below, `eyes: false` with it for 20 and
 * below, where eyes only blur, and `only` for 'takt' or 'twin'.
 */
export function draw(mood = 'rest', beat = STILL[mood], options = {}) {
  return paint(poses(mood, beat), { ...options, beat, asleep: mood === 'asleep' })
}

/** Shapes as SVG markup, without the `<svg>` around them. */
export function markup(shapes) {
  return shapes
    .map((s) => `<path d="${s.d}" fill="${s.fill}"${s.width ? ` stroke="${s.stroke}" stroke-width="${s.width}"` : ''}${s.opacity < 1 ? ` opacity="${s.opacity}"` : ''}/>`)
    .join('')
}

/** A whole SVG file: the drawing on its dark plate, or without one (`plate: false`). */
export function svg(shapes, { label = 'Taktwin', plate = true } = {}) {
  const back = plate
    ? `<defs><linearGradient id="plate" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="${COLOURS.plate[0]}"/><stop offset="1" stop-color="${COLOURS.plate[1]}"/></linearGradient></defs><rect width="512" height="512" rx="114" fill="url(#plate)"/>`
    : ''
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512" role="img" aria-label="${label}">${back}<g stroke-linejoin="round" stroke-linecap="round">${markup(shapes)}</g></svg>\n`
}

/**
 * Puts the moving mascot into an element and returns `set(mood)` and `stop()`.
 * It draws without the plate unless `plate` is true, and is decoration to a screen reader unless it
 * is given a `label`.
 */
export function mount(element, { mood = 'idle', plate = false, label } = {}) {
  const calm = window.matchMedia('(prefers-reduced-motion: reduce)')
  const holder = document.createElement('div')
  holder.innerHTML = svg([], { plate, label: label ?? '' })
  const root = holder.firstElementChild
  if (!label) {
    root.removeAttribute('role')
    root.removeAttribute('aria-label')
    root.setAttribute('aria-hidden', 'true')
  }
  const field = root.querySelector('g')
  element.append(root)

  let current = mood
  let began = performance.now()
  let last = poses(mood, 0)
  let from = null
  let frame = 0
  let drawn = 0

  const show = (now) => {
    const beat = calm.matches ? STILL[current] : (now - began) / BEAT
    const mix = calm.matches || !from ? 1 : beat / 0.5
    if (mix >= 1) from = null
    const next = poses(current, beat)
    last = from ? next.map((p, i) => between(from[i], p, mix)) : next
    field.innerHTML = markup(paint(last, { beat, asleep: current === 'asleep' }))
  }
  const tick = (now) => {
    frame = requestAnimationFrame(tick)
    if (now - drawn < 15) return
    drawn = now
    show(now)
  }
  const start = () => {
    cancelAnimationFrame(frame)
    if (calm.matches) show(performance.now())
    else frame = requestAnimationFrame(tick)
  }
  calm.addEventListener('change', start)
  start()

  return {
    set(next) {
      if (!(next in MOODS)) throw new Error(`There is no mood called ${next}`)
      if (next === current) return
      from = last
      current = next
      began = performance.now()
      start()
    },
    stop() {
      cancelAnimationFrame(frame)
      calm.removeEventListener('change', start)
      root.remove()
    },
  }
}
