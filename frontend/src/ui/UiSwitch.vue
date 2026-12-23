<script setup lang="ts">
import { computed, type Component } from 'vue'
import { Switch, SwitchThumb } from '@ui-sdk/vue/switch'
import { colorClass, type UiColor } from './color'
import { vTip } from './tip'

// A setting that is on or off, with its label beside it, or before it at the start of a row that
// it ends (trailing), as in a list of settings. Every switch has a control's square corners. Off,
// it is an outline with a grey thumb at the left; on, its track is filled and the thumb is at the
// right. The thumb slides, the colours change at once.
//
// Filled, it is grey, so that a page of settings stays quiet. color gives it another colour, with
// that colour's focus ring: amber for a mode that changes how everything runs, as the I/O test does.
//
// Given an icon, it is a switch for a toolbar: as tall as a button, and the icon in its thumb says
// what is switched: a filled one, as every switch's is, and almost black on a neutral one's white
// thumb, so that it can be read. hideLabel leaves the label to screen
// readers and the tooltip.
const props = withDefaults(defineProps<{ label: string; disabled?: boolean; trailing?: boolean; icon?: Component; hideLabel?: boolean; tip?: string; color?: UiColor }>(), {
  color: 'neutral',
  icon: undefined,
  tip: undefined,
})
const model = defineModel<boolean>({ required: true })

const on = computed(() => [colorClass[props.color], 'data-checked:bg-tone data-checked:shadow-[inset_0_0_0_1px_var(--c-edge)]'])
const thumbOn = 'data-checked:bg-on-tone data-checked:text-tone-mark'
</script>

<template>
  <label
    class="cursor-default items-center gap-2 select-none"
    :class="[disabled ? 'opacity-45' : '', trailing ? 'flex flex-row-reverse justify-between' : 'inline-flex']"
    v-tip="tip ?? (hideLabel ? label : undefined)"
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
        <component :is="props.icon" class="size-4" />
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
