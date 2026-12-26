<script setup lang="ts">
import type { Component } from 'vue'

// What stands where there is nothing yet, or nothing was found: a sentence saying what goes here,
// in the slot, and in the slot action a button that is the next step. In a panel or a list it is
// one quiet line. With a title it is large, in the middle of a page, with an icon above it, or a
// picture of its own in the slot picture.
defineProps<{ title?: string; icon?: Component }>()
</script>

<template>
  <div v-if="title" class="flex flex-col items-center gap-1 px-4 py-10 text-center" role="status">
    <slot name="picture"><component :is="icon" v-if="icon" class="mb-1.5 size-10 text-faint" /></slot>
    <p class="m-0 text-title font-semibold text-fg">{{ title }}</p>
    <p class="m-0 max-w-[56ch] text-balance text-muted"><slot /></p>
    <div v-if="$slots.action" class="mt-3 flex gap-2"><slot name="action" /></div>
  </div>
  <div v-else class="flex flex-wrap items-center gap-x-2 gap-y-1 text-muted">
    <span><slot /></span>
    <slot name="action" />
  </div>
</template>
