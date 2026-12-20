<script setup lang="ts">
import { Menu, MenuContent, MenuContextTrigger, MenuItem, MenuSeparator, MenuShortcut } from '@ui-sdk/vue/menu'
import { computed, ref } from 'vue'
import type { MenuEntry } from './UiMenu.vue'

// A menu over an area that opens at the pointer on a right-click, a long press, or Shift+F10,
// such as the one of a file in a tree. Its items can be a function of where it was asked for:
// the element clicked, or the one with the focus, so that its entries are for that. Where there
// are none, it does not open at all. Before it opens, target says where it was asked for.
const props = defineProps<{ items: MenuEntry[] | ((el: Element) => MenuEntry[]) }>()
const emit = defineEmits<{ target: [el: Element] }>()

// The entries without separators at either end or two in a row.
function tidy(list: MenuEntry[]) {
  const out: MenuEntry[] = []
  for (const e of list) if (e.label || (out.length && out[out.length - 1].label)) out.push(e)
  while (out.length && !out[out.length - 1].label) out.pop()
  return out
}
const shown = ref<MenuEntry[]>([])
const entries = computed(() => (typeof props.items === 'function' ? shown.value : tidy(props.items)))

function asked(e: MouseEvent) {
  const el = e.target as Element
  const list = tidy(typeof props.items === 'function' ? props.items(el) : props.items)
  if (!list.length) {
    // Nothing to offer here: no menu, not even the browser's.
    e.preventDefault()
    e.stopPropagation()
    return
  }
  shown.value = list
  emit('target', el)
}

// WebKit sends no contextmenu for Shift+F10 or the menu key, so the menu raises one itself, below
// the focused element; stopping the key keeps Chromium from sending a second.
function key(e: KeyboardEvent) {
  if (!((e.key === 'F10' && e.shiftKey) || e.key === 'ContextMenu')) return
  e.preventDefault()
  const el = document.activeElement instanceof HTMLElement ? document.activeElement : (e.target as HTMLElement)
  const r = el.getBoundingClientRect()
  el.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true, clientX: r.left + 12, clientY: r.bottom }))
}
</script>

<template>
  <Menu>
    <MenuContextTrigger class="contents" @contextmenu.capture="asked" @keydown.capture="key">
      <slot />
    </MenuContextTrigger>
    <MenuContent class="t-popup">
      <template v-for="(item, i) in entries" :key="i">
        <MenuSeparator v-if="!item.label" class="mx-1 my-1 h-px bg-line" />
        <MenuItem
          v-else
          class="t-item group data-disabled:text-muted"
          :class="item.danger ? 'text-danger data-highlighted:bg-danger data-highlighted:text-on-danger' : ''"
          :disabled="item.disabled"
          @select="item.run?.()"
        >
          <component :is="item.icon" v-if="item.icon" class="size-4" :class="item.danger ? 'text-current' : 'text-muted group-data-highlighted:text-fg/80'" />
          <span class="flex-1">{{ item.label }}</span>
          <MenuShortcut v-if="item.shortcut" class="text-xs text-faint group-data-highlighted:text-fg/80">{{ item.shortcut }}</MenuShortcut>
        </MenuItem>
      </template>
    </MenuContent>
  </Menu>
</template>
