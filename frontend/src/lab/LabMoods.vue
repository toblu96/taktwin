<script setup lang="ts">
import { ref } from 'vue'
import { MOODS, type Mood } from '../../../branding/mascot/mascot.js'
import TaktwinMascot from '../components/shell/TaktwinMascot.vue'
import UiButton from '../ui/UiButton.vue'

// Every mood of Takt and Twin with what it means, as branding/README.md has it.
const moods = Object.entries(MOODS) as [Mood, string][]
const played = ref(0)
</script>

<template>
  <section>
    <div class="mb-2 flex items-center gap-3">
      <h2 class="t-section-title mb-0">Takt and Twin</h2>
      <UiButton size="sm" @click="played++">Play again</UiButton>
    </div>
    <ul class="m-0 grid list-none grid-cols-4 gap-x-3 gap-y-4 p-0">
      <li v-for="[mood, meaning] in moods" :key="mood" class="flex flex-col items-center text-center">
        <TaktwinMascot :key="played" :mood="mood" :sign="mood === 'angry' ? ['Leave us alone!'] : undefined" ground class="w-28" />
        <span class="font-semibold">{{ mood }}</span>
        <span class="max-w-48 text-xs text-balance text-muted">{{ meaning }}</span>
      </li>
    </ul>
  </section>
</template>
