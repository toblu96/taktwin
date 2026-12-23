<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch, type Component } from 'vue'
import { vTip } from './tip'

// A row of options where exactly one is on, such as All, Stations and Exercises, with an indicator
// that slides to it. Each option is a button of its own, pressed or not, so Tab reaches every one
// of them, rather than the one stop with arrow keys of a radio group. They lie in a field
// like a text field's, and the one chosen has the grey of a selected row. The edge is an inset
// shadow rather than a border, so that the indicator lines up with the options to the pixel.
// With hide-labels only the icons show, and each label is its tooltip.
const props = // An option may count what it shows, as a plain number after its label.
  defineProps<{ options: { value: string; label: string; icon?: Component; disabled?: boolean; title?: string; count?: number }[]; label: string; hideLabels?: boolean }>()
const model = defineModel<string>({ required: true })

// Where the indicator sits: under the pressed button, measured whenever it or the sizes change.
// It is measured to the fraction of a pixel, as the labels' widths are: offsetLeft and
// offsetWidth round, which can push the indicator of the last option over the frame.
const root = ref<HTMLElement | null>(null)
const box = ref<{ left: number; width: number } | null>(null)
function measure() {
  const on = root.value?.querySelector<HTMLElement>('[aria-pressed="true"]')
  const frame = root.value?.getBoundingClientRect()
  const rect = on?.getBoundingClientRect()
  box.value = frame && rect ? { left: rect.left - frame.left, width: rect.width } : null
}
let sizes: ResizeObserver | undefined
onMounted(() => {
  measure()
  sizes = new ResizeObserver(measure)
  if (root.value) sizes.observe(root.value)
})
onBeforeUnmount(() => sizes?.disconnect())
watch([model, () => props.options], () => nextTick(measure), { deep: true })
</script>

<template>
  <div
    ref="root"
    role="group"
    :aria-label="label"
    class="relative isolate inline-flex h-7 items-stretch gap-0.5 rounded-control bg-s0 p-0.75 shadow-[inset_0_0_0_1px_var(--t-control)]"
  >
    <span v-if="box" class="absolute inset-y-0.75 rounded-sm bg-highlight transition-[left,width] duration-150" :style="{ left: `${box.left}px`, width: `${box.width}px` }" />
    <button
      v-for="o in options"
      :key="o.value"
      type="button"
      :aria-pressed="model === o.value"
      :disabled="o.disabled"
      v-tip="o.title ?? (hideLabels ? o.label : undefined)"
      class="relative z-10 inline-flex h-full cursor-default items-center gap-1.5 rounded-sm border-0 bg-transparent py-0 text-body leading-none select-none focus-visible:-outline-offset-2 disabled:opacity-45"
      :class="[hideLabels ? 'px-2' : 'px-3', model === o.value ? 'text-fg' : 'text-muted enabled:hover:bg-hover enabled:hover:text-fg']"
      @click="model = o.value"
    >
      <component :is="o.icon" v-if="o.icon" class="size-4" />
      <span :class="{ 'sr-only': hideLabels }">{{ o.label }}</span>
      <span v-if="o.count !== undefined" class="text-xs leading-none tabular-nums">{{ o.count }}</span>
    </button>
  </div>
</template>
