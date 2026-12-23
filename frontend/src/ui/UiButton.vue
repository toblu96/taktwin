<script setup lang="ts">
import { computed } from 'vue'
import { colorClass, type UiColor } from './color'
import { vTip } from './tip'

// A button with a text, and an icon before it in the slot if there is one. Neutral, it has an
// outline. color fills it: amber for the one main action of a page or dialog, red for one that
// loses something. variant says otherwise: outline for a red button among others that are not
// asked about yet, ghost for one that is only text until pointed at. sm is for rows and panels.
// tip is its tooltip, written as tip.ts says.
const props = withDefaults(defineProps<{ color?: UiColor; variant?: 'solid' | 'outline' | 'ghost'; size?: 'md' | 'sm'; type?: 'button' | 'submit'; tip?: string }>(), {
  color: 'neutral',
  size: 'md',
  type: 'button',
  variant: undefined,
  tip: undefined,
})
const look = computed(() => props.variant ?? (props.color === 'neutral' ? 'outline' : 'solid'))
</script>

<template>
  <button v-tip="tip" :type="type" class="t-btn" :class="[colorClass[color], `t-btn-${look}`, size === 'sm' ? 't-btn-sm' : '']"><slot /></button>
</template>
