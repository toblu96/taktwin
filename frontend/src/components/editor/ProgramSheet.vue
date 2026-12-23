<script setup lang="ts">
import { ref } from 'vue'
import UiSheet from '../../ui/UiSheet.vue'
import ProgramIde from './ProgramIde.vue'

// The programming tool of a PLC as a sheet over the page it was opened from, the simulation or
// the exercise, so that nothing behind it changes while it is open. Esc or its close button asks
// about unsaved changes first. The solution of an exercise's program has an amber edge.
defineProps<{ plc: string; version?: string; mode?: 'edit' | 'diff' }>()
const emit = defineEmits<{ close: [] }>()
const ide = ref<InstanceType<typeof ProgramIde> | null>(null)
</script>

<template>
  <UiSheet :open="true" :label="`Program of ${ide?.title ?? 'the PLC'}`" :amber="!!ide?.solution" @update:open="(open: boolean) => !open && ide?.closeEditor()">
    <ProgramIde ref="ide" :plc="plc" :version="version" :mode="mode" @close="emit('close')" />
  </UiSheet>
</template>
