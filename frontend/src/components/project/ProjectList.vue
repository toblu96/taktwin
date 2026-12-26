<script setup lang="ts">
import { computed } from 'vue'
import type { ProjectInfo } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp/models'
import UiMenu, { type MenuEntry } from '../../ui/UiMenu.vue'
import UiMessage from '../../ui/UiMessage.vue'
import UiSortHead, { type Sort } from '../../ui/UiSortHead.vue'
import ProjectName from './ProjectName.vue'
import { ago, checked, exact, folderOf } from './entry'

// The projects as a list with columns to sort by, for many of them, such as what a class handed in:
// by the last check, those that failed come first. A click on a row opens its project.
const props = defineProps<{ projects: ProjectInfo[]; menu: (p: ProjectInfo) => MenuEntry[]; busy?: boolean }>()
const sort = defineModel<Sort>('sort', { required: true })
// The path of the project being renamed.
const renaming = defineModel<string>('renaming', { required: true })
const emit = defineEmits<{ open: [p: ProjectInfo]; rename: [p: ProjectInfo, to: string] }>()

const names = new Intl.Collator('en', { numeric: true, sensitivity: 'base' })
const changed = (p: ProjectInfo) => Date.parse(p.modified ?? '') || 0
const orders: Record<string, (a: ProjectInfo, b: ProjectInfo) => number> = {
  name: (a, b) => names.compare(a.name, b.name),
  kind: (a, b) => Number(!!b.exercise) - Number(!!a.exercise),
  station: (a, b) => names.compare(a.stationName ?? '', b.stationName ?? ''),
  check: (a, b) => (checked(a)?.order ?? 0) - (checked(b)?.order ?? 0),
  changed: (a, b) => changed(a) - changed(b),
}
// Those with nothing in the column come last, and those that are the same in it stay the latest first, whichever way it is sorted.
const rows = computed(() => {
  const order = orders[sort.value.by] ?? orders.changed
  const empty = (p: ProjectInfo) => Number(!!p.problem || (sort.value.by === 'check' && !checked(p)))
  return [...props.projects]
    .sort((a, b) => empty(a) - empty(b) || (sort.value.down ? order(b, a) : order(a, b)) || changed(b) - changed(a))
    .map((p) => ({ p, check: checked(p), folder: folderOf(p) }))
})

function open(p: ProjectInfo) {
  if (renaming.value === p.path || props.busy || p.problem) return
  emit('open', p)
}
</script>

<template>
  <table class="t-table -mx-1.5 w-[calc(100%+12px)] table-fixed">
    <thead>
      <tr>
        <th class="w-18"><span class="sr-only">Picture</span></th>
        <UiSortHead v-model="sort" by="name">Name</UiSortHead>
        <UiSortHead v-model="sort" by="kind" class="w-24">Kind</UiSortHead>
        <UiSortHead v-model="sort" by="station" class="w-[20%]">Station</UiSortHead>
        <UiSortHead v-model="sort" by="check" class="w-30">Last check</UiSortHead>
        <UiSortHead v-model="sort" by="changed" down-first class="w-30">Changed</UiSortHead>
        <th class="w-9"><span class="sr-only">Menu</span></th>
      </tr>
    </thead>
    <tbody>
      <tr v-for="{ p, check, folder } in rows" :key="p.path" :data-project="p.path" @click="open(p)">
        <td class="h-11">
          <span class="grid h-8.5 w-15 place-items-center overflow-hidden rounded-sm bg-view" :class="p.problem ? 'opacity-60 grayscale' : ''">
            <img v-if="p.thumbnail" :src="p.thumbnail" alt="" class="size-full object-cover" />
            <img v-else src="/logo-tiny.svg" alt="" class="size-5" />
          </span>
        </td>
        <td>
          <div class="flex items-baseline gap-2">
            <div class="min-w-0" :class="renaming === p.path ? 'flex-1' : ''">
              <ProjectName
                :renaming="renaming === p.path"
                :project="p"
                :busy="busy"
                stop
                @update:renaming="(on) => (renaming = on ? p.path : '')"
                @rename="(to) => emit('rename', p, to)"
              />
            </div>
            <span v-if="folder" class="max-w-1/2 shrink-0 truncate text-xs text-muted" v-tip="p.path">in {{ folder }}</span>
          </div>
        </td>
        <td v-if="p.problem" colspan="4">
          <UiMessage shape="line">{{ p.problem }}</UiMessage>
        </td>
        <template v-else>
          <td class="text-muted">{{ p.lessonSteps ? 'Lesson' : p.exercise ? 'Exercise' : 'Station' }}</td>
          <td class="truncate text-muted" v-tip="p.stationName">{{ p.stationName }}</td>
          <td>
            <span v-if="check" class="flex w-fit items-center gap-1 text-xs font-medium" :class="check.class" v-tip="check.tip"
              ><component :is="check.icon" class="size-3.5" />{{ check.text }}</span
            >
          </td>
          <td class="text-muted">
            <span v-tip="exact(p.modified)">{{ ago(p.modified) }}</span>
          </td>
        </template>
        <td @click.stop><UiMenu size="sm" :items="menu(p)" :label="`More for ${p.name}`" /></td>
      </tr>
    </tbody>
  </table>
</template>
