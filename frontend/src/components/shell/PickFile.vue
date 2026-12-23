<script setup lang="ts">
import { Events } from '@wailsio/runtime'
import { nextTick, onMounted, onUnmounted, ref } from 'vue'
import { Service } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp'
import type { FilePick } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp/models'
import UiDialog from '../../ui/UiDialog.vue'
import UiButton from '../../ui/UiButton.vue'

// Asks for a file or folder by its path, in Wails' server mode, where there is no system
// dialog to pick one in: for running the app in a browser, as to test it. The app in its own
// window uses the system's dialogs, and this never shows.
const pick = ref<FilePick | null>(null)
const path = ref('')
const field = ref<HTMLInputElement | null>(null)

let off: (() => void) | undefined
onMounted(() => {
  off = Events.On('file:pick', async (event) => {
    pick.value = event.data as FilePick
    path.value = pick.value.path
    await nextTick()
    field.value?.select()
  })
})
onUnmounted(() => off?.())

function answer(value: string) {
  const p = pick.value
  pick.value = null
  if (p) void Service.PickedFile(p.id, value)
}
</script>

<template>
  <UiDialog v-if="pick" :open="true" :title="pick.title" @update:open="(open: boolean) => !open && answer('')">
    <form id="pick-file" @submit.prevent="answer(path.trim())">
      <label class="flex flex-col gap-1">
        <span class="t-label">{{ pick.folder ? 'Full path of the folder' : 'Full path of the file' }}</span>
        <input ref="field" v-model="path" class="t-input font-mono text-xs" spellcheck="false" autofocus />
      </label>
    </form>
    <template #footer>
      <UiButton @click="answer('')">Cancel</UiButton>
      <UiButton color="amber" type="submit" form="pick-file" :disabled="!path.trim()">{{ pick.save ? 'Save' : 'Open' }}</UiButton>
    </template>
  </UiDialog>
</template>
