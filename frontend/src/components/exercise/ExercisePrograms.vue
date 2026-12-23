<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ProgramService } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp'
import { ask } from '../../state/ask'
import { save, saveState } from '../../state/exercise-edit'
import { router } from '../../router'
import { openProgram, programming, project, refreshPlcs, simulation } from '../../state/sim'
import {
  applySolution,
  checkSolution,
  checkStart,
  dropSolution,
  keepSolution,
  keepSolutionOpen,
  refreshSolution,
  solution,
  solutionCheck,
  stopSolution,
  unwatchSolution,
  watchSolution,
} from '../../state/solution'
import { unlocks } from '../../state/unlocks'
import UiMenu, { type MenuEntry } from '../../ui/UiMenu.vue'
import UiProgress from '../../ui/UiProgress.vue'
import ExerciseHelp from './ExerciseHelp.vue'
import SolutionLines from './SolutionLines.vue'
import IconCode from '~icons/fluent/code-16-regular'
import IconCompare from '~icons/fluent/split-vertical-16-regular'
import IconCopy from '~icons/fluent/copy-20-regular'
import IconDelete from '~icons/fluent/delete-20-regular'
import IconKeep from '~icons/fluent/bookmark-20-regular'
import IconPlay from '~icons/fluent/play-16-regular'
import { versionIcons } from '../editor/versions'

// The programs of the exercise, in Exercise › Edit: its start, the project's programs, which
// students get, and its solution, which only its author has. Each opens in the programming tool
// over this page, runs on the station in the simulation, and is checked on a station of its own
// against the exercise as it is saved. The tool also compares them side by side.
type Version = 'start' | 'solution'

const problem = ref('')
onMounted(() => {
  void run(refreshSolution)
  void watchSolution()
})
onBeforeUnmount(unwatchSolution)
// A saved change of the exercise leaves its programs to be checked again, and the programming
// tool, once closed, may have changed their files.
watch(saveState, (s) => s === 'saved' && void run(refreshSolution))
watch(programming, (p) => p === null && void run(refreshSolution))

async function run(job: () => Promise<unknown>) {
  problem.value = ''
  try {
    await job()
  } catch (e) {
    problem.value = (e as Error).message ?? String(e)
  }
}

// The station's PLCs, by the id the services take ("" for the first) and the folder their
// programs are kept in.
const plcs = computed(() => {
  const s = simulation.scene.value
  const list = s?.plcs?.length ? s.plcs : s?.plc ? [s.plc] : []
  return list.map((p, i) => ({
    id: i > 0 ? (p.module ?? '') : '',
    name: s?.instances?.find((m) => m.id === p.module)?.name ?? 'PLC',
    files: solution.value?.plcs?.find((v) => v.plc === p.module),
  }))
})
const names = (files?: string[] | null) => (files?.length ? files.join(', ') : 'No program yet')

const running = computed(() => !!solutionCheck.value?.running)
const checking = (v: Version) => running.value && (solutionCheck.value?.version || 'solution') === v
const done = computed(() => solutionCheck.value?.lines?.length ?? 0)
const all = computed(() => solutionCheck.value?.planned?.length ?? 0)

// How the last check of a version went, as it is now, the same for the start and the solution.
function status(v: Version) {
  const s = v === 'start' ? solution.value?.start : solution.value
  if (checking(v)) return { text: 'Checking…', class: 'text-fg' }
  if (s?.checked) return s.passed ? { text: 'Passes the exercise', class: 'text-ok' } : { text: 'Does not pass the exercise', class: 'text-danger' }
  return s?.stale ? { text: 'Changed since its last check', class: 'text-accent-ink' } : { text: 'Not checked yet', class: 'text-muted' }
}
function when(v: Version) {
  const at = v === 'start' ? solution.value?.start?.at : solution.value?.at
  return at && !checking(v) ? new Date(at).toLocaleString() : ''
}

