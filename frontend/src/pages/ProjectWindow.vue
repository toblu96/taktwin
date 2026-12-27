<script setup lang="ts">
import { computed, defineAsyncComponent, onMounted, onUnmounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { editingConnection, programming, programmingMode, programmingOn, programmingVersion, simulation } from '../state/sim'
import { detailsWidth as details, lessonProgramHeight, treeWidth as tree } from '../state/layout'
import UiPanel from '../ui/UiPanel.vue'
import MentorFoot from '../components/mentor/MentorFoot.vue'
import StationViewer from '../components/station/StationViewer.vue'
import PagePanel from '../components/shell/PagePanel.vue'
import EventsPanel from '../components/simulation/EventsPanel.vue'
import LastSteps from '../components/simulation/LastSteps.vue'
import LookingBack from '../components/simulation/LookingBack.vue'
import { events } from '../state/events'
import { moments } from '../state/laststeps'
import { panelTab } from '../state/panel'
import { inLesson } from '../state/lesson'
import LessonFoot from '../components/lesson/LessonFoot.vue'
import LessonFrame from '../components/lesson/LessonFrame.vue'
import ContextPanel from '../components/simulation/ContextPanel.vue'
import StageAlerts from '../components/simulation/StageAlerts.vue'
import SimulationSide from '../components/simulation/SimulationSide.vue'
import ConnectionEditor from '../components/plc/ConnectionEditor.vue'
import UiDialog from '../ui/UiDialog.vue'
import { onPageKey } from '../ui/modal'

// The programming tool, with its code editor, loads when a PLC's program is first opened.
const ProgramSheet = defineAsyncComponent(() => import('../components/editor/ProgramSheet.vue'))
const LessonProgram = defineAsyncComponent(() => import('../components/lesson/LessonProgram.vue'))

// The simulation of an open project as it runs, laid out as VS Code lays out a folder: the
// station's PLCs and controls on the left, the 3D view in the middle with the panel below it,
// and the module selected on the right. Each edge between them can be dragged, and the sizes are
// kept. A PLC's program opens in a sheet over it all, and its bindings in a large dialog, which
// both ask before closing with unsaved changes.
const route = useRoute()
const editor = ref<InstanceType<typeof ConnectionEditor> | null>(null)
const bindingsOf = computed(() => {
  const s = simulation.scene.value
  const id = editingConnection.value?.plc || s?.plcs?.[0]?.module
  return s?.instances?.find((m) => m.id === id)?.name ?? 'the PLC'
})
const active = () => route.name === 'simulate'
const panelTabs = computed(() => [
  { value: 'events', label: 'Events', count: events.value.filter((e) => e.kind !== 'restart').length },
  // The mentor's, once a line of a check failed.
  ...(moments.value.length ? [{ value: 'steps', label: 'Last steps', fill: true }] : []),
])

// Delete or Backspace takes the picked workpiece off the station, unless a field is being typed
// in. ⌘J or Ctrl+J for the panel is the app's (panel.ts).
function key(e: KeyboardEvent) {
  if (!active()) return
  const typing = e.target instanceof HTMLElement && (e.target.isContentEditable || /^(input|textarea|select)$/i.test(e.target.tagName))
  if ((e.key === 'Delete' || e.key === 'Backspace') && !typing && simulation.workpiece.value !== null && !simulation.looksBack.value) {
    e.preventDefault()
    void simulation.takeWorkpiece()
  }
}
let keysOff: (() => void) | undefined
onMounted(() => (keysOff = onPageKey(key)))
onUnmounted(() => keysOff?.())
</script>

<template>
  <div class="flex h-full min-h-0 gap-1.5">
    <UiPanel v-model:size="tree" joined="left" edge="left" :min="180" :max="480" size-label="Width of the station's side bar">
      <SimulationSide />
    </UiPanel>

    <div class="flex min-w-0 flex-1 flex-col gap-1.5">
      <UiPanel
        ><div class="relative grid min-h-0 flex-1">
          <StationViewer :active="active()" />
          <StageAlerts />
          <LookingBack /></div
      ></UiPanel>
      <!-- In a lesson, its program stands below the machine, so that both are in sight. -->
      <UiPanel v-if="inLesson" v-model:size="lessonProgramHeight" class="max-h-[70vh]" edge="bottom" :min="180" :max="720" size-label="Height of the program">
        <LessonProgram />
      </UiPanel>
      <PagePanel v-else v-model:tab="panelTab" :tabs="panelTabs">
        <template #events><EventsPanel /></template>
        <template #steps><LastSteps /></template>
      </PagePanel>
      <ProgramSheet
        v-if="programming !== null && programmingOn === 'simulation'"
        :plc="programming"
        :version="programmingVersion"
        :mode="programmingMode"
        @close="programming = null"
      />
    </div>

    <UiPanel v-model:size="details" edge="right" :min="260" :max="560" size-label="Width of the details">
      <ContextPanel class="min-h-0 flex-1" />
      <LessonFoot v-if="inLesson" />
      <MentorFoot v-else place="page" />
    </UiPanel>

    <LessonFrame v-if="inLesson && active()" />

    <UiDialog
      v-if="editingConnection"
      large
      :open="true"
      :title="`Bindings of ${bindingsOf}`"
      description="Which node on the controller each signal is exchanged with."
      @update:open="(open: boolean) => !open && editor?.close()"
    >
      <ConnectionEditor ref="editor" :key="editingConnection.plc" class="min-h-0 flex-1" v-bind="editingConnection" @close="editingConnection = null" />
    </UiDialog>
  </div>
</template>
