<script setup lang="ts">
import { defineAsyncComponent } from 'vue'

import AskDialog from '../shell/AskDialog.vue'
import WindowFrame from '../shell/WindowFrame.vue'
import UiTooltip from '../../ui/UiTooltip.vue'

const ProgramIde = defineAsyncComponent(() => import('./ProgramIde.vue'))

// The programming tool of a PLC in a window of its own, beside the simulation.
defineProps<{ plc: string; version?: string }>()
</script>

<template>
  <ProgramIde :plc="plc" :version="version" window />
  <WindowFrame />
  <AskDialog />
  <UiTooltip />
</template>
