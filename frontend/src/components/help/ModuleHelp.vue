<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import type { Help, Row, Table } from '../../../bindings/github.com/toblu96/taktwin/internal/modhelp'
import { useSim } from '../../state/sim'
import PinLamp from '../wiring/PinLamp.vue'
import HelpCode from './HelpCode.vue'
import ModuleDiagram from './ModuleDiagram.vue'
import { notes, says, useSignals } from './moduleHelp'
import UiButton from '../../ui/UiButton.vue'
import UiSegmented from '../../ui/UiSegmented.vue'
import UiSelect from '../../ui/UiSelect.vue'
import IconPlay from '~icons/fluent/play-16-regular'
import IconStop from '~icons/fluent/stop-16-regular'

// The help of a module, a page for each thing it moves or watches: what its signals do together,
// with the row it is in now marked, how it behaves over time, what is good to know and how a
// program asks for it. In the library, own shows the signals of every part, which a running station has
// in the tab beside this, and the module can be watched as it does what the diagram shows.
const props = defineProps<{ help: Help; instance: string; own?: boolean }>()

const sim = useSim()
const { service, snapshot, stateOn, runAction } = sim
const { pinOf, name, split, program } = useSignals(sim, () => props.instance)

const parts = computed(() => (props.help.parts ?? []).filter((p) => (props.own ? p.signals?.length : says(p))))
const chosen = ref('')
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

// Show me: the module goes back to its start and does what was recorded, step by step.
const at = ref<number | null>(null)
const canShow = computed(
  () =>
    !!service.SetPin &&
    !!service.Reset &&
    !!part.value?.diagram?.steps?.length &&
    part.value.diagram.steps.every((s) => !s.action || !!sim.scene.value?.instances?.find((i) => i.id === props.instance)?.tests?.length) &&
    part.value.diagram.steps.every((s) => Object.keys(s.set ?? {}).every((key) => pinOf(key)?.forcible)),
)
let frame = 0
function stop() {
  cancelAnimationFrame(frame)
  if (at.value === null) return
  at.value = null
  for (const s of part.value?.diagram?.steps ?? []) for (const key of Object.keys(s.set ?? {})) if (pinOf(key)) void service.SetPin?.(pinOf(key)!.state, false)
}
async function show() {
  const d = part.value?.diagram
  if (!d) return
  at.value = 0
  await service.Reset?.()
  const steps = [...(d.steps ?? [])]
  const from = performance.now()
  const run = () => {
    const t = (performance.now() - from) / 1000
    while (steps.length && steps[0].at <= t) {
      const s = steps.shift()!
      for (const [key, on] of Object.entries(s.set ?? {})) if (pinOf(key)) void service.SetPin?.(pinOf(key)!.state, !!on)
      if (s.action) void runAction(props.instance + s.action, s.kind ? { kind: s.kind } : null)
    }
    if (t >= d.span) return stop()
    at.value = t
    frame = requestAnimationFrame(run)
  }
  cancelAnimationFrame(frame)
  frame = requestAnimationFrame(run)
}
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

      <template v-if="part.table">
        <h4 :class="heading">What it does</h4>
        <div class="-mx-1.5 overflow-x-auto">
          <table class="t-table">
            <thead>
              <tr>
                <th v-for="key in part.table.pins" :key="key" class="font-mono">{{ name(key) }}</th>
                <th class="w-full">{{ part.table.title }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(r, i) in part.table.rows" :key="i" :class="now(part.table, r) ? 'bg-highlight' : ''" :aria-current="now(part.table, r) || undefined">
                <td v-for="(v, k) in r.values" :key="k" class="font-mono whitespace-nowrap" :class="now(part.table, r) && k === 0 ? 't-selected' : ''">{{ v }}</td>
                <td class="py-0.5">{{ r.text }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </template>

      <template v-if="part.diagram">
        <div class="mt-4 mb-1.5 flex h-6 items-center">
          <h4 class="t-section-title m-0 flex-1">How it behaves</h4>
          <UiButton v-if="canShow" size="sm" class="w-24 justify-center" @click="at === null ? show() : stop()"
            ><component :is="at === null ? IconPlay : IconStop" />{{ at === null ? 'Show me' : 'Stop' }}</UiButton
          >
        </div>
        <ModuleDiagram :diagram="part.diagram" :name="name" :at="at" />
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
