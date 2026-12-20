<script setup lang="ts">
import { Tabs, TabsList, TabsPanel, TabsTab } from '@ui-sdk/vue/tabs'

// Tabs as VS Code's panel draws them (t-tab in theme.css): quiet ones apart by a hairline, and
// the one in front outlined with a teal line at its foot, in the colour of the content below it,
// so that the two read as one: s0 for a panel of its own, or the surface around it for a flush
// one, which has no padding and keeps that surface, as in a side bar. Each tab's content goes
// into the slot of its value; the slot actions sits at the end of the row, outside the list of
// tabs, for buttons such as closing a panel.
defineProps<{ tabs: { value: string; label: string; count?: number }[]; label: string; flush?: boolean }>()
const model = defineModel<string>({ required: true })
</script>

<template>
  <Tabs v-model:value="model" class="flex min-h-0 flex-col" :style="flush ? { '--t-tab-bg': 'transparent' } : undefined">
    <div class="flex h-9 shrink-0 items-end border-0 border-b border-solid border-line px-1.5">
      <TabsList :aria-label="label" class="flex h-full min-w-0 flex-1 items-end">
        <TabsTab v-for="t in tabs" :key="t.value" :value="t.value" class="t-tab focus-visible:-outline-offset-2">
          {{ t.label }}
          <span v-if="t.count" class="rounded-full bg-s3 px-1.5 text-[11px] leading-4 text-muted">{{ t.count }}</span>
        </TabsTab>
      </TabsList>
      <div v-if="$slots.actions" class="flex h-full items-center gap-0.5 pl-2"><slot name="actions" /></div>
    </div>
    <TabsPanel
      v-for="t in tabs"
      :key="t.value"
      :value="t.value"
      :class="flush ? 'bg-transparent p-0' : 'bg-s0 p-3'"
      class="min-h-0 flex-1 overflow-auto focus-visible:-outline-offset-2"
    >
      <slot :name="t.value" />
    </TabsPanel>
  </Tabs>
</template>
