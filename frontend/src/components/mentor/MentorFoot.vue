<script setup lang="ts">
import { onActivated, onDeactivated, onMounted, onUnmounted } from 'vue'
import { footArrived, footLeft, openAt, type Place, type Tool } from '../../state/mentor'
import MentorCard from './MentorCard.vue'

// The foot of a panel at the right, where the mentor's card stands while it is open: what is above
// it gets shorter, and nothing is covered. It belongs to the panel, whatever the panel shows. The
// simulation's page is kept while another shows, so it counts only while it is on the screen.
const props = defineProps<{ place: Place; tool?: Tool }>()
let here = false
function arrive() {
  if (!here) footArrived(props.place)
  here = true
}
function leave() {
  if (here) footLeft(props.place)
  here = false
}
onMounted(arrive)
onActivated(arrive)
onDeactivated(leave)
onUnmounted(leave)
</script>

<template>
  <MentorCard v-if="openAt === place" class="relative shrink-0 border-0 border-t border-solid border-line" :place="place" :tool="tool" />
</template>
