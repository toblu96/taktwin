<script setup lang="ts">
import { closeBrackets, closeBracketsKeymap } from '@codemirror/autocomplete'
import { defaultKeymap, history, historyKeymap, indentWithTab } from '@codemirror/commands'
import { bracketMatching, indentOnInput, indentUnit } from '@codemirror/language'
import { goToNextChunk, goToPreviousChunk, MergeView } from '@codemirror/merge'
import { searchKeymap } from '@codemirror/search'
import { EditorState, Prec } from '@codemirror/state'
import { drawSelection, EditorView, highlightActiveLine, highlightSpecialChars, keymap, lineNumbers } from '@codemirror/view'
import { computed, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import { ProgramService } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp'
import { diffTheme, editorTheme } from './setup'
import { structuredText } from './stLanguage'
import IconUp from '~icons/fluent/arrow-up-16-regular'
import IconDown from '~icons/fluent/arrow-down-16-regular'
import { versionIcons } from './versions'
import UiIconButton from '../../ui/UiIconButton.vue'
import { setTip } from '../../ui/tip'

// A file of a PLC's program in the start and the solution side by side, as a tab of the program
// editor: both can be changed, and an arrow takes a change of the solution into the start. What
// is typed is saved with Ctrl+S or ⌘S, and when the editor shows another tab. The I/O list
// compares as the program sees it, and changes in its table.
const props = defineProps<{ plc: string; project: string; file: string }>()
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
    const names = new Set(all.filter((f) => (!f.readOnly || f.kind === 'IO') && f.name === props.file).map((f) => f.name))
    const out: File[] = []
    for (const name of [...names].sort((x, y) => Number(io.has(y)) - Number(io.has(x)) || x.localeCompare(y))) {
      const [a, b] = await Promise.all([read('start', name), read('solution', name)])
      out.push({ name, readOnly: io.has(name), start: a, solution: b, savedStart: a, savedSolution: b })
    }
    files.value = out
    active.value = out[0]?.name ?? ''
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
  b.className = 't-btn t-btn-sm'
  b.textContent = '←'
  b.setAttribute('aria-label', 'Take this change into the start')
  setTip(b, 'Take this change into the start')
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
    <section class="flex min-w-0 flex-1 flex-col" aria-label="The start and the solution">
      <div class="grid shrink-0 grid-cols-2 border-0 border-b border-solid border-line text-body">
        <div class="flex h-8 items-center gap-2 px-3">
          <component :is="versionIcons.start" class="size-4 text-muted" />
          <span class="font-semibold">Start</span><span class="text-xs text-muted">what students get</span>
        </div>
        <div class="flex h-8 items-center gap-2 border-0 border-l border-solid border-line bg-accent-soft px-3">
          <component :is="versionIcons.solution" class="size-4 text-accent-ink" />
          <span class="font-semibold">Solution</span><span class="flex-1 text-xs text-accent-ink">only you</span>
          <UiIconButton size="sm" label="The change before" @click="previous"><IconUp /></UiIconButton>
          <UiIconButton size="sm" label="The next change" @click="next"><IconDown /></UiIconButton>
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
