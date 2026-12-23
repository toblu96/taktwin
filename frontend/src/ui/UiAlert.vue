<script setup lang="ts">
import { toRef } from 'vue'
import { AlertDialog, AlertDialogBackdrop, AlertDialogClose, AlertDialogContent, AlertDialogDescription, AlertDialogTitle } from '@ui-sdk/vue/alert-dialog'
import { countsAsModal } from './modal'

// A question over the page that waits for an answer, with UI SDK's alert dialog: what is asked,
// what it means, and a button for each answer, the main one last. Esc and Cancel answer nothing.
// Enter takes the main answer, unless something is lost by it: that one is red, and Cancel has
// the focus. Without answers it only says something, with one button to close it.
const props = defineProps<{ open: boolean; title: string; text?: string; answers: string[]; cancel: string; danger?: boolean }>()
const emit = defineEmits<{ answer: [value: string | null] }>()
countsAsModal(toRef(props, 'open'))
</script>

<template>
  <AlertDialog :open="open" @open-change="(now, details) => !now && emit('answer', details.returnValue ?? null)">
    <AlertDialogBackdrop class="fixed inset-0 z-60 bg-scrim" />
    <AlertDialogContent
      class="fixed top-1/2 left-1/2 z-60 flex max-h-[85vh] w-[min(480px,calc(100vw-48px))] -translate-x-1/2 -translate-y-1/2 flex-col rounded-dialog border border-line bg-s2 shadow-pop"
      :initial-focus="danger || !answers.length ? '[data-cancel]' : '[data-main]'"
    >
      <div class="min-h-0 overflow-auto px-5 pt-4 pb-4 select-text">
        <AlertDialogTitle class="m-0 text-title leading-snug font-semibold wrap-anywhere">{{ title }}</AlertDialogTitle>
        <AlertDialogDescription v-if="text" class="m-0 mt-2 leading-normal wrap-anywhere text-muted">{{ text }}</AlertDialogDescription>
      </div>
      <footer class="flex flex-wrap justify-end gap-2 border-t border-line px-5 py-3">
        <AlertDialogClose class="t-btn" data-cancel>{{ cancel }}</AlertDialogClose>
        <!-- The first answer is the main one, and stands last, as in every dialog. -->
        <AlertDialogClose
          v-for="(a, i) in answers.toReversed()"
          :key="a"
          :value="a"
          class="t-btn"
          :class="i === answers.length - 1 ? ['t-btn-solid', danger ? 't-color-red' : 't-color-amber'] : ''"
          :data-main="i === answers.length - 1 ? '' : undefined"
        >
          {{ a }}
        </AlertDialogClose>
      </footer>
    </AlertDialogContent>
  </AlertDialog>
</template>
