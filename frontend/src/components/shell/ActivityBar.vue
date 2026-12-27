<script setup lang="ts">
import { computed, type Component } from 'vue'
import { useRoute } from 'vue-router'
import { closeProject, project } from '../../state/sim'
import { showView } from '../../state/project-view'
import { go, toggleSettings } from '../../router'
import { updateAvailable } from '../../state/update'
import UiPanel from '../../ui/UiPanel.vue'
import IconHome from '~icons/fluent/home-20-regular'
import IconHomeOn from '~icons/fluent/home-20-filled'
import IconLibrary from '~icons/fluent/library-20-regular'
import IconLibraryOn from '~icons/fluent/library-20-filled'
import IconBack from '~icons/fluent/arrow-left-20-regular'
import IconPlay from '~icons/fluent/play-20-regular'
import IconPlayOn from '~icons/fluent/play-20-filled'
import IconWiring from '~icons/fluent/plug-connected-20-regular'
import IconWiringOn from '~icons/fluent/plug-connected-20-filled'
import IconExercise from '~icons/fluent/clipboard-task-20-regular'
import IconExerciseOn from '~icons/fluent/clipboard-task-20-filled'
import IconSettings from '~icons/fluent/settings-20-regular'
import IconSettingsOn from '~icons/fluent/settings-20-filled'

// The main menu along the left edge, as in VS Code: where you are, one icon each, with the active one
// marked as a selected row is, by a lighter ground and a teal line, and its icon filled in. It is the
// left end of the page's first section, which its side bar (a joined UiPanel) goes on with, and a
// section alone where the page has none. Without a project it leads to the projects and the library; in a
// project, back to them, and to its views: the simulation, the wiring and, in a project on an
// exercise, the exercise, each run or edited as the switch in the top bar says. Settings sit at
// the foot.
type Item = { id: string; label: string; icon: Component; on?: Component; active: boolean; run: () => unknown; back?: boolean }

defineProps<{ alone?: boolean }>()
const route = useRoute()
const items = computed<Item[]>(() => {
  if (!project.value)
    return [
      { id: 'projects', label: 'Projects', icon: IconHome, on: IconHomeOn, active: route.name === 'projects', run: () => go({ name: 'projects' }) },
      { id: 'library', label: 'Library', icon: IconLibrary, on: IconLibraryOn, active: route.name === 'library', run: () => go({ name: 'library' }) },
    ]
  return [
    { id: 'back', label: 'Close the project and go back to your projects', icon: IconBack, active: false, run: closeProject, back: true },
    { id: 'simulation', label: 'Simulation', icon: IconPlay, on: IconPlayOn, active: route.meta.view === 'simulation', run: () => showView('simulation') },
    { id: 'wiring', label: 'Wiring', icon: IconWiring, on: IconWiringOn, active: route.meta.view === 'wiring', run: () => showView('wiring') },
    ...(project.value.exercise && !project.value.lessonSteps
      ? [{ id: 'exercise', label: 'Exercise', icon: IconExercise, on: IconExerciseOn, active: route.meta.view === 'exercise', run: () => showView('exercise') }]
      : []),
  ]
})
const inSettings = computed(() => route.name === 'settings')

// One look or the other, never both: of two utilities for the same thing on one element, the
// stylesheet's order decides which wins, not the order they are written in.
const look = (active: boolean) => [
  'relative flex size-9 cursor-default items-center justify-center rounded-control border-0 p-0',
  active ? 'bg-highlight text-fg' : 'bg-transparent text-muted hover:bg-hover hover:text-fg',
]
const mark = 'absolute top-2 bottom-2 left-0 w-[3px] rounded-full bg-focus'
</script>

<template>
  <UiPanel as="nav" fit :joined="alone ? undefined : 'right'" :class="alone ? 'mr-1.5' : ''" aria-label="Views" data-tip-side="right"
    ><div class="flex w-11.5 flex-1 flex-col items-center gap-1 py-2">
      <template v-for="item in items" :key="item.id">
        <button v-tip="item.label" :class="look(item.active)" :aria-current="item.active ? 'page' : undefined" :aria-label="item.label" @click="item.run()">
          <span v-if="item.active" :class="mark" />
          <component :is="item.active && item.on ? item.on : item.icon" class="size-5" />
        </button>
        <span v-if="item.back" class="my-1 h-px w-6 bg-line" />
      </template>
      <span class="flex-1" />
      <button
        v-tip="updateAvailable ? 'Settings: an update is available' : 'Settings'"
        :class="look(inSettings)"
        :aria-current="inSettings ? 'page' : undefined"
        aria-label="Settings"
        @click="toggleSettings"
      >
        <span v-if="inSettings" :class="mark" />
        <component :is="inSettings ? IconSettingsOn : IconSettings" class="size-5" />
        <span v-if="updateAvailable" class="absolute top-1.5 right-1.5 size-2 rounded-full bg-accent" />
      </button></div
  ></UiPanel>
</template>
