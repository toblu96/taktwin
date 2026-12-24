<script setup lang="ts">
import { computed, onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import type { Diagram, Help, Row, Table } from '../../../bindings/github.com/toblu96/taktwin/internal/modhelp'
import { useSim } from '../../state/sim'
import PinLamp from '../wiring/PinLamp.vue'
import HelpCode from './HelpCode.vue'
import ModuleDiagram from './ModuleDiagram.vue'
import { examples, notes, pages, says, tables, useSignals } from './moduleHelp'
import UiButton from '../../ui/UiButton.vue'
import UiSegmented from '../../ui/UiSegmented.vue'
import UiSelect from '../../ui/UiSelect.vue'
import IconPlay from '~icons/fluent/play-16-regular'
import IconStop from '~icons/fluent/stop-16-regular'

// The help of a module, a page for each thing it moves or watches: what its signals do together,
// with the row it is in now marked, how it behaves over time, what is good to know and how a
// program asks for it. What the module's author wrote stands there in the same way. In the library, own shows the signals of every part, which a running station has
// in the tab beside this, and the module can be watched as it does what the diagram shows.
const props = defineProps<{ help: Help; instance: string; own?: boolean }>()

const sim = useSim()
const { service, snapshot, stateOn, runAction } = sim
const { pinOf, name, split, plain, program } = useSignals(sim, () => props.instance)

const parts = computed(() => (props.help.parts ?? []).filter((p) => (props.own ? p.signals?.length : says(p))))
const chosen = ref(pages.get(props.instance) ?? '')
watch(chosen, (page) => pages.set(props.instance, page))
const part = computed(() => parts.value.find((p) => p.name === chosen.value) ?? parts.value[0] ?? null)
const partName = computed({ get: () => part.value?.name ?? '', set: (v: string | null) => (chosen.value = v ?? '') })
const options = computed(() => parts.value.map((p) => ({ value: p.name, label: p.name })))
// A row of buttons as long as they fit beside each other, else a list to choose from.
const fits = computed(() => options.value.length <= 4 && options.value.reduce((n, o) => n + o.label.length + 4, 0) <= 40)

const sentences = (t: string[] | null) => (t ?? []).join(' ')

// The row that the module's signals are in now.
const now = (table: Table, row: Row) =>
  !!snapshot.value &&
  (table.pins ?? []).every((key, i) => {
    const pin = pinOf(key)
    const v = row.values?.[i]
    return !!pin && !pin.analog && (v === '–' || (v === '1') === stateOn(pin.state))
  })

// Show me: the module goes back to its start and does what was recorded, step by step, by its own
// clock. It hurries through a wait that is cut out of the diagram.
const playing = shallowRef<Diagram | null>(null)
const at = ref(0)
const speed = ref(1)
const canShow = (d: Diagram) =>
  !!service.SetPin &&
  !!service.Reset &&
  !!d.steps?.length &&
  d.steps.every((s) => !s.action || !!sim.scene.value?.instances?.find((i) => i.id === props.instance)?.alone) &&
  d.steps.every((s) => Object.keys(s.set ?? {}).every((key) => pinOf(key)?.forcible))
// How fast it goes through a cut, to be through in about three seconds.
const hurry = ([from = 0, to = 0]: number[]) => Math.max(2, Math.round((to - from) / 3))
const sayings = (d: Diagram) => {
  const fastest = Math.max(1, ...(d.cuts ?? []).map(hurry))
  return (d.steps ?? []).filter((s) => s.say).map((s) => said(s.say, fastest))
}
const said = (say: string, times: number) => (say && times > 1 ? `${plain(say)} (${times}× as fast)` : plain(say))
const saying = computed(() => {
  const steps = playing.value?.steps?.filter((s) => s.at <= at.value) ?? []
  // A step without words goes on with what the one before it says.
  return said(steps.filter((s) => s.say).pop()?.say ?? '', speed.value)
})
let left: NonNullable<Diagram['steps']> = []
let fresh = false
// What is played is sent one after the other: an axis reads the bits of its position as its go
// comes on, and one sent beside the other can arrive first.
let sent: Promise<unknown> = Promise.resolve()
const send = (what: () => unknown) => (sent = sent.then(what).catch(() => {}))
function setPin(key: string, on: boolean) {
  const pin = pinOf(key) // now, as another module may be shown by the time it is sent
  if (pin) send(() => service.SetPin?.(pin.state, on))
}
function setSpeed(to: number) {
  if (speed.value === to) return
  speed.value = to
  void service.SetSpeed?.(to)
}
function stop() {
  const d = playing.value
  if (!d) return
  playing.value = null
  setSpeed(1)
  for (const s of d.steps ?? []) for (const key of Object.keys(s.set ?? {})) setPin(key, false)
}
async function show(d: Diagram) {
  stop()
  await send(() => service.Reset?.())
  at.value = 0
  left = [...(d.steps ?? [])]
  fresh = false
  playing.value = d
}
watch(snapshot, (snap) => {
  const d = playing.value
  if (!d || !snap) return
  // The last picture from before it went back to its start does not count.
  if (!fresh && snap.time > 1) return
  fresh = true
  while (left.length && left[0].at <= snap.time) {
    const s = left.shift()!
    for (const [key, on] of Object.entries(s.set ?? {})) setPin(key, !!on)
    const action = s.action && props.instance + s.action
    if (action) send(() => runAction(action, s.kind ? { kind: s.kind } : null))
  }
  if (snap.time >= d.span) return stop()
  at.value = snap.time
  const cut = (d.cuts ?? []).find(([from = 0, to = 0]) => snap.time >= from && snap.time < to)
  setSpeed(cut ? hurry(cut) : 1)
})
watch([() => props.instance, () => props.help, part], stop, { flush: 'sync' })
onBeforeUnmount(stop)

const heading = 't-section-title mt-4 mb-1.5 first:mt-0'
</script>

<template>
  <div class="select-text">
    <template v-if="part">
      <template v-if="parts.length > 1">
        <UiSegmented v-if="fits" v-model="partName" :options="options" label="Part of the module" class="mb-3" />
        <UiSelect v-else v-model="partName" :options="options" label="Part of the module" hide-label class="mb-3" />
      </template>
      <p v-if="part.text?.length" class="m-0 text-body/5">{{ sentences(part.text) }}</p>

      <template v-for="(table, n) in tables(part)" :key="n">
        <h4 class="t-section-title mb-1.5" :class="n || part.text?.length ? 'mt-4' : 'mt-0'">{{ table.name || 'What it does' }}</h4>
        <div class="-mx-1.5 overflow-x-auto">
          <table class="t-table">
            <thead>
              <tr>
                <th v-for="key in table.pins" :key="key" class="font-mono">{{ name(key) }}</th>
                <th v-if="table.title" class="w-full">{{ table.title }}</th>
                <td v-else class="w-full" />
              </tr>
            </thead>
            <tbody>
              <tr v-for="(r, i) in table.rows" :key="i" :class="now(table, r) ? 'bg-highlight' : ''" :aria-current="now(table, r) || undefined">
                <td v-for="(v, k) in r.values" :key="k" class="font-mono whitespace-nowrap" :class="now(table, r) && k === 0 ? 't-selected' : ''">{{ v }}</td>
                <td class="py-0.5">{{ r.text }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </template>

      <template v-for="(example, n) in examples(part)" :key="n">
        <div class="mb-1.5 flex min-h-6 items-center gap-2" :class="n || part.text?.length || tables(part).length ? 'mt-4' : ''">
          <h4 class="t-section-title m-0 flex-1">{{ example.name || 'How it behaves' }}</h4>
          <UiButton
            v-if="canShow(example.diagram)"
            size="sm"
            class="w-24 shrink-0 justify-center"
            :aria-label="playing === example.diagram ? undefined : `Show me: ${example.name || 'how it behaves'}`"
            @click="playing === example.diagram ? stop() : show(example.diagram)"
            ><component :is="playing === example.diagram ? IconStop : IconPlay" />{{ playing === example.diagram ? 'Stop' : 'Show me' }}</UiButton
          >
        </div>
        <ModuleDiagram
          :diagram="example.diagram"
          :name="name"
          :at="playing === example.diagram ? at : null"
          :say="playing === example.diagram ? saying : ''"
          :says="canShow(example.diagram) ? sayings(example.diagram) : []"
        />
      </template>

      <template v-if="own || notes(part)">
        <h4 :class="heading">Signals</h4>
        <ul class="m-0 list-none p-0">
          <li v-for="s in part.signals" :key="s.pin" class="flex min-h-7 items-start gap-2.5 py-1">
            <PinLamp v-if="pinOf(s.pin)" :pin="pinOf(s.pin)!" class="h-4.5" />
            <span class="min-w-0 flex-1">
              <span class="block">{{ s.function }}</span>
              <span v-if="s.note" class="block text-xs/[17px] text-muted">{{ s.note }}</span>
            </span>
            <span class="shrink-0 text-right font-mono text-xs leading-[18px]">
              <span v-if="s.analog && pinOf(s.pin)" class="mr-2 text-lamp-in">{{ (snapshot?.states?.[pinOf(s.pin)!.state] ?? 0).toFixed(2) }} V</span>{{ name(s.pin) }}
            </span>
          </li>
        </ul>
      </template>

      <template v-if="part.notes?.length">
        <h4 :class="heading">Good to know</h4>
        <ul class="m-0 flex flex-col gap-1 pl-4 text-xs/[18px]">
          <li v-for="(n, i) in part.notes" :key="i">
            <template v-for="(t, k) in split(n)" :key="k"><code v-if="t.key" class="font-mono">{{ t.text }}</code><template v-else>{{ t.text }}</template></template>
          </li>
        </ul>
      </template>

      <HelpCode v-if="part.code" title="In a program" :code="program(part.code)" />
      <HelpCode
        v-for="(example, n) in part.examples"
        :key="n"
        :title="(part.examples?.length ?? 0) > 1 ? `In a program: ${example.name}` : 'In a program'"
        :code="program(example.code)"
      />
    </template>

    <template v-if="help.also?.length">
      <h4 v-if="part" :class="heading">Without a signal</h4>
      <p v-if="!part && help.also.length === 1" class="m-0 text-body/5">{{ help.also[0] }}</p>
      <ul v-else class="m-0 flex flex-col gap-1 pl-4 text-xs/[18px]">
        <li v-for="line in help.also" :key="line">{{ line }}</li>
      </ul>
    </template>
  </div>
</template>
