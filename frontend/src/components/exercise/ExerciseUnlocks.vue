<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import type { UnlockItem } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp'
import { built } from '../../state/builder'
import { editable, problemsAt } from '../../state/exercise-edit'
import UiListRow from '../../ui/UiListRow.vue'
import type { MenuEntry } from '../../ui/UiMenu.vue'
import UiButton from '../../ui/UiButton.vue'
import UiMessage from '../../ui/UiMessage.vue'
import UiEmpty from '../../ui/UiEmpty.vue'
import { makeStart, refreshUnlocks, setOpen, unlocks, type OpenKind } from '../../state/unlocks'
import { wiringSelection } from '../../state/wiring'
import ExerciseHelp from './ExerciseHelp.vue'
import IconShow from '~icons/fluent/eye-20-regular'
import IconStart from '~icons/fluent/flag-20-regular'
import IconWiring from '~icons/fluent/plug-connected-16-regular'
import IconStation from '~icons/fluent/cube-16-regular'

// What the exercise opens of its station to students, by kind: pins of terminals, cables,
// names of signals and settings of modules. Items are opened where they are, with the lock
// beside each in Wiring and Simulation while editing; here they are listed with how they start,
// as handed out, and how the solution has them, and each can be locked again or shown.
const router = useRouter()
onMounted(() => void refreshUnlocks())

const KINDS: { kind: OpenKind; title: string }[] = [
  { kind: 'pin', title: 'Pins' },
  { kind: 'cable', title: 'Cables' },
  { kind: 'name', title: 'Names of signals' },
  { kind: 'setting', title: 'Settings' },
]
const items = computed(() => unlocks.value?.items ?? [])
const groups = computed(() => KINDS.map((k) => ({ ...k, items: items.value.filter((i) => i.kind === k.kind) })).filter((g) => g.items.length))
const changed = computed(() => items.value.some((i) => i.changed))

const problem = ref('')
const run = (what: () => Promise<unknown>) => () => {
  problem.value = ''
  what().catch((e: Error) => (problem.value = e.message ?? String(e)))
}
const lock = (i: UnlockItem) => run(() => setOpen(i.kind as OpenKind, i.ref, false))

// Showing an item where it is opened: a box of the wiring, or a module in the station.
function show(i: UnlockItem) {
  if (i.kind === 'setting') {
    built.selection.value = i.where
    return router.push({ name: 'build' })
  }
  wiringSelection.value = i.where
  return router.push({ name: 'rewire' })
}
const more = (i: UnlockItem): MenuEntry[] => [
  { label: i.kind === 'setting' ? 'Show it in the station' : 'Show it in the wiring', icon: IconShow, run: () => void show(i) },
  { label: 'Hand it out as it is now…', icon: IconStart, disabled: !i.changed, run: run(() => makeStart(i.kind as OpenKind, i.ref, i.label)) },
]
// The problems of an item: one the station gives it, such as a module it is on that is gone,
// and those of the exercise about it.
const problemsOf = (i: UnlockItem) =>
  [...(i.problem ? [i.problem] : []), ...problemsAt('unlocks', `${i.kind}:${i.ref}`).map((p) => p.text)].filter((p, n, all) => all.indexOf(p) === n)
</script>

<template>
  <div>
    <ExerciseHelp>
      <p>
        What students may change of the station, such as which input a sensor is wired to, or a sensor's position. Everything else stays as the exercise has it, and their check
        runs on what they made of it.
      </p>
      <template #more>
        <p>
          Open items where they are: switch on Edit, go to <strong>Wiring</strong> and click the lock beside a pin, a signal's name or a connector, or to
          <strong>Simulation</strong> and click the lock beside a module's setting. They are listed here.
        </p>
        <h4>Start and solution</h4>
        <p>
          An item starts as it was when you opened it: that is how students get it. What you change of it afterwards is your solution's:
          <strong>Keep the open parts as the solution's</strong>, in the <strong>⋯</strong> of the solution in <strong>Programs</strong>, keeps it. Students can put the open items
          back to their start.
        </p>
        <h4>Example, on a pallet station</h4>
        <p>
          “The end sensor B3 is wired to the wrong input: wire it to I5 and name it B3_END.” Open the pins I2 and I5 of the conveyor's I/O block and the name of B3, then wire it as
          the solution should be and keep the open parts as the solution's. A line such as “The conveyor stops at the end”: <code>!out.M1</code> within 20 s, checks their wiring.
        </p>
      </template>
    </ExerciseHelp>

    <UiMessage v-if="problem" class="mb-2">{{ problem }}</UiMessage>

    <div v-for="g in groups" :key="g.kind" class="mb-4">
      <h3 class="t-section-title">{{ g.title }}</h3>
      <ul class="m-0 flex list-none flex-col gap-1.5 p-0" :aria-label="g.title">
        <UiListRow
          v-for="(i, n) in g.items"
          :id="`exercise-unlocks-${i.kind}:${i.ref}`"
          :key="i.ref"
          :index="n"
          :count="g.items.length"
          :name="i.label"
          :editable="editable"
          :number="false"
          remove-label="Lock it again"
          :more="more(i)"
          :problems="problemsOf(i)"
          @remove="lock(i)()"
        >
          <span class="min-w-0 flex-1 leading-tight">
            <span class="block truncate">{{ i.label }}</span>
            <span class="block truncate text-xs text-muted">
              Starts as {{ i.start || '—' }}<template v-if="i.changed"> · now {{ i.now || '—' }}</template><template v-if="i.solution"> · solution {{ i.solution }}</template>
            </span>
          </span>
        </UiListRow>
      </ul>
    </div>

    <UiEmpty v-if="!items.length" class="py-2">Nothing is open yet: students change nothing of the station.</UiEmpty>
    <div v-if="editable" class="mt-1.5 flex flex-wrap gap-2">
      <UiButton @click="router.push({ name: 'rewire' })"><IconWiring />Open items in the wiring</UiButton>
      <UiButton @click="router.push({ name: 'build' })"><IconStation />Open settings in the station</UiButton>
      <UiButton v-if="items.length" :disabled="!changed" tip="What is open, as it is now, is what students start from" @click="run(() => makeStart())()">
        <IconStart />Hand out the open parts as they are now…
      </UiButton>
    </div>
  </div>
</template>
