<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { LibraryService } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp'
import type { CollectionInfo } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp/models'
import { ask } from '../../state/ask'
import { reloadCollections } from '../../state/sim'
import UiMenu from '../../ui/UiMenu.vue'
import UiMessage from '../../ui/UiMessage.vue'
import UiSettings from '../../ui/UiSettings.vue'
import UiSettingsRow from '../../ui/UiSettingsRow.vue'
import UiSwitch from '../../ui/UiSwitch.vue'
import UiTag from '../../ui/UiTag.vue'
import IconBin from '~icons/fluent/delete-16-regular'

// Collections: what stations, modules and parts come in, each switched on or off, and imported
// ones removed. The page's heading has the button to import one, which calls add.
const collections = ref<CollectionInfo[]>([])
const status = ref('')
const failed = ref('')
const busy = ref(false)
const count = (n: number, one: string, many = `${one}s`) => `${n} ${n === 1 ? one : many}`
const SOURCES: Record<string, string> = { 'built-in': 'Built in', installed: 'Imported', development: 'Development' }
// With a menu in some rows, the others keep its place, so that the switches line up.
const menus = computed(() => collections.value.some((c) => c.source === 'installed'))

async function list() {
  collections.value = (await LibraryService.Collections()) ?? []
}
onMounted(list)

// Does something to the collections and reads everything again. It says what was done, or
// nothing if nothing was.
async function act(action: () => Promise<string>) {
  busy.value = true
  failed.value = ''
  try {
    const done = await action()
    if (done) {
      status.value = done
      await list()
      await reloadCollections()
    }
  } catch (error) {
    failed.value = (error as Error).message ?? String(error)
  } finally {
    busy.value = false
  }
}

// Cancelling the file dialog changes nothing.
const add = () =>
  act(async () => {
    const id = await LibraryService.ImportCollection()
    return id ? `Imported ${id}: its stations are in the lists now.` : ''
  })
const show = (c: CollectionInfo, on: boolean) =>
  act(async () => {
    await LibraryService.SetCollectionHidden(c.id, !on)
    return `${c.name} is ${on ? 'shown again' : 'hidden'}.`
  })
async function remove(c: CollectionInfo) {
  const yes = await ask({
    title: `Remove the collection ${c.name}?`,
    text: 'It is deleted from your folder. Stations of your own that use its modules will not load without it.',
    action: 'Remove',
    danger: true,
  })
  if (!yes) return
  await act(async () => {
    await LibraryService.RemoveCollection(c.id)
    return `${c.name} is removed.`
  })
}
defineExpose({ add, busy })
</script>

<template>
  <UiMessage v-if="failed" class="mb-3">{{ failed }}</UiMessage>
  <UiSettings :note="status || 'One that is switched off does not show in the library and in New project.'">
    <UiSettingsRow
      v-for="c in collections"
      :key="c.source + c.id + c.path"
      :title="c.name"
      :hint="`${count(c.stations, 'station')} · ${count(c.modules, 'module or accessory', 'modules and accessories')} · ${count(c.parts, 'part')}`"
    >
      <template #title>
        <span v-if="c.version" class="font-mono text-xs font-normal text-muted">{{ c.version }}</span>
        <UiTag>{{ SOURCES[c.source] ?? c.source }}</UiTag>
      </template>
      <UiSwitch v-if="c.id" :model-value="!c.hidden" :disabled="busy" :label="`Show ${c.name}`" hide-label tip="" @update:model-value="(on: boolean) => void show(c, on)" />
      <UiMenu
        v-if="c.source === 'installed'"
        :items="[{ label: 'Remove…', icon: IconBin, danger: true, disabled: busy, run: () => void remove(c) }]"
        :label="`More for ${c.name}`"
      />
      <span v-else-if="menus" class="w-7" />
      <template v-if="c.shadowed || c.error" #below>
        <UiMessage v-if="c.shadowed" shape="line" color="neutral">Another collection with the id {{ c.id }} comes first and is used instead.</UiMessage>
        <UiMessage v-if="c.error" shape="line">{{ c.error }}</UiMessage>
      </template>
    </UiSettingsRow>
  </UiSettings>
</template>
