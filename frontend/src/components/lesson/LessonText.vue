<script setup lang="ts">
// A sentence of a lesson, whose names of the program stand in `backticks` in its file.
defineProps<{ text: string; as?: string }>()
</script>

<template>
  <component :is="as ?? 'span'"
    ><template v-for="(part, i) in text.split('`')" :key="i"
      ><code v-if="i % 2" class="font-mono text-fg">{{ part }}</code><template v-else>{{ part }}</template></template
    ></component
  >
</template>