async function check(v: Version) {
  if (!(await save())) throw new Error(`Complete the exercise first: the ${v} is checked against it as it is saved`)
  const path = project.value!.path
  await (v === 'start' ? checkStart(path) : checkSolution(path))
}

// Run in simulation loads the version into each PLC's soft PLC, connects the station to it and
// runs it, then shows the simulation.
async function runInSimulation(v: Version) {
  for (const p of plcs.value) {
    const r = await ProgramService.Run(p.id, v)
    if (!r.ok) throw new Error(`The ${v} of ${p.name} does not build: open it to see why`)
  }
  await refreshPlcs()
  await router.push({ name: 'simulate' })
}

const open = (plc: string, v: Version, mode: 'edit' | 'diff' = 'edit') => openProgram(plc, v, mode, 'exercise')

const startMenu = computed<MenuEntry[]>(() => [
  { label: 'Copy the solution into the start…', icon: IconCopy, disabled: !solution.value?.has || solution.value?.same, run: () => void run(toStart) },
])
const solutionMenu = computed<MenuEntry[]>(() => [
  { label: 'Copy the start into the solution…', icon: IconCopy, disabled: !solution.value?.programs || solution.value?.same, run: () => void run(toSolution) },
  ...(unlocks.value?.items?.length
    ? [{ label: "Keep the open parts as the solution's", icon: IconKeep, disabled: !solution.value?.has, run: () => void run(keepSolutionOpen) }]
    : []),
  {},
  { label: 'Remove the solution…', icon: IconDelete, danger: true, disabled: !solution.value?.has, run: () => void run(remove) },
])
async function toSolution() {
  const text = solution.value?.has ? 'The start, as it is saved, takes the place of the solution, which is lost.' : 'The solution begins as a copy of the start.'
  if (await ask({ title: 'Copy the start into the solution?', text, action: 'Copy', danger: !!solution.value?.has })) await keepSolution()
}
async function toStart() {
  if (await ask({ title: 'Copy the solution into the start?', text: 'Students would get the solution, and what is in the start now is lost.', action: 'Copy', danger: true }))
    await applySolution()
}
async function remove() {
  if (await ask({ title: 'Remove the solution?', text: 'It is deleted from the project. The start stays as it is.', action: 'Remove', danger: true })) await dropSolution()
}
</script>

