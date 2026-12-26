<script setup lang="ts">
import { Tabs, TabsList, TabsPanel, TabsTab } from '@ui-sdk/vue/tabs'

// Tabs as VS Code's panel draws them (t-tabs and t-tab in theme.css): quiet ones apart by a
// hairline, and the one in front with an edge on either side and a teal line at its foot, open
// onto the content below it and in its colour, so that the two read as one. The section's top edge
// or the line of what stands above closes it there; straight below a heading, which has no line,
// say below, and it has an edge of its own on top. A flush one has no padding. Each tab's
// content goes into the slot of its value; the slot actions sits at the end of the row, outside
// the list of tabs, for buttons such as closing a panel. A tab with fill gets the whole panel,
// without padding or scrolling, for content that keeps a part of itself still while the rest
// scrolls, such as the heading of a table.
defineProps<{ tabs: { value: string; label: string; count?: number; fill?: boolean }[]; label: string; flush?: boolean; below?: boolean }>()
const model = defineModel<string>({ required: true })
</script>

<template>
  <Tabs v-model:value="model" class="flex min-h-0 flex-col">
    <div class="t-tabs" :class="{ 't-tabs-below': below }">
      <TabsList :aria-label="label" class="flex min-w-0 flex-1 items-stretch">
        <TabsTab v-for="t in tabs" :key="t.value" :value="t.value" :data-place="t.value" class="t-tab focus-visible:-outline-offset-2">
          {{ t.label }}
          <span v-if="t.count" class="rounded-full bg-s3 px-1.5 text-2xs leading-4 text-muted">{{ t.count }}</span>
        </TabsTab>
      </TabsList>
      <div v-if="$slots.actions" class="flex items-center gap-0.5 px-1.5"><slot name="actions" /></div>
    </div>
    <TabsPanel
      v-for="t in tabs"
      :key="t.value"
      :value="t.value"
      :class="[flush || t.fill ? 'p-0' : 'p-3', t.fill ? 'flex flex-col overflow-hidden' : 'overflow-auto']"
      class="min-h-0 flex-1 focus-visible:-outline-offset-2"
    >
      <slot :name="t.value" />
    </TabsPanel>
  </Tabs>
</template>
