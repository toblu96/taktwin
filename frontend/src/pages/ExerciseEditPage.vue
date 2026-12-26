<script setup lang="ts">
import { computed, defineAsyncComponent, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import type { Problem } from '../../bindings/github.com/toblu96/taktwin/internal/exercise'
import { onBeforeRouteLeave } from 'vue-router'
import { ask } from '../state/ask'
import {
  conditions,
  description,
  draft,
  editable,
  instructions,
  load,
  loadProblem,
  makeOwn,
  mentor,
  mayLeave,
  name,
  notSetUp,
  checkStatus,
  problems,
  result,
  rules,
  saveProblem,
  saveState,
  section,
  startCheck,
  stay,
  steps,
  stopCheck,
  unwatchCheck,
  watchCheck,
  type Section,
  type StepRow,
} from '../state/exercise-edit'
import { exerciseHelpOpen, exerciseHelpWidth, treeWidth } from '../state/layout'
import { leaving, programming, programmingMode, programmingOn, programmingVersion, project } from '../state/sim'
import UiPanel from '../ui/UiPanel.vue'
import UiSwitch from '../ui/UiSwitch.vue'
import MentorFoot from '../components/mentor/MentorFoot.vue'
import UiPanelHeader from '../ui/UiPanelHeader.vue'
import UiButton from '../ui/UiButton.vue'
import UiIconButton from '../ui/UiIconButton.vue'
import UiMessage from '../ui/UiMessage.vue'
import UiEmpty from '../ui/UiEmpty.vue'
import MarkdownText from '../components/shell/MarkdownText.vue'
import PagePanel from '../components/shell/PagePanel.vue'
import CheckIcon from '../components/exercise/CheckIcon.vue'
import ExerciseConditions from '../components/exercise/ExerciseConditions.vue'
import ExerciseHelp from '../components/exercise/ExerciseHelp.vue'
import ExerciseRules from '../components/exercise/ExerciseRules.vue'
import ExercisePrograms from '../components/exercise/ExercisePrograms.vue'
import ExerciseSteps from '../components/exercise/ExerciseSteps.vue'
import ExerciseUnlocks from '../components/exercise/ExerciseUnlocks.vue'
import { unlocks } from '../state/unlocks'
import IconUnlocks from '~icons/fluent/lock-open-16-regular'
import IconTask from '~icons/fluent/clipboard-task-16-regular'
import IconText from '~icons/fluent/text-description-16-regular'
import IconRules from '~icons/fluent/arrow-split-16-regular'
import IconConditions from '~icons/fluent/braces-16-regular'
import IconSteps from '~icons/fluent/text-number-list-ltr-16-regular'
import IconPrograms from '~icons/fluent/code-16-regular'
import IconWarning from '~icons/fluent/warning-16-regular'
import IconHelp from '~icons/fluent/question-circle-16-regular'
import IconClose from '~icons/fluent/dismiss-16-regular'

// The exercise view edited: writing the project's exercise. Its parts on the left, Task,
// Instructions, Rules, Conditions, Steps, what it opens to students and its Programs, with the
// check below them; the part chosen in the middle, and a program opened from Programs in a
// sheet over the page; how that part works in a column at the right, which can be closed; and
// what is not complete or does not fit the station in the panel below. Every change is kept in
// the project shortly after it is made, and the check runs the exercise as kept,
// against the PLC of the station, connected first if it is not, marking the steps it went through.

// The programming tool, with its code editor, loads when a program is first opened.
const ProgramSheet = defineAsyncComponent(() => import('../components/editor/ProgramSheet.vue'))

onMounted(() => {
  void load()
  void watchCheck()
  Object.assign(leaving, { ask: mayLeave, stay })
})
onBeforeUnmount(() => {
  unwatchCheck()
  Object.assign(leaving, { ask: null, stay: null })
})
// Once the project has closed, which asked before, there is nothing left to keep.
onBeforeRouteLeave(() => !project.value || mayLeave())

const countSteps = (rows: StepRow[]): number => rows.reduce((n, r) => n + 1 + countSteps(r.rows), 0)
const sections = computed<{ value: Section; label: string; icon: unknown; count?: number }[]>(() => [
  { value: 'task', label: 'Task', icon: IconTask },
  { value: 'instructions', label: 'Instructions', icon: IconText },
  { value: 'rules', label: 'Rules', icon: IconRules, count: rules.value.length },
  { value: 'conditions', label: 'Conditions', icon: IconConditions, count: conditions.value.length },
  { value: 'steps', label: 'Steps', icon: IconSteps, count: countSteps(steps.value) },
  { value: 'unlocks', label: 'Open to students', icon: IconUnlocks, count: unlocks.value?.items?.length ?? 0 },
  { value: 'programs', label: 'Programs', icon: IconPrograms },
])
const sectionLabel = computed(() => sections.value.find((s) => s.value === section.value)?.label ?? '')
const troubled = (s: Section) => problems.value.some((p) => p.section === s)

// Why the exercise is not in the project's file. The bar at the window's foot says whether it is.
const unsaved = computed<{ text: string; color: 'amber' | 'red' } | null>(() => {
  if (saveState.value === 'incomplete') return { text: 'Not saved until it is complete', color: 'amber' }
  if (saveState.value === 'refused') return { text: `Not saved: ${saveProblem.value}`, color: 'red' }
  return null
})

const checkProblem = ref('')
const status = checkStatus
async function runCheck() {
  checkProblem.value = ''
  try {
    section.value = 'steps'
    await startCheck()
  } catch (e) {
    checkProblem.value = (e as Error).message ?? String(e)
  }
}
// A line the check gave without a step, such as an exercise that does not fit the station.
const loose = computed(() => (result.value?.lines ?? []).filter((l) => !l.step))

async function own() {
  const from = draft.value?.collection ?? 'a collection'
  const yes = await ask({
    title: 'Make this exercise your own?',
    text: `It comes from ${from}. To change it, it becomes this project's own, with an id of its own. The collection's exercise stays as it is, and a check no longer uses it in its place.`,
    action: 'Make it my own',
  })
  if (yes) await makeOwn().catch((e: Error) => (checkProblem.value = e.message ?? String(e)))
}

// Where a problem is, in words, and showing it: its part, and the row it is about.
function where(p: Problem) {
  if (p.section === 'steps') return `Step ${p.path}`
  if (p.section === 'rules') return `Rule ${p.path}`
  if (p.section === 'conditions') return `Condition ${p.path}`
  if (p.section === 'unlocks') return 'Open to students'
  return 'Task'
}
async function reveal(p: Problem) {
  section.value = p.section as Section
  await nextTick()
  const row = document.getElementById(`exercise-${p.section}-${p.path}`)
  row?.scrollIntoView({ block: 'center' })
  row?.querySelector<HTMLElement>('button, input, [contenteditable]')?.focus()
}
</script>

<template>
  <div class="flex h-full min-h-0 gap-1.5">
    <UiPanel v-model:size="treeWidth" joined="left" edge="left" :min="200" :max="480" size-label="Width of the exercise's side bar">
      <UiPanelHeader thing :title="name || 'Exercise'" :tip="name"><template #note>On {{ project?.stationName }}</template></UiPanelHeader>
      <nav class="flex flex-col gap-px px-1.5" aria-label="Parts of the exercise">
        <button
          v-for="s in sections"
          :key="s.value"
          class="t-item w-full border-0 text-left text-body focus-visible:-outline-offset-2"
          :class="section === s.value ? 't-selected' : 'bg-transparent hover:bg-hover'"
          :aria-current="section === s.value ? 'page' : undefined"
          @click="section = s.value"
        >
          <component :is="s.icon" class="size-4 shrink-0 text-muted" />
          <span class="flex-1">{{ s.label }}</span>
          <IconWarning v-if="troubled(s.value)" class="size-4 shrink-0 text-danger" aria-label="Has problems" />
          <span v-if="s.count !== undefined" class="text-xs" :class="section === s.value ? 'text-fg' : 'text-muted'">{{ s.count }}</span>
        </button>
      </nav>

      <section class="mt-3 border-0 border-t border-solid border-line p-3" aria-label="Check">
        <div class="flex items-center gap-2">
          <span class="font-semibold" :class="status.class" role="status">{{ status.text }}</span>
          <span class="flex-1" />
          <UiButton v-if="result?.running" @click="stopCheck()">Stop</UiButton>
          <UiButton
            v-else
            color="amber"
            :tip="notSetUp ? 'Set up the PLC first' : 'Connect the PLC if it is not, reset the station and check it line by line, with the exercise as it is saved'"
            :disabled="!draft || notSetUp"
            @click="runCheck"
          >
            {{ result ? 'Check again' : 'Check' }}
          </UiButton>
        </div>
        <p class="m-0 mt-2 text-xs text-muted">
          <template v-if="notSetUp">The check runs the station with its PLC: choose how it connects with <b>Set up…</b> on its card in the simulation first.</template>
          <template v-else>The check resets the station, runs it with its PLC, and marks each step it goes through.</template>
        </p>
        <UiMessage v-if="result?.error || checkProblem" class="mt-2" shape="line">{{ result?.error || checkProblem }}</UiMessage>
        <ul v-if="loose.length" class="m-0 mt-2 list-none p-0 text-xs">
          <li v-for="(l, i) in loose" :key="i" class="flex items-start gap-1.5"><CheckIcon :state="l.ok ? 'passed' : 'failed'" small class="mt-px" />{{ l.line }}</li>
        </ul>
      </section>

      <span class="flex-1" />
      <div role="status">
        <UiMessage v-if="unsaved" class="border-0 border-t border-solid border-line px-3 py-2" shape="line" :color="unsaved.color">{{ unsaved.text }}</UiMessage>
      </div>
    </UiPanel>

    <div class="flex min-w-0 flex-1 flex-col gap-1.5">
      <UiPanel as="main"
        ><div class="min-h-0 flex-1 overflow-auto">
          <div class="mx-auto max-w-5xl px-8 py-6">
            <UiMessage v-if="loadProblem">{{ loadProblem }}</UiMessage>
            <template v-else-if="draft">
              <div class="mb-2 flex items-center gap-2">
                <h2 class="m-0 flex-1 text-page font-semibold">{{ sectionLabel }}</h2>
                <UiButton
                  :aria-pressed="exerciseHelpOpen"
                  :tip="exerciseHelpOpen ? 'Close the help at the right' : 'How this part works, with an example, at the right'"
                  @click="exerciseHelpOpen = !exerciseHelpOpen"
                >
                  <IconHelp />How it works
                </UiButton>
              </div>
              <div v-if="!draft.own && section !== 'programs'" class="mb-4 flex items-start gap-3 rounded-control border border-solid border-line bg-s1 px-3 py-2.5">
                <IconWarning class="mt-0.5 size-4 shrink-0 text-accent-ink" />
                <p class="m-0 flex-1">
                  This exercise comes from {{ draft.collection }}. To change it, make it this project's own: it gets an id of its own, and the collection's stays as it is.
                </p>
                <UiButton class="shrink-0" @click="own">Make it my own…</UiButton>
              </div>

              <ExercisePrograms v-if="section === 'programs'" />
              <fieldset v-else :disabled="!editable" class="m-0 min-w-0 border-0 p-0">
                <legend class="sr-only">{{ sections.find((s) => s.value === section)?.label }}</legend>

                <div v-if="section === 'task'" class="flex flex-col gap-3">
                  <ExerciseHelp>
                    <p>
                      An exercise is the marking sheet for a student's program. It does not say how to program the station; it says what the station must do. Check goes through it
                      as a teacher at the station would: it puts workpieces in and presses buttons, and ticks off each line, stopping at the first that fails.
                    </p>
                    <template #more>
                      <h4>Its parts</h4>
                      <ul>
                        <li><strong>Task</strong>: its name, and what it asks for in a sentence or two, as students see it in the list of exercises.</li>
                        <li><strong>Instructions</strong>: the task in full, as students read it while they work.</li>
                        <li><strong>Steps</strong>: the marking sheet itself, in order. This is where the exercise is written.</li>
                        <li><strong>Conditions</strong>: short names for long expressions, so the lines stay readable. Optional.</li>
                        <li><strong>Rules</strong>: where workpieces should end up, for those that stay on the station. Optional.</li>
                      </ul>
                      <h4>Example, on a sorting station</h4>
                      <p>
                        “Sort parcels: on Start, both belts run, and each parcel goes where the code on its label says: A onto the branch belt, B and C down their chutes, and one
                        without a code to the reject chute.” Its steps press Start, put in one parcel of each code, and check after each that the right chute took it, with a line
                        such as “Parcel B goes down the chute at the front”: <code>chuteB.taken.count == 1</code> within 30 s.
                      </p>
                      <h4>How to write one</h4>
                      <p>
                        Run the station with a program that does the task, watch what it does, and write down what a teacher would tick off, line by line, under Steps. Then press
                        Check, at the left: each step shows whether it passed, and a failed line why. Students check the same way, with their own program.
                      </p>
                    </template>
                  </ExerciseHelp>
                  <label class="flex flex-col gap-1">
                    <span class="t-label">Name</span>
                    <input v-model="name" class="t-input" />
                  </label>
                  <label class="flex flex-col gap-1">
                    <span class="t-label">What it asks for, in a sentence or two</span>
                    <textarea v-model="description" rows="4" class="t-input h-auto py-1.5 leading-normal" />
                  </label>
                  <div>
                    <UiSwitch v-model="mentor" label="Students can ask the mentor" :disabled="!draft.own" />
                    <p class="m-0 mt-1 text-xs text-muted">It says why the station does not do what it should. Switch it off for a test.</p>
                  </div>
                  <p class="m-0 text-xs text-muted">
                    On the station {{ project?.stationName }}. To change the station for this exercise, switch to Simulation or Wiring while editing.
                  </p>
                  <div v-if="draft.changes?.length" class="text-xs text-muted">
                    <span class="font-medium">Set up for this exercise, by its file</span>
                    <ul class="m-0 mt-1 pl-4">
                      <li v-for="c in draft.changes" :key="c">{{ c }}</li>
                    </ul>
                  </div>
                </div>

                <div v-else-if="section === 'instructions'">
                  <ExerciseHelp>
                    <p>
                      What students read while they work: the task in full, with what to program and any hints, beside the station. Without instructions, they see the description
                      of the task.
                    </p>
                    <template #more>
                      <p>
                        Write them in Markdown: <code># Heading</code>, <code>**bold**</code>, <code>*italic*</code>, <code>`code`</code>, and lists that start with
                        <code>-</code> or <code>1.</code>. The preview shows them as students see them.
                      </p>
                      <h4>Example</h4>
                      <pre class="m-0 mt-1 font-mono text-xs leading-normal whitespace-pre-wrap text-fg">
# Sort parcels

On **Start** (S10), both belts run. Each parcel goes where the code on its label says:

- A onto the branch belt
- B down the chute at the front
- C down the chute at the rear
- a parcel without a code to the reject chute

The diverters have no sensors for the parcels: use the encoder to know where each one is.</pre>
                    </template>
                  </ExerciseHelp>
                  <div class="grid gap-4 lg:grid-cols-2">
                    <label class="flex min-w-0 flex-col gap-1">
                      <span class="t-label">The task in full, in Markdown</span>
                      <textarea
                        v-model="instructions"
                        rows="24"
                        spellcheck="true"
                        class="t-input h-auto min-h-80 py-1.5 font-mono text-xs leading-normal"
                        placeholder="# The task&#10;&#10;What to program, step by step. **Bold**, *italic*, `code` and lists work."
                      />
                    </label>
                    <div class="min-w-0">
                      <span class="t-label">As students see it</span>
                      <MarkdownText v-if="instructions.trim()" class="mt-1" :source="instructions" />
                      <UiEmpty v-else class="mt-1">No instructions: students see the description.</UiEmpty>
                    </div>
                  </div>
                </div>

                <ExerciseRules v-else-if="section === 'rules'" />
                <ExerciseConditions v-else-if="section === 'conditions'" />
                <ExerciseUnlocks v-else-if="section === 'unlocks'" />
                <ExerciseSteps v-else v-model="steps" />
              </fieldset>
            </template>
          </div></div
      ></UiPanel>

      <PagePanel :tabs="[{ value: 'problems', label: 'Problems', count: problems.length }]">
        <template #problems>
          <ul v-if="problems.length" class="m-0 flex list-none flex-col p-0">
            <li v-for="(p, i) in problems" :key="i">
              <button
                class="flex w-full cursor-default items-start gap-2 rounded-sm border-0 bg-transparent px-2 py-1 text-left text-fg hover:bg-hover focus-visible:-outline-offset-2"
                @click="reveal(p)"
              >
                <IconWarning class="mt-0.5 size-4 shrink-0 text-danger" />
                <span><span class="font-medium">{{ where(p) }}</span>: {{ p.text }}</span>
              </button>
            </li>
          </ul>
          <UiEmpty v-else>Nothing found: the exercise fits the station.</UiEmpty>
        </template>
      </PagePanel>
      <ProgramSheet
        v-if="programming !== null && programmingOn === 'exercise'"
        :plc="programming"
        :version="programmingVersion"
        :mode="programmingMode"
        @close="programming = null"
      />
    </div>

    <UiPanel
      v-if="exerciseHelpOpen"
      v-model:size="exerciseHelpWidth"
      as="aside"
      edge="right"
      :min="260"
      size-label="Width of the help"
      :aria-label="`How it works: ${sectionLabel}`"
    >
      <UiPanelHeader title="How it works">
        <template #actions
          ><UiIconButton size="sm" label="Close the help" @click="exerciseHelpOpen = false"><IconClose /></UiIconButton
        ></template>
      </UiPanelHeader>
      <div
        id="exercise-help"
        tabindex="0"
        class="min-h-0 flex-1 overflow-auto px-3 pt-1 pb-4 leading-normal select-text focus-visible:-outline-offset-2 [&_code]:rounded-sm [&_code]:bg-s3 [&_code]:px-1 [&_code]:font-mono [&_code]:text-xs [&_code]:[overflow-wrap:anywhere] [&_code]:text-fg [&_h4]:m-0 [&_h4]:mt-4 [&_h4]:mb-1 [&_h4]:text-body [&_h4]:font-semibold [&_h4]:text-fg [&_h4:first-child]:mt-0 [&_li]:my-1 [&_p]:m-0 [&_p+p]:mt-2 [&_table]:text-xs [&_table+p]:mt-2 [&_td]:py-1 [&_td]:align-top [&_ul]:m-0 [&_ul]:pl-5"
      />
      <MentorFoot place="page" />
    </UiPanel>
  </div>
</template>
