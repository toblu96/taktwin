<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { LibraryService, SettingsService } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp'
import { expert, setExpert } from '../../state/expert'
import { look, setLook, type Look } from '../../state/look'
import { mentorOn, setMentor } from '../../state/mentor'
import { reloadFiles } from '../../state/sim'
import UiButton from '../../ui/UiButton.vue'
import UiMenu from '../../ui/UiMenu.vue'
import UiMessage from '../../ui/UiMessage.vue'
import UiPictureChoice from '../../ui/UiPictureChoice.vue'
import UiSettings from '../../ui/UiSettings.vue'
import UiSettingsRow from '../../ui/UiSettingsRow.vue'
import UiSwitch from '../../ui/UiSwitch.vue'
import LookPicture from './LookPicture.vue'
import IconReset from '~icons/fluent/arrow-undo-20-regular'

// General: how the app looks, the user's folder with their projects and own stations, the
// mentor, and expert mode for teachers.
const looks: { value: Look; label: string }[] = [
  { value: 'system', label: 'System' },
  { value: 'light', label: 'Light' },
  { value: 'dark', label: 'Dark' },
]

const folder = ref('')
const isDefault = ref(true)
const fixed = ref(false)
const busy = ref(false)
const read = ref('')
const failed = ref('')
const problems = ref<{ name: string; error: string }[]>([])

function show(info: { path: string; default: boolean; fixed: boolean }) {
  folder.value = info.path
  isDefault.value = info.default
  fixed.value = info.fixed
}
onMounted(async () => show(await SettingsService.Folder()))

// Whether the mentor looks at step chains too, when it looks a program over.
const stepRules = ref(true)
onMounted(async () => (stepRules.value = await SettingsService.StepRules()))
async function setStepRules(on: boolean) {
  stepRules.value = on
  await SettingsService.SetStepRules(on)
}

// Another folder: the lists and the station in the simulation read it at once.
async function change(choose: boolean) {
  failed.value = ''
  try {
    const before = folder.value
    show(choose ? await SettingsService.ChooseUserFolder() : await SettingsService.SetUserFolder(''))
    if (folder.value !== before) await reload()
  } catch (error) {
    failed.value = `Could not use that folder: ${(error as Error).message}`
  }
}

async function open() {
  failed.value = ''
  try {
    await SettingsService.OpenUserFolder()
  } catch (error) {
    failed.value = `Could not open the folder: ${(error as Error).message}`
  }
}

// Reads every station again and says which ones do not load.
async function reload() {
  busy.value = true
  failed.value = ''
  try {
    const stations = ((await LibraryService.Entries()) ?? []).filter((e) => e.level === 'station')
    problems.value = stations.filter((e) => e.error).map((e) => ({ name: e.name, error: e.error ?? '' }))
    read.value = `Read ${stations.length} ${stations.length === 1 ? 'station' : 'stations'} at ${new Date().toLocaleTimeString()}`
    await reloadFiles()
  } catch (error) {
    failed.value = `The station in the simulation did not load again: ${(error as Error).message}`
  } finally {
    busy.value = false
  }
}

const more = computed(() => [{ label: 'Use the default folder', icon: IconReset, disabled: busy.value || fixed.value, run: () => void change(false) }])
</script>

<template>
  <UiSettings title="Appearance">
    <UiPictureChoice v-slot="{ value }" class="p-3.5" :model-value="look" :options="looks" label="Appearance" @update:model-value="(to: Look) => void setLook(to)">
      <!-- As the system does: half of each. -->
      <span v-if="value === 'system'" class="relative block">
        <LookPicture look="light" />
        <LookPicture look="dark" class="absolute inset-0 [clip-path:inset(0_0_0_50%)]" />
      </span>
      <LookPicture v-else :look="value" />
    </UiPictureChoice>
  </UiSettings>

  <UiSettings title="Files">
    <UiSettingsRow title="Your folder">
      <template #hint><span class="font-mono select-text">{{ folder }}</span></template>
      <UiButton @click="open">Open</UiButton>
      <UiButton :disabled="busy || fixed" :tip="fixed ? 'Set by TAKTWIN_HOME' : undefined" @click="change(true)">Change…</UiButton>
      <UiMenu v-if="!isDefault && !fixed" :items="more" label="More for your folder" />
      <template v-if="failed" #below><UiMessage shape="line">{{ failed }}</UiMessage></template>
    </UiSettingsRow>
    <UiSettingsRow title="Stations you add by hand">
      <template #hint><span role="status">{{ read || 'Reload them after you change a file in your folder' }}</span></template>
      <UiButton :disabled="busy" @click="reload">Reload</UiButton>
      <template v-if="problems.length" #below>
        <UiMessage v-for="p in problems" :key="p.name" shape="line"><strong class="font-semibold">{{ p.name }}</strong> {{ p.error }}</UiMessage>
      </template>
    </UiSettingsRow>
  </UiSettings>

  <UiSettings title="Help">
    <UiSettingsRow title="Mentor" hint="Takt and Twin say why a station does not do what it should, with their button at the bottom right">
      <UiSwitch :model-value="mentorOn" label="Mentor" hide-label tip="" @update:model-value="(on: boolean) => void setMentor(on)" />
    </UiSettingsRow>
    <UiSettingsRow title="Rules for step chains" hint="Looking a program over, they also look at its steps: first what happens, then when it goes on">
      <UiSwitch
        :model-value="stepRules"
        label="Rules for step chains"
        hide-label
        :tip="mentorOn ? '' : 'Rules for step chains: they need the mentor'"
        :disabled="!mentorOn"
        @update:model-value="(on: boolean) => void setStepRules(on)"
      />
    </UiSettingsRow>
  </UiSettings>

  <UiSettings title="For teachers">
    <UiSettingsRow title="Expert mode" hint="Build stations and write exercises, with Edit in the top bar of a project">
      <UiSwitch :model-value="expert" label="Expert mode" hide-label tip="" @update:model-value="(on: boolean) => void setExpert(on)" />
    </UiSettingsRow>
  </UiSettings>
</template>
