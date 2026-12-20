<script setup lang="ts">
import { Clipboard } from '@wailsio/runtime'
import { computed, nextTick, ref, watch } from 'vue'
import { stored } from '../ui/stored'
import HelpDiagram from './HelpDiagram.vue'
import { entryOf, library, loadLibrary, type Entry, type Topic } from './library'
import { tokenize, type TokenKind } from './st'
import IconBack from '~icons/fluent/chevron-left-16-regular'
import IconChevron from '~icons/fluent/chevron-right-12-regular'
import IconClose from '~icons/fluent/dismiss-16-regular'
import IconCopy from '~icons/fluent/copy-16-regular'
import IconDone from '~icons/fluent/checkmark-16-regular'
import IconSearch from '~icons/fluent/search-16-regular'

// The help of the program editor, on its right as VS Code shows a side panel: the function
// blocks and functions the soft PLC brings, to search, each with what it does, its inputs and
// outputs, what is good to know, an example to copy and, for those that work over time, a timing
// diagram. F1 opens it at what the cursor is on, as CODESYS's help does.
const emit = defineEmits<{ close: [] }>()

loadLibrary()

const query = ref('')
const page = ref<string | null>(null)
const pin = ref('')
// What F1 found the name to be, where the help has nothing on it.
const topicWord = ref('')
const about = ref('')
const back = ref<string[]>([])
const openGroups = stored<string[]>('program.helpGroups', [])

const search = ref<HTMLInputElement | null>(null)
const body = ref<HTMLElement | null>(null)

const entry = computed(() => (page.value ? (library.value.find((e) => e.name === page.value) ?? null) : null))
const blocks = computed(() => library.value.filter((e) => e.kind === 'fb'))
const functions = computed(() => library.value.filter((e) => e.kind === 'function'))
const groupsOf = (list: Entry[]) => {
  const out: { name: string; entries: Entry[] }[] = []
  for (const e of list) {
    const g = out.find((x) => x.name === e.group)
    if (g) g.entries.push(e)
    else out.push({ name: e.group, entries: [e] })
  }
  return out
}
const blockGroups = computed(() => groupsOf(blocks.value))
const functionGroups = computed(() => groupsOf(functions.value))

// The search finds an entry by its name, its summary and the words it is known by, every word
// typed somewhere in them; names that start with what is typed come first.
const words = computed(() => query.value.trim().toLowerCase().split(/\s+/).filter(Boolean))
const found = computed(() => {
  const w = words.value
  if (!w.length) return []
  const hits = library.value.filter((e) => {
    const hay = `${e.name} ${e.summary} ${e.words ?? ''} ${e.group}`.toLowerCase()
    return w.every((x) => hay.includes(x))
  })
  const rank = (e: Entry) => (e.name.toLowerCase() === w[0] ? 0 : e.name.toLowerCase().startsWith(w[0]) ? 1 : 2)
  return hits
    .map((e, i) => ({ e, i }))
    .sort((a, b) => rank(a.e) - rank(b.e) || a.i - b.i)
    .map((x) => x.e)
})

// marked splits a text into the parts that match the search and those that do not.
function marked(text: string): { t: string; m: boolean }[] {
  const w = words.value
  if (!w.length) return [{ t: text, m: false }]
  const re = new RegExp(`(${w.map((x) => x.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')).join('|')})`, 'gi')
  return text
    .split(re)
    .filter(Boolean)
    .map((t) => ({ t, m: w.includes(t.toLowerCase()) }))
}

function open(name: string, at = '') {
  if (page.value && page.value !== name) back.value.push(page.value)
  page.value = name
  pin.value = at.toUpperCase()
  void nextTick(() => {
    const row = body.value?.querySelector<HTMLElement>('[data-pin-on]')
    if (row) row.scrollIntoView({ block: 'nearest' })
    else body.value?.scrollTo({ top: 0 })
  })
}

function goBack() {
  page.value = back.value.pop() ?? null
  pin.value = ''
  void nextTick(() => body.value?.scrollTo({ top: 0 }))
}

