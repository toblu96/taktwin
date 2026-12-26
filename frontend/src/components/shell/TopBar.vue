<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Service as service } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp'
import { useRoute } from 'vue-router'
import { closeProject, newExercise, project, saveProjectAs, saveState, simulation } from '../../state/sim'
import { expert } from '../../state/expert'
import { setEditing } from '../../state/project-view'
import { editing, viewProblem } from '../../router'
import IconEdit from '~icons/fluent/edit-16-filled'
import UiSegmented from '../../ui/UiSegmented.vue'
import IconChevron from '~icons/fluent/chevron-right-16-regular'
import IconPause from '~icons/fluent/pause-20-filled'
import IconPlay from '~icons/fluent/play-20-filled'
import IconRestart from '~icons/fluent/arrow-counterclockwise-20-regular'
import IconTest from '~icons/fluent/hand-point-16-filled'
import UiSwitch from '../../ui/UiSwitch.vue'
import UiTag from '../../ui/UiTag.vue'
import IconWarning from '~icons/fluent/warning-16-filled'
import IconUndo from '~icons/fluent/arrow-undo-20-regular'
import IconKeep from '~icons/fluent/bookmark-20-regular'
import IconShare from '~icons/fluent/share-20-regular'
import IconCopy from '~icons/fluent/copy-20-regular'
import IconFolder from '~icons/fluent/folder-20-regular'
import IconNewExercise from '~icons/fluent/clipboard-task-add-20-regular'
import UiDialog from '../../ui/UiDialog.vue'
import UiMenu, { type MenuEntry } from '../../ui/UiMenu.vue'
import UiButton from '../../ui/UiButton.vue'
import UiIconButton from '../../ui/UiIconButton.vue'
import UiMessage from '../../ui/UiMessage.vue'
import { handOut, keepAsOriginal, original, putBack, refreshOriginal } from '../../state/original'
import { makeStart, putBackOpen, refreshUnlocks, student, teacher, unlocks } from '../../state/unlocks'
import IconStart from '~icons/fluent/flag-20-regular'

// What the window's bar shows of an open project: where it is, how its station runs, and in expert mode the switch
// between running its views and editing them. The activity bar has the ways to go elsewhere;
// warnings that need an answer sit on the 3D view.
const { scene, snapshot } = simulation

// The I/O test, of every PLC at once: their programs let go of the outputs, which are switched
// by hand at their lamps. Only its switch is here, so turning it on moves nothing; switching every
// output off is on the amber frame round the 3D view.
const testing = computed({ get: () => !!snapshot.value?.ioTest, set: (on: boolean) => void service.SetIOTest(on) })

// The project's menu: what can be put back as its original has it, keeping it as the original
// in expert mode, and handing it out, saving a copy or showing its file. What differs from the
// original is looked at again whenever the file is saved.
watch(
  [project, () => saveState.value?.state, scene],
  () => {
    void refreshOriginal().catch(() => undefined)
    void refreshUnlocks()
  },
  { immediate: true },
)
const plcName = (key: string) => {
  const first = scene.value?.plcs?.[0]?.module ?? scene.value?.plc?.module ?? ''
  const module = key || first
  const name = scene.value?.instances?.find((m) => m.id === module)?.name ?? 'the PLC'
  return (scene.value?.plcs?.length ?? 1) > 1 ? name : 'the PLC'
}
const menuProblem = ref('')
const run = (what: () => Promise<unknown>) => () => {
  menuProblem.value = ''
  what().catch((e: Error) => (menuProblem.value = e.message ?? String(e)))
}
const projectMenu = computed<MenuEntry[]>(() => {
  const p = project.value
  const o = original.value
  if (!p) return []
  const back: MenuEntry[] = []
  for (const key of o?.connections ?? [])
    back.push({ label: `Put back how ${plcName(key)} is connected`, icon: IconUndo, run: run(() => putBack('connection', key, `how ${plcName(key)} is connected`)) })
  for (const key of o?.programs ?? [])
    back.push({ label: `Put back the programs of ${plcName(key)}`, icon: IconUndo, run: run(() => putBack('programs', key, `the programs of ${plcName(key)}`)) })
  if (o?.station && !p.exercise) back.push({ label: 'Put back the station', icon: IconUndo, run: run(() => putBack('station', '', 'the station, as built and wired')) })
  const openChanged = (unlocks.value?.items ?? []).some((i) => i.changed)
  if (p.exercise && openChanged) back.push({ label: 'Put back what the exercise opens', icon: IconUndo, run: run(putBackOpen) })
  if (o?.settings) back.push({ label: "Put back the station's settings", icon: IconUndo, run: run(() => putBack('settings', '', "the station's settings")) })
  if (o?.changed) back.push({ label: 'Put back everything…', icon: IconUndo, run: run(() => putBack('everything', '', 'everything')) })
  if (!back.length) back.push({ label: o?.at ? 'Nothing changed since the original' : 'No original to put back', icon: IconUndo, disabled: true })
  return [
    ...back,
    {},
    ...(expert.value ? [{ label: 'Keep this as the original', icon: IconKeep, disabled: !o?.changed, run: run(keepAsOriginal) }] : []),
    ...(teacher.value && unlocks.value?.items?.length
      ? [{ label: 'Hand out the open parts as they are now…', icon: IconStart, disabled: !openChanged, run: run(() => makeStart()) }]
      : []),
    ...(expert.value && !p.exercise ? [{ label: 'New exercise…', icon: IconNewExercise, run: () => askExerciseName() }] : []),
    { label: 'Hand out…', icon: IconShare, run: run(() => handOut(p)) },
    { label: 'Save a copy…', icon: IconCopy, run: run(() => service.SaveProjectCopy(p.path)) },
    { label: 'Show in folder', icon: IconFolder, run: run(() => service.RevealProject(p.path)) },
  ]
})

