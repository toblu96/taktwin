<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import UiDialog from '../../ui/UiDialog.vue'
import UiMessage from '../../ui/UiMessage.vue'

// The licences of Taktwin and of the software it is built with, each with its full text. The
// build collects them (licences.ts), so they are the ones of what is really in the app.
const open = defineModel<boolean>('open', { required: true })
type Licence = { name: string; version: string; licence: string; text: string }
const all = ref<Licence[]>([])
const picked = ref(0)
const failed = ref('')
const shown = computed(() => all.value[picked.value])
const text = ref<HTMLElement | null>(null)

watch(open, async (now) => {
  if (!now || all.value.length) return
  failed.value = ''
  try {
    const answer = await fetch('/licences.json')
    if (!answer.ok) throw new Error(`${answer.status} ${answer.statusText}`)
    all.value = await answer.json()
  } catch (e) {
    failed.value = `Could not read the licences: ${e instanceof Error ? e.message : String(e)}`
  }
})
watch(picked, () => text.value?.scrollTo(0, 0))
</script>

<template>
  <UiDialog v-model:open="open" large title="Licences" description="Taktwin, and the software it is built with">
    <UiMessage v-if="failed" class="m-4">{{ failed }}</UiMessage>
    <div v-else class="flex min-h-0 flex-1">
      <ul class="m-0 flex w-72 shrink-0 list-none flex-col gap-0.5 overflow-auto border-0 border-r border-solid border-line p-1.5" aria-label="Software">
        <li v-for="(l, i) in all" :key="l.name + l.version">
          <button
            class="flex w-full cursor-default items-baseline gap-2 rounded-control border-0 px-2.5 py-1 text-left focus-visible:-outline-offset-2"
            :class="i === picked ? 't-selected' : 'bg-transparent hover:bg-hover'"
            :aria-current="i === picked ? 'true' : undefined"
            @click="picked = i"
          >
            <span class="min-w-0 flex-1 truncate">{{ l.name }}</span>
            <span class="shrink-0 text-2xs text-muted">{{ l.licence }}</span>
          </button>
        </li>
      </ul>
      <div
        v-if="shown"
        ref="text"
        class="min-w-0 flex-1 overflow-auto px-5 py-4 select-text focus-visible:-outline-offset-2"
        role="region"
        :aria-label="`The licence of ${shown.name}`"
        tabindex="0"
      >
        <h3 class="m-0 mb-3 text-title font-semibold">{{ shown.name }} <span class="font-mono text-xs font-normal text-muted">{{ shown.version }}</span></h3>
        <pre class="m-0 max-w-[80ch] font-mono text-xs leading-relaxed wrap-anywhere whitespace-pre-wrap text-muted">{{ shown.text }}</pre>
      </div>
    </div>
  </UiDialog>
</template>
