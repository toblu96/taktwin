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
  idle: 'Waiting for you',
  running: 'The PLC is running, and nothing is in the way',
  asleep: 'The station is paused, or the program is stopped',
  plugging: 'Nothing is connected yet',
  startled: 'Something fell or was hit',
  watching: 'A check is running',
  apart: 'The check failed: the program and the machine are out of step',
  looking: 'Goes through the last steps again',
  thinking: 'A question is open, and it is your turn',
  idea: 'There is a hint',
  confused: 'Something contradicts itself, such as a second check without a change',
  calling: 'It is time to ask someone',
  happy: 'A step is done, or the check passed',
  party: 'The check passed after it had failed',
  showing: 'Points at a place in the app',
  tempted: 'Asks before it shows the solution',
  search: 'Takes a close look, or found nothing',
  building: 'A station is about to be built',
  playful: 'Loading, or an empty page',
  angry: 'Clicked too often in About, and nothing else',
}

/** How long one beat, one takt, lasts in milliseconds. */
export const BEAT = 560

/** The beat at which each mood makes its best still picture. */
export const STILL = {
  rest: 0,
  idle: 2.5,
  running: 0.6,
  asleep: 1.5,
  plugging: 3.4,
  startled: 0.5,
  watching: 5.2,
  apart: 4,
  looking: 4,
  thinking: 3.2,
  idea: 2,
  confused: 1.7,
  calling: 2,
  happy: 0.45,
  party: 5.2,
  showing: 2.4,
  tempted: 3,
  search: 1,
  building: 2.5,
  playful: 3.55,
  angry: 1.6,
}

/** The beats after which each mood has said it and stands still, 8 unless it is here. */
const RESTS = { running: 8.6, happy: 4, party: 14, showing: 6, idea: 5, startled: 6, playful: 10 }

/** The colours of the brand's drawing. The app's own come from frontend/src/ui/theme.css. */
export const COLOURS = {
  takt: { top: '#ffe09a', front: '#f5b83d', side: '#c9861a', eye: '#15181a', glint: '#ffffff' },
  twin: { top: '#3d7a72', front: '#28544f', side: '#1d3f3c', line: '#4ec5b2', eye: '#a5efe2' },
  fault: { top: '#ffb8a0', front: '#ee7350', side: '#ab4128' },
  faultTwin: { top: '#7a453f', front: '#54302c', side: '#3f2523', line: '#f2766b', eye: '#ffc3bb' },
  asleepTwin: { top: '#2f5752', front: '#22423f', side: '#1a3230', line: '#3b8176', eye: '#5fa99d' },
  plate: ['#343a40', '#15181a'],
}

const COS = Math.cos(Math.PI / 6)
/** How many pieces of confetti come down at the party. */
const PIECES = 66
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
const pose = (p) => ({ shift: 0, lift: 0, sway: 0, head: HEAD, eyes: 'open', open: 1, look: 0, up: 0, fault: 0, sleep: 0, ...p })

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
    case 'asleep':
      return pose({ head: 136 + 8 * Math.sin((Math.PI * beat) / 3), eyes: 'closed', sleep: 1 })
    case 'party':
      // Four jumps. Then they stand there, pleased, until the last piece is down.
      return beat < 8 ? act('happy', beat) : pose({ eyes: 'happy', head: HEAD + 4 * Math.sin((Math.PI * beat) / 2) })
    case 'angry': {
      // Trembles, then stamps.
      const c = wrap(beat, 4)
      return pose({ shift: c < 2.4 ? 3.5 * Math.sin(beat * 31) * ease(c * 3) : 0, lift: 16 * bump(c, 2.7, 3.05), head: 150 - 20 * bump(c, 3.02, 3.4), eyes: 'angry', fault: 1 })
    }
    case 'calling': {
      const c = wrap(beat, 8)
      return pose({ head: 164 + 3 * Math.sin((Math.PI * beat) / 2), look: -1.2 * ease((c - 0.4) * 4), up: 5, open: blink(c, 5) })
    }
    case 'watching': {
      // The eyes go down the list with it, line by line.
      const c = wrap(beat, 8)
      const line = ease((c - 2) * 4) + ease((c - 3.5) * 4) + ease((c - 5) * 4)
      return pose({ head: 160, look: -1.3, up: 2 - 6 * line, open: blink(c, 6.6) })
    }
    case 'showing': {
      // Leans over to where the arrow points, and looks back at who it is for.
      const c = wrap(beat, 8)
      const away = ease((c - 0.3) * 4) - ease((c - 4.6) * 4)
      return pose({ head: 160 + 6 * away, look: -1.3 * away, up: 7 * away, open: blink(c, 5) })
    }
    case 'tempted':
      return pose({})
    case 'thinking': {
      const c = wrap(beat, 8)
      return pose({ head: 160 + 3 * Math.sin((Math.PI * beat) / 2), look: 0.5, up: 17 * ease(beat * 2), open: 0.86 * blink(c, 5) })
    }
    case 'idea':
      // Sees it, and stretches.
      return pose({ head: HEAD + 12 * ease(beat * 3) - 12 * ease((beat - 1) * 2), lift: 18 * bump(beat, 0.1, 0.9), eyes: 'wide', up: 13 * ease(beat * 2), open: blink(wrap(beat, 8), 5) })
    case 'startled': {
      const calm = ease((beat - 4) * 2)
      return pose({ lift: 26 * bump(beat, 0, 0.75), head: HEAD + 14 * ease(beat * 6) * (1 - calm) - 16 * bump(beat, 0.7, 1.1), shift: -10 * ease(beat * 5) * (1 - calm), eyes: 'wide', open: 1 - 0.1 * calm })
    }
    case 'confused': {
      const c = wrap(beat, 8)
      // Shakes its head, twice: no, that can't be.
      const shake = (from) => Math.sin((2 * Math.PI * (c - from)) / 0.95) * ease((c - from) * 3) * (1 - ease((c - from - 1.9) * 2))
      const no = c > 0.5 && c < 3 ? shake(0.5) : c > 4.6 && c < 7.1 ? shake(4.6) : 0
      return pose({ head: 162, sway: 18 * no, look: 1.5 * no, eyes: 'odd', open: blink(c, 3.6) })
    }
    case 'plugging': {
      const c = wrap(beat, 4)
      return pose({ shift: 6 * bump(c, 0.8, 2.4), head: 160, look: 0.9, up: -10, open: blink(wrap(beat, 8), 6) })
    }
    case 'building': {
      // Up goes the floor, then the next.
      const c = wrap(beat, 2)
      return pose({ head: 150 + 14 * ease(c / 0.3) - 14 * ease((c - 1) / 0.3), lift: 10 * bump(c, 0, 0.5), look: 0.3, open: blink(wrap(beat, 8), 5) })
    }
    case 'search': {
      const c = wrap(beat, 8)
      // Goes along with the glass, up and down, from one side to the other.
      const side = Math.sin((Math.PI * c) / 4)
      return pose({ head: 156 + 8 * Math.sin((Math.PI * c) / 2), shift: 12 * side, look: 1.2 * side, up: -5, open: blink(c, 6.2) })
    }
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

