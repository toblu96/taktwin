<script setup lang="ts">
import { nextTick, reactive, ref, type Component } from 'vue'
import IconChevron from '~icons/fluent/chevron-right-12-regular'
import UiMenu, { type MenuEntry } from './UiMenu.vue'

// A tree as VS Code's explorer draws one: rows indented by depth, a chevron on those that open,
// an icon and a name, the selected row in the highlight, with headings between them, and
// sections that set apart what belongs together, such as the collections of the library: a
// section's bar stays at the top while its rows scroll, and opens and closes them. Each row is
// a button of its own; Up and Down go through the rows, Right opens one and Left closes it or
// goes to its parent. Clicking the chevron only opens or closes; clicking the row selects it.
// A row being renamed has a field in place of its name, as VS Code's has: Enter or leaving it
// renames, Esc keeps the name, and a problem with the name shows below it. A row can have buttons
// of its own and a ⋯ menu, for what is done with it, such as a PLC's New POU.
export type TreeRow = {
  key: string
  label: string
  depth?: number
  icon?: Component
  // Whether the row opens, and whether it is open now.
  children?: boolean
  open?: boolean
  selected?: boolean
  // The row above it, which Left goes to.
  parent?: string
  title?: string
  count?: number
  // A word or two after the name, quieter, such as a node's type.
  hint?: string
  danger?: boolean
  strong?: boolean
  // Greyed, for a row there is less to do with, such as a PLC whose program is elsewhere.
  quiet?: boolean
  // A lamp before the name, by its colour class, such as bg-ok for a PLC that runs.
  lamp?: string
  // Whether its name is being changed, in a field, and what is wrong with the name typed.
  editing?: boolean
  problem?: string
  // Buttons at its end, and a menu of more, which show while the pointer or the focus is on it,
  // over its hint and the end of its name, as VS Code's explorer shows them: under the pointer,
  // with the keyboard's focus in the row, or while its menu is open, and not once a click has
  // left the focus on one of them. They stand on the
  // tree's surface, --t-tree-bg where that is not s0.
  actions?: TreeAction[]
  menu?: MenuEntry[]
  menuLabel?: string
}
export type TreeAction = { label: string; icon: Component; run: () => void; disabled?: boolean }
export type TreeHeading = { key: string; heading: string; count?: number; depth?: number }
export type TreeSection = { key: string; section: string; open: boolean; count?: number }
type Item = TreeRow | TreeHeading | TreeSection

defineProps<{ items: Item[]; label: string }>()
const emit = defineEmits<{ select: [key: string]; toggle: [key: string, open: boolean]; rename: [key: string, to: string]; cancel: [key: string]; dblclick: [key: string] }>()

// The field of a row being renamed takes the focus with its name selected, as it appears. Enter
// renames, and so does the focus leaving it, unless Enter or Esc has answered already.
let answered = false
// What is typed in each field, which a problem shown with it leaves as it is.
const typed = reactive<Record<string, string>>({})
const draft = (row: TreeRow) => typed[row.key] ?? row.label
function field(el: unknown) {
  if (!(el instanceof HTMLInputElement) || el.dataset.ready) return
  el.dataset.ready = '1'
  answered = false
  delete typed[el.dataset.key ?? '']
  void nextTick(() => {
    el.focus()
    el.select()
  })
}
function answer(key: string, to: string | null, leaving = false) {
  if (leaving && answered) return
  answered = true
  if (to === null) emit('cancel', key)
  else emit('rename', key, to)
}

const root = ref<HTMLElement | null>(null)
const rows = () => Array.from(root.value?.querySelectorAll<HTMLElement>('[data-row]') ?? [])

function key(e: KeyboardEvent, row: TreeRow | TreeSection) {
  const all = rows()
  const here = all.indexOf(e.currentTarget as HTMLElement)
  const focus = (i: number) => all[Math.max(0, Math.min(all.length - 1, i))]?.focus()
  if (e.key === 'ArrowDown') focus(here + 1)
  else if (e.key === 'ArrowUp') focus(here - 1)
  else if (e.key === 'Home') focus(0)
  else if (e.key === 'End') focus(all.length - 1)
  else if (e.key === 'ArrowRight' && opens(row) && !row.open) emit('toggle', row.key, true)
  else if (e.key === 'ArrowLeft' && opens(row) && row.open) emit('toggle', row.key, false)
  else if (e.key === 'ArrowLeft' && 'parent' in row && row.parent !== undefined) {
    const parent = row.parent
    void nextTick(() => all.find((el) => el.dataset.row === parent)?.focus())
  } else return
  e.preventDefault()
}

const hasActions = (row: TreeRow) => !!row.actions?.length || !!row.menu?.length
const isRow = (item: Item): item is TreeRow => 'label' in item
const isSection = (item: Item): item is TreeSection => 'section' in item
const opens = (row: TreeRow | TreeSection) => isSection(row) || !!row.children
const indent = (depth = 0) => ({ paddingLeft: `${4 + depth * 16}px` })
</script>

