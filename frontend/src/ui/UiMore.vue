<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import UiButton from './UiButton.vue'

// A text that takes two lines, until More opens the rest of it. One that is only a line longer
// shows in full, as the button would take that line. Give it a key where it goes on to a text
// about something else, which then starts closed.
const props = defineProps<{ text: string }>()

const LINES = 2
const open = ref(false)
const long = ref(false)
const text = ref<HTMLElement>()

function measure() {
  const el = text.value
  if (el) long.value = el.scrollHeight > (LINES + 1) * parseFloat(getComputedStyle(el).lineHeight) + 1
}
let sizes: ResizeObserver | undefined
onMounted(() => {
  measure()
  sizes = new ResizeObserver(measure)
  sizes.observe(text.value!)
})
onBeforeUnmount(() => sizes?.disconnect())
watch(
  () => props.text,
  () => nextTick(measure),
)
</script>

<template>
  <div>
    <p ref="text" class="m-0 text-body/5 text-muted select-text" :class="long && !open ? 'line-clamp-2' : ''">{{ props.text }}</p>
    <UiButton v-if="long" variant="ghost" size="sm" class="mt-0.5 -ml-2.25" :aria-expanded="open" @click="open = !open">{{ open ? 'Less' : 'More' }}</UiButton>
  </div>
</template>
