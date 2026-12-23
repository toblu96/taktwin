import { computed, ref } from 'vue'
import { Service } from '../../bindings/github.com/toblu96/taktwin/internal/simapp'
import type { UnlocksInfo } from '../../bindings/github.com/toblu96/taktwin/internal/simapp/models'
import { ask } from './ask'
import { expert } from './expert'
import { refreshOriginal } from './original'
import { project, refreshProject, simulation } from './sim'

// What the open project's exercise opens of its station to students: pins of terminals, cables,
// names of signals and settings of modules, each an item by its kind and how the station names
// it. A student changes only those, in the wiring and the builder; a teacher opens and locks
// them in the same places, with a lock beside each, and sees them listed in the exercise.
export type OpenKind = 'pin' | 'cable' | 'name' | 'setting'

export const unlocks = ref<UnlocksInfo | null>(null)

export async function refreshUnlocks() {
  unlocks.value = project.value?.exercise ? await Service.Unlocks().catch(() => null) : null
}

// The items open, by kind:ref.
const openKeys = computed(() => new Set((unlocks.value?.items ?? []).map((i) => `${i.kind}:${i.ref}`)))
export const isOpen = (kind: OpenKind, ref: string) => openKeys.value.has(`${kind}:${ref}`)

// A student, on an exercise that opens something: what is not open is locked.
export const student = computed(() => !!unlocks.value?.student && !!project.value?.exercise)
export const isLocked = (kind: OpenKind, ref: string) => student.value && !isOpen(kind, ref)

// A teacher on an exercise of their own, who opens and locks items while editing.
export const teacher = computed(() => expert.value && !!project.value?.exercise && !!unlocks.value && !unlocks.value.student)

export const LOCKED = 'Locked by the exercise'

// A cable a student cannot move: one locked at both its ends. A cable moves at an end that is
// open, so a locked connector still takes one from an open connector, or gives its own up to one.
export const cableLocked = (ref: string, partner: string | undefined) => isLocked('cable', ref) && (!partner || isLocked('cable', partner))

// Opens an item to students, or locks it again. An exercise that sets its station up with
// changes of its own first has them written into the station, after asking.
export async function setOpen(kind: OpenKind, ref: string, open: boolean) {
  if (open && unlocks.value?.folds) {
    const yes = await ask({
      title: "Write the exercise's set-up into its station?",
      text: 'This exercise sets its station up with changes of its own, such as settings and pins swapped. To open parts of the station to students, they are written into the station first, which then runs the same.',
      action: 'Write them in',
    })
    if (!yes) return
    unlocks.value = await Service.FoldChanges()
    simulation.scene.value = await Service.Scene()
  }
  unlocks.value = await Service.SetOpen(kind, ref, open)
}

// Puts what the exercise opens back as it was handed out, and keeps the rest, after asking.
export async function putBackOpen() {
  const ok = await ask({
    title: 'Put back what the exercise opens?',
    text: 'The pins, cables, names and settings that the exercise lets you change go back to how they were handed out. What you changed of them is lost.',
    action: 'Put back',
    danger: true,
  })
  if (!ok) return
  await Service.PutBack('open', '')
  simulation.scene.value = await Service.Scene()
  await Promise.all([refreshUnlocks(), refreshOriginal(), refreshProject()])
}

// Makes the open items, or one of them, as they are now what students start from, after asking.
export async function makeStart(kind: OpenKind | '' = '', ref = '', label = '') {
  const ok = await ask({
    title: kind ? `Hand out ${label} as it is now?` : 'Hand out the open parts as they are now?',
    text: kind
      ? 'Students start from it as it is now. Your solution keeps its own value only if you keep the solution again.'
      : 'Students start from what is open as it is now, not as it was when you opened it.',
    action: 'Make this the start',
  })
  if (ok) unlocks.value = await Service.MakeStart(kind, ref)
}