// show opens what F1 found: an entry, at a pin, or the search for a name the help has nothing
// on, with what that name is. Without a topic, it shows the list and its search.
async function show(t: Topic) {
  await loadLibrary()
  back.value = []
  if (t.entry && entryOf(t.entry)) {
    query.value = ''
    open(entryOf(t.entry)!.name, t.pin ?? '')
    return
  }
  page.value = null
  query.value = t.word ?? ''
  topicWord.value = t.word ?? ''
  about.value = t.about ?? ''
  await nextTick()
  if (!t.word) focusSearch()
}

function focusSearch() {
  search.value?.focus()
  search.value?.select()
}

watch(query, (q) => {
  if (q) page.value = null
  if (q !== topicWord.value) about.value = ''
})

function searchKey(e: KeyboardEvent) {
  if (e.key === 'Enter' && found.value[0]) open(found.value[0].name)
  else if (e.key === 'Escape' && query.value) {
    e.stopPropagation()
    query.value = ''
  }
}

function toggleGroup(name: string) {
  openGroups.value = openGroups.value.includes(name) ? openGroups.value.filter((g) => g !== name) : [...openGroups.value, name]
}

const pinOn = (p: { name: string; also?: string }) => !!pin.value && (p.name.toUpperCase() === pin.value || p.also?.toUpperCase() === pin.value)
const pinColour = (p: { dir: string; type: string }) => (p.dir === 'in' ? '' : p.dir === 'out' && p.type !== 'BOOL' ? 'text-[var(--t-code-keyword)]' : 'text-focus')
const where = computed(() => (entry.value ? `${entry.value.kind === 'fb' ? 'Function blocks' : 'Functions'} › ${entry.value.group}` : ''))

// The example, coloured as the editor colours code.
const CODE: Partial<Record<TokenKind, string>> = {
  keyword: 'font-semibold text-[var(--t-code-keyword)]',
  type: 'text-[var(--t-code-type)]',
  function: 'text-[var(--t-code-function)]',
  comment: 'italic text-[var(--t-code-comment)]',
  string: 'text-[var(--t-code-string)]',
  number: 'text-[var(--t-code-number)]',
  bool: 'text-[var(--t-code-number)]',
  address: 'text-[var(--t-code-address)]',
}
const example = computed(() => (entry.value ? tokenize(entry.value.example).map((t) => ({ text: t.text, cls: CODE[t.kind] ?? '' })) : []))

const copied = ref(false)
let copiedTimer = 0
async function copy() {
  const text = entry.value?.example ?? ''
  try {
    await Clipboard.SetText(text)
  } catch {
    await navigator.clipboard?.writeText(text).catch(() => undefined)
  }
  copied.value = true
  window.clearTimeout(copiedTimer)
  copiedTimer = window.setTimeout(() => (copied.value = false), 1500)
}

function key(e: KeyboardEvent) {
  if (e.key !== 'Escape') return
  e.stopPropagation()
  e.preventDefault()
  emit('close')
}

defineExpose({ show, focusSearch })

const heading = 't-section-title mt-4 mb-1.5'
const rowBase = 'grid w-full cursor-default items-baseline gap-2.5 rounded-[5px] border-0 bg-transparent py-1 pr-2 text-left hover:bg-hover focus-visible:-outline-offset-2'
const row = `${rowBase} grid-cols-[84px_1fr] pl-2`
// A row in an open group of functions, in by the width of the group's arrow.
const nested = `${rowBase} grid-cols-[84px_1fr] pl-6.5`
</script>