<template>
  <div>
    <ExerciseHelp>
      <p>
        Each PLC of the exercise has two programs. The <strong>start</strong> is what students get: an empty program, a part of it, or one with a fault to find. The
        <strong>solution</strong> is yours: it shows that the exercise can be done as it is written, and it is never handed out.
      </p>
      <template #more>
        <ul>
          <li><strong>Open</strong> edits a program over this page. Its switches change between the start and the solution, and Differences shows both side by side.</li>
          <li><strong>Run in simulation</strong> loads it into the soft PLC and runs the station with it, to watch it or to look for the fault students will look for.</li>
          <li><strong>Check</strong> runs it against the exercise on a station of its own, faster than the station moves. The solution must pass; the start usually does not.</li>
          <li>The solution begins as a copy of the start when it is first opened. <strong>Hand out…</strong> checks it, and gives students only the start.</li>
        </ul>
      </template>
    </ExerciseHelp>

    <div v-if="solution" class="grid grid-cols-2 gap-3">
      <section
        v-for="v in ['start', 'solution'] as Version[]"
        :key="v"
        class="flex min-w-0 flex-col rounded-card border border-solid bg-s1"
        :class="v === 'solution' ? 'border-accent' : 'border-line'"
        :aria-label="v === 'start' ? 'The start' : 'The solution'"
      >
        <header class="flex items-start gap-2 border-0 border-b border-solid border-line px-3 py-2">
          <component :is="versionIcons[v]" class="mt-0.5 size-4 shrink-0" :class="v === 'solution' ? 'text-accent-ink' : 'text-muted'" />
          <span class="min-w-0 flex-1">
            <span class="block font-semibold" :class="v === 'solution' ? 'text-accent-ink' : ''">{{ v === 'start' ? 'Start' : 'Solution' }}</span>
            <span class="block text-xs text-muted">{{ v === 'start' ? 'What students get' : 'Only you: never handed out' }}</span>
          </span>
          <UiMenu :items="v === 'start' ? startMenu : solutionMenu" :label="v === 'start' ? 'More for the start' : 'More for the solution'" />
        </header>

        <ul class="m-0 flex list-none flex-col gap-1.5 px-3 py-2">
          <li v-for="p in plcs" :key="p.id" class="flex items-center gap-2">
            <span class="min-w-0 flex-1">
              <span class="block truncate font-medium">{{ p.name }}</span>
              <span class="block truncate text-xs text-muted">
                {{ v === 'solution' && !solution.has ? 'No solution yet: it begins as a copy of the start' : names(v === 'start' ? p.files?.start : p.files?.solution) }}
              </span>
            </span>
            <button class="t-btn h-7 shrink-0 px-2" :title="`Edit the ${v} of ${p.name}`" @click="open(p.id, v)"><IconCode class="size-4" />Open</button>
          </li>
        </ul>

        <div class="mt-auto flex flex-col gap-2 border-0 border-t border-solid border-line px-3 py-2">
          <div class="flex items-center gap-2">
            <span class="min-w-0 flex-1">
              <span class="block font-medium" :class="status(v).class" role="status">{{ status(v).text }}</span>
              <span v-if="when(v)" class="block text-xs text-muted">{{ when(v) }}</span>
            </span>
            <button v-if="checking(v)" class="t-btn h-7 px-2" @click="run(stopSolution)">Stop</button>
            <button v-else class="t-btn h-7 px-2" :disabled="running || (v === 'solution' && !solution.has)" @click="run(() => check(v))">Check</button>
          </div>
          <div v-if="checking(v) && all" class="flex items-center gap-2">
            <UiProgress class="flex-1" :value="done" :max="all" label="Lines checked" :text="`${done} of ${all} lines`" />
            <span class="text-xs text-muted tabular-nums">{{ done }} of {{ all }}</span>
          </div>
          <button
            class="t-btn h-7 justify-center px-2"
            :disabled="!plcs.length || (v === 'solution' && !solution.has) || (v === 'start' && !solution.programs)"
            :title="`Load the ${v} into the soft PLC and run the station with it`"
            @click="run(() => runInSimulation(v))"
          >
            <IconPlay class="size-4" />Run in simulation
          </button>
        </div>
      </section>
    </div>

    <div v-if="solution" class="mt-3 flex flex-col gap-1.5">
      <div v-for="p in plcs" :key="p.id" class="flex items-center gap-2">
        <span class="min-w-0 flex-1 text-xs" :class="solution.has && p.files?.differ?.length ? 'text-fg' : 'text-muted'">
          <template v-if="!solution.has">The solution will begin as the start.</template>
          <template v-else-if="!p.files?.differ?.length">{{ plcs.length > 1 ? `${p.name}: the` : 'The' }} start and the solution are the same.</template>
          <template v-else
            >{{ plcs.length > 1 ? `${p.name}: ` : '' }}{{ p.files.differ.map((n) => (n === 'IO.st' ? 'I/O list' : n.replace(/\.st$/, ''))).join(', ') }}
            {{ p.files.differ.length > 1 ? 'differ' : 'differs' }}.</template
          >
        </span>
        <button class="t-btn h-7 shrink-0 px-2" :disabled="!solution.has" :title="`The start and the solution of ${p.name} side by side`" @click="open(p.id, 'solution', 'diff')">
          <IconCompare class="size-4" />Compare in the editor
        </button>
      </div>
      <p v-if="solution.same" class="m-0 text-xs text-accent-ink">The start is the solution: students would get it. Change the start before you hand the exercise out.</p>
    </div>

    <p v-if="problem || solutionCheck?.error" class="m-0 mt-3 text-danger select-text" role="alert">{{ problem || solutionCheck?.error }}</p>
    <SolutionLines class="mt-4" />
  </div>
</template>