/** Out of step: Takt has gone up, Twin tries to follow, stays down, and they look at each other. */
function apart(twin, beat) {
  const c = wrap(beat, 8)
  if (!twin) return pose({ head: 182, shift: -14 * ease(c * 2), look: 1.25 * ease((c - 0.8) * 3), up: -10 * ease((c - 0.8) * 3), open: blink(c, 6) })
  const head = 78 + 44 * (ease((c - 1) / 0.35) - ease((c - 1.7) / 0.5))
  return pose({ head, shift: 9 * ease(c * 2), look: -1.25 * ease((c - 2.6) * 3), up: 6 * ease((c - 2.6) * 3), open: blink(c, 6.8) })
}

/** Going through it again: the eyes move on in steps, as along the steps of a program. */
function looking(beat) {
  const c = wrap(beat, 8)
  let look = -1.3
  for (const at of [1, 2, 3]) look += 0.87 * ease((c - at) * 5)
  return pose({ head: 150, look: look - 2.6 * ease((c - 6.4) * 3), up: -9, open: blink(c, 6.4) })
}

/** The shortcut: Takt cannot keep its eyes off the box, and Twin looks at Takt. */
function tempted(twin, beat) {
  const c = wrap(beat, 8)
  if (!twin) return pose({ head: 150 + 5 * Math.sin((Math.PI * beat) / 2), look: -0.7 * ease((c - 0.4) * 4), up: -16 * ease((c - 0.4) * 4), open: blink(c, 6) })
  return pose({ head: 168, look: -1.3 * ease((c - 1.4) * 4), open: 1 - 0.42 * ease((c - 1.6) * 3) })
}

function poses(mood, beat) {
  if (mood === 'tempted') return [tempted(false, beat), tempted(true, beat)]
  if (mood === 'apart') return [apart(false, beat), apart(true, beat)]
  if (mood === 'looking') return [looking(beat), looking(beat - 0.5)]
  if (mood === 'search') return [{ ...act(mood, beat), eyes: 'glass' }, { ...act(mood, beat - 1), shift: 0 }]
  if (mood === 'rest') return [pose({ look: 0.7 }), pose({})]
  if (mood === 'playful') return [hideAndSeek(false, beat), hideAndSeek(true, beat)]
  return [act(mood, beat), act(mood, beat - 1)]
}

