<script setup lang="ts">
import { vTip } from './tip'

// A button that is only an icon, from the slot. label says what it does, to a screen reader and
// as its tooltip; tip says more, written as tip.ts says. pressed is for one that stays pressed,
// such as one that shows a panel. sm is for rows and panels. The icon is 16 pixels in both.
const props = withDefaults(defineProps<{ label: string; tip?: string; size?: 'md' | 'sm'; pressed?: boolean }>(), { size: 'md', tip: undefined, pressed: undefined })
</script>

<template>
  <button
    v-tip="props.tip || label"
    type="button"
    class="t-icon-btn"
    :class="[size === 'sm' ? 't-icon-btn-sm' : '', pressed ? 't-icon-btn-pressed' : '']"
    :aria-label="label"
    :aria-pressed="pressed"
  >
    <slot />
  </button>
</template>
