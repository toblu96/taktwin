<script setup lang="ts">
import { expert } from '../state/expert'
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { Service } from '../../bindings/github.com/toblu96/taktwin/internal/simapp'
import type { Example, ProjectInfo } from '../../bindings/github.com/toblu96/taktwin/internal/simapp/models'
import { ask } from '../state/ask'
import { filesRead, importProject, newProject, openProjectFile, projectError } from '../state/sim'
import { handOut } from '../state/original'
import NewProjectDialog from '../components/project/NewProjectDialog.vue'
import ProjectCard from '../components/project/ProjectCard.vue'
import UiPanel from '../ui/UiPanel.vue'
import UiSegmented from '../ui/UiSegmented.vue'
import UiButton from '../ui/UiButton.vue'
import UiMessage from '../ui/UiMessage.vue'
import UiEmpty from '../ui/UiEmpty.vue'
import UiPanelHeader from '../ui/UiPanelHeader.vue'
import UiSearch from '../ui/UiSearch.vue'
import IconSearch from '~icons/fluent/search-20-regular'
import IconAdd from '~icons/fluent/add-20-regular'
import IconOpen from '~icons/fluent/folder-open-20-regular'
import IconWrench from '~icons/fluent/wrench-20-regular'
import IconCube from '~icons/fluent/cube-20-regular'
import IconNext from '~icons/fluent/chevron-right-16-regular'
import IconBox from '~icons/fluent/box-20-regular'
import { onPageKey } from '../ui/modal'

// The app's start: the user's projects, the latest first. While there are none, the page says what
// a project is and offers the ways to the first one, such as the stations the collections open
// with. A project file dropped onto the page opens. Everything in the simulation belongs to a
// project.
const projects = ref<ProjectInfo[]>([])
const examples = ref<Example[]>([])
const read = ref(false)
const busy = ref(false)
const creating = ref(false)
const start = ref<'station' | 'exercise' | 'empty'>('station')
const create = (from: 'station' | 'exercise' | 'empty') => {
  start.value = from
  creating.value = true
}

async function refresh() {
  const [p, e] = await Promise.all([Service.Projects(), Service.Examples()])
  projects.value = p ?? []
  examples.value = e ?? []
  read.value = true
}
onMounted(refresh)
watch(filesRead, refresh)
// A dropped file may be imported and still not open.
watch(projectError, refresh)

// act runs an action and shows what went wrong, in the same place as the app menu's errors.
async function act(what: () => Promise<unknown>) {
  busy.value = true
  projectError.value = ''
  try {
    await what()
  } catch (e) {
    projectError.value = (e as Error).message ?? String(e)
  } finally {
    busy.value = false
    await refresh()
  }
}

async function remove(p: ProjectInfo) {
  if (!(await ask({ title: `Delete the project ${p.name}?`, text: 'Its file is deleted, with its programs. This cannot be undone.', action: 'Delete', danger: true }))) return
  await act(() => Service.DeleteProject(p.path))
}

// Finds a project file that was moved: the one picked opens, and takes the old place in the list.
async function locate(p: ProjectInfo) {
  const path = await Service.ChooseProjectFile()
  if (!path) return
  Service.ForgetProject(p.path)
  await openProjectFile(path)
}

// Hands a project out as a copy for others.
const handout = (p: ProjectInfo) => act(() => handOut(p))

// The kinds to show, once there are projects of both.
type Kind = 'all' | 'station' | 'exercise'
const kind = ref<Kind>('all')
const query = ref('')
const search = ref<InstanceType<typeof UiSearch> | null>(null)
const matches = (...texts: (string | undefined)[]) => {
  const q = query.value.trim().toLowerCase()
  return !q || texts.some((t) => t?.toLowerCase().includes(q))
}
const counts = computed(() => ({
  all: projects.value.length,
  station: projects.value.filter((p) => !p.exercise).length,
  exercise: projects.value.filter((p) => p.exercise).length,
}))
const shown = computed(() => projects.value.filter((p) => (kind.value === 'all' || (kind.value === 'exercise') === !!p.exercise) && matches(p.name, p.stationName, p.exerciseName)))

// The ways to a first project, beside New project.
const none = computed(() => read.value && !projects.value.length)
const ways = computed(() => [
  ...examples.value.map((e) => ({
    key: `example:${e.station}`,
    name: e.stationName,
    about: `The example station of ${e.collection}, as a project of your own`,
    icon: IconCube,
    run: () => act(() => newProject({ station: e.station, exercise: '' })),
  })),
  ...(expert.value ? [{ key: 'empty', name: 'An empty station', about: 'Build your own from the modules of the library', icon: IconWrench, run: () => create('empty') }] : []),
  { key: 'open', name: 'A project file', about: 'Open one you were given, or drop it onto this page', icon: IconOpen, run: () => act(importProject) },
])
const kinds = computed(() => [
  { value: 'all', label: 'All', count: counts.value.all },
  { value: 'station', label: 'Stations', count: counts.value.station },
  { value: 'exercise', label: 'Exercises', count: counts.value.exercise },
])
watch(counts, (c) => {
  if (!c.station || !c.exercise) kind.value = 'all'
})

