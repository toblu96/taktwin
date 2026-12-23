<script setup lang="ts">
import { colorClass, type UiColor } from './color'

// A word or two that say what something is, such as Exercise, on a tint of its colour. solid gives
// it a ground of its own, for a tag that lies on a picture.
withDefaults(defineProps<{ color?: UiColor; solid?: boolean }>(), { color: 'neutral' })
</script>

<template>
  <span class="inline-block shrink-0 rounded-sm px-1.5 text-2xs leading-4.5 font-medium" :class="[colorClass[color], solid ? 'bg-s2 text-fg' : 'bg-tone-soft text-tone-ink']"
    ><slot
  /></span>
</template>
