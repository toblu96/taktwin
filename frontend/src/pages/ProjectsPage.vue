<script setup lang="ts">
import { expert } from '../state/expert'
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { LessonService, Service } from '../../bindings/github.com/toblu96/taktwin/internal/simapp'
import type { Example, LessonInfo, ProjectInfo } from '../../bindings/github.com/toblu96/taktwin/internal/simapp/models'
import { ask } from '../state/ask'
import { filesRead, importProject, newProject, openProjectFile, projectError } from '../state/sim'
import { handOut } from '../state/original'
import NewProjectDialog from '../components/project/NewProjectDialog.vue'
import ProjectCard from '../components/project/ProjectCard.vue'
import ProjectList from '../components/project/ProjectList.vue'
import TaktwinMascot from '../components/shell/TaktwinMascot.vue'
import TaktwinStage from '../components/shell/TaktwinStage.vue'
import { stored } from '../ui/stored'
import type { Sort } from '../ui/UiSortHead.vue'
import type { MenuEntry } from '../ui/UiMenu.vue'
import UiContextMenu from '../ui/UiContextMenu.vue'
import UiPanel from '../ui/UiPanel.vue'
import UiSegmented from '../ui/UiSegmented.vue'
import UiButton from '../ui/UiButton.vue'
import UiMessage from '../ui/UiMessage.vue'
import UiEmpty from '../ui/UiEmpty.vue'
import UiSearch from '../ui/UiSearch.vue'
import IconSearch from '~icons/fluent/search-20-regular'
import IconAdd from '~icons/fluent/add-20-regular'
import IconOpen from '~icons/fluent/folder-open-20-regular'
import IconWrench from '~icons/fluent/wrench-20-regular'
import IconCube from '~icons/fluent/cube-20-regular'
import IconLesson from '~icons/fluent/hat-graduation-20-regular'
import IconNext from '~icons/fluent/chevron-right-16-regular'
import IconCards from '~icons/fluent/grid-20-regular'
import IconList from '~icons/fluent/text-bullet-list-ltr-20-regular'
import IconRename from '~icons/fluent/rename-20-regular'
import IconCopy from '~icons/fluent/copy-20-regular'
import IconFolder from '~icons/fluent/folder-20-regular'
import IconShare from '~icons/fluent/share-20-regular'
import IconDelete from '~icons/fluent/delete-20-regular'
import IconRemove from '~icons/fluent/dismiss-20-regular'
import { onPageKey } from '../ui/modal'

// The app's start: the user's projects as cards, the latest first, or as a list to sort, whichever
// was used last. While there are none, the page says what
// a project is and offers the ways to the first one, such as the stations the collections open
// with. A project file dropped onto the page opens. Everything in the simulation belongs to a
// project.
const projects = ref<ProjectInfo[]>([])
const examples = ref<Example[]>([])
const lessons = ref<LessonInfo[]>([])
const read = ref(false)
const busy = ref(false)
const creating = ref(false)
const start = ref<'station' | 'exercise' | 'empty'>('station')
const create = (from: 'station' | 'exercise' | 'empty') => {
  start.value = from
  creating.value = true
}

