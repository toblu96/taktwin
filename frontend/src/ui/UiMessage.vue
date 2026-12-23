<script setup lang="ts">
import { computed } from 'vue'
import { colorClass, type UiColor } from './color'
import UiIconButton from './UiIconButton.vue'
import IconError from '~icons/fluent/error-circle-16-filled'
import IconWarning from '~icons/fluent/warning-16-filled'
import IconInfo from '~icons/fluent/info-16-filled'
import IconClose from '~icons/fluent/dismiss-16-regular'

// What has to be said where it happened: red for what failed, amber to take note of, neutral for
// a hint. The text stays in the colour of text, so that it reads well; the icon and the edge have
// the colour. A box stands in a page, a strip lies across the top of a panel, and a line is short
// and stands under the field or button it is about, in the colour itself. floating is a box over a
// picture, such as the 3D view. A button to do something about it goes into the slot action, and
// dismissable adds one that puts it away.
const props = withDefaults(defineProps<{ color?: Exclude<UiColor, 'teal'>; shape?: 'box' | 'strip' | 'line'; floating?: boolean; dismissable?: boolean }>(), {
  color: 'red',
  shape: 'box',
})
const emit = defineEmits<{ dismiss: [] }>()
const icon = computed(() => ({ red: IconError, amber: IconWarning, neutral: IconInfo })[props.color])
const look = computed(() => {
  if (props.shape === 'line') return 'gap-1.5 text-xs text-tone-ink'
  if (props.shape === 'strip') return 'shrink-0 gap-2 border-0 border-b border-solid border-tone-edge/45 bg-tone-soft px-3 py-2 text-fg'
  return ['gap-2 rounded-card border border-solid border-tone-edge/45 py-1.5 pr-1.5 pl-2.5 text-fg', props.floating ? 'bg-s2 shadow-pop' : 'bg-tone-soft']
})
</script>

<template>
  <div class="flex items-start" :class="[colorClass[color], look]" :role="color === 'red' ? 'alert' : undefined">
    <component :is="icon" class="size-4 shrink-0 text-tone-ink" :class="shape === 'box' ? 'mt-1' : shape === 'strip' ? 'mt-px' : ''" />
    <div class="min-w-0 flex-1 wrap-anywhere select-text" :class="shape === 'box' ? 'py-0.5 pr-1' : ''"><slot /></div>
    <slot name="action" />
    <UiIconButton v-if="dismissable" class="shrink-0" size="sm" label="Dismiss" @click="emit('dismiss')"><IconClose /></UiIconButton>
  </div>
</template>