/** A pose between two others, for changing mood without a jump. The eyes change in a blink. */
function between(a, b, k) {
  const out = { ...(k < 0.5 ? a : b) }
  for (const key of ['shift', 'lift', 'sway', 'head', 'look', 'up', 'fault', 'sleep']) out[key] = a[key] + (b[key] - a[key]) * ease(k)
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
      [0, PULSE[0] + p.sway, FOOT],
      [PULSE[0] + p.sway, PULSE[1] + p.sway, p.head],
      [PULSE[1] + p.sway, PULSE[2], FOOT],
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
    const at = [-grow, PULSE[0] - grow + p.sway, PULSE[1] + grow + p.sway, PULSE[2] + grow].map((v) => v + x + p.shift)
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
      // One eye is behind the glass, which draws it, and the other is screwed up.
      if (p.eyes === 'glass' && !i) return
      const [cx, cy] = this.at(x + p.shift + p.sway + place, y, p.lift + p.head - 55)
      this.eye(p, cx + p.look * 7 * size, cy - p.up * size, i ? 1 : -1, c, p.eyes === 'odd' ? size * (i ? 0.68 : 1.22) : size)
    })
  }
  eye(p, x, y, side, c, k) {
    const px = (u) => num(x + u * k)
    const py = (v) => num(y + v * k)
    if (p.eyes === 'happy' && p.open > 0.5) return this.add(`M${px(-14)} ${py(9)}Q${px(0)} ${py(-25)} ${px(14)} ${py(9)}`, 'none', c.eye, 10.5 * k)
    if (p.eyes === 'glass') return this.eye({ ...p, eyes: 'open', open: Math.min(p.open, 0.84) }, x + (Math.max(0, -p.look) * 7 + 7) * k, y, side, c, k)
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
  /*
    Things. Everything a mood has around it is a solid body in the same space as the two, seen from
    the same side, and has a layer: behind both, between them, or in front.
  */
  /** A shape in the x-z plane, pushed back from y1 to y0. Further contours are holes. */
  extrude(contours, y0, y1, c, round = 2.4) {
    const sides = []
    contours.forEach((points, n) => {
      const area = points.reduce((sum, [x, z], i) => {
        const [u, v] = points[(i + 1) % points.length]
        return sum + x * v - u * z
      }, 0)
      const turn = (area > 0 ? 1 : -1) * (n ? -1 : 1)
      points.forEach(([x, z], i) => {
        const [u, v] = points[(i + 1) % points.length]
        const length = Math.hypot(u - x, v - z) || 1
        const [nx, nz] = [(turn * (v - z)) / length, (-turn * (u - x)) / length]
        if (nx + nz > 0.02) sides.push({ a: [x, z], b: [u, v], light: clamp((nz - nx + 1) / 2), depth: x + u + z + v })
      })
    })
    sides.sort((p, q) => p.depth - q.depth)
    for (const { a, b, light } of sides) this.face([[a[0], y0, a[1]], [b[0], y0, b[1]], [b[0], y1, b[1]], [a[0], y1, a[1]]], blend(c.side, c.top, light), c.line, c.line ? c.width : round)
    const d = contours.map((points) => points.map(([x, z], i) => (i ? 'L' : 'M') + this.at(x, y1, z).map(num).join(' ')).join('') + 'Z').join('')
    this.shapes.push({ d, fill: c.front, stroke: c.line ?? c.front, width: Math.round((c.line ? c.width : round) * this.scale * 10) / 10, opacity: 1, rule: 'evenodd' })
  }
  box(x0, x1, y0, y1, z0, z1, c, round) {
    this.extrude([[[x0, z0], [x1, z0], [x1, z1], [x0, z1]]], y0, y1, c, round)
  }
  /** A round body that stands on the ground: rings of a radius at a height, from the bottom up. */
  turned(x, y, rings, c, lid = c.top) {
    const at = (r, z, a) => [x + r * Math.cos(a), y + r * Math.sin(a), z]
    const steps = 12
    for (let i = 0; i + 1 < rings.length; i++) {
      const [[r0, z0], [r1, z1]] = [rings[i], rings[i + 1]]
      for (let k = 0; k < steps; k++) {
        const [a, b] = [k, k + 1].map((n) => -Math.PI / 4 + (Math.PI * n) / steps)
        const light = clamp((Math.sin((a + b) / 2) - Math.cos((a + b) / 2) + 1) / 2)
        this.face([at(r0, z0, a), at(r0, z0, b), at(r1, z1, b), at(r1, z1, a)], blend(c.side, c.front, light), undefined, 1)
      }
    }
    const [r, z] = rings[rings.length - 1]
    if (r > 0.5) this.face(Array.from({ length: 28 }, (_, k) => at(r, z, (k * Math.PI) / 14)), lid, undefined, 1)
  }
  /** A round body that lies along x: rings of a radius at a place, from the back to the front. */
  lying(y, z, rings, c, lid = c.side) {
    const at = (radius, x, a) => [x, y + radius * Math.cos(a), z + radius * Math.sin(a)]
    const steps = 12
    for (let i = 0; i + 1 < rings.length; i++) {
      const [[r0, x0], [r1, x1]] = [rings[i], rings[i + 1]]
      for (let k = 0; k < steps; k++) {
        const [a, b] = [k, k + 1].map((n) => -Math.PI / 4 + (Math.PI * n) / steps)
        const light = clamp((Math.sin((a + b) / 2) + 0.35) / 1.35)
        this.face([at(r0, x0, a), at(r0, x0, b), at(r1, x1, b), at(r1, x1, a)], light > 0.5 ? blend(c.front, c.top, light * 2 - 1) : blend(c.side, c.front, light * 2), undefined, 1)
      }
    }
    const [radius, x] = rings[rings.length - 1]
    this.ring(x, y, z, radius, lid)
  }
  ring(x, y, z, radius, fill) {
    this.face(Array.from({ length: 28 }, (_, k) => [x, y + radius * Math.cos((k * Math.PI) / 14), z + radius * Math.sin((k * Math.PI) / 14)]), fill, undefined, 1)
  }
  /** Words on the front of a body, in its slant. */
  words(lines, x, y, z, size, fill) {
    lines.forEach((text, i) => {
      const [u, v] = this.at(x, y, z - i * size * 1.12)
      this.shapes.push({ text, u, v, size: size * this.scale, fill })
    })
  }
  /** A pyramid on a square: the party's hats. */
  pyramid(x, y, z, half, height, c) {
    const top = [x, y, z + height]
    this.face([[x + half, y - half, z], [x + half, y + half, z], top], c.side, c.line, c.line ? c.width : 3)
    this.face([[x - half, y + half, z], [x + half, y + half, z], top], c.front, c.line, c.line ? c.width : 3)
  }
  /** Something flat on the ground, or at a height. */
  flat(points, z, fill, opacity) {
    this.add(points.map(([x, y], i) => (i ? 'L' : 'M') + this.at(x, y, z).map(num).join(' ')).join('') + 'Z', fill, 'none', 0, opacity)
  }
  things(layer, mood, beat, [takt, twin], ghost, sign) {
    const c = COLOURS
    const grey = { top: '#f3f6f7', front: '#c5ced3', side: '#8e9aa2' }
    const dark = { top: '#6b757c', front: '#474f56', side: '#2c3237' }
    const mid = { top: '#a9b3b9', front: '#5a646b', side: '#2c3237' }
    const amber = { top: c.takt.top, front: c.takt.front, side: c.takt.side }
    const wire = { top: ghost.top, front: ghost.front, side: ghost.side, line: ghost.line, width: 6 }
    const pop = (at, speed = 4) => ease((beat - at) * speed)
    const fall = (at, from) => {
      // Falls with the pull of the earth, and bounces once.
      const q = (beat - at) / 0.8
      return q <= 0 ? from : q < 1 ? from * (1 - q * q) : 14 * bump(q, 1, 1.45)
    }
    const shape = (points, x, z, s) => points.map((part) => part.map(([u, v]) => [x + u * s, z + v * s]))
    // The middle of each head, and its top.
    const A = { x: 90 + takt.shift + takt.sway, y: 116, z: takt.lift + takt.head }
    const B = { x: 158 + twin.shift + twin.sway, y: 17, z: twin.lift + twin.head }
    const back = layer === 'back'
    const between = layer === 'between'
    const front = layer === 'front'
    const MARK = [[[0, 5.4], [0, 7.2], [1, 8.2], [4.2, 8.2], [5.2, 7.2], [5.2, 5], [3.3, 3.6], [3.3, 2.6], [1.9, 2.6], [1.9, 4.3], [3.8, 5.6], [3.8, 6.8], [1.4, 6.8], [1.4, 5.4]]]
    const DOT = [[[1.9, 0], [3.3, 0], [3.3, 1.4], [1.9, 1.4]]]
    const Z = [[[0, 0], [3.6, 0], [3.6, 1], [1.7, 1], [3.6, 3], [3.6, 4], [0, 4], [0, 3], [1.9, 3], [0, 1]]]
    const mark = (x, y, z, s, w, col) => {
      this.extrude(shape(DOT, x, z, s), y - w, y, col)
      this.extrude(shape(MARK, x, z, s), y - w, y, col)
    }
    switch (mood) {
      case 'thinking':
        // Three blocks that go up and down one after the other, as a pulse that runs along.
        if (front)
          [0, 1, 2].forEach((i) => {
            const k = 21 * pop(0.2 + i * 0.35)
            const z = A.z + 42 + 24 * bump(wrap(beat - i * 0.5, 3), 0.5, 1.6)
            const x = A.x - 72 + i * 60
            if (k > 1) this.box(x - k, x + k, A.y - k, A.y + k, z - k + 14, z + k + 14, i === 1 ? amber : grey)
          })
        break
      case 'idea': {
        // The lamp on Takt's head comes on. Its light is a glow all around, which fits every angle.
        if (!front) break
        const on = ease((beat - 0.5) * 6)
        const [x, y, z, k] = [A.x, A.y, A.z + 2, 1.27]
        const [gx, gy] = this.at(x, y, z + 53 * k)
        for (const [q, o] of [[70, 0.2], [60, 0.3]]) this.disc(gx, gy, (q + 4 * Math.sin(Math.PI * beat)) * this.scale, '#ffcf4d', o * on)
        // Rays as round rods, evenly spread and turned to the viewer, so none of them hangs or leans.
        const out = ease((beat - 0.8) * 4)
        if (out > 0.05)
          for (let i = 0; i < 7; i++) {
            const a = ((-12 + i * 34) * Math.PI) / 180
            const far = 66 + 24 * out + 3 * Math.sin(Math.PI * beat)
            const rod = (dx, dy, col, w) => this.add(`M${num(gx + dx + Math.cos(a) * 67 * this.scale)} ${num(gy + dy - Math.sin(a) * 67 * this.scale)}L${num(gx + dx + Math.cos(a) * far * this.scale)} ${num(gy + dy - Math.sin(a) * far * this.scale)}`, 'none', col, w * this.scale)
            rod(0, 0, '#c9861a', 15)
            rod(-1.2, -1.6, '#f5b83d', 12)
            rod(-2.4, -3.2, '#ffe09a', 3.5)
          }
        for (const [i, w] of [21, 18, 21, 18, 21].entries()) this.turned(x, y, [[w * k * 0.9, z + i * 5.5], [w * k * 0.9, z + i * 5.5 + 6]], i % 2 ? dark : mid)
        const lit = { top: blend('#a7afb4', '#fffef6', on), front: blend('#929ba1', '#fff3c2', on), side: blend('#717b82', '#f5b83d', on) }
        this.turned(x, y, [[19, 27], [24, 36], [32, 48], [36, 60], [35, 72], [29, 84], [18, 93], [8, 97], [0.4, 98]].map(([a, h]) => [a * k, z + (h - 7) * k + 1]), lit)
        break
      }
      case 'showing': {
        // A solid arrow over Takt's head, in the colour of the frame it points at.
        if (!front) break
        const k = pop(0.1)
        if (k < 0.05) break
        const go = -20 * (bump(wrap(beat, 2), 0.2, 1.4))
        const teal = { top: '#8ee6d6', front: '#33b3a0', side: '#1b7d70' }
        const [x, z] = [A.x + 6 + go, A.z + 62]
        const points = [[-92, 0], [-26, 50], [-26, 22], [62, 22], [62, -22], [-26, -22], [-26, -50]].map(([u, v]) => [x + u * k, z + v * k])
        this.extrude([points], A.y - 18, A.y + 18, teal, 3)
        break
      }
      case 'tempted': {
        // The solution is in the box. The lid is not quite closed, and light comes out.
        if (!front && !between) break
        const gap = 30 + 14 * bump(wrap(beat, 4), 0.6, 2.4)
        const [x0, x1, y0, y1, h] = [8, 110, 168, 232, 52]
        if (between) {
          const glow = 0.75 + 0.25 * bump(wrap(beat, 4), 0.6, 2.4)
          const [gx, gy] = this.at((x0 + x1) / 2, y1, h + 12)
          for (const [q, o] of [[74, 0.22], [52, 0.32]]) this.disc(gx, gy, q * this.scale, '#ffd66b', o * glow)
          break
        }
        const col = { top: '#f1d9b0', front: '#d3aa70', side: '#a67c45' }
        this.shade(x0, x1, y0, y1, 0.18)
        this.box(x0, x1, y0, y1, 0, h, col)
        this.face([[x0 + 4, y0 + 4, h], [x1 - 4, y0 + 4, h], [x1 - 4, y1 - 4, h], [x0 + 4, y1 - 4, h]], '#fff3c4', undefined, 1)
        // The light in the gap, then the lid, which hangs at the back.
        this.face([[x1, y0, h], [x1, y1, h], [x1, y1, h + gap]], '#f5b83d', undefined, 1)
        this.face([[x0, y1, h], [x1, y1, h], [x1, y1, h + gap], [x0, y1, h + gap]], '#ffdc6e', undefined, 1)
        this.face([[x0, y0, h + 8], [x1, y0, h + 8], [x1, y1, h + gap + 8], [x0, y1, h + gap + 8]], col.top, undefined, 3)
        this.face([[x1, y0, h], [x1, y1, h + gap], [x1, y1, h + gap + 8], [x1, y0, h + 8]], col.side, undefined, 2)
        this.face([[x0, y1, h + gap], [x1, y1, h + gap], [x1, y1, h + gap + 8], [x0, y1, h + gap + 8]], col.front, undefined, 2)
        this.face([[x0 + 45, y1, 0], [x0 + 57, y1, 0], [x0 + 57, y1, h], [x0 + 45, y1, h]], '#efe3c8', undefined, 0.5)
        this.face([[x0 + 45, y0, h + 8], [x0 + 57, y0, h + 8], [x0 + 57, y1, h + gap + 8], [x0 + 45, y1, h + gap + 8]], '#fbf3e0', undefined, 0.5)
        break
      }
      case 'calling': {
        // The signal tower that calls someone to a machine. Its light goes on and off, as a real one.
        if (!front && !between) break
        const [x, y, k] = [46, 216, 1.34]
        const on = ease(0.5 + 1.8 * Math.cos(Math.PI * beat))
        if (between) {
          const [px, py] = this.at(x, y, 121 * k)
          for (const [q, o] of [[78, 0.2], [62, 0.3], [47, 0.4]]) this.disc(px, py, q * this.scale, '#ffc93d', o * on)
          break
        }
        const tube = (r0, z0, z1, col) => this.turned(x, y, [[r0 * k, z0 * k], [r0 * k, z1 * k]], col)
        this.shade(x - 34, x + 34, y - 34, y + 34, 0.16)
        tube(27, 0, 8, dark)
        tube(7, 8, 66, mid)
        tube(22, 66, 72, dark)
        tube(20, 72, 96, { top: '#3f6b5a', front: '#355a4c', side: '#26443a' })
        const lit = { top: blend('#8f6a2c', '#fffbe8', on), front: blend('#7d5a20', '#ffd34f', on), side: blend('#5f4215', '#ffb01f', on) }
        tube(24, 97, 141, lit)
        tube(20, 142, 166, { top: '#7d463e', front: '#6b3a33', side: '#4f2924' })
        tube(22, 166, 172, dark)
        break
      }
      case 'startled': {
        // Something fell or was hit. What it was is different in each station, so only the mark says it.
        if (!front) break
        const k = pop(0.02, 5) * (1 + 0.22 * bump(beat, 0.1, 0.6))
        if (k < 0.05) break
        const red = { top: c.fault.top, front: c.fault.front, side: c.fault.side }
        const [x, y, z] = [A.x, A.y + 11, A.z + 12 + 6 * bump(beat, 0.6, 1.3)]
        this.extrude(shape([[[-11, 0], [11, 0], [11, 19], [-11, 19]]], x, z, k), y - 22, y, red, 5)
        this.extrude(shape([[[-9, 40], [9, 40], [15, 96], [-15, 96]]], x, z, k), y - 22, y, red, 5)
        break
      }
      case 'confused':
        if (between && pop(1.2) > 0.05) mark(B.x - 20, B.y + 14, B.z + 12 + 5 * Math.sin((Math.PI * (beat - 1)) / 2), 10 * pop(1.2), 9, { top: c.twin.line, front: '#2f9c8b', side: c.twin.side })
        if (front && pop(0.2) > 0.05) mark(A.x - 36, A.y + 8, A.z + 14 + 5 * Math.sin((Math.PI * beat) / 2), 12.5 * pop(0.2), 10, mid)
        break
      case 'plugging': {
        // Socket and plug: Takt's end shows its holes, Twin's end its pins. They meet, and part again.
        if (!front) break
        const c4 = wrap(beat, 4)
        const near = 34 * (ease((c4 - 0.6) * 2) - ease((c4 - 2.3) * 3))
        const [y, z] = [204, 31]
        const cable = (points, col, shine) => {
          const [a, b, m, e] = points.map((q) => this.at(...q).map(num).join(' '))
          this.add(`M${a}C${b} ${m} ${e}`, 'none', col, 13 * this.scale)
          this.add(`M${a}C${b} ${m} ${e}`, 'none', shine, 4 * this.scale)
        }
        const teal = { top: '#8ee6d6', front: '#33b3a0', side: '#1b7d70' }
        const x0 = 4 + near * 0.15
        const x1 = 150 - near * 0.85
        this.shade(x0 - 8, x0 + 76, y - 30, y + 22, 0.18)
        this.shade(x1, x1 + 96, y - 30, y + 22, 0.18)
        cable([[-6, 128, 8], [-52, 132, 6], [-56, y, 8], [x0 - 14, y, z - 4]], c.takt.side, c.takt.front)
        this.lying(y, z, [[9, x0 - 18], [11, x0 + 2]], dark)
        this.lying(y, z, [[13, x0 + 2], [31, x0 + 24], [31, x0 + 74]], amber, c.takt.front)
        this.ring(x0 + 74, y, z, 24, '#8a5a10')
        this.ring(x0 + 74, y, z, 21, '#3a2a10')
        for (const v of [-10, 10]) this.ring(x0 + 74, y + v, z, 5.5, '#0d0f10')
        for (const v of [-10, 10]) {
          const from = Math.max(x0 + 73, x1 - 32)
          if (from < x1 - 1) this.lying(y + v, z, [[4.6, from], [4.6, x1]], { top: '#ffffff', front: '#c5ced3', side: '#7d8990' })
        }
        this.lying(y, z, [[20, x1 - 6], [20, x1]], dark)
        this.lying(y, z, [[31, x1], [31, x1 + 44], [15, x1 + 68]], teal)
        this.lying(y, z, [[11, x1 + 68], [9, x1 + 88]], dark)
        cable([[x1 + 86, y, z - 2], [x1 + 150, y, 4], [330, 90, 6], [262, 30, 10]], '#1b7d70', '#33b3a0')
        break
      }
      case 'building': {
        // Block upon block, on Takt's foot and a beat later on Twin's.
        const blocks = (x, y, at, col) => {
          for (let i = 0; i < 3; i++) {
            const z = fall(at + i * 1.6, 260)
            if (beat < at + i * 1.6 + 0.05) continue
            this.box(x, x + 44, y, y + 52, z + i * 40, z + i * 40 + 38, col[i % col.length])
          }
        }
        if (between) blocks(228 + twin.shift, -2, 1, [wire])
        if (front) blocks(150 + takt.shift, 112, 0, [grey, amber, grey])
        break
      }
      case 'search': {
        // A big glass right before Takt's eye: on the line of sight, so what it shows is that eye.
        if (!front) break
        const ring = (q) => Array.from({ length: 40 }, (_, i) => [q * Math.cos((i * Math.PI) / 20), q * Math.sin((i * Math.PI) / 20)])
        const y = 196
        const [x, z] = [44 + takt.shift + (y - 148), takt.lift + takt.head - 55 + (y - 148)]
        const place = (points) => points.map(([u, v]) => [x + u, z + v])
        const flat = (points) => points.map(([u, v], i) => (i ? 'L' : 'M') + this.at(u, y - 5, v).map(num).join(' ')).join('') + 'Z'
        const [cx, cy] = this.at(x, y - 5, z)
        this.extrude([place([[18, -48], [32, -42], [37, -54], [23, -60]])], y - 9, y - 1, mid, 2)
        this.extrude([place([[17, -60], [41, -49], [70, -112], [46, -123]])], y - 14, y + 4, dark, 5)
        this.add(flat(place(ring(46))), '#ffe9b8')
        const h = Math.max(9, 82 * takt.open)
        const ex = cx + takt.look * 9
        this.pill(ex - 23, cy - h / 2, 46, h, Math.min(23, h / 2), c.takt.eye)
        if (takt.open > 0.6) this.pill(ex - 5 + takt.look * 3, cy - 31, 18, 18, 9.5, '#ffffff')
        this.add(flat(place([[-34, 14], [-14, 34], [-6, 34], [-34, 6]])), '#ffffff', 'none', 0, 0.55)
        this.extrude([place(ring(56)), place(ring(45))], y - 11, y, dark, 1.5)
        break
      }
      case 'watching': {
        // The list of the check, ticked off line by line. Every exercise has one, whatever its station.
        if (!front) break
        const y = 222
        const [x0, x1] = [-34, 62]
        this.shade(x0, x1, y - 26, y + 4, 0.16)
        this.box(x0 + 22, x1 - 22, y - 26, y + 4, 0, 10, dark, 3)
        this.box(x0, x1, y - 14, y - 4, 10, 144, { top: '#ffffff', front: '#f4f6f7', side: '#a5afb5' }, 5)
        const on = (points, fill) => this.face(points.map(([u, v]) => [u, y - 3, v]), fill, undefined, 0.5)
        for (let i = 0; i < 4; i++) {
          const z = 120 - i * 31
          // The last line stays open: how it ends is not known yet.
          const k = i < 3 ? pop(1 + i * 1.5, 5) : 0
          on([[x0 + 40, z - 4], [x1 - (i % 2 ? 24 : 12), z - 4], [x1 - (i % 2 ? 24 : 12), z + 4], [x0 + 40, z + 4]], '#a5afb5')
          if (k < 0.05) on([[x0 + 12, z - 8], [x0 + 28, z - 8], [x0 + 28, z + 8], [x0 + 12, z + 8]], '#d5dbde')
          else this.line([[-11, 1], [-3, -8], [12, 10]].map(([u, v]) => [x0 + 20 + u * k, y - 3, z + v * k]), '#1f9d63', 7.5)
        }
        break
      }
      case 'looking': {
        // The last steps stand in a row, and the one they look at comes up.
        if (!front) break
        const y = 226
        const t = wrap(beat, 8)
        ;[0, 1, 2].forEach((i) => {
          const h = 22 + 30 * bump(t, 0.95 + i, 2.05 + i) + (i === 2 && t > 3.5 ? 30 * (1 - ease((t - 6.4) * 3)) * ease((t - 3) * 4) * (1 - bump(t, 2.95, 4.05)) : 0)
          const u = -16 + i * 72
          this.shade(u, u + 50, y - 50, y, 0.14)
          this.box(u, u + 50, y - 50, y, 0, h, h > 24 && i === 2 ? amber : grey)
        })
        break
      }
      case 'party': {
        if (between) this.pyramid(B.x, B.y, B.z + 4, 26, 62, amber)
        // Pieces come down one after the other, turn as they fall, and stay on the ground.
        const teal = { top: '#8ee6d6', front: '#33b3a0', side: '#1b7d70' }
        const piece = (i) => {
          const q = (beat - (i / PIECES) * 8.4) / 4.6
          if (q <= 0) return
          const any = (n) => wrap(Math.sin(i * 12.9898 + n * 78.233) * 43758.5453, 1)
          const [f, g] = [any(1), any(2)]
          const [px, py] = i % 3 === 0 ? [-30 + 230 * f, 170 + 74 * g] : i % 3 === 1 ? [-50 + 270 * f, -96 + 56 * g] : f < 0.5 ? [272 + 60 * g, -30 + 200 * f] : [-90 + 56 * g, -60 + 170 * f]
          const s = 6 + (i % 4) * 1.7
          const down = Math.min(1, q)
          const turn = down < 1 ? beat * 2.4 + i : 0
          const [a, b] = [0.45 + 0.55 * Math.abs(Math.cos(turn)), 0.35 + 0.65 * Math.abs(Math.sin(turn))]
          const [x, y, z] = [px + 12 * Math.sin(beat * 1.3 + i) * (1 - down), py, 520 * (1 - down)]
          this.box(x - s * a, x + s * a, y - s, y + s, z, z + 2 * s * b, [amber, teal, grey][Math.floor(any(3) * 3)], 1.5)
        }
        if (back) for (let i = 0; i < PIECES; i++) if (i % 3) piece(i)
        if (front) {
          this.pyramid(A.x, A.y, A.z + 4, 29, 72, teal)
          this.disc(...this.at(A.x, A.y, A.z + 80), 10 * this.scale, '#f5b83d', 1)
          for (let i = 0; i < PIECES; i += 3) piece(i)
        }
        break
      }
      case 'angry': {
        // Holds up a sign, if there is something to say.
        if (!front || !sign) break
        const k = pop(0.5, 3)
        if (k < 0.05) break
        const [y, z] = [A.y + 6, A.z]
        const high = 14 * k
        this.box(A.x - 5, A.x + 5, y - 10, y, z, z + high + 6, { top: '#d8b98a', front: '#b58e5a', side: '#8a6a40' }, 2)
        this.box(A.x - 132, A.x + 132, y - 6, y + 6, z + high, z + high + 86, { top: '#ffffff', front: '#f7f8f8', side: '#aeb8bd' }, 5)
        this.words(sign, A.x, y + 6, z + high + (sign.length > 1 ? 50 : 32), 31, '#15181a')
        break
      }
      case 'asleep':
        if (front)
          [0, 1].forEach((i) => {
            const q = wrap(beat / 6 + i / 2, 1)
            const s = 5 + 9 * q
            const o = Math.sin(Math.PI * q)
            if (o < 0.08) return
            const from = this.shapes.length
            this.extrude(shape(Z, A.x + 34 - 74 * q, A.z + 8 + 92 * q, s), A.y - 8, A.y, mid, 1.4)
            for (const one of this.shapes.slice(from)) one.opacity = Math.round(Math.min(1, o * 2.4) * 100) / 100
          })
        break
    }
  }
  disc(x, y, r, fill, opacity) {
    if (r < 0.5) return
    this.add(`M${num(x - r)} ${num(y)}a${num(r)} ${num(r)} 0 1 1 ${num(2 * r)} 0a${num(r)} ${num(r)} 0 1 1 ${num(-2 * r)} 0Z`, fill, 'none', 0, Math.round(opacity * 100) / 100)
  }
  /** The shadow of a thing on the ground: a little to the left and the front, where no light comes. */
  shade(x0, x1, y0, y1, opacity) {
    this.flat([[x0 - 9, y0 + 5], [x1 - 3, y0 + 5], [x1 - 3, y1 + 9], [x0 - 9, y1 + 9]], 0, '#0d1b1a', Math.round(opacity * 100) / 100)
  }
}

