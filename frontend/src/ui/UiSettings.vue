<script setup lang="ts">
import { useId } from 'vue'

// A group of settings: its name in small words, then a card with a row (UiSettingsRow) for each.
// note says something about the whole group on a line below, whose place is kept, so that a
// message that comes and goes there moves nothing.
defineProps<{ title?: string; note?: string }>()
const id = useId()
</script>

<template>
  <section class="mt-6 first:mt-0" :aria-labelledby="title ? id : undefined">
    <h3 v-if="title" :id="id" class="m-0 mb-1.5 text-xs font-semibold text-muted">{{ title }}</h3>
    <div class="flex flex-col divide-x-0 divide-y divide-solid divide-line rounded-card border border-solid border-line bg-s1"><slot /></div>
    <p v-if="note" class="m-0 mt-2 min-h-4 text-xs text-muted" role="status">{{ note }}</p>
  </section>
</template>