const route = useRoute()
const running = computed(() => route.name === 'simulate')

const edit = computed({ get: () => editing.value, set: (on: boolean) => void setEditing(on) })
const editTitle = computed(() => (edit.value ? 'Editing: switch off to run the station again' : 'Edit: change the station and its wiring'))

// A student edits only where the exercise opens something: the wiring for pins, cables and
// names, the simulation for settings.
const studentEdits = computed(() => student.value && !!(unlocks.value?.wiring || unlocks.value?.station))
const studentView = computed(() => {
  const view = route.meta.view
  if (view === 'wiring') return !!unlocks.value?.wiring
  if (view === 'simulation') return !!unlocks.value?.station
  return false
})

// A new exercise on the station of this project: a project file of its own, copied from this
// one, with an empty exercise of the name given, which opens to be written.
const naming = ref(false)
const exerciseName = ref('')
const namingProblem = ref('')
function askExerciseName() {
  exerciseName.value = ''
  namingProblem.value = ''
  naming.value = true
}
async function makeExercise() {
  namingProblem.value = ''
  try {
    await newExercise(exerciseName.value.trim())
    naming.value = false
  } catch (e) {
    namingProblem.value = (e as Error).message ?? String(e)
  }
}
const paused = computed(() => snapshot.value?.paused ?? false)
const time = computed(() => {
  const total = snapshot.value?.time ?? 0
  const minutes = Math.floor(total / 60)
  const seconds = (total % 60).toFixed(1).padStart(4, '0')
  return `${String(minutes).padStart(2, '0')}:${seconds}`
})

// The speed, kept here so that a click shows at once: the simulation's snapshot only reports it
// a frame later, and changes it here only when it really changes. It makes the station and the
// soft PLC run faster together, so that a program does the same at every speed. A PLC outside the
// app keeps its own time.
const speed = ref(String(snapshot.value?.speed ?? 1))
watch(
  () => snapshot.value?.speed,
  (v) => (speed.value = String(v ?? 1)),
)
watch(speed, (v) => {
  if (Number(v) !== snapshot.value?.speed) void service.SetSpeed(Number(v))
})
// A check with a PLC outside the app holds the speed at 1×, as its timers run on the wall clock.
const outside = computed(() => (snapshot.value?.plcs ?? []).some((p) => p?.ownTime && p.link?.state === 'connected'))
const speeds = computed(() =>
  [1, 2, 5].map((s) => ({
    value: String(s),
    label: `${s}×`,
    disabled: s !== 1 && !!snapshot.value?.speedHeld,
    title:
      s === 1
        ? 'The station moves in real time'
        : snapshot.value?.speedHeld
          ? 'With a PLC outside the app, a check runs in real time, as the timers of that PLC run'
          : outside.value
            ? `The station runs ${s} times as fast: the PLC outside the app does not, so it can miss short signals`
            : `The station and its PLC run ${s} times as fast`,
  })),
)

// How fast the station really runs while this computer cannot keep up, beside the time, where nothing moves for it.
const slow = computed(() => (snapshot.value?.reaches ? `${snapshot.value.reaches.toFixed(1)}×` : ''))
const slowTip = computed(
  () =>
    `This computer is too slow for ${speed.value}×: ` +
    (!outside.value
      ? 'the program does the same as on a fast one, only slower'
      : (snapshot.value?.reaches ?? 0) < 1
        ? 'the PLC outside the app runs on at full speed, so faults may not come from its program'
        : 'the station runs as fast as it can'),
)
</script>

