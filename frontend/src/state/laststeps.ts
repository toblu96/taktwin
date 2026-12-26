import { computed, ref, shallowRef, watch } from 'vue'
import { Service } from '../../bindings/github.com/toblu96/taktwin/internal/simapp'
import type { Moment, Steps } from '../../bindings/github.com/toblu96/taktwin/internal/lookback'
import { checkState } from './check'
import { simulation } from './sim'

// The last steps of a check that failed, to look at again: what the program did before the line
// failed, step by step, and the station as it was at any moment of it. Everything that shows the
// station shows it as it was then: the 3D view, the lamps, the inputs and outputs. The station
// itself stays paused meanwhile, and going on with it, by Resume or a restart, ends the look back.

export const steps = shallowRef<Steps | null>(null)
export const moments = computed(() => steps.value?.moments ?? [])

// The moment that shows, in seconds of the check, or null for the station as it is now; the step
// that was clicked, by its place, or -1; and whether the steps play on their own.
export const at = ref<number | null>(null)
export const picked = ref(-1)
export const playing = ref(false)

// The steps the program was in at the moment that shows, and the one of them to tell about: the one
// clicked, or the one it came to last.
export const within = (m: Moment) => at.value !== null && m.from <= at.value + 0.001 && (at.value < m.to || m.open)
export const current = computed(() => {
  if (picked.value >= 0) return picked.value
  return moments.value.findLastIndex(within)
})

// They are asked for when a line failed, and go when the next check starts or the station does.
watch(
  () => (checkState.value?.recorded && !checkState.value.running ? checkState.value : null),
  async (st) => {
    leave()
    steps.value = null
    if (!st) return
    const got = await Service.LastSteps().catch(() => null)
    if (checkState.value === st) steps.value = got?.moments?.length ? got : null
  },
)

let held = 0
let asked = 0
async function show(t: number) {
  const s = steps.value
  if (!s) return
  const n = ++asked
  at.value = Math.min(s.to, Math.max(s.from, t))
  if (!simulation.live.value?.paused) await Service.SetPaused(true)
  const then = await Service.LastMoment(at.value).catch(() => null)
  // Another moment was asked for meanwhile, or the look back ended.
  if (n !== asked || !then || at.value === null) return
  if (!simulation.looksBack.value) held = simulation.live.value?.time ?? 0
  simulation.showEarlier(then)
}

// Back to the station as it is now.
export function leave() {
  asked++
  stop()
  at.value = null
  picked.value = -1
  if (simulation.looksBack.value) simulation.showEarlier(null)
}
watch(simulation.live, (now) => {
  if (simulation.looksBack.value && (!now?.paused || Math.abs(now.time - held) > 0.5)) leave()
})

// A step that was clicked shows how it ended, which is where it did its work or hung; one that
// was over at once how it began.
export function pick(i: number) {
  const m = moments.value[i]
  if (!m) return
  stop()
  picked.value = i
  void show(m.open ? m.to : m.to - m.from < 0.15 ? m.from : m.to - 0.05)
}
export function goTo(t: number) {
  stop()
  picked.value = -1
  void show(t)
}

// Played, they run three times as fast as they were, and a long wait faster still.
const FAST = 3
const WAIT = 12
let frame = 0
export function stop() {
  cancelAnimationFrame(frame)
  playing.value = false
}
export function play() {
  const s = steps.value
  if (!s) return
  picked.value = -1
  playing.value = true
  let t = at.value === null || at.value >= s.to - 0.05 ? s.from : at.value
  let was = performance.now()
  let busy = false
  const go = (now: number) => {
    const m = moments.value[moments.value.findLastIndex((m) => m.from <= t)]
    t = Math.min(s.to, t + (Math.min(100, now - was) / 1000) * (m && t - m.from > 5 ? WAIT : FAST))
    was = now
    if (!busy || t >= s.to) {
      busy = true
      void show(t).finally(() => (busy = false))
    }
    if (t >= s.to) stop()
    else if (playing.value) frame = requestAnimationFrame(go)
  }
  cancelAnimationFrame(frame)
  frame = requestAnimationFrame(go)
}
