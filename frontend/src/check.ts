import { Events } from '@wailsio/runtime'
import { computed, ref } from 'vue'
import { Service, type CheckState } from '../bindings/github.com/toblu96/taktwin/internal/simapp'
import type { Check } from '../bindings/github.com/toblu96/taktwin/internal/exercise'

// The check of an exercise, as a grading sheet: every line it goes through shows from the start,
// and only how each one stands changes as the check runs: not reached yet, being checked, passed
// or failed. The state comes from the app's check, kept in step by its event while any page
// shows it, and the lines from the exercise before a check has run.

export type LineState = 'pending' | 'running' | 'passed' | 'failed'
export interface SheetLine extends Check {
  state: LineState
}

export const checkState = ref<CheckState | null>(null)
const planned = ref<{ exercise: string; lines: Check[] } | null>(null)

let watching = 0
let off: (() => void) | undefined
export async function watchCheck() {
  if (watching++ === 0) off = Events.On('sim:check', (event) => (checkState.value = event.data as CheckState))
  checkState.value = await Service.Check()
}
export function unwatchCheck() {
  if (--watching === 0) off?.()
}

// Reads the lines of an exercise as a check would go through them on the station as it is.
export async function loadLines(exercise: string | undefined) {
  if (!exercise) return
  const lines = await Service.CheckLines(exercise).catch(() => [])
  planned.value = { exercise, lines: lines ?? [] }
}

export const startCheck = (exercise: string) => Service.StartCheck(exercise)
export const stopCheck = () => Service.StopCheck()

// The sheet of an exercise, by its id: its check, if one ran or runs, each line with how it
// stands, whether it passed, and what to say about it.
export function useSheet(exercise: () => string | undefined) {
  const result = computed(() => (checkState.value && checkState.value.exercise === exercise() ? checkState.value : null))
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
      else out.push({ ...p, state: r?.running && !failed && i === next ? 'running' : 'pending' })
    })
    extras(plan.length)
    return out
  })
  const passed = computed(() => !!result.value && !result.value.running && !result.value.error && lines.value.length > 0 && lines.value.every((l) => l.state === 'passed'))
  const status = computed(() => {
    if (!result.value) return { text: 'Not checked yet', class: 'text-muted' }
    if (result.value.running) return { text: 'Checking…', class: 'text-fg' }
    return passed.value ? { text: 'Passed', class: 'text-ok' } : { text: 'Failed', class: 'text-danger' }
  })
  return { result, lines, passed, status }
}
