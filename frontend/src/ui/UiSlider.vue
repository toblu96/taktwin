<script setup lang="ts">
import { computed } from 'vue'
import { Slider, SliderControl, SliderIndicator, SliderThumb, SliderTrack } from '@ui-sdk/vue/slider'

// A place between two ends to drag or step to with the arrow keys, such as a moment of a recording:
// a track that is filled up to it, and a square thumb as a switch has. What it stands at is
// written beside it, and text words it for screen readers.
const props = withDefaults(defineProps<{ min?: number; max: number; step?: number; label: string; text?: (value: number) => string; disabled?: boolean }>(), {
  min: 0,
  step: 1,
  text: undefined,
})
const model = defineModel<number>({ required: true })
const value = computed({ get: () => Math.min(props.max, Math.max(props.min, model.value)), set: (v: number) => (model.value = v) })
</script>

<template>
  <Slider
    v-model:value="value"
    :min="min"
    :max="Math.max(max, min + step)"
    :step="step"
    :format="text"
    :disabled="disabled"
    class="flex min-w-0 items-center data-disabled:opacity-45"
  >
    <SliderControl class="flex h-7 w-full touch-none items-center px-1.75">
      <SliderTrack class="relative h-1 w-full rounded-full bg-s3">
        <SliderIndicator class="absolute h-full rounded-full bg-control" />
        <SliderThumb
          :aria-label="label"
          class="absolute top-1/2 size-3.5 rounded-[3px] bg-muted outline-offset-2 hover:bg-fg has-focus-visible:outline-2 has-focus-visible:outline-focus"
        />
      </SliderTrack>
    </SliderControl>
  </Slider>
</template>
