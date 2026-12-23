<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from 'vue'
import { mount, type Mood } from '../../../../branding/mascot/mascot.js'

// Takt and Twin, moving in one of their moods, or still for those who ask for less motion. It has
// no plate, so it stands on the logo's plate colour or on the stage (TaktwinStage). What a mood means
// and where the mascot may be is in branding/README.md. It is decoration: say the state in words.
const props = withDefaults(defineProps<{ mood?: Mood }>(), { mood: 'idle' })
const el = ref<HTMLElement | null>(null)
let mascot: ReturnType<typeof mount> | undefined
onMounted(() => (mascot = mount(el.value!, { mood: props.mood })))
onUnmounted(() => mascot?.stop())
watch(
  () => props.mood,
  (mood) => mascot?.set(mood),
)
</script>

<template><div ref="el" aria-hidden="true" /></template>
