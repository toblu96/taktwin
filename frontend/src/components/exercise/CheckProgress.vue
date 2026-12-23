<script setup lang="ts">
import { computed } from 'vue'
import type { Timing } from '../../../bindings/github.com/toblu96/taktwin/internal/exercise'
import { simulation } from '../../state/sim'
import UiProgress from '../../ui/UiProgress.vue'

// How far the line being checked is, on the station's time, so it stands still while the
// station is paused: how much of its limit has passed for something to happen, or how long it
// has kept holding.
const props = defineProps<{ timing: Timing }>()
const { snapshot } = simulation
const elapsed = computed(() => Math.min(props.timing.limit, Math.max(0, (snapshot.value?.time ?? 0) - props.timing.since)))
const limit = computed(() => Number(props.timing.limit.toFixed(1)))
const text = computed(() => {
  const s = elapsed.value.toFixed(1)
  return props.timing.holds ? `Held ${s} of ${limit.value} s` : `${s} of ${limit.value} s`
})
</script>

<template>
  <div class="mt-1 flex items-center gap-2">
    <UiProgress class="min-w-8 flex-1" :value="elapsed" :max="timing.limit" :label="timing.holds ? 'How long it has held' : 'Time taken'" :text="text" />
    <span class="shrink-0 text-xs text-muted tabular-nums">{{ text }}</span>
  </div>
</template>