async function refresh() {
  const [p, e, l] = await Promise.all([Service.Projects(), Service.Examples(), LessonService.Lessons()])
  projects.value = p ?? []
  examples.value = e ?? []
  lessons.value = l ?? []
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

// What can be done with a project, from its ⋯ and with a right click. A file opened from elsewhere
// is taken off the list rather than deleted, and one that was moved can be found again.
const renaming = ref('')
const menuOf = (p: ProjectInfo): MenuEntry[] =>
  p.missing
    ? [
        { label: 'Locate…', icon: IconSearch, run: () => act(() => locate(p)) },
        { label: 'Remove from list', icon: IconRemove, run: () => act(() => Service.ForgetProject(p.path)) },
      ]
    : [
        { label: 'Rename', icon: IconRename, run: () => (renaming.value = p.path) },
        { label: 'Save a copy…', icon: IconCopy, run: () => act(() => Service.SaveProjectCopy(p.path)) },
        { label: 'Show in folder', icon: IconFolder, run: () => act(() => Service.RevealProject(p.path)) },
        {},
        { label: 'Hand out…', icon: IconShare, run: () => handout(p) },
        {},
        p.inFolder
          ? { label: 'Delete…', icon: IconDelete, danger: true, run: () => remove(p) }
          : { label: 'Remove from list', icon: IconRemove, run: () => act(() => Service.ForgetProject(p.path)) },
      ]
function menuAt(el: Element) {
  const path = el.closest<HTMLElement>('[data-project]')?.dataset.project
  const p = projects.value.find((x) => x.path === path)
  // In the field for a new name, a right click is for its text.
  return p && renaming.value !== p.path ? menuOf(p) : []
}
const openProject = (p: ProjectInfo) => act(() => openProjectFile(p.path))
const rename = (p: ProjectInfo, to: string) => act(() => Service.RenameProject(p.path, to))

const view = stored<'cards' | 'list'>('projects.view', 'cards')
const sort = stored<Sort>('projects.sort', { by: 'changed', down: true })
const views = [
  { value: 'cards', label: 'Cards', icon: IconCards },
  { value: 'list', label: 'List', icon: IconList },
]

// The kinds to show, once there are projects of more than one.
type Kind = 'all' | 'station' | 'exercise' | 'lesson'
const kindOf = (p: ProjectInfo): Kind => (p.lessonSteps ? 'lesson' : p.exercise ? 'exercise' : 'station')
const kind = ref<Kind>('all')
const query = ref('')
const search = ref<InstanceType<typeof UiSearch> | null>(null)
const matches = (...texts: (string | undefined)[]) => {
  const q = query.value.trim().toLowerCase()
  return !q || texts.some((t) => t?.toLowerCase().includes(q))
}
const counts = computed(() => ({
  all: projects.value.length,
  station: projects.value.filter((p) => kindOf(p) === 'station').length,
  exercise: projects.value.filter((p) => kindOf(p) === 'exercise').length,
  lesson: projects.value.filter((p) => kindOf(p) === 'lesson').length,
}))
const shown = computed(() => projects.value.filter((p) => (kind.value === 'all' || kind.value === kindOf(p)) && matches(p.name, p.stationName, p.exerciseName)))

// The ways to a first project, beside New project.
const none = computed(() => read.value && !projects.value.length)
const ways = computed(() => [
  // The first lesson, for someone who starts with PLCs.
  ...lessons.value
    .slice(0, 1)
    .map((l) => ({ key: 'lesson', name: l.name, about: l.description, icon: IconLesson, run: () => act(() => newProject({ station: '', exercise: l.id })) })),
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
  ...[
    { value: 'station', label: 'Stations', count: counts.value.station },
    { value: 'exercise', label: 'Exercises', count: counts.value.exercise },
    { value: 'lesson', label: 'Lessons', count: counts.value.lesson },
  ].filter((k) => k.count),
])
watch(counts, (c) => {
  if (!c[kind.value]) kind.value = 'all'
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
      <div class="mx-auto max-w-295 px-8 pt-6 pb-8">
        <header class="mb-4 flex h-7 items-center gap-2">
          <h1 class="m-0 flex-1 text-page font-semibold tracking-tight">Projects</h1>
          <template v-if="read && !none">
            <UiButton variant="ghost" :disabled="busy" tip="Open a .taktwin-project file, or drop one onto this page" @click="act(importProject)">
              <IconOpen />Open file…
            </UiButton>
            <UiButton color="amber" :disabled="busy" @click="create('station')"><IconAdd />New project</UiButton>
          </template>
        </header>

        <!-- In the columns of the cards below, so that the search is as wide as one. -->
        <div v-if="projects.length" class="mb-4 items-center" :class="columns">
          <UiSearch ref="search" v-model="query" label="Search projects" />
          <div class="col-[2/-1] flex items-center justify-between gap-4">
            <UiSegmented v-if="kinds.length > 2" v-model="kind" label="Show" :options="kinds" />
            <UiSegmented v-model="view" class="ml-auto" label="View" :options="views" hide-labels />
          </div>
        </div>

        <UiMessage v-if="projectError" class="mb-4" dismissable @dismiss="projectError = ''">{{ projectError }}</UiMessage>

        <UiContextMenu v-if="shown.length" :items="menuAt">
          <ProjectList v-if="view === 'list'" v-model:sort="sort" v-model:renaming="renaming" :projects="shown" :menu="menuOf" :busy="busy" @open="openProject" @rename="rename" />
          <div v-else :class="columns">
            <ProjectCard
              v-for="p in shown"
              :key="p.path"
              :renaming="renaming === p.path"
              :project="p"
              :menu="menuOf(p)"
              :busy="busy"
              @update:renaming="(on) => (renaming = on ? p.path : '')"
              @open="openProject(p)"
              @rename="(to) => rename(p, to)"
            />
          </div>
        </UiContextMenu>
        <UiEmpty v-else-if="query" title="No project found">
          <template #picture><TaktwinMascot mood="search" ground class="mb-2 w-44" /></template>
          Nothing matches “{{ query }}”.
          <template #action><UiButton @click="query = ''">Show all projects</UiButton></template>
        </UiEmpty>
        <!-- Nothing yet: what a project is, and every way to get to the first one. -->
        <div v-else-if="none" class="mx-auto max-w-150 overflow-hidden rounded-card border border-line bg-s1">
          <div class="flex h-49 justify-center bg-view"><TaktwinStage class="h-full" mood="playful" /></div>
          <UiEmpty title="No projects yet" class="pt-4 pb-5">
            A project holds a station, its PLC programs and your work on it.
            <template #action>
              <UiButton color="amber" :disabled="busy" @click="create('station')"><IconAdd />New project</UiButton>
            </template>
          </UiEmpty>
          <section class="border-0 border-t border-solid border-line px-1.5 pt-3 pb-1.5" aria-labelledby="begin">
            <h2 id="begin" class="t-label m-0 mb-1 px-2.5">Or begin with</h2>
            <ul class="m-0 list-none p-0">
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
    <!-- Wails marks the page while a file is dragged over the window. The whole section goes grey, and the border stands a little inside it. -->
    <div class="pointer-events-none absolute inset-0 hidden rounded-card-fill bg-s0/85 p-3 group-[.file-drop-target-active]:flex" aria-hidden="true">
      <div class="flex flex-1 items-center justify-center rounded-dialog border-2 border-dashed border-accent text-title font-semibold text-accent-ink">
        Drop a project file to open it
      </div>
    </div>
    <NewProjectDialog v-model:open="creating" :start="start" />
  </UiPanel>
</template>
