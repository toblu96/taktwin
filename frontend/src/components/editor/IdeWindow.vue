<script setup lang="ts">
import { defineAsyncComponent, onMounted } from 'vue'
import { followMentor } from '../../state/mentor'
import { followStation } from '../../state/sim'

import AskDialog from '../shell/AskDialog.vue'
import WindowFrame from '../shell/WindowFrame.vue'
import UiTooltip from '../../ui/UiTooltip.vue'

const ProgramIde = defineAsyncComponent(() => import('./ProgramIde.vue'))

// The programming tool of a PLC in a window of its own, beside the simulation.
defineProps<{ plc: string; version?: string }>()
// For the mentor, which says how the station does here too.
onMounted(() => {
  void followStation()
  followMentor()
})
</script>

<template>
  <ProgramIde :plc="plc" :version="version" window />
  <WindowFrame />
  <AskDialog />
  <UiTooltip />
</template>
