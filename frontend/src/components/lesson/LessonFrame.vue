<script setup lang="ts">
import { onUnmounted, shallowRef, watch } from 'vue'
import { placeArea, showing } from '../../state/lesson'

// "Show me where": a frame round the button or the lines the step is about. It is only drawn, so
// everything stays usable, and it follows its place while the page scrolls or is resized.
const at = shallowRef<{ x: number; y: number; width: number; height: number } | null>(null)
let frame = 0
function follow() {
  const r = placeArea()
  const was = at.value
  if (!r || !r.height) at.value = null
  else if (!was || was.x !== r.x || was.y !== r.y || was.width !== r.width || was.height !== r.height) at.value = { x: r.x, y: r.y, width: r.width, height: r.height }
  frame = requestAnimationFrame(follow)
}
watch(
  showing,
  (on) => {
    cancelAnimationFrame(frame)
    at.value = null
    if (on) follow()
  },
  { immediate: true },
)
onUnmounted(() => {
  cancelAnimationFrame(frame)
  showing.value = false
})
</script>

<template>
  <div
    v-if="at"
    class="pointer-events-none fixed z-30 rounded-control border-2 border-solid border-accent-ring shadow-[0_0_0_1px_var(--t-ground),inset_0_0_0_1px_var(--t-ground)]"
    :style="{ left: `${at.x - 5}px`, top: `${at.y - 5}px`, width: `${at.width + 10}px`, height: `${at.height + 10}px` }"
    data-frame
    aria-hidden="true"
  />
</template>
