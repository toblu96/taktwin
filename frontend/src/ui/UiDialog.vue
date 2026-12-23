<script setup lang="ts">
import { Dialog, DialogBackdrop, DialogClose, DialogContent, DialogDescription, DialogTitle } from '@ui-sdk/vue/dialog'
import { countsAsModal } from './modal'
import { vTip } from './tip'
import IconDismiss from '~icons/fluent/dismiss-20-regular'

// A dialog over the page, with UI SDK's dialog: a title, what it is about, its content, and its
// buttons at the foot. Esc closes it, and focus goes back to what opened it. A wide one has room for a picture. A large one fills
// the window below its bar but for a margin, for a tool of its own such as a PLC's bindings, whose content
// lays itself out edge to edge and has its own buttons. Given open without updating it, closing
// only asks, as an editor with unsaved changes does.
defineProps<{ title: string; description?: string; wide?: boolean; large?: boolean }>()
const open = defineModel<boolean>('open', { required: true })
countsAsModal(open)
</script>

<template>
  <Dialog v-model:open="open">
    <DialogBackdrop class="fixed inset-0 z-40 bg-scrim transition-opacity duration-150 data-ending-style:opacity-0 data-starting-style:opacity-0" />
    <DialogContent
      class="fixed z-50 flex flex-col rounded-dialog border border-line bg-s2 shadow-pop transition-[opacity,scale] duration-150 data-ending-style:scale-[.98] data-ending-style:opacity-0 data-starting-style:scale-[.98] data-starting-style:opacity-0"
      :class="
        large
          ? 'inset-x-8 top-13 bottom-8 overflow-hidden'
          : ['top-1/2 left-1/2 max-h-[85vh] -translate-x-1/2 -translate-y-1/2', wide ? 'w-[min(900px,calc(100vw-48px))]' : 'w-[min(560px,calc(100vw-48px))]']
      "
    >
      <header class="flex items-start gap-3 px-5 pt-4 pb-2" :class="{ 'border-b border-line pb-3': large }">
        <div class="flex-1">
          <DialogTitle class="m-0 text-title font-semibold">{{ title }}</DialogTitle>
          <DialogDescription v-if="description" class="m-0 mt-0.5 text-muted">{{ description }}</DialogDescription>
        </div>
        <DialogClose v-tip="'Close (Esc)'" class="t-icon-btn -mr-2" aria-label="Close"><IconDismiss /></DialogClose>
      </header>
      <div v-if="large" class="flex min-h-0 flex-1 flex-col"><slot /></div>
      <div v-else class="min-h-0 overflow-auto px-5 py-3"><slot /></div>
      <footer v-if="$slots.footer" class="flex justify-end gap-2 border-t border-line px-5 py-3"><slot name="footer" /></footer>
    </DialogContent>
  </Dialog>
</template>
