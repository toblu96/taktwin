<script setup lang="ts">
import { computed } from 'vue'
import type { ListOrder } from './list'
import UiMenu, { type MenuEntry } from './UiMenu.vue'
import UiIconButton from './UiIconButton.vue'
import IconDrag from '~icons/fluent/re-order-dots-vertical-16-regular'
import IconUp from '~icons/fluent/arrow-up-20-regular'
import IconDown from '~icons/fluent/arrow-down-20-regular'
import IconCopy from '~icons/fluent/copy-20-regular'
import IconBin from '~icons/fluent/delete-16-regular'
import IconWarning from '~icons/fluent/warning-16-regular'
import { vTip } from './tip'

// A row of a list that a person writes, such as a rule, a condition or a step: every list of
// the exercise editor has the same. Its number, its fields from the slot, then a bin that
// removes it and a ⋯ menu with the rest: what the list adds (more), Move up and Move down where
// the order counts, and Duplicate where it makes sense. A row with none of these has no menu.
// Where the order counts, a grip at the start drags the row to another place in its list.
// Below the fields: what the slot below holds, such as the steps inside a repeat, the problems
// of the row, and what the slot after holds, such as how the last check went for it. A list that cannot be changed shows its rows without any of these.
// A list whose rows run one after another, as steps do, draws its numbers on a rail: circles
// joined by a line down the list, each coloured by how its row went in the last check.
// Inside another row, such as the steps of a repeat, a circle shows the row's own number, 1 or
// 2, and the whole one, 14.1, as its title.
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
    rail?: boolean
    state?: 'pending' | 'running' | 'passed' | 'failed' | null
  }>(),
  { number: undefined, order: undefined, removeLabel: 'Remove', more: () => [], problems: () => [] },
)
const emit = defineEmits<{ remove: []; duplicate: [] }>()

const shown = computed(() => (props.number === false ? '' : (props.number ?? String(props.index + 1))))
const grip = computed(() => props.editable && !!props.order)
// What is below the fields lines up with the first of them.
const indent = computed(() => (grip.value ? 24 : 0) + (shown.value ? 36 : 0))
// The rail runs from the middle of this row's circle to the middle of the next one's: past the
// row's padding and grip, and down past its border, the gap between rows and the next one's top.
const railLeft = computed(() => 8 + (grip.value ? 24 : 0) + 14 - 1)
const circle = computed(() => {
  switch (props.state) {
    case 'passed':
      return 'border-ok bg-ok text-s0'
    case 'failed':
      return 'border-danger bg-danger text-on-danger'
    case 'running':
      return 'border-focus bg-highlight text-fg'
    default:
      return 'border-control bg-s1 text-muted'
  }
})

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
  return entries
})
</script>

<template>
  <li
    class="relative rounded-card border border-solid bg-s1 px-2 py-1.5"
    :class="[order && order.over.value === index && order.dragged.value !== index ? 'border-focus' : 'border-line', order?.dragged.value === index ? 'opacity-50' : '']"
    :draggable="grip && order!.grabbed.value === index"
    @dragstart="order?.start(index, $event)"
    @dragover="order?.enter(index, $event)"
    @dragleave="order && (order.over.value = null)"
    @drop="order?.drop(index, $event)"
    @dragend="order?.end()"
  >
    <span
      v-if="rail && index < count - 1"
      class="pointer-events-none absolute top-5 -bottom-7 w-0.5"
      :class="state === 'passed' ? 'bg-ok' : 'bg-line'"
      :style="{ left: `${railLeft}px` }"
      aria-hidden="true"
    />
    <div class="flex items-start gap-2">
      <span
        v-if="grip"
        class="flex h-7 w-4 shrink-0 cursor-grab items-center text-faint hover:text-muted"
        v-tip="'Drag to move it'"
        aria-hidden="true"
        @pointerdown="order!.grabbed.value = index"
        @pointerup="order!.grabbed.value = null"
      >
        <IconDrag class="size-4" />
      </span>
      <span v-if="shown && rail" class="relative z-[1] flex h-7 w-7 shrink-0 items-center justify-center">
        <span class="box-border grid size-6 place-items-center rounded-full border border-solid font-mono text-xs" :class="circle" v-tip="shown">{{
          shown.split('.').at(-1)
        }}</span>
      </span>
      <span v-else-if="shown" class="h-7 w-7 shrink-0 font-mono text-xs leading-7 text-muted">{{ shown }}</span>
      <!-- Only the fields wrap: the number, the bin and the menu stay on the first line. -->
      <div class="flex min-h-7 min-w-0 flex-1 flex-wrap items-center gap-2">
        <slot />
      </div>
      <div v-if="$slots.end" class="flex h-7 shrink-0 items-center"><slot name="end" /></div>
      <template v-if="editable">
        <UiIconButton class="shrink-0" :label="`${removeLabel}: ${name}`" :tip="removeLabel" @click="emit('remove')">
          <IconBin />
        </UiIconButton>
        <UiMenu v-if="menu.length" :items="menu" :label="`More for ${name}`" class="shrink-0" />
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
