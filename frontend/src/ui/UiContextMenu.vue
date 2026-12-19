<script setup lang="ts">
import { Menu, MenuContent, MenuContextTrigger, MenuItem, MenuSeparator, MenuShortcut } from '@ui-sdk/vue/menu'
import type { MenuEntry } from './UiMenu.vue'

// A menu over an area that opens at the pointer on a right-click, a long press, or Shift+F10,
// such as the one of a file in a tree. Before it opens, target says where it was asked for: the
// element clicked, or the one with the focus, so that its entries can be for that.
defineProps<{ items: MenuEntry[] }>()
const emit = defineEmits<{ target: [el: Element] }>()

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
    <MenuContextTrigger class="contents" @contextmenu.capture="(e: MouseEvent) => emit('target', e.target as Element)" @keydown.capture="key">
      <slot />
    </MenuContextTrigger>
    <MenuContent class="t-popup">
      <template v-for="(item, i) in items" :key="i">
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
