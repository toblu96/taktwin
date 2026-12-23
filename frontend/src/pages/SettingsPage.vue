<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, type Component } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AboutSettings from '../components/settings/AboutSettings.vue'
import CollectionSettings from '../components/settings/CollectionSettings.vue'
import GeneralSettings from '../components/settings/GeneralSettings.vue'
import { closeSettings, lastSettingsTab, type SettingsTab } from '../router'
import { updateAvailable } from '../state/update'
import { onPageKey } from '../ui/modal'
import UiButton from '../ui/UiButton.vue'
import UiPanel from '../ui/UiPanel.vue'
import UiPanelHeader from '../ui/UiPanelHeader.vue'
import IconGeneral from '~icons/fluent/options-20-regular'
import IconCollections from '~icons/fluent/box-multiple-20-regular'
import IconAbout from '~icons/fluent/info-20-regular'
import IconImport from '~icons/fluent/arrow-import-16-regular'

// The settings by topic, one tab at a time, which the address names. Without one they open on
// the tab they showed last. Esc, or their button in the main menu, goes back to where the app was.
const tabs: { id: SettingsTab; name: string; icon: Component; page: Component }[] = [
  { id: 'general', name: 'General', icon: IconGeneral, page: GeneralSettings },
  { id: 'collections', name: 'Collections', icon: IconCollections, page: CollectionSettings },
  { id: 'about', name: 'About', icon: IconAbout, page: AboutSettings },
]
const route = useRoute()
const router = useRouter()
const tab = computed(() => tabs.find((t) => t.id === (route.params.tab || lastSettingsTab.value)) ?? tabs[0])
const showTab = (id: SettingsTab) => void router.replace({ name: 'settings', params: { tab: id } })
const page = ref<Partial<InstanceType<typeof CollectionSettings>> | null>(null)

let keysOff: (() => void) | undefined
onMounted(
  () =>
    (keysOff = onPageKey((e) => {
      if (e.key === 'Escape') closeSettings()
    })),
)
onUnmounted(() => keysOff?.())
</script>

<template>
  <main class="flex min-h-0 gap-1.5">
    <UiPanel as="nav" joined="left" class="max-w-52" aria-label="Settings">
      <UiPanelHeader as="h1" title="Settings" />
      <div class="flex flex-col gap-0.5 px-1.5">
        <button
          v-for="t in tabs"
          :key="t.id"
          class="flex h-8 cursor-default items-center gap-2.5 rounded-control border-0 px-2 text-left focus-visible:-outline-offset-2"
          :class="tab.id === t.id ? 't-selected' : 'bg-transparent text-muted hover:bg-hover hover:text-fg'"
          :aria-current="tab.id === t.id ? 'page' : undefined"
          @click="showTab(t.id)"
        >
          <component :is="t.icon" class="size-4.5 shrink-0" />
          <span class="flex-1">{{ t.name }}</span>
          <span v-if="t.id === 'about' && updateAvailable" class="size-2 rounded-full bg-accent" v-tip="'An update is available'" />
        </button>
      </div>
    </UiPanel>

    <UiPanel>
      <div class="min-h-0 flex-1 [scrollbar-gutter:stable] overflow-auto">
        <div class="max-w-3xl px-8 py-6">
          <div class="mb-4 flex h-7 items-center gap-2">
            <h2 class="m-0 flex-1 text-page font-semibold">{{ tab.name }}</h2>
            <UiButton v-if="tab.id === 'collections'" color="amber" :disabled="page?.busy" @click="page?.add?.()"><IconImport />Import collection…</UiButton>
          </div>
          <component :is="tab.page" ref="page" />
        </div>
      </div>
    </UiPanel>
  </main>
</template>
