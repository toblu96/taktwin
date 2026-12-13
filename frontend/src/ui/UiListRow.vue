<script setup lang="ts">
import { computed } from 'vue'
import type { ListOrder } from './list'
import UiMenu, { type MenuEntry } from './UiMenu.vue'
import IconDrag from '~icons/fluent/re-order-dots-vertical-16-regular'
import IconUp from '~icons/fluent/arrow-up-20-regular'
import IconDown from '~icons/fluent/arrow-down-20-regular'
import IconCopy from '~icons/fluent/copy-20-regular'
import IconDelete from '~icons/fluent/delete-20-regular'
import IconBin from '~icons/fluent/delete-16-regular'
import IconWarning from '~icons/fluent/warning-16-regular'

// A row of a list that a person writes, such as a rule, a condition or a step: every list of
// the exercise editor has the same. Its number, its fields from the slot, then a bin that
// removes it and a ⋯ menu with the rest: what the list adds (more), Move up and Move down where
// the order counts, Duplicate where it makes sense, and Remove once more, for the keyboard.
// Where the order counts, a grip at the start drags the row to another place in its list.
// Below the fields: what the slot below holds, such as the steps inside a repeat, the problems
// of the row, and what the slot after holds, such as how the last check went for it. A list that cannot be changed shows its rows without any of these.
const props = withDefaults(
  defineProps<{
    index: number
    count: number
    // name says which row it is, for the labels of its buttons, such as "rule 2".
    name: string
    editable: boolean
    number?: string | false
    order?: ListOrder
    duplicable?: boolean
    removeLabel?: string
    more?: MenuEntry[]
    problems?: string[]
  }>(),
  { number: undefined, order: undefined, removeLabel: 'Remove', more: () => [], problems: () => [] },
)
const emit = defineEmits<{ remove: []; duplicate: [] }>()

const shown = computed(() => (props.number === false ? '' : (props.number ?? String(props.index + 1))))
const grip = computed(() => props.editable && !!props.order)
// What is below the fields lines up with the first of them.
const indent = computed(() => (grip.value ? 24 : 0) + (shown.value ? 36 : 0))

const menu = computed<MenuEntry[]>(() => {
  const o = props.order
  const entries: MenuEntry[] = [...props.more]
  if (entries.length && (o || props.duplicable)) entries.push({})
  if (o) {
    entries.push(
      { label: 'Move up', icon: IconUp, disabled: props.index === 0, run: () => o.move(props.index, props.index - 1) },
      { label: 'Move down', icon: IconDown, disabled: props.index === props.count - 1, run: () => o.move(props.index, props.index + 1) },
    )
  }
  if (props.duplicable) entries.push({ label: 'Duplicate', icon: IconCopy, run: () => emit('duplicate') })
  if (entries.length) entries.push({})
  entries.push({ label: props.removeLabel, icon: IconDelete, danger: true, run: () => emit('remove') })
  return entries
})
</script>

<template>
  <li
    class="rounded-card border border-solid bg-s1 px-2 py-1.5"
    :class="[order && order.over.value === index && order.dragged.value !== index ? 'border-focus' : 'border-line', order?.dragged.value === index ? 'opacity-50' : '']"
    :draggable="grip && order!.grabbed.value === index"
    @dragstart="order?.start(index, $event)"
    @dragover="order?.enter(index, $event)"
    @dragleave="order && (order.over.value = null)"
    @drop="order?.drop(index, $event)"
    @dragend="order?.end()"
  >
    <div class="flex items-start gap-2">
      <span
        v-if="grip"
        class="flex h-7 w-4 shrink-0 cursor-grab items-center text-faint hover:text-muted"
        title="Drag to move it"
        aria-hidden="true"
        @pointerdown="order!.grabbed.value = index"
        @pointerup="order!.grabbed.value = null"
      >
        <IconDrag class="size-4" />
      </span>
      <span v-if="shown" class="h-7 w-7 shrink-0 font-mono text-xs leading-7 text-muted">{{ shown }}</span>
      <!-- Only the fields wrap: the number, the bin and the menu stay on the first line. -->
      <div class="flex min-h-7 min-w-0 flex-1 flex-wrap items-center gap-2">
        <slot />
      </div>
      <div v-if="$slots.end" class="flex h-7 shrink-0 items-center"><slot name="end" /></div>
      <template v-if="editable">
        <button class="t-icon-btn shrink-0" :aria-label="`${removeLabel}: ${name}`" :title="removeLabel" @click="emit('remove')">
          <IconBin class="size-4" />
        </button>
        <UiMenu :items="menu" :label="`More for ${name}`" class="shrink-0" />
      </template>
    </div>
    <div v-if="$slots.below" class="mt-1.5" :style="{ paddingLeft: `${indent}px` }">
      <slot name="below" />
    </div>
    <ul v-if="problems.length" class="m-0 mt-1.5 list-none p-0" :style="{ paddingLeft: `${indent}px` }">
      <li v-for="(p, j) in problems" :key="j" class="flex items-start gap-1.5 text-xs text-danger"><IconWarning class="mt-px size-3.5 shrink-0" />{{ p }}</li>
    </ul>
    <div v-if="$slots.after" class="mt-1.5" :style="{ paddingLeft: `${indent}px` }">
      <slot name="after" />
    </div>
  </li>
</template>
