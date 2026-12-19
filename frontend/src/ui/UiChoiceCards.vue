<script setup lang="ts">
import type { Component } from 'vue'

// One of a few, each as a card that says in a line what it is, such as the kind of a new POU.
// Each card is a button of its own, pressed or not, so Tab reaches every one of them, as in
// UiSegmented. The one chosen has the highlight and a filled dot.
defineProps<{ options: { value: string; label: string; description?: string; icon?: Component }[]; label: string }>()
const model = defineModel<string>({ required: true })
</script>

<template>
  <div role="group" :aria-label="label" class="flex flex-col gap-1.5">
    <button
      v-for="o in options"
      :key="o.value"
      type="button"
      :aria-pressed="model === o.value"
      class="flex cursor-default items-start gap-2.5 rounded-card border border-solid px-3 py-2 text-left"
      :class="model === o.value ? 'border-focus bg-highlight text-fg' : 'border-line bg-s1 text-fg hover:bg-hover'"
      @click="model = o.value"
    >
      <span class="mt-0.5 size-3.5 shrink-0 rounded-full border-solid" :class="model === o.value ? 'border-4 border-focus' : 'border-[1.5px] border-control'" aria-hidden="true" />
      <span class="flex min-w-0 flex-1 flex-col gap-0.5">
        <span class="flex items-center gap-1.5 text-[13px] font-medium"><component :is="o.icon" v-if="o.icon" class="size-4 text-muted" />{{ o.label }}</span>
        <span v-if="o.description" class="text-xs leading-snug" :class="model === o.value ? 'text-fg/80' : 'text-muted'">{{ o.description }}</span>
      </span>
    </button>
  </div>
</template>
