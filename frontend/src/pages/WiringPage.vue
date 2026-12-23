<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { enter, leave, loadWiring, problem, state, wiring } from '../state/builder'
import { treeWidth, wiringDetailsWidth } from '../state/layout'
import { simulation } from '../state/sim'
import UiSash from '../ui/UiSash.vue'
import { loadStationWiring, stationWiring, stationWiringProblem, wiringIndex, wiringSelection as selected } from '../state/wiring'
import PagePanel from '../components/shell/PagePanel.vue'
import ProblemsPanel from '../components/builder/ProblemsPanel.vue'
import WiringDetails from '../components/wiring/WiringDetails.vue'
import WiringDiagram from '../components/wiring/WiringDiagram.vue'
import WiringSide from '../components/wiring/WiringSide.vue'

// The wiring view of an open project: the station's PLCs and I/O terminals, the cables between
// them as a diagram, and what is clicked beside it, such as a PLC's signals or a terminal's
// pins. It runs and is edited alike: as it runs it shows the wiring of the station as it runs,
// read only; edited, in expert mode, it builds on the project's
// own station, and what is wrong shows in the panel below. How a PLC is connected, and its
// bindings, are in the simulation.
const route = useRoute()
const editable = computed(() => !!route.meta.edit)

const shown = computed(() => (editable.value ? wiring.value : stationWiring.value))
const trouble = computed(() => (editable.value ? problem.value : stationWiringProblem.value))
const checks = computed(() => state.value?.scene.checks ?? [])

// Editing opens the builder on the project's station, and running leaves it again.
let entered = false
async function start(edit: boolean) {
  if (edit) {
    entered = true
    await enter()
    await loadWiring()
    return
  }
  if (entered) leave()
  entered = false
  await loadStationWiring()
}
onMounted(() => void start(editable.value))
watch(editable, (edit) => void start(edit))
onBeforeUnmount(() => {
  if (entered) leave()
})
// Each change while editing shows at once; as it runs, a station loaded again shows anew.
watch(state, () => editable.value && void loadWiring())
watch(simulation.scene, () => !editable.value && void loadStationWiring())

// What is shown beside the diagram: the box clicked, or the first PLC.
const boxes = computed(() => wiringIndex(shown.value).boxes)
const box = computed(() => boxes.value.find((b) => b.id === selected.value) ?? null)
watch(
  boxes,
  (list) => {
    if (!list.some((b) => b.id === selected.value)) selected.value = list.find((b) => b.kind === 'plc')?.id ?? list[0]?.id ?? null
  },
  { immediate: true },
)
</script>

<template>
  <div class="flex h-full min-h-0">
    <div class="relative shrink-0 border-0 border-r border-solid border-line" :style="{ width: `${treeWidth}px` }">
      <WiringSide :wiring="shown" :selected="selected" @select="(id) => (selected = id)" />
      <UiSash v-model="treeWidth" side="left" :min="180" :max="480" label="Width of the wiring's side bar" />
    </div>

    <div class="relative flex min-w-0 flex-1 flex-col">
      <p v-if="trouble" class="m-0 shrink-0 border-0 border-b border-solid border-line bg-s1 px-3 py-2 text-danger" role="alert">{{ trouble }}</p>
      <WiringDiagram class="min-h-0 flex-1" :wiring="shown" :editable="editable" :selected="selected" @select="(id) => (selected = id)" />
      <PagePanel v-if="editable" :tabs="[{ value: 'problems', label: 'Problems', count: checks.length }]">
        <template #problems><ProblemsPanel :checks="checks" /></template>
      </PagePanel>
    </div>

    <div class="relative shrink-0 border-0 border-l border-solid border-line" :style="{ width: `${wiringDetailsWidth}px` }">
      <UiSash v-model="wiringDetailsWidth" side="right" :min="320" :max="720" label="Width of the details" />
      <WiringDetails :box="box" :wiring="shown" :editable="editable" />
    </div>
  </div>
</template>