<template>
  <section class="flex h-full min-h-0 flex-col overflow-hidden rounded-card border border-solid border-line bg-s0" aria-label="Help" @keydown="key">
    <div class="flex h-9 shrink-0 items-center pr-1.5 pl-3">
      <h3 class="t-section-title m-0 flex-1">Help</h3>
      <button class="t-icon-btn size-6" aria-label="Close the help (Esc)" title="Close the help (Esc)" @click="emit('close')"><IconClose class="size-4" /></button>
    </div>
    <div class="relative mx-2.5 mb-2 shrink-0">
      <IconSearch class="pointer-events-none absolute top-1.5 left-2 size-4 text-faint" />
      <input
        ref="search"
        v-model="query"
        class="t-input pl-8"
        type="search"
        placeholder="Search, such as edge, delay or count"
        aria-label="Search the help"
        spellcheck="false"
        @keydown="searchKey"
      />
    </div>
    <div ref="body" class="min-h-0 flex-1 overflow-auto px-1.5 pb-4 select-text">
      <!-- A page. -->
      <article v-if="entry" class="px-2.5">
        <div class="-ml-1.5 flex h-7 items-center gap-1 text-xs text-muted">
          <button
            class="t-icon-btn size-6"
            :aria-label="back.length ? `Back to ${back.at(-1)}` : 'Back to the list'"
            :title="back.length ? `Back to ${back.at(-1)}` : 'Back to the list'"
            @click="goBack"
          >
            <IconBack class="size-3.5" />
          </button>
          {{ where }}
        </div>
        <div class="mt-1.5 flex flex-wrap items-baseline gap-2">
          <h2 class="m-0 font-mono text-xl font-semibold text-fg">{{ entry.name }}</h2>
          <span class="rounded border border-solid border-line px-1.5 text-[11px]/4 text-muted">{{ entry.kind === 'fb' ? 'Function block' : 'Function' }}</span>
          <span class="rounded border border-solid border-line px-1.5 text-[11px]/4 text-muted">{{ entry.library }}</span>
        </div>
        <p class="mt-2 mb-0 text-[13.5px]/5 text-fg">{{ entry.text }}</p>
        <p v-if="entry.call" class="mt-2 mb-0 rounded-control bg-s1 px-3 py-1.5 font-mono text-xs text-fg">{{ entry.call }}</p>

        <template v-if="entry.diagram">
          <h4 :class="heading">How it behaves</h4>
          <HelpDiagram :diagram="entry.diagram" :name="entry.name" />
        </template>

        <h4 :class="heading">{{ entry.kind === 'fb' ? 'Inputs and outputs' : 'Inputs and result' }}</h4>
        <!-- One grid for all rows, so that names, types and texts line up. -->
        <div class="-mx-2 grid grid-cols-[max-content_max-content_1fr] gap-y-0.5 text-[12.5px]/[17px]">
          <div
            v-for="p in entry.pins"
            :key="p.name"
            class="col-span-3 grid grid-cols-subgrid items-baseline gap-x-2.5 rounded-[5px] px-2 py-[3px]"
            :class="pinOn(p) ? 'bg-highlight outline outline-1 -outline-offset-1 outline-focus' : ''"
            :data-pin-on="pinOn(p) ? '' : undefined"
          >
            <span class="flex flex-col">
              <b class="font-mono font-semibold" :class="pinColour(p)">{{ p.name }}</b>
              <span v-if="p.also" class="text-[11px] text-faint" :title="`The name IEC 61131-3 gives it, which works as well`">or {{ p.also }}</span>
            </span>
            <span class="font-mono text-faint">{{ p.type }}</span>
            <span class="text-fg">{{ p.text }}</span>
          </div>
        </div>

        <template v-if="entry.notes?.length">
          <h4 :class="heading">Good to know</h4>
          <ul class="m-0 flex flex-col gap-1 pl-4 text-[12.5px]/[18px] text-fg">
            <li v-for="(n, i) in entry.notes" :key="i">{{ n }}</li>
          </ul>
        </template>

        <div class="mt-4 mb-1.5 flex items-center">
          <h4 class="t-section-title m-0 flex-1">Example</h4>
          <button class="t-btn h-6 gap-1.5 px-2 text-xs" :aria-label="copied ? 'Copied' : 'Copy the example'" @click="copy">
            <component :is="copied ? IconDone : IconCopy" class="size-3.5" />{{ copied ? 'Copied' : 'Copy' }}
          </button>
        </div>
        <pre
          class="m-0 rounded-control bg-s1 px-3 py-2 font-mono text-xs/[19px] break-words whitespace-pre-wrap [tab-size:4]"
        ><span v-for="(t, i) in example" :key="i" :class="t.cls">{{ t.text }}</span></pre>

        <template v-if="entry.see?.length">
          <h4 :class="heading">See also</h4>
          <div class="flex flex-wrap gap-1.5">
            <button v-for="s in entry.see" :key="s" class="t-btn h-6 px-2 font-mono text-xs" @click="open(s)">{{ s }}</button>
          </div>
        </template>
      </article>

      <!-- What the search finds. -->
      <template v-else-if="words.length">
        <p v-if="about" class="mx-2.5 mt-1 mb-2 text-[13px]/[19px] text-fg">
          <b class="font-mono font-semibold">{{ topicWord }}</b>{{ about.slice(topicWord.length) }}: the help covers the function blocks and functions the PLC brings.
        </p>
        <p v-if="!found.length && !about" class="mx-2.5 mt-1 mb-2 text-[12.5px] text-muted">Nothing found for “{{ query.trim() }}”.</p>
        <button v-if="!found.length" class="t-btn mx-2.5 h-7 px-2.5" @click="query = ''">Show the whole list</button>
        <template v-for="kind in ['fb', 'function']" :key="kind">
          <template v-if="found.some((e) => e.kind === kind)">
            <h4 :class="[heading, 'mx-2.5']">{{ kind === 'fb' ? 'Function blocks' : 'Functions' }}</h4>
            <button v-for="e in found.filter((x) => x.kind === kind)" :key="e.name" :class="row" @click="open(e.name)">
              <b class="truncate font-mono text-[12.5px] font-semibold text-fg">{{ e.name }}</b>
              <span class="text-[12.5px]/[17px] text-muted"
                ><template v-for="(s, i) in marked(e.summary)" :key="i"
                  ><mark v-if="s.m" class="bg-transparent text-fg underline decoration-focus underline-offset-2">{{ s.t }}</mark><template v-else>{{ s.t }}</template></template
                ></span
              >
            </button>
          </template>
        </template>
      </template>

      <!-- The list. -->
      <template v-else>
        <h4 :class="[heading, 'mx-2.5 mt-1']">Function blocks</h4>
        <template v-for="g in blockGroups" :key="g.name">
          <p class="mx-2.5 mt-2 mb-0.5 text-xs text-muted">{{ g.name }}</p>
          <button v-for="e in g.entries" :key="e.name" :class="row" @click="open(e.name)">
            <b class="truncate font-mono text-[12.5px] font-semibold text-fg">{{ e.name }}</b>
            <span class="text-[12.5px]/[17px] text-muted">{{ e.summary }}</span>
          </button>
        </template>
        <h4 :class="[heading, 'mx-2.5 mt-5']">Functions</h4>
        <template v-for="g in functionGroups" :key="g.name">
          <button
            class="flex h-7 w-full cursor-default items-center gap-1.5 rounded-[5px] border-0 bg-transparent px-2 text-left text-[13px] text-fg hover:bg-hover focus-visible:-outline-offset-2"
            :aria-expanded="openGroups.includes(g.name)"
            @click="toggleGroup(g.name)"
          >
            <IconChevron class="size-3 shrink-0 text-muted" :class="openGroups.includes(g.name) ? 'rotate-90' : ''" />
            <span class="shrink-0">{{ g.name }}</span>
            <span v-if="!openGroups.includes(g.name)" class="min-w-0 truncate font-mono text-[11px] text-faint">{{
              g.entries
                .slice(0, 4)
                .map((e) => e.name)
                .join(', ') + (g.entries.length > 4 ? ' …' : '')
            }}</span>
            <span class="ml-auto pl-2 text-[11px] text-faint">{{ g.entries.length }}</span>
          </button>
          <template v-if="openGroups.includes(g.name)">
            <button v-for="e in g.entries" :key="e.name" :class="nested" @click="open(e.name)">
              <b class="truncate font-mono text-[12.5px] font-semibold text-fg">{{ e.name }}</b>
              <span class="text-[12.5px]/[17px] text-muted">{{ e.summary }}</span>
            </button>
          </template>
        </template>
      </template>
    </div>
  </section>
</template>