function paint([takt, twin], { small = false, eyes = true, only, beat = 0, ground = false, mood, sign } = {}) {
  if (!eyes) [takt, twin] = [takt, twin].map((p) => ({ ...p, eyes: 'none' }))
  const c = COLOURS
  const ghost = blendAll(blendAll(c.twin, c.faultTwin, twin.fault), c.asleepTwin, twin.sleep)
  const solid = { ...c.takt, ...blendAll({ top: c.takt.top, front: c.takt.front, side: c.takt.side }, c.fault, takt.fault) }
  // The small drawing is closer and bolder, for 32 pixels and below, where thin lines blur.
  const pen = small ? new Pen(203, 230, 1.3) : new Pen(197, 234, 1.16)
  const scene = mood && !small && !only
  const things = (layer) => scene && pen.things(layer, mood, beat, [takt, twin], ghost, sign)
  if (scene && ground) {
    pen.shade(60 + twin.shift, 256 + twin.shift, -14, 48, 0.16 - 0.002 * Math.min(50, twin.lift))
    pen.shade(-8 + takt.shift, 188 + takt.shift, 84, 148, 0.2 - 0.002 * Math.min(50, takt.lift))
  }
  things('back')
  if (only !== 'takt') {
    const [x, y0, y1] = small ? [44, 4, 62] : [60, -14, 48]
    pen.body(twin, x, y0, y1, ghost, small ? 20 : 13)
    if (small) pen.eyes(twin, x, y1, [120], ghost, 1.5)
    else pen.eyes(twin, x, y1, [80, 130], ghost, 1.14)
  }
  things('between')
  if (only !== 'twin') {
    pen.solid(takt, small ? -4 : -8, 84, 148, solid, small ? 5 : 6)
    pen.eyes(takt, small ? -4 : -8, 148, small ? [68, 128] : [72, 124], small ? { ...solid, glint: undefined } : solid, small ? 1.5 : 1.18)
  }
  things('front')
  return pen.shapes
}

