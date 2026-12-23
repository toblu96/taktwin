<script setup lang="ts">
import UiIconButton from '../../ui/UiIconButton.vue'
import TaktwinStage from '../shell/TaktwinStage.vue'
import IconQuestion from '~icons/fluent/question-circle-20-regular'

// The top of About: Takt and Twin on the floor of a station, on the ground of the 3D view, which
// is the same in dark and light, and beside them the name and what Taktwin is. The question mark by
// the name asks for its explanation. It wears the ground's own colours, as the theme's are for the
// page.
const emit = defineEmits<{ name: [] }>()
</script>

<template>
  <div class="flex h-58 items-center overflow-hidden rounded-card bg-view text-on-view">
    <TaktwinStage class="h-full" />
    <div class="min-w-0 pr-8 pl-6">
      <div class="mb-3 flex items-center gap-2">
        <img src="/wordmark-on-light.svg" alt="Taktwin" class="block h-9" />
        <UiIconButton
          class="text-on-view [--t-ring-color:var(--t-on-view)] enabled:hover:bg-view-note enabled:hover:text-on-view"
          label="Learn about the name"
          aria-haspopup="dialog"
          @click="emit('name')"
          ><IconQuestion
        /></UiIconButton>
      </div>
      <p class="m-0 max-w-80">A PLC training simulator with a 3D digital twin of production stations.</p>
    </div>
  </div>
</template>
