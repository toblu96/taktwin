import { Events } from '@wailsio/runtime'
import { ref, shallowRef } from 'vue'
import { Service, type CheckState } from '../../bindings/github.com/toblu96/taktwin/internal/simapp'
import type { SolutionInfo } from '../../bindings/github.com/toblu96/taktwin/internal/simapp/models'
import { programming, project } from './sim'

// The programs of an exercise: its start, the project's own programs, which students get, and
// its solution, programs its author keeps in the project beside them, which are never handed
// out. Either is checked on a station of its own in the app, in Exercise › Edit; the solution
// also before the exercise is handed out. solutionCheck is the last check of either.

export const solution = ref<SolutionInfo | null>(null)
export const solutionCheck = ref<CheckState | null>(null)

export async function refreshSolution() {
  const p = project.value
  solution.value = p?.exercise ? await Service.Solution(p.path) : null
}

let watching = 0
let off: (() => void) | undefined
export async function watchSolution() {
  if (watching++ === 0) off = Events.On('solution:check', (event) => (solutionCheck.value = event.data as CheckState))
  const st = await Service.SolutionCheck()
  // One that ran before may be of another project, so only one that runs shows from the start.
  solutionCheck.value = st.running ? st : null
}
export function unwatchSolution() {
  if (--watching === 0) off?.()
}

export async function keepSolution() {
  solution.value = await Service.KeepSolution()
  solutionCheck.value = null
}
export async function keepSolutionOpen() {
  solution.value = await Service.KeepSolutionOpen()
  solutionCheck.value = null
}
export async function dropSolution() {
  solution.value = await Service.DropSolution()
  solutionCheck.value = null
}
// The programming tool closes, as the files it has open are replaced.
export async function applySolution() {
  programming.value = null
  solution.value = await Service.UseSolution()
}

// Checks the solution of a project and gives how it went.
export async function checkSolution(path: string): Promise<CheckState> {
  const st = await Service.CheckSolution(path)
  solutionCheck.value = st
  if (path === project.value?.path) await refreshSolution()
  return st
}
// Checks the start of the open project, which students get, and gives how it went.
export async function checkStart(path: string): Promise<CheckState> {
  const st = await Service.CheckStart(path)
  solutionCheck.value = st
  if (path === project.value?.path) await refreshSolution()
  return st
}
export const stopSolution = () => Service.StopSolutionCheck()

// --- Before an exercise is handed out ---

// The project whose solution is being checked to hand it out, and what to do with the answer.
export const handingOut = shallowRef<{ path: string; name: string; answer: (go: boolean) => void } | null>(null)

// Says whether to hand a project out, after checking its solution in a dialog: at once when it
// passes, or when its author chooses to all the same. One that passed as it is needs no check.
export async function mayHandOut(path: string, name: string, info: SolutionInfo): Promise<boolean> {
  if (!info.has || (info.checked && info.passed)) return true
  return new Promise((resolve) => {
    handingOut.value = {
      path,
      name,
      answer: (go) => {
        handingOut.value = null
        resolve(go)
      },
    }
  })
}
