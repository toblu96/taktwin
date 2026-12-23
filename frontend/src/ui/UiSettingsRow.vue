<script setup lang="ts">
// A setting, or something to do, in a group of them (UiSettings): its name with a short hint
// below on the left, and its control on the right. The slot title adds to the name, such as a
// version or a tag, and hint takes more than plain text. What only matters at times, such as a
// problem, goes into the slot below, over the row's whole width.
defineProps<{ title: string; hint?: string }>()
</script>

<template>
  <div class="px-3.5 py-2.5">
    <div class="flex min-h-8.5 items-center gap-4">
      <div class="min-w-0 flex-1">
        <div class="flex flex-wrap items-center gap-x-2 font-medium">{{ title }}<slot name="title" /></div>
        <div v-if="hint || $slots.hint" class="text-xs wrap-anywhere text-muted"><slot name="hint">{{ hint }}</slot></div>
      </div>
      <div class="flex shrink-0 items-center gap-2"><slot /></div>
    </div>
    <div v-if="$slots.below" class="mt-1.5 flex flex-col gap-1.5"><slot name="below" /></div>
  </div>
</template>
