<script setup lang="ts">
import { computed, type Component } from 'vue'
import { Switch, SwitchThumb } from '@ui-sdk/vue/switch'

// A setting that is on or off, with its label beside it, or before it at the start of a row that
// it ends (trailing), as in a list of settings. Every switch has a control's square corners. Off,
// its thumb is grey at the left; on, the thumb is teal at the right, on the tint and with the edge
// that a selected row has, so that what is on and what is chosen look alike. The thumb slides, the
// colours change at once.
//
// Given an icon, it is a switch for a toolbar, such as the I/O test's: as tall as a button, and
// the icon in its thumb says what is switched: a filled one, as every switch's is, dark on the
// thumb in the dark theme and white in the light one. hideLabel leaves the label to screen readers and
// the tooltip. accent makes it amber while on, with an amber focus ring, for a mode that changes
// how everything runs, as the I/O test does.
const props = defineProps<{ label: string; disabled?: boolean; trailing?: boolean; icon?: Component; hideLabel?: boolean; title?: string; accent?: boolean }>()
const model = defineModel<boolean>({ required: true })

// What on looks like: the track tinted and edged, the thumb in the colour itself. Amber's edge and
// thumb are the ring's amber, which is dark enough on a light page.
const on = computed(() =>
  props.accent
    ? '[--t-ring-color:var(--t-accent-ring)] data-checked:bg-accent-soft data-checked:shadow-[inset_0_0_0_1px_var(--t-accent-ring)]'
    : 'data-checked:bg-highlight data-checked:shadow-[inset_0_0_0_1px_var(--t-focus)]',
)
const thumbOn = computed(() => (props.accent ? 'data-checked:bg-accent-ring' : 'data-checked:bg-focus'))
</script>

<template>
  <label
    class="cursor-default items-center gap-2 select-none"
    :class="[disabled ? 'opacity-45' : '', trailing ? 'flex flex-row-reverse justify-between' : 'inline-flex']"
    :title="title ?? (hideLabel ? label : undefined)"
  >
    <Switch
      v-if="props.icon"
      v-model="model"
      :disabled="disabled"
      class="relative inline-flex h-7 w-12 shrink-0 cursor-default items-center rounded-control border-0 bg-s0 p-0 shadow-[inset_0_0_0_1px_var(--t-control)]"
      :class="on"
    >
      <SwitchThumb
        class="grid size-5.5 translate-x-0.75 place-items-center rounded-[4px] bg-muted text-s0 transition-transform duration-100 data-checked:translate-x-5.75"
        :class="thumbOn"
      >
        <component :is="props.icon" class="size-3.5" />
      </SwitchThumb>
    </Switch>
    <Switch
      v-else
      v-model="model"
      :disabled="disabled"
      class="relative inline-flex h-5 w-9 shrink-0 cursor-default items-center rounded-[5px] border-0 bg-s0 p-0 shadow-[inset_0_0_0_1px_var(--t-control)]"
      :class="on"
    >
      <SwitchThumb class="block size-3.5 translate-x-0.75 rounded-[3px] bg-muted transition-transform duration-100 data-checked:translate-x-4.75" :class="thumbOn" />
    </Switch>
    <span :class="{ 'sr-only': hideLabel, 'text-muted': props.icon && !model }">{{ label }}</span>
  </label>
</template>
