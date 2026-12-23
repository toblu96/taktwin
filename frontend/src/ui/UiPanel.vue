<script setup lang="ts">
import UiSash from './UiSash.vue'

// A section of a page: a rounded surface that stands on the ground with a gap of 6px around it,
// as every page and the program editor are laid out. It is as large as its neighbours leave it,
// unless it lies at an edge of the page: then it has a size, kept by its owner, and the gap beside
// it drags; or it fits what is in it. joined makes it one section with what is on that side, such as
// a side bar with the main menu to its left, a hairline between the two. What is inside is cut off at its corners, so a control at its
// very edge draws its focus ring inside. as names its element, such as aside or main.
withDefaults(defineProps<{ as?: string; edge?: 'left' | 'right' | 'bottom'; min?: number; max?: number; sizeLabel?: string; joined?: 'left' | 'right'; fit?: boolean }>(), {
  as: 'div',
  min: 180,
  max: 560,
})
const size = defineModel<number>('size')
</script>

<template>
  <component
    :is="as"
    class="relative flex min-h-0 min-w-0 flex-col border-solid border-line bg-s0"
    :class="[
      joined === 'left' ? 'rounded-r-card border-0 border-y border-r' : joined === 'right' ? 'rounded-l-card border' : 'rounded-card border',
      size === undefined && !fit ? 'flex-1' : 'shrink-0',
    ]"
    :style="size === undefined ? undefined : { [edge === 'bottom' ? 'height' : 'width']: `${size}px` }"
  >
    <div
      class="flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden"
      :class="joined === 'left' ? 'rounded-r-card-fill' : joined === 'right' ? 'rounded-l-card-fill' : 'rounded-card-fill'"
    >
      <slot />
    </div>
    <UiSash v-if="edge && size !== undefined" v-model="size" :side="edge" :min="min" :max="max" :label="sizeLabel ?? 'Size'" />
  </component>
</template>
