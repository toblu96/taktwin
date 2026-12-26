import { computed, ref, watch } from 'vue'
import { Service, type ExerciseDraft, type ExerciseNames } from '../../bindings/github.com/toblu96/taktwin/internal/simapp'
import type { ExerciseDef, RuleDef, StepDef } from '../../bindings/github.com/toblu96/taktwin/internal/model'
import type { Problem } from '../../bindings/github.com/toblu96/taktwin/internal/exercise'
import { startCheck as runCheck, useSheet, type LineState, type SheetLine } from './check'
import { ask } from './ask'
import { refreshProject } from './sim'
import type { ExpressionName, ExpressionValue } from '../components/exercise/ExpressionField.vue'

// The exercise of the open project as Exercise › Edit writes it: its task, instructions, rules,
// conditions and steps, kept here as rows that the page changes in place. Every change is saved
// shortly after, as the builder keeps every change, unless a row is not complete yet; what does
// not fit the station is looked at after every change, saved or not, and a check marks the rows
// it went through.

export type Section = 'task' | 'instructions' | 'rules' | 'conditions' | 'steps' | 'unlocks' | 'programs'
export type StepKind = 'place' | 'press' | 'set' | 'wait' | 'take' | 'until' | 'holds' | 'repeat'

// A step as a row: its kind, which the step's fields alone do not always tell while it is being
// written, its fields, and for a repeat the rows inside it.
export type StepRow = { id: number; kind: StepKind; step: StepDef; rows: StepRow[] }
export type RuleRow = { id: number; rule: RuleDef }
export type ConditionRow = { id: number; name: string; expr: string }

// The kinds of step, as the rows and Add step name them.
export const stepKinds: { value: StepKind; label: string; description: string }[] = [
  { value: 'place', label: 'Put in', description: 'Put a workpiece in at a place' },
  { value: 'press', label: 'Press', description: 'Press a button for a moment' },
  { value: 'set', label: 'Switch', description: 'Turn a switch or key on or off' },
  { value: 'wait', label: 'Wait', description: 'Let time pass' },
  { value: 'take', label: 'Take away', description: 'Take away by hand what waits where its rule says' },
  { value: 'until', label: 'Check: happens', description: 'A line of the check: something happens within a time' },
  { value: 'holds', label: 'Check: keeps holding', description: 'A line of the check: something keeps holding for a time' },
  { value: 'repeat', label: 'Repeat', description: 'Steps once for each kind of workpiece, with {kind} and {place}' },
]

export const section = ref<Section>('steps')
export const draft = ref<ExerciseDraft | null>(null)
export const names = ref<ExerciseNames | null>(null)
export const loadProblem = ref('')

export const name = ref('')
export const description = ref('')
export const instructions = ref('')
// Whether students have the app's mentor in the exercise, which a test goes without.
export const mentor = ref(true)
export const rules = ref<RuleRow[]>([])
export const conditions = ref<ConditionRow[]>([])
export const steps = ref<StepRow[]>([])

// Whether what is shown is saved: saved, about to be, not complete enough to be, or refused.
export const saveState = ref<'saved' | 'pending' | 'incomplete' | 'refused'>('saved')
export const saveProblem = ref('')
export const editable = computed(() => !!draft.value?.own)

let ids = 0
const nextID = () => ++ids

// --- Steps between the file's form and rows. ---

export function kindOf(s: StepDef): StepKind {
  if (s.repeat?.length || s.steps?.length) return 'repeat'
  if (s.place !== undefined) return 'place'
  if (s.press !== undefined) return 'press'
  if (s.set !== undefined) return 'set'
  if (s.take) return 'take'
  if (s.until !== undefined) return 'until'
  if (s.holds !== undefined) return 'holds'
  return 'wait'
}

export function toRow(s: StepDef): StepRow {
  const kind = kindOf(s)
  const step = { ...s }
  delete step.steps
  if (kind === 'wait') step.wait ??= 0
  if (kind === 'repeat') step.repeat ??= []
  return { id: nextID(), kind, step, rows: (s.steps ?? []).map(toRow) }
}

