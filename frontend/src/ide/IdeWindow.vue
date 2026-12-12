<script setup lang="ts">
import { defineAsyncComponent } from 'vue'

import AskDialog from '../components/AskDialog.vue'

const ProgramIde = defineAsyncComponent(() => import('./ProgramIde.vue'))

// The programming tool of a PLC in a window of its own, beside the simulation.
defineProps<{ plc: string }>()
</script>

<template>
  <ProgramIde :plc="plc" window />
  <AskDialog />
</template>