<template>
  <nav ref="root" :aria-label="label">
    <template v-for="(item, i) in items" :key="item.key">
      <button
        v-if="isSection(item)"
        :data-row="item.key"
        class="sticky top-0 z-10 -mx-1.5 flex h-7 w-[calc(100%+0.75rem)] cursor-default items-center gap-1.5 border-0 border-solid border-line bg-s1 px-2 text-left text-2xs font-semibold tracking-wide text-muted uppercase hover:text-fg focus-visible:-outline-offset-2"
        :class="i > 0 ? 'mt-2 border-t' : ''"
        :aria-expanded="item.open"
        @click="emit('toggle', item.key, !item.open)"
        @keydown="key($event, item)"
      >
        <IconChevron class="size-3 shrink-0" :class="item.open ? 'rotate-90' : ''" />
        <span class="min-w-0 flex-1 truncate">{{ item.section }}</span>
        <span v-if="item.count !== undefined" class="shrink-0 font-normal tracking-normal text-faint">{{ item.count }}</span>
      </button>
      <div v-else-if="isRow(item) && item.editing" :data-row="item.key" class="flex flex-col gap-1 py-0.5 pr-1" :style="indent(item.depth)">
        <span class="flex h-6 min-w-0 items-center gap-1.5">
          <span class="size-4 shrink-0" aria-hidden="true" />
          <component :is="item.icon" v-if="item.icon" class="size-4 shrink-0 text-muted" />
          <input
            :ref="field"
            class="t-input h-6 min-w-0 flex-1 px-1.5 font-mono text-body"
            :class="item.problem ? 'border-danger' : ''"
            :value="draft(item)"
            :data-key="item.key"
            spellcheck="false"
            :aria-label="`New name of ${item.label}`"
            :aria-invalid="!!item.problem"
            @input="
              (e: Event) => {
                typed[item.key] = (e.target as HTMLInputElement).value
                answered = false
              }
            "
            @keydown.enter.prevent="answer(item.key, ($event.target as HTMLInputElement).value)"
            @keydown.esc.stop.prevent="answer(item.key, null)"
            @blur="answer(item.key, ($event.target as HTMLInputElement).value, true)"
          />
        </span>
        <span v-if="item.problem" role="alert" class="ml-5.5 rounded-sm bg-s2 px-1.5 py-1 text-xs text-danger">{{ item.problem }}</span>
      </div>
      <div v-else-if="isRow(item)" class="group/row relative">
        <button
          :data-row="item.key"
          class="flex h-7 w-full min-w-0 cursor-default items-center gap-1.5 rounded-[5px] border-0 pr-2 text-left focus-visible:-outline-offset-2"
          :class="[
            item.selected ? 't-selected' : 'bg-transparent group-hover/row:bg-hover',
            hasActions(item) && !item.selected ? 'group-has-focus-visible/row:bg-hover' : '',
            item.danger ? 'text-danger' : item.quiet && !item.selected ? 'text-muted' : 'text-fg',
          ]"
          :style="indent(item.depth)"
          :title="item.title"
          :aria-current="item.selected ? 'true' : undefined"
          :aria-expanded="item.children ? !!item.open : undefined"
          @click="emit('select', item.key)"
          @dblclick="emit('dblclick', item.key)"
          @keydown="key($event, item)"
        >
          <span
            class="-my-1 grid size-4 shrink-0 place-items-center rounded-sm text-faint hover:text-fg"
            :class="item.children ? '' : 'invisible'"
            aria-hidden="true"
            @click.stop="emit('toggle', item.key, !item.open)"
          >
            <IconChevron class="size-3" :class="item.open ? 'rotate-90' : ''" />
          </span>
          <span v-if="item.lamp" class="mx-1 size-2 shrink-0 rounded-full" :class="item.lamp" aria-hidden="true" />
          <component :is="item.icon" v-if="item.icon" class="size-4 shrink-0" :class="item.danger ? '' : 'text-muted'" />
          <span class="min-w-0 flex-1 truncate" :class="item.strong ? 'font-medium' : ''">{{ item.label }}</span>
          <span
            v-if="item.hint"
            class="shrink-0 font-mono text-2xs"
            :class="[item.selected ? 'text-fg/80' : 'text-muted', hasActions(item) ? 'group-hover/row:invisible group-has-focus-visible/row:invisible' : '']"
            >{{ item.hint }}</span
          >
          <span v-if="item.count !== undefined" class="shrink-0 text-xs text-faint">{{ item.count }}</span>
        </button>
        <span
          v-if="hasActions(item)"
          class="absolute inset-y-0.5 right-1 flex items-center gap-0.5 rounded-r-[5px] pl-1 opacity-0 group-hover/row:opacity-100 group-has-focus-visible/row:opacity-100 has-data-open:opacity-100"
          :style="{ background: item.selected ? 'var(--t-highlight)' : 'linear-gradient(var(--t-hover), var(--t-hover)), var(--t-tree-bg, var(--t-s0))' }"
        >
          <button
            v-for="a in item.actions"
            :key="a.label"
            class="t-icon-btn size-6 focus-visible:-outline-offset-2"
            :disabled="a.disabled"
            :aria-label="a.label"
            :title="a.label"
            @click="a.run()"
          >
            <component :is="a.icon" class="size-4" />
          </button>
          <UiMenu v-if="item.menu?.length" :items="item.menu" :label="item.menuLabel ?? `More for ${item.label}`" class="size-6 focus-visible:-outline-offset-2" />
        </span>
      </div>
      <h3 v-else class="m-0 mt-3 mb-1 flex items-center pr-2 text-2xs font-medium text-faint first:mt-1" :style="{ paddingLeft: `${8 + (item.depth ?? 0) * 16}px` }">
        <span class="flex-1">{{ item.heading }}</span>
        <span v-if="item.count !== undefined">{{ item.count }}</span>
      </h3>
    </template>
  </nav>
</template>
