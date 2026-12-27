<script setup lang="ts">
import { computed } from 'vue'
import type { ProjectInfo } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp/models'
import UiMenu, { type MenuEntry } from '../../ui/UiMenu.vue'
import UiMessage from '../../ui/UiMessage.vue'
import UiTag from '../../ui/UiTag.vue'
import ProjectName from './ProjectName.vue'
import { ago, checked, exact, folderOf, madeFrom } from './entry'

// A project file on the projects page: a picture of its station, its name, what the name does not
// say of what it is made from, when it last changed, where it is if not with the others, and how
// its last check went. Clicking it opens it, and its menu has the rest.
const props = defineProps<{ project: ProjectInfo; menu: MenuEntry[]; busy?: boolean }>()
const renaming = defineModel<boolean>('renaming', { required: true })
const emit = defineEmits<{ open: []; rename: [to: string] }>()

const p = computed(() => props.project)
const check = computed(() => checked(p.value))
const folder = computed(() => folderOf(p.value))
// There is no room for both, and where a file is matters more: the picture shows the station.
const from = computed(() => (folder.value ? '' : madeFrom(p.value)))

// A click on the card's text opens the project, as one on its picture does, unless it cannot be opened now.
function openFromText() {
  if (renaming.value || props.busy || p.value.problem) return
  emit('open')
}
</script>

<template>
  <article class="flex flex-col overflow-hidden rounded-card border border-line bg-s1 hover:border-control" :data-project="p.path">
    <button
      class="relative block aspect-2/1 w-full cursor-default overflow-hidden border-0 bg-view p-0 focus-visible:outline-offset-[-3px]"
      :class="p.problem ? 'opacity-60' : ''"
      :disabled="busy || !!p.problem"
      :aria-label="`Open ${p.name}${p.lessonSteps ? ', Lesson' : p.exercise ? ', Exercise' : ''}`"
      v-tip="p.problem"
      @click="emit('open')"
    >
      <img v-if="p.thumbnail" :src="p.thumbnail" alt="" class="block size-full object-cover" :class="p.problem ? 'grayscale' : ''" />
      <img v-else src="/logo.svg" alt="" class="absolute top-1/2 left-1/2 size-14 -translate-1/2" />
      <UiTag v-if="p.exercise" solid class="absolute top-2 left-2">{{ p.lessonSteps ? 'Lesson' : 'Exercise' }}</UiTag>
    </button>
    <!-- The text below the picture opens the project as well; its menu and the name being typed do not. -->
    <div class="pt-1.5 pr-2 pb-2.5 pl-3" @click="openFromText">
      <div class="flex h-7 items-center gap-2">
        <div class="min-w-0 flex-1"><ProjectName v-model:renaming="renaming" :project="p" :busy="busy" @rename="(to) => emit('rename', to)" /></div>
        <div @click.stop><UiMenu size="sm" :items="menu" :label="`More for ${p.name}`" /></div>
      </div>
      <UiMessage v-if="p.problem" class="mt-0.5 mr-1" shape="line">{{ p.problem }}</UiMessage>
      <!-- What gives way when there is little room is what it is made from, never when or how the check went. -->
      <p v-else class="m-0 mr-1 flex items-center text-xs text-muted">
        <span v-if="from" class="truncate" v-tip="from">{{ from }}</span>
        <span v-if="from" class="mx-1">·</span>
        <span class="shrink-0" v-tip="exact(p.modified)">{{ ago(p.modified) }}</span>
        <span v-if="folder" class="ml-1 min-w-0 truncate" v-tip="p.path">· in {{ folder }}</span>
        <span v-if="check" class="ml-auto flex shrink-0 items-center gap-1 pl-2 font-medium" :class="check.class" v-tip="check.tip">
          <component :is="check.icon" class="size-3.5" /><span class="sr-only">Check</span>{{ check.text }}
        </span>
      </p>
    </div>
  </article>
</template>
