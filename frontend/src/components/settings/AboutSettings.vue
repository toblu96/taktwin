<script setup lang="ts">
import { computed, onUnmounted, ref } from 'vue'
import { Clipboard } from '@wailsio/runtime'
import { SettingsService } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp'
import { checkForUpdate, checking, downloaded, installing, restartForUpdate, restarting, setAutoCheck, showUpdate, step, update } from '../../state/update'
import UiButton from '../../ui/UiButton.vue'
import UiMessage from '../../ui/UiMessage.vue'
import UiSettings from '../../ui/UiSettings.vue'
import UiSettingsRow from '../../ui/UiSettingsRow.vue'
import UiSwitch from '../../ui/UiSwitch.vue'
import AboutStage from './AboutStage.vue'
import LicencesDialog from './LicencesDialog.vue'
import NameDialog from './NameDialog.vue'
import IconCopy from '~icons/fluent/copy-16-regular'
import IconCopied from '~icons/fluent/checkmark-16-regular'

// About: what Taktwin is, its version with its updates, and what one needs to get help. Where its
// name comes from is in a dialog, from the stage and from a row under Help.
const time = (iso: string) => new Date(iso).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
const hint = computed(() => {
  const u = update.value
  if (checking.value) return 'Looking for a newer version…'
  if (step.value === 'restart') return `${u?.latest?.version} is ready: restart to put it in place`
  if (installing.value) return `Updating to ${u?.latest?.version}: ${Math.round(downloaded.value * 100)}% downloaded`
  if (u?.latest) return `${u.latest.version} is available`
  return u?.checked ? `Up to date, checked at ${time(u.checked)}` : 'Not checked for a newer version yet'
})
const checkFailed = computed(() => !checking.value && !step.value && !update.value?.latest && !!update.value?.problem)

const copied = ref(false)
let timer = 0
async function copy() {
  let text = await SettingsService.Details()
  if (update.value?.problem) text += `Updates: ${update.value.problem}\n`
  try {
    await Clipboard.SetText(text)
  } catch {
    await navigator.clipboard?.writeText(text).catch(() => undefined)
  }
  copied.value = true
  window.clearTimeout(timer)
  timer = window.setTimeout(() => (copied.value = false), 2500)
}
onUnmounted(() => window.clearTimeout(timer))

const licences = ref(false)
const name = ref(false)
</script>

<template>
  <AboutStage @name="name = true" />

  <UiSettings title="Version">
    <UiSettingsRow :title="`Taktwin ${update?.version ?? ''}`">
      <template #hint>
        <UiMessage v-if="checkFailed" shape="line">{{
          update?.retryAt
            ? `GitHub has had too many requests from this network. Try again after ${time(update.retryAt)}.`
            : 'Could not look for a newer version. Check the connection, then try again.'
        }}</UiMessage>
        <span v-else role="status">{{ hint }}</span>
      </template>
      <UiButton v-if="step === 'restart'" color="amber" :disabled="restarting" @click="restartForUpdate">Restart now</UiButton>
      <UiButton v-else-if="installing" @click="showUpdate">Show progress</UiButton>
      <UiButton v-else-if="update?.latest" color="amber" @click="showUpdate">Update…</UiButton>
      <UiButton v-else :disabled="checking" @click="checkForUpdate">Check for updates</UiButton>
    </UiSettingsRow>
    <UiSettingsRow title="Check for updates when Taktwin starts">
      <UiSwitch :model-value="update?.autoCheck ?? true" label="Check for updates when Taktwin starts" hide-label tip="" @update:model-value="setAutoCheck" />
    </UiSettingsRow>
  </UiSettings>

  <UiSettings title="Help">
    <UiSettingsRow title="The name" hint="Takt is German for the beat of a machine or a production line">
      <UiButton @click="name = true">Learn about the name…</UiButton>
    </UiSettingsRow>
    <UiSettingsRow title="Details for support">
      <template #hint><span role="status">{{ copied ? 'Copied' : 'Version, system and collections, as text' }}</span></template>
      <UiButton @click="copy"><IconCopied v-if="copied" /><IconCopy v-else />Copy details</UiButton>
    </UiSettingsRow>
    <UiSettingsRow title="Licences" hint="Apache License 2.0, and the software Taktwin is built with">
      <UiButton @click="licences = true">Show…</UiButton>
    </UiSettingsRow>
  </UiSettings>
  <LicencesDialog v-model:open="licences" />
  <NameDialog v-model:open="name" />
</template>
