<script setup lang="ts">
import { onActivated, onBeforeUnmount, onDeactivated, onMounted, watch } from 'vue'
import { panelHeight } from '../../state/layout'
import { panelArrived, panelLeft, panelOpen } from '../../state/panel'
import UiPanel from '../../ui/UiPanel.vue'
import UiTabs from '../../ui/UiTabs.vue'
import UiIconButton from '../../ui/UiIconButton.vue'
import IconClose from '~icons/fluent/dismiss-16-regular'

// The panel below a page's middle, with the tabs the page has for it, such as the events of a
// running station or the problems of one being built. Each tab's content goes into the slot of
// its value. It is open or closed, and as high, on every page that has one (panel.ts); its top
// edge drags. A page in a kept-alive view counts as gone while another shows.
const props = defineProps<{ tabs: { value: string; label: string; count?: number; fill?: boolean }[] }>()

// The tab in front, which the page can choose too.
const tab = defineModel<string>('tab', { default: '' })
watch(
  () => props.tabs.map((t) => t.value),
  (values) => {
    if (!values.includes(tab.value)) tab.value = values[0] ?? ''
  },
  { immediate: true },
)

let here = false
const arrive = () => {
  if (!here) panelArrived()
  here = true
}
const leave = () => {
  if (here) panelLeft()
  here = false
}
onMounted(arrive)
onActivated(arrive)
onDeactivated(leave)
onBeforeUnmount(leave)
</script>

<template>
  <UiPanel v-if="panelOpen" v-model:size="panelHeight" class="max-h-[70vh]" edge="bottom" :min="120" :max="720" size-label="Height of the panel">
    <UiTabs v-model="tab" label="Panel" :tabs="tabs" class="h-full">
      <template #actions>
        <UiIconButton size="sm" label="Close the panel" @click="panelOpen = false"><IconClose /></UiIconButton>
      </template>
      <template v-for="t in tabs" :key="t.value" #[t.value]><slot :name="t.value" /></template>
    </UiTabs>
  </UiPanel>
</template>