// A new step of a kind, filled in as far as the station tells: the first place, kind of
// workpiece and button, and {kind} for the workpiece inside a repeat.
export function blankStep(kind: StepKind, inRepeat: boolean, line = ''): StepRow {
  const n = names.value
  const steps: Record<StepKind, StepDef> = {
    place: { place: n?.places?.[0]?.name ?? '', kind: inRepeat ? '{kind}' : (n?.kinds?.[0]?.name ?? '') },
    press: { press: n?.controls?.[0] ?? '' },
    set: { set: n?.controls?.[0] ?? '', on: true },
    wait: { wait: 1 },
    take: { take: true },
    until: { line, until: '', within: 5 },
    holds: { line, holds: '', for: 2 },
    repeat: { repeat: [] },
  }
  return { id: nextID(), kind, step: steps[kind], rows: [] }
}

// The step a row writes into the file: only the fields of its kind.
export function toStep(row: StepRow): StepDef {
  const s = row.step
  const line = s.line?.trim() ? { line: s.line.trim() } : {}
  switch (row.kind) {
    case 'place':
      return { ...line, place: s.place, kind: s.kind, ...(s.upsideDown ? { upsideDown: true } : {}) }
    case 'press':
      return { press: s.press }
    case 'set':
      return { set: s.set, on: !!s.on }
    case 'wait':
      return { wait: s.wait }
    case 'take':
      return { take: true }
    case 'until':
      return { ...line, until: s.until?.trim(), within: s.within ?? 0 }
    case 'holds':
      return { ...line, holds: s.holds?.trim(), for: s.for ?? 0 }
    case 'repeat':
      return { repeat: [...(s.repeat ?? [])], steps: row.rows.map(toStep) }
  }
}

// Where a row is among the steps, as checks and problems name it: "3", or "6.2" inside the sixth.
export const pathOf = (within: string, i: number) => (within ? `${within}.${i + 1}` : String(i + 1))

// --- What is not complete yet, which keeps the exercise from being saved. ---

const identifier = /^[A-Za-z_][A-Za-z0-9_]*$/

export const incomplete = computed<Problem[]>(() => {
  const out: Problem[] = []
  if (!name.value.trim()) out.push({ section: 'task', path: '', text: 'The exercise needs a name' })
  rules.value.forEach((r, i) => {
    if (!(r.rule.endsOn || r.rule.waitsAt)) out.push({ section: 'rules', path: String(i + 1), text: 'Say where the workpiece ends or waits' })
  })
  const seen = new Set<string>()
  for (const c of conditions.value) {
    if (!identifier.test(c.name)) out.push({ section: 'conditions', path: c.name, text: `A condition's name is a word of letters, digits and _, such as ready` })
    else if (seen.has(c.name)) out.push({ section: 'conditions', path: c.name, text: `There are two conditions named ${c.name}` })
    else if (!c.expr.trim()) out.push({ section: 'conditions', path: c.name, text: `The condition ${c.name} needs its expression` })
    seen.add(c.name)
  }
  const visit = (rows: StepRow[], within: string) =>
    rows.forEach((row, i) => {
      const path = pathOf(within, i)
      const s = row.step
      const need = (text: string) => out.push({ section: 'steps', path, text })
      if (row.kind === 'place' && !s.place) need('Pick the place to put the workpiece in')
      if (row.kind === 'place' && !s.kind) need('Pick the workpiece to put in')
      if ((row.kind === 'press' || row.kind === 'set') && !(s.press || s.set)) need('Pick the button or switch')
      if (row.kind === 'wait' && !((s.wait ?? 0) > 0)) need('Say how many seconds to wait')
      if (row.kind === 'until' && !s.until?.trim()) need('Write what has to happen')
      if (row.kind === 'holds' && !s.holds?.trim()) need('Write what has to keep holding')
      if (row.kind === 'repeat' && !s.repeat?.length) need('Pick the kinds to repeat the steps for')
      if (row.kind === 'repeat') visit(row.rows, path)
    })
  visit(steps.value, '')
  return out
})