<template>
  <div v-if="project" class="flex h-full min-w-0 flex-1 items-center gap-2">
    <UiButton variant="ghost" @click="closeProject">Projects</UiButton>
    <IconChevron class="size-3.5 shrink-0 text-faint" />
    <span class="min-w-0 truncate font-semibold" v-tip="project.path">{{ project.name }}</span>
    <template v-if="saveState?.state === 'readOnly'">
      <UiTag color="amber" v-tip="`${project.path} cannot be written`">Read only</UiTag>
      <UiButton class="shrink-0" size="sm" tip="Save the project as a copy that can be written, and go on in it" @click="saveProjectAs().catch(() => undefined)">
        Save a copy…
      </UiButton>
    </template>
    <UiTag v-if="project.exerciseName">{{ project.lessonSteps ? 'Lesson' : 'Exercise' }}</UiTag>
    <span v-if="(project.exerciseName || project.stationName) !== project.name" class="min-w-0 truncate text-muted">{{ project.exerciseName || project.stationName }}</span>
    <UiMenu :items="projectMenu" :label="`More for ${project.name}`" class="-mx-1" />
    <span v-if="viewProblem || menuProblem" class="flex min-w-0 items-center gap-1.5 truncate text-danger" v-tip="viewProblem || menuProblem">
      <IconWarning class="size-4 shrink-0" />{{ viewProblem || menuProblem }}
    </span>
    <!-- How the station runs, beside its name as the program editor has it, and on the right what switches the page to something else. -->
    <template v-if="running">
      <span class="mx-1 h-4.5 w-px shrink-0 bg-line" />
      <UiIconButton :label="paused ? 'Resume' : 'Pause'" @click="service.SetPaused(!paused)">
        <component :is="paused ? IconPlay : IconPause" />
      </UiIconButton>
      <UiIconButton label="Restart" tip="Restart the station and its PLC" @click="service.Reset()">
        <IconRestart />
      </UiIconButton>
      <UiSegmented v-model="speed" label="Simulation speed" :options="speeds" />
      <span class="ml-1 font-mono text-xs text-muted" v-tip="'Simulated time'">{{ time }}</span>
      <UiTag v-if="slow" color="amber" v-tip="slowTip">Slow: {{ slow }}</UiTag>
    </template>
    <span class="flex-1" />
    <UiSwitch
      v-if="running"
      v-model="testing"
      label="I/O test"
      :icon="IconTest"
      color="amber"
      class="shrink-0"
      :tip="testing ? 'I/O test: on. Switch off to give the outputs back to the programs' : 'I/O test: switch the outputs of every PLC by hand, without their programs'"
    />
    <template v-if="expert">
      <span v-if="running" class="mx-1 h-4.5 w-px shrink-0 bg-line" />
      <UiSwitch v-model="edit" label="Edit" :icon="IconEdit" class="shrink-0" :tip="editTitle" />
    </template>
    <template v-else-if="studentEdits">
      <span v-if="running" class="mx-1 h-4.5 w-px shrink-0 bg-line" />
      <UiSwitch
        v-model="edit"
        label="Edit"
        :icon="IconEdit"
        class="shrink-0"
        :disabled="!studentView && !edit"
        :tip="
          !studentView && !edit
            ? unlocks?.wiring
              ? 'The exercise lets you change parts of its wiring: edit them in Wiring'
              : 'The exercise lets you change settings of its station: edit them in Simulation'
            : editTitle
        "
      />
    </template>
    <UiDialog
      v-model:open="naming"
      title="New exercise"
      description="A project file of its own, copied from this one with its station, PLCs and programs, and an empty exercise to write. This project stays as it is."
    >
      <form id="new-exercise" class="flex flex-col gap-1" @submit.prevent="makeExercise">
        <label class="flex flex-col gap-1">
          <span class="t-label">Name of the exercise</span>
          <input v-model="exerciseName" class="t-input" placeholder="Such as Sort by colour" autofocus />
        </label>
        <UiMessage v-if="namingProblem" class="mt-1" shape="line">{{ namingProblem }}</UiMessage>
      </form>
      <template #footer>
        <UiButton @click="naming = false">Cancel</UiButton>
        <UiButton color="amber" type="submit" form="new-exercise" :disabled="!exerciseName.trim()">Make exercise</UiButton>
      </template>
    </UiDialog>
  </div>
</template>
