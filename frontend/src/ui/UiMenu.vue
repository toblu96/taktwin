<script setup lang="ts">
import type { Component } from 'vue'
import { vTip } from './tip'
import { Menu, MenuContent, MenuItem, MenuSeparator, MenuShortcut, MenuTrigger } from '@ui-sdk/vue/menu'
import IconMore from '~icons/fluent/more-horizontal-20-regular'

// A menu from a button, such as a project card's ⋯, with UI SDK's menu. A separator is an entry
// without a label; a disabled entry says something that cannot be done now. With button, the
// trigger is a button with its text, from the slot, such as Add step ▾, rather than an icon. A
// class given goes to the trigger, as the menu itself renders no element.
export type MenuEntry = { label?: string; icon?: Component; shortcut?: string; danger?: boolean; disabled?: boolean; run?: () => void }
defineProps<{ items: MenuEntry[]; label: string; button?: boolean; size?: 'md' | 'sm' }>()
defineOptions({ inheritAttrs: false })
</script>

<template>
  <Menu>
    <MenuTrigger
      v-bind="$attrs"
      v-tip="button ? undefined : label"
      :aria-label="label"
      :class="button ? 't-btn data-open:bg-s3' : ['t-icon-btn data-open:bg-highlight data-open:text-fg', size === 'sm' ? 't-icon-btn-sm' : '']"
    >
      <slot><IconMore /></slot>
    </MenuTrigger>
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