// What does not fit the station in the exercise as shown, saved or not: a row that is not complete
// keeps the exercise from being saved, but not the rest of it from being looked at. Null until
// the first change; the saved draft's problems stand for it until then.
const fits = ref<Problem[] | null>(null)
let fitsTimer: ReturnType<typeof setTimeout> | undefined
let asked = 0
function lookAgain() {
  clearTimeout(fitsTimer)
  fitsTimer = setTimeout(async () => {
    const n = ++asked
    const got = await Service.ExerciseProblems(definition()).catch(() => null)
    if (n === asked && got) fits.value = got
  }, 300)
}

// Every problem to show: what is not complete, then what does not fit the station, each said once
// where a row has both.
export const problems = computed<Problem[]>(() => {
  const open = incomplete.value
  const rest = (fits.value ?? draft.value?.problems ?? []).filter((p) => !open.some((o) => o.section === p.section && o.path === p.path))
  return [...open, ...rest]
})
export const problemsAt = (section: Section, path: string) => problems.value.filter((p) => p.section === section && p.path === path)

// --- The exercise as the file has it. ---

export function definition(): ExerciseDef {
  const d = draft.value!.exercise
  const conds: Record<string, string> = {}
  for (const c of conditions.value) if (c.name) conds[c.name] = c.expr.trim()
  return {
    ...d,
    name: name.value,
    description: description.value,
    noMentor: !mentor.value,
    rules: rules.value.map((r) => clean(r.rule)),
    conditions: conds,
    steps: steps.value.map(toStep),
  }
}

// A rule without the fields that say nothing: it ends on or waits at, and at only where it waits.
function clean(r: RuleDef): RuleDef {
  const out: RuleDef = {}
  if (r.kind) out.kind = r.kind
  if (r.family) out.family = r.family
  if (r.upsideDown !== undefined && r.upsideDown !== null) out.upsideDown = r.upsideDown
  if (r.endsOn) out.endsOn = r.endsOn
  else if (r.waitsAt) {
    out.waitsAt = r.waitsAt
    if (r.at !== undefined && r.at !== null && !Number.isNaN(r.at)) out.at = r.at
  }
  if (r.place?.trim()) out.place = r.place.trim()
  return out
}

// --- Loading and saving. ---

let loading = false

function show(d: ExerciseDraft) {
  loading = true
  draft.value = d
  name.value = d.exercise.name
  description.value = d.exercise.description ?? ''
  instructions.value = d.instructions
  mentor.value = !d.exercise.noMentor
  rules.value = (d.exercise.rules ?? []).map((rule) => ({ id: nextID(), rule: { ...rule } }))
  conditions.value = Object.entries(d.exercise.conditions ?? {}).map(([n, expr]) => ({ id: nextID(), name: n, expr: expr ?? '' }))
  steps.value = (d.exercise.steps ?? []).map(toRow)
  saveState.value = 'saved'
  saveProblem.value = ''
  left = false
  fits.value = null
  // The watch below hears of these changes after this tick, and lets them be.
  queueMicrotask(() => (loading = false))
}

export async function load() {
  loadProblem.value = ''
  try {
    const [d, n] = await Promise.all([Service.ExerciseDraft(), Service.ExerciseNames()])
    names.value = n
    show(d)
  } catch (e) {
    loadProblem.value = (e as Error).message ?? String(e)
  }
}

let timer: ReturnType<typeof setTimeout> | undefined
watch(
  [name, description, instructions, mentor, rules, conditions, steps],
  () => {
    if (loading || !draft.value) return
    left = false
    lookAgain()
    clearTimeout(timer)
    saveState.value = incomplete.value.length ? 'incomplete' : 'pending'
    if (saveState.value === 'pending') timer = setTimeout(() => void save(), 400)
  },
  { deep: true },
)

// Saves the exercise as shown, if it is complete, and gives whether it is saved.
export async function save(): Promise<boolean> {
  clearTimeout(timer)
  if (!draft.value || !editable.value) return true
  if (incomplete.value.length) {
    saveState.value = 'incomplete'
    return false
  }
  const { name: nameBefore, noMentor: mentorBefore } = draft.value.exercise
  try {
    const d = await Service.SaveExercise(definition(), instructions.value)
    draft.value = d
    fits.value = null
    saveState.value = 'saved'
    saveProblem.value = ''
    if (d.exercise.name !== nameBefore || !!d.exercise.noMentor !== !!mentorBefore) await refreshProject()
    return true
  } catch (e) {
    saveState.value = 'refused'
    saveProblem.value = (e as Error).message ?? String(e)
    return false
  }
}

