<script setup lang="ts">
// The heading of a panel, the same height in every one, so that the headings of neighbours line
// up with each other and with a row of tabs. It names what the panel is, in small capitals, or,
// as a thing, what is selected and shown in it, by its own name. note says more about that thing
// on a line below; before and actions take small buttons, such as back and close.
withDefaults(defineProps<{ title: string; as?: string; thing?: boolean; tip?: string }>(), { as: 'h2' })
</script>

<template>
  <header class="shrink-0">
    <div class="flex h-9 items-center gap-1 pr-1.5" :class="$slots.before ? 'pl-1.5' : 'pl-3'">
      <slot name="before" />
      <component :is="as" v-tip="tip" class="m-0 min-w-0 flex-1 truncate" :class="thing ? 'text-body font-semibold' : 't-section-title'">{{ title }}</component>
      <slot name="actions" />
    </div>
    <div v-if="$slots.note" class="-mt-1.5 truncate px-3 pb-2 text-xs text-muted"><slot name="note" /></div>
  </header>
</template>
