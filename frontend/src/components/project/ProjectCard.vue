<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import type { ProjectInfo } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp/models'
import UiMenu, { type MenuEntry } from '../../ui/UiMenu.vue'
import UiTag from '../../ui/UiTag.vue'
import IconCube from '~icons/fluent/cube-16-regular'
import IconTask from '~icons/fluent/clipboard-task-20-regular'
import IconPassed from '~icons/fluent/checkmark-circle-16-filled'
import IconFailed from '~icons/fluent/dismiss-circle-16-filled'
import IconCancelled from '~icons/fluent/subtract-circle-16-filled'
import IconRename from '~icons/fluent/rename-20-regular'
import IconCopy from '~icons/fluent/copy-20-regular'
import IconFolder from '~icons/fluent/folder-20-regular'
import IconShare from '~icons/fluent/share-20-regular'
import IconDelete from '~icons/fluent/delete-20-regular'
import IconRemove from '~icons/fluent/dismiss-20-regular'
import IconSearch from '~icons/fluent/search-20-regular'
import UiMessage from '../../ui/UiMessage.vue'

// A project file on the projects page: a picture of its station, its name, what it is made from,
// when it last changed, where it is if not with the others, and how its last check went.
// Clicking it opens it; its menu has the rest. A file opened from elsewhere is taken off the
// list rather than deleted, and one that was moved can be found again.
const props = defineProps<{ project: ProjectInfo; busy?: boolean }>()
const emit = defineEmits<{
  open: []
  rename: [to: string]
  copy: []
  reveal: []
  handout: []
  remove: []
  forget: []
  locate: []
}>()

const p = computed(() => props.project)

const renaming = ref(false)
const newName = ref('')
const input = ref<HTMLInputElement | null>(null)
async function startRename() {
  newName.value = p.value.name
  renaming.value = true
  await nextTick()
  input.value?.select()
}
function finishRename() {
  if (!renaming.value) return
  renaming.value = false
  const to = newName.value.trim()
  if (to && to !== p.value.name) emit('rename', to)
}

const menu = computed<MenuEntry[]>(() =>
  p.value.missing
    ? [
        { label: 'Locate…', icon: IconSearch, run: () => emit('locate') },
        { label: 'Remove from list', icon: IconRemove, run: () => emit('forget') },
      ]
    : [
        { label: 'Rename', icon: IconRename, run: startRename },
        { label: 'Save a copy…', icon: IconCopy, run: () => emit('copy') },
        { label: 'Show in folder', icon: IconFolder, run: () => emit('reveal') },
        {},
        { label: 'Hand out…', icon: IconShare, run: () => emit('handout') },
        {},
        p.value.inFolder
          ? { label: 'Delete…', icon: IconDelete, danger: true, run: () => emit('remove') }
          : { label: 'Remove from list', icon: IconRemove, run: () => emit('forget') },
      ],
)

// A click on the card's text opens the project, as one on its picture does, unless it cannot be opened now.
function openFromText() {
  if (renaming.value || props.busy || p.value.problem) return
  emit('open')
}

// The folder a file opened from elsewhere is in, by its name.
const folder = computed(() => (p.value.inFolder ? '' : (p.value.path.split(/[\\/]/).slice(-2, -1)[0] ?? '')))

const rtf = new Intl.RelativeTimeFormat('en', { numeric: 'auto' })
const units: [Intl.RelativeTimeFormatUnit, number][] = [
  ['year', 31536000],
  ['month', 2592000],
  ['week', 604800],
  ['day', 86400],
  ['hour', 3600],
  ['minute', 60],
]
function ago(iso?: string) {
  if (!iso) return ''
  const seconds = (Date.parse(iso) - Date.now()) / 1000
  for (const [unit, size] of units) if (Math.abs(seconds) >= size) return rtf.format(Math.round(seconds / size), unit)
  return 'just now'
}
const exact = (iso?: string) => (iso ? new Date(iso).toLocaleString() : '')

// How the last check went. One that was stopped since says nothing about the program, so the one
// before it stays in the tooltip.
const check = computed(() => {
  const last = p.value.lastCheck
  const before = last ? `The last full check ${last.passed ? 'passed' : 'failed'}, ${exact(last.at)}` : ''
  if (p.value.stoppedCheck) return { icon: IconCancelled, text: 'Check cancelled', class: 'text-muted', tip: before || `Cancelled ${exact(p.value.stoppedCheck)}` }
  if (!last) return null
  const tip = `Checked ${exact(last.at)}`
  return last.passed ? { icon: IconPassed, text: 'Check passed', class: 'text-ok', tip } : { icon: IconFailed, text: 'Check failed', class: 'text-danger', tip }
})
</script>

<template>
  <article class="group flex flex-col overflow-hidden rounded-card border border-line bg-s1 hover:border-control">
    <button
      class="relative block aspect-16/10 w-full cursor-default overflow-hidden border-0 bg-view p-0 focus-visible:outline-offset-[-3px]"
      :class="p.problem ? 'opacity-60' : ''"
      :disabled="busy || !!p.problem"
      :aria-label="`Open ${p.name}${p.exercise ? ', Exercise' : ''}`"
      v-tip="p.problem"
      @click="emit('open')"
    >
      <img v-if="p.thumbnail" :src="p.thumbnail" alt="" class="block size-full object-cover" :class="p.problem ? 'grayscale' : ''" />
      <img v-else src="/logo.svg" alt="" class="absolute top-1/2 left-1/2 size-14 -translate-1/2" />
      <UiTag v-if="p.exercise" solid class="absolute top-2 left-2">Exercise</UiTag>
    </button>
    <!-- The text below the picture opens the project as well; its menu and the name being typed do not. -->
    <div class="px-3 pt-2.5 pb-3" @click="openFromText">
      <div class="flex items-start gap-2">
        <div class="min-w-0 flex-1">
          <input
            v-if="renaming"
            ref="input"
            v-model="newName"
            class="t-input t-input-sm text-body font-semibold"
            type="text"
            maxlength="80"
            aria-label="New name"
            @keydown.enter="finishRename"
            @keydown.esc="renaming = false"
            @blur="finishRename"
          />
          <button
            v-else
            tabindex="-1"
            class="block w-full cursor-default truncate border-0 bg-transparent p-0 text-left font-semibold text-fg"
            v-tip="p.path"
            :disabled="busy || !!p.problem"
          >
            {{ p.name }}
          </button>
          <p v-if="!p.missing" class="m-0 mt-0.5 flex items-center gap-1.5 text-xs text-muted">
            <component :is="p.exercise ? IconTask : IconCube" class="size-3.5 shrink-0" />
            <span class="truncate">{{ p.exerciseName ? `${p.exerciseName} · ${p.stationName}` : p.stationName }}</span>
          </p>
          <UiMessage v-if="p.problem" class="mt-2" shape="line">{{ p.problem }}</UiMessage>
        </div>
        <div class="-mr-1" @click.stop>
          <UiMenu :items="menu" :label="`More for ${p.name}`" />
        </div>
      </div>
      <!-- Below both, so that how the check went ends at the card's edge, under the menu. -->
      <p v-if="!p.problem" class="m-0 mt-2 flex items-center justify-between gap-2 text-xs text-faint">
        <span class="truncate" v-tip="exact(p.modified)">{{ ago(p.modified) }}<span v-if="folder" v-tip="p.path"> · in {{ folder }}</span></span>
        <span v-if="check" class="flex shrink-0 items-center gap-1 font-medium" :class="check.class" v-tip="check.tip">
          <component :is="check.icon" class="size-3.5" />{{ check.text }}
        </span>
      </p>
    </div>
  </article>
</template>