// Before the exercise is left, for another view or as its project closes: saves what waits to be
// saved, and asks where it cannot be, as it is lost then. It is asked once, until something
// changes or the exercise stays open after all (stay).
let left = false
export async function mayLeave(): Promise<boolean> {
  if (left || saveState.value === 'saved' || (await save())) return true
  const why = saveState.value === 'refused' ? `It could not be saved: ${saveProblem.value.replace(/\.$/, '')}.` : 'It is not complete yet: what is missing is under Problems.'
  left = await ask({ title: 'Leave the exercise without saving?', text: `${why} What you changed since it was last saved is lost.`, action: 'Leave without saving', danger: true })
  return left
}
export const stay = () => {
  left = false
}

// Makes an exercise of a collection the project's own, to write it.
export async function makeOwn() {
  show(await Service.OwnExercise())
  await refreshProject()
}

// --- The check, run from here on the exercise as it is saved. ---

export { notSetUp, stopCheck, unwatchCheck, watchCheck } from './check'
const sheet = useSheet(() => draft.value?.exercise.id)
export const result = sheet.result
export const passed = sheet.passed
export const checkStatus = sheet.status

// The lines of the check a step gives, by its path, with how each stands, once a check has run:
// a repeat's inner steps give one for each round.
export const linesAt = (path: string): SheetLine[] => (sheet.result.value ? sheet.lines.value.filter((l) => l.step === path) : [])

// How a step stands in the check, by its lines and those of the steps inside it, or null before
// a check and for a step that gives no line.
export function stateAt(path: string): LineState | null {
  if (!sheet.result.value) return null
  const lines = sheet.lines.value.filter((l) => l.step === path || l.step?.startsWith(`${path}.`))
  if (!lines.length) return null
  if (lines.some((l) => l.state === 'failed')) return 'failed'
  if (lines.some((l) => l.state === 'running')) return 'running'
  if (lines.some((l) => l.state === 'cancelled')) return 'cancelled'
  return lines.every((l) => l.state === 'passed') ? 'passed' : 'pending'
}

export async function startCheck() {
  if (!(await save())) throw new Error('Complete the exercise first: the check runs it as it is saved')
  await runCheck(draft.value!.exercise.id)
}

// --- Expressions: the names they can use, and what one comes to now. ---

const functions = [
  { label: 'count', detail: 'count("transport", "kind"): how many are on it', apply: 'count("' },
  { label: 'at', detail: 'at("transport", mm, tolerance): whether one is there', apply: 'at("' },
  { label: 'loads', detail: 'loads("transport", "kind"): what they carry', apply: 'loads("' },
  { label: 'rules', detail: 'whether every workpiece is where its rule wants it', apply: 'rules()' },
  { label: 'step', detail: "the PLC's step, or -1" },
  { label: 'lost', detail: 'workpieces lost off the station' },
  { label: 'hits', detail: 'things that ran into something' },
]

// The names an expression can use, for completion; inside a repeat also {kind} and {place}.
export function expressionNames(inRepeat: boolean): ExpressionName[] {
  const n = names.value
  return [
    ...(inRepeat
      ? [
          { label: '{kind}', type: 'round', detail: "the round's kind" },
          { label: '{place}', type: 'round', detail: "its rule's place" },
        ]
      : []),
    ...conditions.value.filter((c) => c.name).map((c) => ({ label: c.name, type: 'condition', detail: 'condition' })),
    ...(n?.signals ?? []).map((s) => ({ label: s.name, type: 'signal', detail: s.detail })),
    ...functions.map((f) => ({ ...f, type: 'function' })),
    ...(n?.transports ?? []).map((t) => ({ label: t, type: 'transport', detail: 'transport' })),
    ...(n?.states ?? []).map((s) => ({ label: s, type: 'state', detail: 'state' })),
  ]
}

// What an expression comes to on the running station now, with the conditions as written.
export async function evaluate(expr: string): Promise<ExpressionValue | null> {
  if (!draft.value) return null
  const v = await Service.EvaluateExpressions(definition(), [expr])
  return v?.[0] ?? null
}
