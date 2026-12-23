<script setup lang="ts">
import { computed } from 'vue'
import {
  amount,
  cancelUpdate,
  downloaded,
  installing,
  installUpdate,
  restartForUpdate,
  restarting,
  step,
  STEPS,
  update,
  updateFailed,
  updateOpen,
  type UpdateStep,
} from '../../state/update'
import UiButton from '../../ui/UiButton.vue'
import UiDialog from '../../ui/UiDialog.vue'
import UiMessage from '../../ui/UiMessage.vue'
import UiProgress from '../../ui/UiProgress.vue'
import UiStateIcon, { type StepState } from '../../ui/UiStateIcon.vue'
import MarkdownText from './MarkdownText.vue'
import IconDownload from '~icons/fluent/arrow-download-16-regular'

// An update: what is new in it, and the steps of its installation, which are there before it
// starts and are ticked off as it goes, so nothing moves meanwhile. Closing the dialog leaves the
// installation running: the status bar says how far it is and opens it again.
const words: Record<UpdateStep, { name: string; what: string; failed: string }> = {
  download: { name: 'Download', what: '', failed: 'The download did not go through. Check the connection, then try again.' },
  verify: { name: 'Verify', what: 'Checks that it is the file that was released', failed: 'The file is not the one that was released, so it was thrown away. Try again.' },
  prepare: { name: 'Unpack', what: 'Puts it beside the version you have', failed: 'The update could not be unpacked. Check that there is room on the disk, then try again.' },
  restart: { name: 'Restart', what: 'Starts Taktwin as the new version', failed: 'Taktwin could not restart. Close it and start it again.' },
}
const labels: Record<StepState, string> = { pending: 'To do', running: 'Under way', passed: 'Done', failed: 'Failed', cancelled: 'Cancelled' }

const at = computed(() => (step.value ? STEPS.indexOf(step.value) : -1))
function state(i: number): StepState {
  if (i !== at.value) return i < at.value ? 'passed' : 'pending'
  if (updateFailed.value) return 'failed'
  return STEPS[i] === 'restart' && !restarting.value ? 'pending' : 'running'
}

// The line under the steps: what to know now.
const note = computed(() => {
  if (restarting.value) return 'Taktwin is restarting.'
  if (step.value === 'restart') return 'The update is ready, and Restart now puts it in place. If you close Taktwin yourself instead, you keep the version you have.'
  if (installing.value) return 'You can close this and go on working. The status bar shows how far it is.'
  if (!update.value?.installable) return 'This Taktwin runs from its sources, which an update does not replace.'
  return 'Your projects, collections and settings stay as they are.'
})
</script>

<template>
  <UiDialog v-if="update?.latest" v-model:open="updateOpen" :title="`Taktwin ${update.latest.version}`" :description="`You have ${update.version}`">
    <div class="h-56 overflow-auto rounded-card border border-solid border-line bg-s1 px-4 py-3" role="region" aria-label="What is new" tabindex="0">
      <MarkdownText v-if="update.latest.notes" :source="update.latest.notes" />
      <p v-else class="m-0 text-muted">The release says nothing about what is new.</p>
    </div>

    <ol class="m-0 mt-3 flex list-none flex-col p-0" aria-label="The installation">
      <li v-for="(s, i) in STEPS" :key="s" class="flex h-7.5 items-center gap-2.5 px-1" :aria-current="i === at ? 'step' : undefined">
        <UiStateIcon :state="state(i)" :label="labels[state(i)]" />
        <span class="w-20 shrink-0" :class="i > at ? 'text-muted' : ''">{{ words[s].name }}</span>
        <template v-if="s === 'download'">
          <UiProgress class="flex-1" color="teal" :value="downloaded" :max="1" label="Download" :text="amount" />
          <span class="w-26 shrink-0 text-right text-xs text-muted tabular-nums">{{ amount }}</span>
        </template>
        <span v-else class="text-xs text-muted">{{ words[s].what }}</span>
      </li>
    </ol>

    <div class="mt-2 min-h-13 px-1 text-xs">
      <UiMessage v-if="updateFailed && step" shape="line">
        {{ words[step].failed }}
        <span class="mt-0.5 line-clamp-2 text-muted">{{ updateFailed }}</span>
      </UiMessage>
      <p v-else class="m-0 text-muted" role="status">{{ note }}</p>
    </div>

    <template #footer>
      <template v-if="installing">
        <UiButton :disabled="step !== 'download'" @click="cancelUpdate">Cancel the update</UiButton>
        <UiButton @click="updateOpen = false">Go on working</UiButton>
      </template>
      <template v-else-if="step === 'restart'">
        <UiButton :disabled="restarting" @click="updateOpen = false">Later</UiButton>
        <UiButton color="amber" :disabled="restarting" @click="restartForUpdate">Restart now</UiButton>
      </template>
      <template v-else>
        <UiButton @click="updateOpen = false">Later</UiButton>
        <UiButton color="amber" :disabled="!update.installable" @click="installUpdate"><IconDownload />{{ updateFailed ? 'Try again' : 'Download and install' }}</UiButton>
      </template>
    </template>
  </UiDialog>
</template>
