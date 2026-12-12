<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ask } from '../ask'
import { save, saveState } from '../exercise-edit'
import { project } from '../sim'
import { applySolution, checkSolution, dropSolution, keepSolution, refreshSolution, solution, solutionCheck, stopSolution, unwatchSolution, watchSolution } from '../solution'
import UiMenu, { type MenuEntry } from '../ui/UiMenu.vue'
import UiProgress from '../ui/UiProgress.vue'
import ExerciseHelp from './ExerciseHelp.vue'
import SolutionLines from './SolutionLines.vue'
import IconDelete from '~icons/fluent/delete-20-regular'
import IconKeep from '~icons/fluent/bookmark-20-regular'
import IconProgram from '~icons/fluent/code-20-regular'

// The reference solution of the exercise, in Exercise › Edit: keeping the project's programs as
// it, checking it, and putting it back into the programs. It is checked as it is kept, with the
// exercise as it is saved, on a station of its own.
const problem = ref('')
onMounted(() => {
  void run(refreshSolution)
  void watchSolution()
})
onBeforeUnmount(unwatchSolution)
// A saved change of the exercise leaves its solution to be checked again.
watch(saveState, (s) => s === 'saved' && void run(refreshSolution))

async function run(job: () => Promise<unknown>) {
  problem.value = ''
  try {
    await job()
  } catch (e) {
    problem.value = (e as Error).message ?? String(e)
  }
}

const running = computed(() => !!solutionCheck.value?.running)
const done = computed(() => solutionCheck.value?.lines?.length ?? 0)
const all = computed(() => solutionCheck.value?.planned?.length ?? 0)
const status = computed(() => {
  const s = solution.value
  if (running.value) return { text: 'Checking…', class: 'text-fg' }
  if (s?.checked) return s.passed ? { text: 'Passes the exercise', class: 'text-ok' } : { text: 'Does not pass the exercise', class: 'text-danger' }
  return s?.stale ? { text: 'Changed since its last check', class: 'text-accent-ink' } : { text: 'Not checked yet', class: 'text-muted' }
})
const when = computed(() => (solution.value?.at && !running.value ? new Date(solution.value.at).toLocaleString() : ''))

async function check() {
  if (!(await save())) throw new Error('Complete the exercise first: the solution is checked against it as it is saved')
  await checkSolution(project.value!.path)
}

const menu = computed<MenuEntry[]>(() => [
  { label: 'Keep the programs as the solution…', icon: IconKeep, disabled: solution.value?.same || !solution.value?.programs, run: () => void run(replace) },
  { label: 'Put the solution into the programs…', icon: IconProgram, disabled: solution.value?.same, run: () => void run(apply) },
  {},
  { label: 'Remove the solution…', icon: IconDelete, danger: true, run: () => void run(remove) },
])
async function replace() {
  if (
    await ask({ title: 'Keep the programs as the solution?', text: 'The programs, as they are saved, take the place of the solution kept so far.', action: 'Keep', danger: true })
  )
    await keepSolution()
}
async function apply() {
  if (await ask({ title: 'Put the solution into the programs?', text: 'What is in the programs now is lost.', action: 'Put in', danger: true })) await applySolution()
}
async function remove() {
  if (await ask({ title: 'Remove the solution?', text: "It is deleted from the project. The project's programs stay as they are.", action: 'Remove', danger: true }))
    await dropSolution()
}
</script>

<template>
  <div class="max-w-[80ch]">
    <ExerciseHelp v-if="solution" :empty="!solution.has" label="How it works">
      <p>A program of yours that does what the exercise asks. Its check shows that the exercise can be done as it is written. It stays with you: it is never handed out.</p>
      <template #more>
        <ul>
          <li>Write the program in <strong>Simulation</strong>, with <strong>Program</strong> on the PLC's card, save it, and keep it here as the solution.</li>
          <li>
            The solution is a copy, so the project's programs can then be cut down to a start for students, and handed out with the exercise. <strong>…</strong> puts the solution
            back into them.
          </li>
          <li>Its check runs on a station of its own, on the soft PLC and faster than the station moves. No PLC needs to be connected, and the running station stays as it is.</li>
          <li>A change of the exercise or its station leaves the solution to be checked again. <strong>Hand out…</strong> does so by itself, and says if it does not pass.</li>
        </ul>
      </template>
    </ExerciseHelp>

    <template v-if="solution && !solution.has">
      <button class="t-btn" :disabled="!solution.programs" @click="run(keepSolution)">Keep the programs as the solution</button>
      <p v-if="!solution.programs" class="m-0 mt-2 text-xs text-muted">The project has no program yet. Write it in Simulation first, with <b>Program</b> on the PLC's card.</p>
    </template>

    <template v-else-if="solution">
      <div class="flex items-center gap-2">
        <span class="font-semibold" :class="status.class" role="status">{{ status.text }}</span>
        <span v-if="when" class="text-xs text-muted">{{ when }}</span>
        <span class="flex-1" />
        <button v-if="running" class="t-btn" @click="run(stopSolution)">Stop</button>
        <button v-else class="t-btn" @click="run(check)">Check the solution</button>
        <UiMenu :items="menu" label="More for the solution" />
      </div>
      <div v-if="running && all" class="mt-2 flex items-center gap-2">
        <UiProgress class="flex-1" :value="done" :max="all" label="Lines checked" :text="`${done} of ${all} lines`" />
        <span class="text-xs text-muted tabular-nums">{{ done }} of {{ all }} lines</span>
      </div>
      <p class="m-0 mt-2 text-xs text-muted">
        {{ solution.same ? "The project's programs are the solution now: with the programs, Hand out… would give it away." : "The project's programs are not the solution." }}
      </p>
    </template>

    <p v-if="problem || solutionCheck?.error" class="m-0 mt-3 text-danger select-text" role="alert">{{ problem || solutionCheck?.error }}</p>
    <SolutionLines class="mt-4" />
  </div>
</template>
