<script setup lang="ts">
import { Dialog, DialogBackdrop, DialogContent, DialogTitle } from '@ui-sdk/vue/dialog'
import { onMounted, ref, watch } from 'vue'
import { countsAsModal, provideLayer } from './modal'

// A sheet over the page for a tool of its own, such as a PLC's program: it fills the window but
// for a margin, below the window's bar, so that it does not pass for a window itself. The page is
// dimmed and a little blurred behind it, the bar too, and the tool brings its own title bar. Focus
// stays in it, Esc asks to close it, and focus goes back to what opened it. The page takes no
// keys while it is open, and the tool hears its own at the sheet's layer (onLayerKey). Given
// open without updating it, closing only asks, as a tool with unsaved changes does. amber draws
// its edge amber and twice as wide, outside it, so that nothing inside moves; what is inside keeps
// its own colours and focus rings.
defineProps<{ label: string; amber?: boolean }>()
const open = defineModel<boolean>('open', { required: true })
provideLayer(countsAsModal(open))

// UI SDK takes focus into a dialog, and keeps it there, as the dialog opens; one shown open from
// the start opens once it is on the page.
const shown = ref(false)
onMounted(() => (shown.value = open.value))
watch(open, (now) => (shown.value = now))
</script>

<template>
  <Dialog :open="shown" @update:open="(now: boolean) => (open = now)">
    <DialogBackdrop class="fixed inset-0 z-40 bg-scrim backdrop-blur-xs" />
    <DialogContent
      class="fixed inset-x-6 top-13 bottom-6 z-50 flex min-h-0 flex-col overflow-hidden rounded-dialog border bg-s0 shadow-pop"
      :class="amber ? 'border-accent-ring ring-1 ring-accent-ring' : 'border-line'"
    >
      <DialogTitle class="sr-only">{{ label }}</DialogTitle>
      <slot />
    </DialogContent>
  </Dialog>
</template>
