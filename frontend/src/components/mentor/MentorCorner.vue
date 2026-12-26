<script setup lang="ts">
import { hasFoot, openAt, type Place, type Tool } from '../../state/mentor'
import MentorCard from './MentorCard.vue'

// The mentor's card over the corner above its button, on a page without a panel at the right.
defineProps<{ place: Place; tool?: Tool }>()
</script>

<template>
  <MentorCard
    v-if="openAt === place && !hasFoot(place)"
    class="absolute right-1.5 bottom-8.5 z-20 w-82 rounded-card border border-solid border-control bg-s1 shadow-pop"
    :place="place"
    :tool="tool"
  />
</template>
