// The inside of a cup-shaped workpiece, found from its outline as the simulation finds it
// (internal/sim/shape.go), so that a filling is drawn where sensors see it.

export type Outline = [number, number][] // points of radius and height, as a lathe turns them

export interface Cavity {
  floor: number // the height of its floor
  wall: Outline // its inner wall from the floor up to the rim
}

// The largest radius of an outline between the heights lo and hi.
export function widest(outline: Outline, lo: number, hi: number) {
  let r = 0
  for (let i = 1; i < outline.length; i++) {
    const [r1, z1] = outline[i - 1]
    const [r2, z2] = outline[i]
    const a = Math.max(lo, Math.min(z1, z2))
    const b = Math.min(hi, Math.max(z1, z2))
    if (a > b) continue
    if (z1 === z2) {
      r = Math.max(r, r1, r2)
      continue
    }
    const at = (z: number) => r1 + ((z - z1) / (z2 - z1)) * (r2 - r1)
    r = Math.max(r, at(a), at(b))
  }
  return r
}

// The inside of a body whose outline ends on its axis below its top: the wall is the points
// before that, back for as long as they rise. Null for a body without one.
export function cavityOf(outline: Outline, height: number): Cavity | null {
  const n = outline.length
  if (n < 3 || outline[n - 1][0] !== 0 || outline[n - 1][1] >= height) return null
  let start = n - 1
  while (start > 0 && outline[start - 1][1] >= outline[start][1]) start--
  if (start === n - 1) return null
  return { floor: outline[n - 1][1], wall: outline.slice(start) }
}

// The step in which the inside of a cavity is summed up, in mm.
const volumeStep = 0.1

// How high above its base an amount of mm³ fills a cavity, up to top: the level at which the
// inside below holds that much, as its wall has it.
export function fillLevel(cavity: Cavity, volume: number, top: number) {
  let z = cavity.floor
  let held = 0
  while (z < top) {
    const r = widest(cavity.wall, z + volumeStep / 2, z + volumeStep / 2)
    const step = Math.PI * r * r * volumeStep
    if (held + step >= volume) return Math.min(top, z + (volumeStep * (volume - held)) / step)
    held += step
    z += volumeStep
  }
  return top
}

// The side of a filling from the floor of a cavity up to level, as points of radius and height
// from the bottom up, a little inside the wall so that the wall does not cover it: where the
// inside narrows towards its floor, the filling narrows with it.
export function fillingSide(cavity: Cavity, level: number, inset = 0.3): Outline {
  const heights = new Set([cavity.floor, level])
  for (const [, z] of cavity.wall) if (z > cavity.floor && z < level) heights.add(z)
  return [...heights].sort((a, b) => a - b).map((z) => [Math.max(widest(cavity.wall, z, z) - inset, 0), z])
}
