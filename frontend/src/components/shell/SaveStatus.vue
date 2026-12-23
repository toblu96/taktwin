<script setup lang="ts">
import { computed, ref } from 'vue'
import { Service } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp'
import { project, saveState } from '../../state/sim'
import IconSaved from '~icons/fluent/checkmark-16-regular'
import IconSaving from '~icons/fluent/arrow-sync-16-regular'
import IconLocked from '~icons/fluent/lock-closed-16-regular'
import IconUnsaved from '~icons/fluent/warning-16-regular'

// Whether the work is in the project's file, at the right of the app's status bar and of the
// program editor's: a click shows the file. unsaved says what the tool in front has that is not
// in the project yet, such as an exercise that is not complete, and failed that it could not be
// saved. What is wrong with the file itself comes first.
const props = defineProps<{ unsaved?: string; failed?: boolean }>()

const problem = ref('')
async function reveal() {
  problem.value = ''
  try {
    if (project.value) await Service.RevealProject(project.value.path)
  } catch (e) {
    problem.value = (e as Error).message ?? String(e)
  }
}

const WARN = 'text-danger hover:text-danger'
const QUIET = 'text-muted hover:text-fg'
const saving = computed(() => {
  const st = saveState.value
  const where = project.value?.path ?? ''
  switch (st?.state) {
    case 'readOnly':
      return {
        icon: IconLocked,
        text: st.unsaved || props.unsaved ? 'Read only · not saved' : 'Read only',
        title: `${where} cannot be written: save a copy to keep changes`,
        class: st.unsaved ? WARN : QUIET,
      }
    case 'conflict':
      return { icon: IconUnsaved, text: 'Not saved', title: `${st.problem ?? ''} Click to show the file.`, class: WARN }
    case 'failed':
      return { icon: IconUnsaved, text: 'Not saved', title: `${where} could not be written, and is tried again: ${st.problem ?? ''}`, class: WARN }
  }
  if (props.unsaved) return { icon: IconUnsaved, text: 'Not saved', title: props.unsaved, class: props.failed ? WARN : 'text-accent-ink hover:text-accent-ink' }
  if (st?.state === 'pending') return { icon: IconSaving, text: 'Saving', title: `Saved into ${where} in a moment: click to show the file`, class: QUIET }
  return { icon: IconSaved, text: 'Saved', title: `Saved into ${where} as it changes: click to show the file`, class: QUIET }
})
</script>

<template>
  <span v-if="problem" class="px-1.5 text-xs text-danger">{{ problem }}</span>
  <button
    v-if="project"
    class="flex h-6 shrink-0 cursor-default items-center gap-1.5 rounded-sm border-0 bg-transparent px-1.5 text-xs hover:bg-hover focus-visible:-outline-offset-2"
    :class="saving.class"
    v-tip="saving.title"
    @click="reveal"
  >
    <component :is="saving.icon" class="size-3.5" />{{ saving.text }}
  </button>
</template>
