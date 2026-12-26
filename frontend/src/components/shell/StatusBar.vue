<script setup lang="ts">
import { computed } from 'vue'
import { edits } from '../../state/builder'
import { useRoute } from 'vue-router'
import { openSettings } from '../../router'
import { saveProblem as exerciseProblem, saveState as exerciseState } from '../../state/exercise-edit'
import { project } from '../../state/sim'
import { downloaded, installing, showUpdate, step, update } from '../../state/update'
import IconPanel from '~icons/fluent/panel-bottom-20-regular'
import SaveStatus from './SaveStatus.vue'
import MentorButton from '../mentor/MentorButton.vue'
import { panelHere, panelOpen, togglePanel } from '../../state/panel'

// The status bar, quiet as VS Code's is now: the app and its version on the left, with an
// update if there is one, then whether the open project's station is being built, and on the right where the project is kept, and the mentor. Each
// item shows a state, and a click goes to where it is changed. How the PLCs run is in the
// simulation's side bar, the I/O test in the top bar.
const route = useRoute()
const building = computed(() => !!project.value && !!route.meta.edit)

// What the exercise being written has that is not in the project yet, which the file alone does
// not tell.
const unsaved = computed(() => {
  if (route.name !== 'write') return undefined
  if (exerciseState.value === 'incomplete') return 'The exercise is saved once it is complete: what is missing is under Problems'
  return exerciseState.value === 'refused' ? `The exercise could not be saved: ${exerciseProblem.value}` : undefined
})

// An update that is there, or how far its installation is; a click opens it.
const updating = computed(() => {
  const version = update.value?.latest?.version
  if (!version) return ''
  if (step.value === 'restart') return `Restart to update to ${version}`
  return installing.value ? `Updating to ${version}: ${Math.round(downloaded.value * 100)}%` : `${version} is available`
})

const base = 'flex h-6 shrink-0 cursor-default items-center gap-1.5 rounded-sm border-0 px-1.5 text-xs'
const item = `${base} bg-transparent text-muted`
const button = `${item} hover:bg-hover hover:text-fg focus-visible:-outline-offset-2 tabular-nums`
</script>

<template>
  <footer class="flex h-7 min-w-0 shrink-0 items-center gap-0.5 overflow-hidden px-1.5 whitespace-nowrap">
    <button :class="button" v-tip="'About Taktwin'" @click="openSettings('about')">
      <img src="/logo-tiny.svg" alt="" class="size-3.5" />
      Taktwin {{ update?.version ?? '' }}
    </button>
    <button v-if="updating" :class="button" aria-haspopup="dialog" @click="showUpdate"><span class="size-1.5 rounded-full bg-accent" />{{ updating }}</button>

    <template v-if="building">
      <span class="mx-1 h-3 w-px bg-line" />
      <span :class="item">Building{{ edits ? ` · ${edits} ${edits === 1 ? 'change' : 'changes'}` : '' }}</span>
    </template>

    <span class="flex-1" />
    <button v-if="panelHere" :class="button" :aria-pressed="panelOpen" v-tip="'Show or hide the panel (⌘J or Ctrl+J)'" @click="togglePanel">
      <IconPanel class="size-3.5" />Panel
    </button>
    <SaveStatus :unsaved="unsaved" :failed="exerciseState === 'refused'" />
    <MentorButton place="page" />
  </footer>
</template>