/**
 * The drawing of a mood at a beat, as shapes on a 512 by 512 field, from the back to the front.
 * `rest` is the logo itself. Options: `small` for 32 pixels and below, `eyes: false` with it for 20 and
 * below, where eyes only blur, and `only` for 'takt' or 'twin'.
 */
export function draw(mood = 'rest', beat = STILL[mood], options = {}) {
  return paint(poses(mood, beat), { ...options, beat, mood })
}

/** Shapes as SVG markup, without the `<svg>` around them. */
export function markup(shapes) {
  return shapes
    .map((s) => s.text !== undefined ? `<text transform="matrix(0.866 0.5 0 1 ${num(s.u)} ${num(s.v)})" text-anchor="middle" font-family="Inter,-apple-system,'Segoe UI',sans-serif" font-weight="700" font-size="${num(s.size)}" fill="${s.fill}">${s.text}</text>` : `<path d="${s.d}" fill="${s.fill}"${s.width ? ` stroke="${s.stroke}" stroke-width="${s.width}"` : ''}${s.rule ? ` fill-rule="${s.rule}"` : ''}${s.opacity < 1 ? ` opacity="${s.opacity}"` : ''}/>`)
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
 * Puts the moving mascot into an element and returns `set(mood, sign)` and `stop()`.
 * A mood moves once and then stands still, unless it `loops`. Both cast a shadow with `ground`, and
 * the angry one holds up a `sign`, a list of lines. It draws without the plate unless `plate` is
 * true, and is decoration to a screen reader unless it is given a `label`. What they hold can reach
 * a little beyond the field, so the element should not cut it off.
 */
export function mount(element, { mood = 'idle', plate = false, label, sign, loops = false, ground = false } = {}) {
  const calm = window.matchMedia('(prefers-reduced-motion: reduce)')
  const holder = document.createElement('div')
  holder.innerHTML = svg([], { plate, label: label ?? '' })
  const root = holder.firstElementChild
  root.style.overflow = 'visible'
  if (!label) {
    root.removeAttribute('role')
    root.removeAttribute('aria-label')
    root.setAttribute('aria-hidden', 'true')
  }
  const field = root.querySelector('g')
  element.append(root)

  let current = mood
  let words = sign
  let began = performance.now()
  let last = poses(mood, 0)
  let from = null
  let frame = 0
  let drawn = 0

  const show = (now) => {
    const beat = calm.matches ? STILL[current] : Math.min((now - began) / BEAT, loops ? Infinity : (RESTS[current] ?? 8))
    const mix = calm.matches || !from ? 1 : beat / 0.5
    if (mix >= 1) from = null
    const next = poses(current, beat)
    last = from ? next.map((p, i) => between(from[i], p, mix)) : next
    field.innerHTML = markup(paint(last, { beat, ground, mood: current, sign: words }))
  }
  const tick = (now) => {
    frame = requestAnimationFrame(tick)
    if (now - drawn < 15) return
    drawn = now
    show(now)
    if (!loops && (now - began) / BEAT > (RESTS[current] ?? 8)) cancelAnimationFrame(frame)
  }
  const start = () => {
    cancelAnimationFrame(frame)
    if (calm.matches) show(performance.now())
    else frame = requestAnimationFrame(tick)
  }
  calm.addEventListener('change', start)
  start()

  return {
    set(next, sign) {
      if (!(next in MOODS)) throw new Error(`There is no mood called ${next}`)
      if (next === current && String(sign) === String(words)) return
      words = sign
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
