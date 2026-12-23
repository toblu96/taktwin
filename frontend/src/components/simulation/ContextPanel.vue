<script setup lang="ts">
import { computed } from 'vue'
import { project, simulation, useSim } from '../../state/sim'
import { exerciseSide } from '../../state/layout'
import UiTabs from '../../ui/UiTabs.vue'
import CheckList from '../exercise/CheckList.vue'
import ConnectorsSection from '../wiring/ConnectorsSection.vue'
import PlcSection from '../plc/PlcSection.vue'
import WidgetList from '../station/WidgetList.vue'
import IoPanel from '../io/IoPanel.vue'
import IconDelete from '~icons/fluent/delete-16-regular'
import IconBack from '~icons/fluent/arrow-left-16-regular'

// The side bar on the right of a running station: the station's inputs and outputs, or what was
// clicked in the 3D view or in the side bar on the left: a workpiece, to take it off the station,
// or a module, with what can be done with it while it runs: its controls, and its signals and I/O connectors
// with their live pins, or for a PLC how it is connected and its program. The arrow in its header,
// or clicking beside it in the 3D view, goes back to the inputs and outputs; how the station is
// built and wired is for the other views. A project on an exercise has its check there too, in a
// tab beside the inputs and outputs, to watch the station while it is checked.
const sim = useSim()
const { pickWorkpiece, pickedWorkpiece, scene, selected, selection, takeWorkpiece } = sim
function back() {
  selection.value = null
  pickWorkpiece(null)
}
const kindName = (kind: string) => scene.value?.workpieces.kinds?.find((k) => k.id === kind)?.label ?? kind
const panelWidgets = computed(() => (selected.value?.controls ?? []).filter((w) => w.show === 'panel'))
// Only the running simulation has an exercise to check, not a module's preview in the library.
const exercise = computed(() => (sim === simulation ? (project.value?.exercise ?? '') : ''))
</script>

<template>
  <aside class="flex h-full min-h-0 flex-col bg-s1" aria-label="Selected">
    <template v-if="pickedWorkpiece">
      <header class="flex h-11 shrink-0 items-center gap-1.5 border-b border-line px-2">
        <button class="t-icon-btn shrink-0" title="Back to the inputs and outputs" aria-label="Back to the inputs and outputs" @click="back"><IconBack class="size-4" /></button>
        <h2 class="m-0 truncate text-title font-semibold">{{ kindName(pickedWorkpiece.kind) }}</h2>
      </header>
      <section class="t-section flex flex-col gap-2">
        <p v-if="pickedWorkpiece.loads?.length" class="m-0 text-muted">
          With {{ pickedWorkpiece.loads.length === 1 ? kindName(pickedWorkpiece.loads[0].kind).toLowerCase() : `${pickedWorkpiece.loads.length} workpieces` }} on it, which go with
          it.
        </p>
        <button class="t-btn self-start" @click="takeWorkpiece"><IconDelete class="size-4" />Take it off the station</button>
        <p class="m-0 text-xs text-muted">Delete or Backspace does the same. Clicking beside it lets go of it.</p>
      </section>
    </template>
    <template v-else-if="selected">
      <header class="flex h-11 shrink-0 items-center gap-1.5 border-b border-line px-2">
        <button class="t-icon-btn shrink-0" title="Back to the inputs and outputs" aria-label="Back to the inputs and outputs" @click="back"><IconBack class="size-4" /></button>
        <h2 class="m-0 truncate text-title font-semibold" :title="selected.description">{{ selected.name }}</h2>
      </header>
      <div class="min-h-0 flex-1 overflow-y-auto">
        <section v-if="panelWidgets.length" class="t-section">
          <h3 class="t-section-title">Controls</h3>
          <WidgetList :widgets="panelWidgets" />
        </section>
        <PlcSection v-if="selected.isPlc" :signals="false" />
        <ConnectorsSection v-else :connectors="selected.connectors ?? []" />
      </div>
    </template>
    <UiTabs
      v-else-if="exercise"
      v-model="exerciseSide"
      label="Beside the station"
      flush
      class="min-h-0 flex-1"
      :tabs="[
        { value: 'check', label: 'Check' },
        { value: 'io', label: 'Inputs and outputs' },
      ]"
    >
      <template #check><CheckList :exercise="exercise" compact class="p-3" /></template>
      <template #io><IoPanel class="h-full overflow-y-auto" /></template>
    </UiTabs>
    <template v-else>
      <header class="flex h-11 shrink-0 items-center border-b border-line px-3">
        <h2 class="m-0 truncate text-title font-semibold">Inputs and outputs</h2>
      </header>
      <IoPanel class="min-h-0 flex-1 overflow-y-auto" />
    </template>
  </aside>
</template>
