<script setup lang="ts">
import { computed } from 'vue'
import { colorClass, type UiColor } from './color'

// How far something that takes a known time or number of steps is, as a thin bar that fills
// from the left. Its label is for screen readers; what people read stands beside it.
const props = withDefaults(defineProps<{ value: number; max: number; label: string; text?: string; color?: UiColor }>(), { color: 'neutral', text: undefined })
const part = computed(() => (props.max > 0 ? Math.min(1, Math.max(0, props.value / props.max)) : 0))
</script>

<template>
  <div
    class="h-1 overflow-hidden rounded-full bg-s3"
    role="progressbar"
    :aria-label="label"
    aria-valuemin="0"
    aria-valuemax="100"
    :aria-valuenow="Math.round(part * 100)"
    :aria-valuetext="text"
  >
    <div class="h-full rounded-full bg-tone" :class="colorClass[color]" :style="{ width: `${part * 100}%` }" />
  </div>
</template>
