<script setup lang="ts">
import { onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import TitleBar from './components/shell/TitleBar.vue'
import WindowFrame from './components/shell/WindowFrame.vue'
import TopBar from './components/shell/TopBar.vue'
import StatusBar from './components/shell/StatusBar.vue'
import ActivityBar from './components/shell/ActivityBar.vue'
import AskDialog from './components/shell/AskDialog.vue'
import UpdateDialog from './components/shell/UpdateDialog.vue'
import HandOutDialog from './components/project/HandOutDialog.vue'
import PickFile from './components/shell/PickFile.vue'
import UiTooltip from './ui/UiTooltip.vue'
import UiMessage from './ui/UiMessage.vue'
import { connect, loadError, project, simulation } from './state/sim'
import { built } from './state/builder'
import { pictureSoon } from './state/picture'
import { connectUpdates } from './state/update'
import { trackEvents } from './state/events'
import { panelKeys } from './state/panel'
import { followLesson } from './state/lesson'
import { followChecks, followMentor, followWork } from './state/mentor'
import MentorCorner from './components/mentor/MentorCorner.vue'

const route = useRoute()

// The project's picture follows its station, as it opens and with each change in the builder.
watch([simulation.scene, built.scene], ([running, building]) => {
  if (running || building) pictureSoon()
})

onMounted(() => {
  connect()
  connectUpdates()
  trackEvents()
  panelKeys()
  followMentor()
  followChecks()
  followWork()
  followLesson()
})
</script>

<template>
  <!-- The frame: the window's bar with the open project, the page's sections with the main menu before them, and the status bar, all on the ground. -->
  <div class="relative flex h-full flex-col bg-ground">
    <TitleBar>
      <TopBar v-if="route.meta.project && project" />
      <span v-else class="pl-1.5 font-semibold text-muted">Taktwin</span>
    </TitleBar>
    <UiMessage v-if="loadError" class="m-6">Could not load the station: {{ loadError }}</UiMessage>
    <div v-else class="flex min-h-0 flex-1 px-1.5">
      <ActivityBar :alone="route.meta.noSideBar" />
      <div class="grid min-h-0 min-w-0 flex-1 grid-cols-[minmax(0,1fr)] grid-rows-[minmax(0,1fr)]">
        <!-- The project's window is kept while the settings or the builder show, with its 3D view and panel as they were. -->
        <RouterView v-slot="{ Component }">
          <KeepAlive include="ProjectWindow"><component :is="Component" /></KeepAlive>
        </RouterView>
      </div>
    </div>
    <StatusBar v-if="!loadError" />
    <MentorCorner place="page" />
  </div>
  <WindowFrame />
  <HandOutDialog />
  <PickFile />
  <UpdateDialog />
  <AskDialog />
  <UiTooltip />
</template>