const columns = 'grid grid-cols-[repeat(auto-fill,minmax(240px,1fr))] gap-4'

// ⌘F or Ctrl+F goes to the filter, Esc clears it.
function key(e: KeyboardEvent) {
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'f') {
    e.preventDefault()
    search.value?.focus()
  }
}
let keysOff: (() => void) | undefined
onMounted(() => (keysOff = onPageKey(key)))
onUnmounted(() => keysOff?.())
</script>

<template>
  <UiPanel as="main" class="group" data-file-drop-target>
    <!-- The scrollbar keeps its room, so that filtering the cards moves nothing sideways. -->
    <div class="min-h-0 flex-1 [scrollbar-gutter:stable] overflow-auto">
      <div class="mx-auto max-w-295 px-8 pt-7 pb-10">
        <header class="mb-5 flex items-end gap-3">
          <div>
            <h1 class="m-0 text-page font-semibold tracking-tight">Projects</h1>
            <p class="m-0 mt-0.5 text-muted">Your work on stations and exercises, saved into its file as you go.</p>
          </div>
          <span class="flex-1" />
          <template v-if="!none">
            <UiButton variant="ghost" :disabled="busy" tip="Open a .taktwin-project file, or drop one onto this page" @click="act(importProject)">
              <IconOpen />Open file…
            </UiButton>
            <UiButton color="amber" :disabled="busy" @click="create('station')"><IconAdd />New project</UiButton>
          </template>
        </header>

        <!-- In the columns of the cards below, so that the search is as wide as one. -->
        <div v-if="projects.length" class="mb-4 items-center" :class="columns">
          <UiSearch ref="search" v-model="query" label="Search projects" />
          <UiSegmented v-if="counts.station && counts.exercise" v-model="kind" label="Show" :options="kinds" class="col-[2/-1] justify-self-start" />
        </div>

        <UiMessage v-if="projectError" class="mb-4" dismissable @dismiss="projectError = ''">{{ projectError }}</UiMessage>

        <div v-if="shown.length" :class="columns">
          <ProjectCard
            v-for="p in shown"
            :key="p.path"
            :project="p"
            :busy="busy"
            @open="act(() => openProjectFile(p.path))"
            @rename="(to) => act(() => Service.RenameProject(p.path, to))"
            @copy="act(() => Service.SaveProjectCopy(p.path))"
            @reveal="act(() => Service.RevealProject(p.path))"
            @handout="handout(p)"
            @remove="remove(p)"
            @forget="act(() => Service.ForgetProject(p.path))"
            @locate="act(() => locate(p))"
          />
        </div>
        <UiEmpty v-else-if="query" title="No project found" :icon="IconSearch">
          Nothing matches “{{ query }}”.
          <template #action><UiButton @click="query = ''">Show all projects</UiButton></template>
        </UiEmpty>
        <!-- Nothing yet: what a project is, and every way to get to the first one. -->
        <div v-else-if="none" class="mx-auto mt-8 max-w-150 rounded-card border border-line bg-s1 px-4 pb-4">
          <UiEmpty title="No projects yet" :icon="IconBox">
            A project holds a station, its PLC programs and your work on it.
            <template #action>
              <UiButton color="amber" :disabled="busy" @click="create('station')"><IconAdd />New project</UiButton>
            </template>
          </UiEmpty>
          <section class="overflow-hidden rounded-card border border-line bg-s0">
            <UiPanelHeader title="Or begin with" />
            <ul class="m-0 list-none border-0 border-t border-solid border-line p-1">
              <li v-for="w in ways" :key="w.key">
                <button
                  class="group/way flex w-full cursor-default items-center gap-3 rounded-control border-0 bg-transparent px-2 py-2 text-left text-fg focus-visible:-outline-offset-2 enabled:hover:bg-hover"
                  :disabled="busy"
                  @click="w.run"
                >
                  <span class="grid size-9 shrink-0 place-items-center rounded-control bg-s3 text-muted"><component :is="w.icon" class="size-5" /></span>
                  <span class="min-w-0 flex-1">
                    <span class="block truncate font-semibold">{{ w.name }}</span>
                    <span class="line-clamp-2 text-xs text-muted">{{ w.about }}</span>
                  </span>
                  <IconNext class="size-4 shrink-0 text-faint group-hover/way:text-fg" />
                </button>
              </li>
            </ul>
          </section>
        </div>
      </div>
    </div>
    <!-- Wails marks the page while a file is dragged over the window. -->
    <div
      class="pointer-events-none absolute inset-3 hidden items-center justify-center rounded-dialog border-2 border-dashed border-accent bg-s0/85 text-title font-semibold text-accent-ink group-[.file-drop-target-active]:flex"
      aria-hidden="true"
    >
      Drop a project file to open it
    </div>
    <NewProjectDialog v-model:open="creating" :start="start" />
  </UiPanel>
</template>
