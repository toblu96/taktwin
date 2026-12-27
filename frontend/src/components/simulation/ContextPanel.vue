<script setup lang="ts">
import { computed, defineAsyncComponent, nextTick, ref, watch } from 'vue'
import { project, simulation, useSim } from '../../state/sim'
import { exerciseSide, moduleSide } from '../../state/layout'
import UiPanelHeader from '../../ui/UiPanelHeader.vue'
import UiTabs from '../../ui/UiTabs.vue'
import UiButton from '../../ui/UiButton.vue'
import UiIconButton from '../../ui/UiIconButton.vue'
import ModuleHelp from '../help/ModuleHelp.vue'
import { says, useModuleHelp } from '../help/moduleHelp'
import { firstSentence } from '../../utils/text'
import { blockHelp, inLesson, lessonSide } from '../../state/lesson'
import LessonPanel from '../lesson/LessonPanel.vue'
import CheckList from '../exercise/CheckList.vue'
import ConnectorsSection from '../wiring/ConnectorsSection.vue'
import PlcSection from '../plc/PlcSection.vue'
import WidgetList from '../station/WidgetList.vue'
import IoPanel from '../io/IoPanel.vue'
import IconDelete from '~icons/fluent/delete-16-regular'
import IconBack from '~icons/fluent/arrow-left-16-regular'

// The side bar on the right of a running station: the station's inputs and outputs, or what was
// clicked in the 3D view or in the side bar on the left: a workpiece, to take it off the station,
// or a module, with what can be done with it while it runs: its controls, and in tabs its signals and
// I/O connectors with their live pins and the help on what they do, or for a PLC how it is connected and its program. The arrow in its header,
// or clicking beside it in the 3D view, goes back to the inputs and outputs; how the station is
// built and wired is for the other views. A project on an exercise has its check there too, in a
// tab beside the inputs and outputs, to watch the station while it is checked, and one on a lesson
// the lesson, whose help on a block takes the place of both.
const sim = useSim()
const { pickWorkpiece, pickedWorkpiece, scene, selected, selection, takeWorkpiece } = sim
function back() {
  selection.value = null
  pickWorkpiece(null)
}
const kindName = (kind: string) => scene.value?.workpieces.kinds?.find((k) => k.id === kind)?.label ?? kind
const panelWidgets = computed(() => (selected.value?.controls ?? []).filter((w) => w.show === 'panel'))
// A module's help stands beside its signals where it says more than they do.
const { help, loaded } = useModuleHelp(sim, () => (selected.value && !selected.value.isPlc ? selected.value.id : null))
const hasSignals = computed(() => (selected.value?.connectors ?? []).some((c) => c.pins?.some((p) => p.function || p.wired)))
const helps = computed(() => !!help.value?.parts?.some(says))
// Only the running simulation has an exercise to check, not a module's preview in the library.
const exercise = computed(() => (sim === simulation ? (project.value?.exercise ?? '') : ''))
const teaches = computed(() => sim === simulation && inLesson.value)

// The help comes with the programming tool.
const HelpPanel = defineAsyncComponent(() => import('../editor/HelpPanel.vue'))
const blockPage = ref<{ show: (t: { entry?: string }) => unknown } | null>(null)
watch([blockPage, blockHelp], async ([page, name]) => {
  if (!page || !name) return
  await nextTick()
  page.show({ entry: name })
})
</script>

<template>
  <aside class="flex h-full min-h-0 flex-col" aria-label="Selected">
    <template v-if="pickedWorkpiece">
      <UiPanelHeader thing :title="kindName(pickedWorkpiece.kind)"
        ><template #before
          ><UiIconButton label="Back to the inputs and outputs" @click="back"><IconBack /></UiIconButton></template
      ></UiPanelHeader>
      <section class="t-section flex flex-col gap-2">
        <p v-if="pickedWorkpiece.loads?.length" class="m-0 text-muted">
          With {{ pickedWorkpiece.loads.length === 1 ? kindName(pickedWorkpiece.loads[0].kind).toLowerCase() : `${pickedWorkpiece.loads.length} workpieces` }} on it, which go with
          it.
        </p>
        <UiButton class="self-start" @click="takeWorkpiece"><IconDelete />Take it off the station</UiButton>
        <p class="m-0 text-xs text-muted">Delete or Backspace does the same. Clicking beside it lets go of it.</p>
      </section>
    </template>
    <template v-else-if="selected">
      <UiPanelHeader thing :title="selected.name" :tip="firstSentence(selected.description ?? '')"
        ><template #before
          ><UiIconButton label="Back to the inputs and outputs" @click="back"><IconBack /></UiIconButton></template
      ></UiPanelHeader>
      <section v-if="panelWidgets.length" class="t-section shrink-0">
        <h3 class="t-section-title">Controls</h3>
        <WidgetList :widgets="panelWidgets" />
      </section>
      <div v-if="selected.isPlc" class="min-h-0 flex-1 overflow-y-auto"><PlcSection :signals="false" /></div>
      <!-- Its help takes a moment to work out, so nothing shows that would then move. -->
      <template v-else-if="loaded === selected.id">
        <UiTabs
          v-if="hasSignals && helps"
          v-model="moduleSide"
          label="About the module"
          flush
          :below="!panelWidgets.length"
          class="min-h-0 flex-1"
          :tabs="[
            { value: 'signals', label: 'Signals' },
            { value: 'help', label: 'Help' },
          ]"
        >
          <template #signals><ConnectorsSection :connectors="selected.connectors ?? []" /></template>
          <template #help><ModuleHelp :key="selected.id" :help="help!" :instance="selected.id" class="p-3" /></template>
        </UiTabs>
        <!-- It scrolls, so the keyboard can reach it, as it does a tab's panel. -->
        <div v-else tabindex="0" class="min-h-0 flex-1 overflow-y-auto focus-visible:-outline-offset-2">
          <ConnectorsSection v-if="hasSignals" :connectors="selected.connectors ?? []" />
          <section v-else-if="!panelWidgets.length" class="t-section flex flex-col gap-3">
            <p class="m-0 text-muted">It has no signals, so there is nothing to control.</p>
            <ModuleHelp v-if="help?.also?.length" :help="help" :instance="selected.id" />
          </section>
        </div>
      </template>
    </template>
    <HelpPanel v-else-if="teaches && blockHelp" ref="blockPage" class="min-h-0 flex-1" @close="blockHelp = null" />
    <UiTabs
      v-else-if="teaches"
      v-model="lessonSide"
      label="Beside the station"
      flush
      class="min-h-0 flex-1"
      :tabs="[
        { value: 'lesson', label: 'Lesson' },
        { value: 'io', label: 'Inputs and outputs' },
      ]"
    >
      <template #lesson><LessonPanel /></template>
      <template #io><IoPanel class="h-full overflow-y-auto" /></template>
    </UiTabs>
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
      <UiPanelHeader title="Inputs and outputs" />
      <IoPanel class="min-h-0 flex-1 overflow-y-auto" />
    </template>
  </aside>
</template>
