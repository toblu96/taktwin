<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from 'vue'
import { mount, type Mood } from '../../../../branding/mascot/mascot.js'

// Takt and Twin in one of their moods. They move once and then stand still, unless the mood loops,
// and are a still picture for those who ask for less motion. They have no plate: on a page of the app
// they cast a shadow (ground), on the stage (TaktwinStage) the floor is drawn. The angry ones can hold
// up a sign. What a mood means and where the mascot may be is in branding/README.md. It is
// decoration: say the state in words. A click goes to what is behind it, as the drawing is replaced
// with every picture, and a click that begins on one and ends on the next would be lost.
const props = withDefaults(defineProps<{ mood?: Mood; sign?: string[]; loops?: boolean; ground?: boolean }>(), { mood: 'idle' })
const el = ref<HTMLElement | null>(null)
let mascot: ReturnType<typeof mount> | undefined
onMounted(() => (mascot = mount(el.value!, { mood: props.mood, sign: props.sign, loops: props.loops, ground: props.ground })))
onUnmounted(() => mascot?.stop())
watch(
  () => [props.mood, props.sign] as const,
  ([mood, sign]) => mascot?.set(mood, sign),
)
</script>

<template><div ref="el" class="pointer-events-none" aria-hidden="true" /></template>
