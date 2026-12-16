<script setup lang="ts">
import type { Component } from 'vue'

// A switch between two modes, drawn as the segmented controls beside it are: a pair of icons in
// an inset frame, with a rounded thumb on the mode that is on, teal for the second, so that
// editing stands out. It is one button and one Tab stop, which a click or Space flips, as a
// toggle does. Off is the first icon, on the second; the title names the mode that shows.
const props = defineProps<{ label: string; off: { icon: Component; label: string }; on: { icon: Component; label: string }; disabled?: boolean; title?: string }>()
const model = defineModel<boolean>({ required: true })
const half = 'grid w-8 place-items-center rounded-sm'
</script>

<template>
  <button
    type="button"
    role="switch"
    :aria-checked="model"
    :aria-label="label"
    :title="title ?? `${model ? props.on.label : props.off.label}: click for ${model ? props.off.label : props.on.label}`"
    :disabled="disabled"
    class="inline-flex h-7 shrink-0 cursor-default items-stretch gap-px rounded-control border-0 bg-s0 p-0.5 shadow-[inset_0_0_0_1px_var(--t-control)] disabled:opacity-45"
    @click="model = !model"
  >
    <span :class="[half, model ? 'text-muted' : 'bg-s3 text-fg shadow-[0_0_0_1px_var(--t-line),0_1px_2px_#0000002e]']"><component :is="off.icon" class="size-4" /></span>
    <span :class="[half, model ? 'bg-highlight text-fg shadow-[0_0_0_1px_var(--t-line)]' : 'text-muted']"><component :is="on.icon" class="size-4" /></span>
  </button>
</template>
