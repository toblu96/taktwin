<script setup lang="ts">
import { computed } from 'vue'
import { at, leave, steps } from '../../state/laststeps'
import { simulation } from '../../state/sim'
import UiButton from '../../ui/UiButton.vue'

// While the station shows as it was at an earlier moment of its check, a teal frame runs round the
// 3D view, with a bar in its corner that says when that was and leads back.
const { looksBack } = simulation
const ago = computed(() => Math.round(((steps.value?.to ?? 0) - (at.value ?? 0)) * 10) / 10)
</script>

<template>
  <div v-if="looksBack && steps && at !== null" class="pointer-events-none absolute inset-0 z-10 rounded-card-fill border-2 border-solid border-focus">
    <div
      class="pointer-events-auto absolute bottom-0 left-0 flex items-center gap-2 rounded-tr-card border-0 border-t border-r border-solid border-line bg-s0 py-1 pr-1 pl-2.5 text-xs whitespace-nowrap text-fg"
    >
      <span class="tabular-nums"><span class="font-semibold">As it was</span> {{ ago ? `${ago.toFixed(1)} s before the line failed` : 'when the line failed' }}</span>
      <UiButton size="sm" @click="leave">Back to now</UiButton>
    </div>
  </div>
</template>
