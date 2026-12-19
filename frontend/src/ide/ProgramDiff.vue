<script setup lang="ts">
import { closeBrackets, closeBracketsKeymap } from '@codemirror/autocomplete'
import { defaultKeymap, history, historyKeymap, indentWithTab } from '@codemirror/commands'
import { bracketMatching, indentOnInput, indentUnit } from '@codemirror/language'
import { Chunk, goToNextChunk, goToPreviousChunk, MergeView } from '@codemirror/merge'
import { searchKeymap } from '@codemirror/search'
import { EditorState, Prec, Text } from '@codemirror/state'
import { drawSelection, EditorView, highlightActiveLine, highlightSpecialChars, keymap, lineNumbers } from '@codemirror/view'
import { computed, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import { ProgramService } from '../../bindings/github.com/toblu96/taktwin/internal/simapp'
import { diffTheme, editorTheme } from './setup'
import { structuredText } from './stLanguage'
import IconUp from '~icons/fluent/arrow-up-16-regular'
import IconDown from '~icons/fluent/arrow-down-16-regular'

// The start and the solution of a PLC's program side by side, file by file, as the editor shows
// them in Differences: both can be changed, and an arrow takes a change of the solution into the
// start. What is typed is saved with Ctrl+S or ⌘S, and when another file or Edit is chosen. The
// I/O list compares as the program sees it, and changes in its table.
// It shows the file given first, if there is one, or else the first that differs.
const props = defineProps<{ plc: string; project: string; file?: string }>()
const emit = defineEmits<{ error: [message: string] }>()

interface File {
  name: string
  readOnly: boolean
  start: string
  solution: string
  // As saved, to tell what is typed and not yet saved.
  savedStart: string
  savedSolution: string
}

const files = ref<File[]>([])
const active = ref('')
const host = ref<HTMLDivElement | null>(null)
const merge = shallowRef<MergeView | null>(null)
const file = computed(() => files.value.find((f) => f.name === active.value) ?? null)

// How many lines each side has that the other has not.
function counts(f: File) {
  const a = Text.of(f.start.split('\n'))
  const b = Text.of(f.solution.split('\n'))
  let removed = 0
  let added = 0
  for (const c of Chunk.build(a, b)) {
    if (c.fromA < c.toA) removed += a.lineAt(c.endA).number - a.lineAt(c.fromA).number + 1
    if (c.fromB < c.toB) added += b.lineAt(c.endB).number - b.lineAt(c.fromB).number + 1
  }
  return { removed, added }
}
const list = computed(() => files.value.map((f) => ({ ...f, ...counts(f), same: f.start === f.solution })))
const changed = computed(() => list.value.filter((f) => !f.same).length)
const dirty = (f: File) => f.start !== f.savedStart || f.solution !== f.savedSolution

async function read(version: string, name: string) {
  try {
    return await ProgramService.ReadFile(props.plc, version, name)
  } catch {
    // A file that one of them does not have compares as empty.
    return ''
  }
}

async function load() {
  try {
    const [start, solution] = await Promise.all([ProgramService.Open(props.plc, 'start'), ProgramService.Open(props.plc, 'solution')])
    const all = [...(start.files ?? []), ...(solution.files ?? [])]
    const io = new Set(all.filter((f) => f.kind === 'IO').map((f) => f.name))
    const names = new Set(all.filter((f) => !f.readOnly || f.kind === 'IO').map((f) => f.name))
    const out: File[] = []
    for (const name of [...names].sort((x, y) => Number(io.has(y)) - Number(io.has(x)) || x.localeCompare(y))) {
      const [a, b] = await Promise.all([read('start', name), read('solution', name)])
      out.push({ name, readOnly: io.has(name), start: a, solution: b, savedStart: a, savedSolution: b })
    }
    files.value = out
    active.value = out.find((f) => f.name === props.file)?.name ?? list.value.find((f) => !f.same)?.name ?? out[0]?.name ?? ''
  } catch (e) {
    emit('error', (e as Error).message ?? String(e))
  }
}

async function save() {
  for (const f of files.value) {
    if (f.readOnly) continue
    if (f.start !== f.savedStart) {
      await ProgramService.SaveFile(props.project, props.plc, 'start', f.name, f.start)
      f.savedStart = f.start
    }
    if (f.solution !== f.savedSolution) {
      await ProgramService.SaveFile(props.project, props.plc, 'solution', f.name, f.solution)
      f.savedSolution = f.solution
    }
  }
}
function saveNow() {
  save().catch((e) => emit('error', (e as Error).message ?? String(e)))
  return true
}

// The arrow between the two takes a change of the solution into the start.
function revertControl() {
  const b = document.createElement('button')
  b.className = 't-btn'
  b.textContent = '←'
  b.title = 'Take this change into the start'
  b.setAttribute('aria-label', 'Take this change into the start')
  return b
}

function side(doc: string, version: 'start' | 'solution', readOnly: boolean) {
  return {
    doc,
    extensions: [
      EditorState.readOnly.of(readOnly),
      lineNumbers(),
      highlightSpecialChars(),
      history(),
      drawSelection(),
      indentOnInput(),
      bracketMatching(),
      closeBrackets(),
      highlightActiveLine(),
      EditorState.tabSize.of(4),
      indentUnit.of('\t'),
      structuredText(),
      Prec.highest(keymap.of([{ key: 'Mod-s', run: saveNow, preventDefault: true }])),
      keymap.of([...closeBracketsKeymap, ...defaultKeymap, ...searchKeymap, ...historyKeymap, indentWithTab]),
      editorTheme,
      diffTheme,
      // The two sides are narrow, so long lines wrap rather than scroll each on its own.
      EditorView.lineWrapping,
      EditorView.contentAttributes.of({ 'aria-label': version === 'start' ? 'The start' : 'The solution', spellcheck: 'false', autocapitalize: 'off', autocorrect: 'off' }),
      EditorView.updateListener.of((u) => {
        const f = file.value
        if (u.docChanged && f) f[version] = u.state.doc.toString()
      }),
    ],
  }
}

function show() {
  merge.value?.destroy()
  merge.value = null
  const f = file.value
  if (!f || !host.value) return
  merge.value = new MergeView({
    a: side(f.start, 'start', f.readOnly),
    b: side(f.solution, 'solution', f.readOnly),
    parent: host.value,
    revertControls: f.readOnly ? undefined : 'b-to-a',
    renderRevertControl: revertControl,
    // A file the same in both shows whole, rather than as one folded block.
    collapseUnchanged: f.start === f.solution ? undefined : { margin: 3, minSize: 6 },
    gutter: true,
  })
}

async function choose(name: string) {
  if (name === active.value) return
  await save().catch((e) => emit('error', (e as Error).message ?? String(e)))
  active.value = name
}
watch(active, show, { flush: 'post' })

const next = () => merge.value && goToNextChunk(merge.value.b)
const previous = () => merge.value && goToPreviousChunk(merge.value.b)

onMounted(async () => {
  await load()
  show()
})
onBeforeUnmount(() => merge.value?.destroy())

// The editor saves what was typed here before it shows Edit again.
defineExpose({ save, unsaved: () => files.value.some(dirty) })
</script>

<template>
  <div class="flex min-h-0 flex-1">
    <aside class="flex w-56 shrink-0 flex-col border-0 border-r border-solid border-line bg-s1" aria-label="Files">
      <div class="flex h-9 shrink-0 items-center gap-1 pr-1.5 pl-3">
        <h3 class="t-section-title m-0 flex-1">Files</h3>
        <button class="t-icon-btn size-7" title="The change before" aria-label="The change before" @click="previous"><IconUp class="size-4" /></button>
        <button class="t-icon-btn size-7" title="The next change" aria-label="The next change" @click="next"><IconDown class="size-4" /></button>
      </div>
      <ul class="m-0 flex min-h-0 flex-1 list-none flex-col gap-px overflow-auto px-1 pb-2" aria-label="Files of the program">
        <li v-for="f in list" :key="f.name">
          <button
            class="flex h-7 w-full cursor-default items-center gap-2 rounded-[5px] border-0 px-2 text-left text-[13px] text-fg focus-visible:-outline-offset-2"
            :class="f.name === active ? 'bg-highlight' : 'bg-transparent hover:bg-hover'"
            :aria-current="f.name === active ? 'true' : undefined"
            @click="choose(f.name)"
          >
            <span class="min-w-0 flex-1 truncate">{{ f.readOnly ? 'I/O' : f.name.replace(/\.st$/, '') }}</span>
            <span v-if="dirty(f)" class="size-2 shrink-0 rounded-full bg-accent" title="Not saved yet (Ctrl+S or ⌘S)" />
            <span v-if="f.same" class="text-xs text-muted">the same</span>
            <template v-else>
              <span class="font-mono text-xs" :class="f.name === active ? 'text-fg' : 'text-ok'" :title="`${f.added} lines only the solution has`">+{{ f.added }}</span>
              <span class="font-mono text-xs" :class="f.name === active ? 'text-fg' : 'text-danger'" :title="`${f.removed} lines only the start has`">−{{ f.removed }}</span>
            </template>
          </button>
        </li>
      </ul>
      <p class="m-0 shrink-0 border-0 border-t border-solid border-line px-3 py-1.5 text-xs text-muted" role="status">
        {{ changed ? `${changed} of ${list.length} files differ` : 'The start is the solution' }}
      </p>
    </aside>
    <section class="flex min-w-0 flex-1 flex-col" aria-label="The start and the solution">
      <div class="grid shrink-0 grid-cols-2 border-0 border-b border-solid border-line text-[13px]">
        <div class="flex h-8 items-center gap-2 px-3">
          <span class="size-2 rounded-xs bg-control" />
          <span class="font-semibold">Start</span><span class="text-xs text-muted">what students get</span>
        </div>
        <div class="flex h-8 items-center gap-2 border-0 border-l border-solid border-line bg-accent-soft px-3">
          <span class="size-2 rounded-xs bg-accent" />
          <span class="font-semibold">Solution</span><span class="text-xs text-accent-ink">only you</span>
        </div>
      </div>
      <div
        ref="host"
        class="diff min-h-0 flex-1 overflow-auto bg-s0 focus-visible:-outline-offset-2"
        tabindex="0"
        :aria-label="`${active || 'The file'} in the start and the solution`"
      />
    </section>
  </div>
</template>

<style scoped>
.diff :deep(.cm-mergeView) {
  min-height: 100%;
}
.diff :deep(.cm-merge-revert) {
  width: 28px;
  background: var(--t-s1);
  border-left: 1px solid var(--t-line);
  border-right: 1px solid var(--t-line);
}
.diff :deep(.cm-merge-revert button) {
  display: grid;
  place-items: center;
  width: 22px;
  height: 20px;
  margin-left: 2px;
  padding: 0;
  font-size: 12px;
}
</style>
