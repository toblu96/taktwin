<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import type { UnlockItem } from '../../bindings/github.com/toblu96/taktwin/internal/simapp'
import { built } from '../builder'
import { editable, problemsAt } from '../exercise-edit'
import UiMenu, { type MenuEntry } from '../ui/UiMenu.vue'
import { makeStart, refreshUnlocks, setOpen, unlocks, type OpenKind } from '../unlocks'
import { wiringSelection } from '../wiring'
import ExerciseHelp from './ExerciseHelp.vue'
import IconDelete from '~icons/fluent/delete-16-regular'
import IconShow from '~icons/fluent/eye-20-regular'
import IconStart from '~icons/fluent/flag-20-regular'
import IconLock from '~icons/fluent/lock-closed-20-regular'
import IconWiring from '~icons/fluent/plug-connected-16-regular'
import IconStation from '~icons/fluent/cube-16-regular'
import IconWarning from '~icons/fluent/warning-16-regular'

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
const menu = (i: UnlockItem): MenuEntry[] => [
  { label: i.kind === 'setting' ? 'Show it in the station' : 'Show it in the wiring', icon: IconShow, run: () => void show(i) },
  { label: 'Hand it out as it is now…', icon: IconStart, disabled: !i.changed, run: run(() => makeStart(i.kind as OpenKind, i.ref, i.label)) },
  {},
  { label: 'Lock it again', icon: IconLock, danger: true, run: lock(i) },
]
</script>

<template>
  <div>
    <ExerciseHelp :empty="!items.length">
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
          An item starts as it was when you opened it: that is how students get it. What you change of it afterwards is your solution's, and goes with the solution when you keep
          it. Students can put the open items back to their start.
        </p>
        <h4>Example, on a pallet station</h4>
        <p>
          “The end sensor B3 is wired to the wrong input: wire it to I5 and name it B3_END.” Open the pins I2 and I5 of the conveyor's I/O block and the name of B3, then wire it as
          the solution should be and keep the solution. A line such as “The conveyor stops at the end”: <code>!out.M1</code> within 20 s, checks their wiring.
        </p>
      </template>
    </ExerciseHelp>

    <p v-if="problem" class="m-0 mb-2 text-danger" role="alert">{{ problem }}</p>

    <div v-for="g in groups" :key="g.kind" class="mb-4">
      <h3 class="t-section-title">{{ g.title }}</h3>
      <ul class="m-0 flex list-none flex-col gap-1.5 p-0" :aria-label="g.title">
        <li v-for="i in g.items" :id="`exercise-unlocks-${i.kind}:${i.ref}`" :key="i.ref" class="rounded-card border border-solid border-line bg-s1 px-2 py-1.5">
          <div class="flex items-center gap-2">
            <span class="min-w-0 flex-1 leading-tight">
              <span class="block truncate">{{ i.label }}</span>
              <span class="block truncate text-xs text-muted">
                Starts as {{ i.start || '—' }}<template v-if="i.changed"> · now {{ i.now || '—' }}</template><template v-if="i.solution"> · solution {{ i.solution }}</template>
              </span>
            </span>
            <button v-if="editable" class="t-icon-btn shrink-0" :aria-label="`Lock ${i.label} again`" title="Lock it again" @click="lock(i)()">
              <IconDelete class="size-4" />
            </button>
            <UiMenu v-if="editable" :items="menu(i)" :label="`More for ${i.label}`" class="size-7 shrink-0" />
          </div>
          <ul v-if="i.problem || problemsAt('unlocks', `${i.kind}:${i.ref}`).length" class="m-0 mt-1.5 list-none p-0">
            <li class="flex items-start gap-1.5 text-xs text-danger"><IconWarning class="mt-px size-3.5 shrink-0" />{{ i.problem }}</li>
          </ul>
        </li>
      </ul>
    </div>

    <template v-if="!items.length">
      <p class="m-0 py-2 text-muted">Nothing is open: students change nothing of the station.</p>
      <div class="flex flex-wrap gap-2">
        <button class="t-btn" @click="router.push({ name: 'rewire' })"><IconWiring class="size-4" />Open items in the wiring</button>
        <button class="t-btn" @click="router.push({ name: 'build' })"><IconStation class="size-4" />Open settings in the station</button>
      </div>
    </template>
    <button v-else-if="editable" class="t-btn mt-1" :disabled="!changed" title="What is open, as it is now, is what students start from" @click="run(() => makeStart())()">
      <IconStart class="size-4" />Hand out the open parts as they are now…
    </button>
  </div>
</template>
