import { Events } from '@wailsio/runtime'
import { computed, ref, watch, type Ref } from 'vue'
import { Service, type CheckState } from '../../bindings/github.com/toblu96/taktwin/internal/simapp'
import type { Check, Timing } from '../../bindings/github.com/toblu96/taktwin/internal/exercise'
import { connectAsPlanned, plcStates, simulation } from './sim'

// The check of an exercise, as a grading sheet: every line it goes through shows from the start,
// and only how each one stands changes as the check runs: not reached yet, being checked, passed,
// failed, or cancelled, the one a check was stopped at. The state comes from the app's check, kept in step by its event while any page
// shows it, and the lines from the exercise before a check has run.

export type LineState = 'pending' | 'running' | 'passed' | 'failed' | 'cancelled'
export interface SheetLine extends Check {
  state: LineState
  // How long the line being checked has, and since when, if it takes time.
  timing?: Timing
}

export const checkState = ref<CheckState | null>(null)
const planned = ref<{ exercise: string; lines: Check[] } | null>(null)

let watching = 0
let off: (() => void) | undefined
export async function watchCheck() {
  if (watching++ === 0)
    off = Events.On('sim:check', (event) => {
      const st = event.data as CheckState
      follow(checkState.value, st)
      checkState.value = st
    })
  checkState.value = await Service.Check()
}
export function unwatchCheck() {
  if (--watching === 0) off?.()
}

// Whether the station went on since the last check ended: resumed, or started again.
export const wentOn = ref(false)
watch(simulation.live, (now, was) => {
  if (checkState.value?.running) return
  if ((!now?.paused && was?.paused) || (now?.time ?? 0) < (was?.time ?? 0)) wentOn.value = true
})

// Whether the station still stands as it was when a line failed.
export const standsAsFailed = computed(() => {
  const st = checkState.value
  return !!st?.paused && !st.running && !wentOn.value && !!simulation.live.value?.paused
})

// A line that fails shows the modules it was about in the station, which the check paused as it
// was then; the next check starts with none shown.
function follow(was: CheckState | null, st: CheckState) {
  const { highlight } = simulation
  if (st.running && !was?.running) {
    highlight.value = null
    wentOn.value = false
    return
  }
  const last = st.lines?.at(-1)
  if (was?.running && !st.running && st.paused && last?.instances?.length) highlight.value = { instances: last.instances, at: null }
}

// Whether the station shows the modules of a line, and showing them or not.
export const showsLine = (line: Check) => !!line.instances?.length && simulation.highlight.value?.instances.join() === line.instances.join()
export function showLine(line: Check) {
  simulation.highlight.value = showsLine(line) ? null : { instances: line.instances ?? [], at: null }
}

// Reads the lines of an exercise as a check would go through them on the station as it is.
export async function loadLines(exercise: string | undefined) {
  if (!exercise) return
  const lines = await Service.CheckLines(exercise).catch(() => [])
  planned.value = { exercise, lines: lines ?? [] }
}

// The check runs the station with its PLCs, so those not connected are connected first, as the
// project means them to be. One the project has no way to connect yet has to be set up before.
export const unconnected = computed(() => Object.entries(plcStates.value).filter(([, st]) => st.running.mode === 'none'))
export const notSetUp = computed(() => unconnected.value.some(([, st]) => st.planned.mode === 'none'))

// A teacher's check may load the station as their collections have it: the view follows.
export async function startCheck(exercise: string) {
  for (const [id] of unconnected.value) await connectAsPlanned(id)
  await Service.StartCheck(exercise)
  if ((await Service.Check()).note) simulation.scene.value = await Service.Scene()
}
export const stopCheck = () => Service.StopCheck()

// The sheet of an exercise, by its id: its check, if one ran or runs, each line with how it
// stands, whether it passed, and what to say about it: one that was stopped neither passed nor failed. The check is the station's, or another
// given, such as that of the exercise's solution.
export function useSheet(exercise: () => string | undefined, check: Ref<CheckState | null> = checkState) {
  const result = computed(() => (check.value && check.value.exercise === exercise() ? check.value : null))
  const lines = computed<SheetLine[]>(() => {
    const r = result.value
    const done = r?.lines ?? []
    const plan = r ? (r.planned ?? []) : planned.value && planned.value.exercise === exercise() ? planned.value.lines : []
    // A check from before lines were planned gives only its own.
    if (!plan.length) return done.map((l) => ({ ...l, state: l.ok ? 'passed' : 'failed' }))
    const checked = new Map(done.filter((l) => !l.extra).map((l) => [l.index, l]))
    const failed = done.some((l) => !l.ok)
    const next = checked.size
    const out: SheetLine[] = []
    const extras = (i: number) => done.filter((l) => l.extra && l.index === i).forEach((l) => out.push({ ...l, state: 'failed' }))
    plan.forEach((p, i) => {
      extras(i)
      const c = checked.get(i)
      if (c) out.push({ ...c, state: c.ok ? 'passed' : 'failed' })
      else if (r?.running && !failed && i === next) out.push({ ...p, state: 'running', timing: r.current?.index === i ? r.current : undefined })
      else out.push({ ...p, state: r?.stopped && !failed && i === next ? 'cancelled' : 'pending' })
    })
    extras(plan.length)
    return out
  })
  const passed = computed(
    () => !!result.value && !result.value.running && !result.value.stopped && !result.value.error && lines.value.length > 0 && lines.value.every((l) => l.state === 'passed'),
  )
  const status = computed(() => {
    if (!result.value) return { text: 'Not checked yet', class: 'text-muted' }
    if (result.value.running) return { text: 'Checking…', class: 'text-fg' }
    if (result.value.stopped) return { text: 'Cancelled', class: 'text-muted' }
    return passed.value ? { text: 'Passed', class: 'text-ok' } : { text: 'Failed', class: 'text-danger' }
  })
  return { result, lines, passed, status }
}
