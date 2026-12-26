<script setup lang="ts">
import { onUnmounted, ref } from 'vue'
import UiIconButton from '../../ui/UiIconButton.vue'
import TaktwinStage from '../shell/TaktwinStage.vue'
import IconQuestion from '~icons/fluent/question-circle-20-regular'

// The top of About: Takt and Twin on the floor of a station, on the ground of the 3D view, which
// is the same in dark and light, and beside them the name and what Taktwin is. The question mark by
// the name asks for its explanation. It wears the ground's own colours, as the theme's are for the
// page. Nothing is cut off at its edge, as the sign of the angry ones reaches over it.
const emit = defineEmits<{ name: [] }>()

// Takt and Twin are no push buttons. Whoever clicks them five times in a row makes them angry for a
// moment, each time with another sign. It is a joke and does nothing else, so the page never says so,
// and it is the one place where they are angry.
const signs = [['We are not', 'push buttons!'], ['What is wrong', 'with you?'], ['This is not', 'in your task!'], ['Leave us alone!'], ['Stop! We have', 'a cycle time!']]
const sign = ref<string[]>()
let clicks = 0
let last = 0
let times = 0
let calm = 0
function poke() {
  if (sign.value) return
  const now = performance.now()
  clicks = now - last < 2500 ? clicks + 1 : 1
  last = now
  if (clicks < 5) return
  clicks = 0
  sign.value = signs[times++ % signs.length]
  calm = window.setTimeout(() => (sign.value = undefined), 5500)
}
onUnmounted(() => clearTimeout(calm))
</script>

<template>
  <div class="flex h-58 items-center rounded-card bg-view text-on-view">
    <TaktwinStage class="h-full" :mood="sign ? 'angry' : 'idle'" :sign="sign" @click="poke" />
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
