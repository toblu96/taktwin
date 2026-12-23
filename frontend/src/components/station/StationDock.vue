<script setup lang="ts">
import { computed } from 'vue'
import { useSim } from '../../state/sim'
import WidgetList from './WidgetList.vue'

// The station's own controls, such as putting workpieces in: a strip below the 3D view, as in
// the library's preview, or, without a place, all of them one group under the other, as in the
// side bar of a running station.
const props = defineProps<{ place?: 'bottom' }>()

const { scene, service } = useSim()

const widgets = computed(() => (scene.value?.docks ?? []).filter((d) => !props.place || d.place === props.place).flatMap((d) => d.widgets ?? []))

// Where workpieces go in, a line says how they come off again, where they can.
const takes = computed(() => !!service.TakeWorkpiece && widgets.value.some((w) => w.piece || w.widgets?.some((inner) => inner.piece)))
</script>

<template>
  <div v-if="widgets.length && !place" class="flex flex-col gap-4">
    <WidgetList v-for="(widget, index) in widgets" :key="index" :widgets="[widget]" inline />
    <p v-if="takes" class="m-0 text-xs text-muted">To take a workpiece off, click it in the 3D view.</p>
  </div>
  <section v-else-if="widgets.length" class="flex flex-wrap gap-x-7 gap-y-1.5 border-0 border-t border-solid border-line bg-s1 px-3 pt-1.5 pb-2">
    <div v-for="(widget, index) in widgets" :key="index" class="min-w-0">
      <WidgetList :widgets="[widget]" inline />
    </div>
    <p v-if="takes" class="m-0 self-end text-xs text-muted">To take a workpiece off, click it in the 3D view.</p>
  </section>
</template>
