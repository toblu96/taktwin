<script setup lang="ts">
import { autocompletion, closeBrackets, closeBracketsKeymap, completionKeymap, startCompletion, type CompletionContext, type CompletionResult } from '@codemirror/autocomplete'
import { defaultKeymap, history, historyKeymap, indentLess, indentMore, toggleComment } from '@codemirror/commands'
import { bracketMatching, foldGutter, foldKeymap, indentOnInput, indentUnit } from '@codemirror/language'
import { lintGutter, lintKeymap, setDiagnostics, type Action, type Diagnostic } from '@codemirror/lint'
import { highlightSelectionMatches, searchKeymap } from '@codemirror/search'
import { Chunk } from '@codemirror/merge'
import { Compartment, EditorSelection, EditorState, Prec, RangeSet, StateEffect, StateField, Text, type Range } from '@codemirror/state'
import {
  Decoration,
  drawSelection,
  EditorView,
  gutter,
  GutterMarker,
  highlightActiveLine,
  highlightActiveLineGutter,
  highlightSpecialChars,
  hoverTooltip,
  keymap,
  lineNumbers,
  rectangularSelection,
  crosshairCursor,
  dropCursor,
  WidgetType,
  type DecorationSet,
} from '@codemirror/view'
import { computed, nextTick, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import type { Completion } from './complete'
import { tokenize, wordAt, type Monitored } from './st'
import { editorTheme as theme } from './setup'
import { closeBlock, structuredText } from './stLanguage'
import UiButton from '../../ui/UiButton.vue'

// A code editor for Structured Text, on CodeMirror: what VS Code does with text, such as moving
// lines (Alt+↑/↓), several cursors, search and replace, folding and comments (Ctrl/⌘+/), with
// CODESYS's completion (Ctrl+Space), Format Document (Shift+Alt+F), mistakes underlined as they
// are typed, quick fixes such as declaring a name or adding a missing ;, Fix mistakes for all of
// them (Shift+Alt+.), and blocks closed as they are opened.
//
// Online it shows the program as CODESYS does: the value of each variable in a box after its
// name, while the code can still be edited. A click on a value prepares one to write or force.
const props = defineProps<{
  modelValue: string
  readOnly?: boolean
  // A mark's fix, where it has one, mends it at its place: delete characters make way for insert.
  marks?: { line: number; col?: number; severity: string; msg: string; fix?: { title: string; delete: number; insert: string } }[]
  // monitor finds a variable by its name as the code writes it; set while online.
  monitor?: (name: string) => Monitored | null
  prepared?: Record<string, string>
  // scope says whose values show, such as PLC_PRG or PLC_PRG.stepHandler.
  scope?: string
  // downloads changes with each download, which shows the values again.
  downloads?: number
  // goto moves the cursor to a line; n changes for each jump, also to the same line.
  goto?: { line: number; col: number; n: number } | null
  // complete lists what fits at an offset of the text, for Ctrl+Space.
  complete?: (text: string, offset: number) => Completion | null
  // place is where the cursor and the view were left, to come back to.
  place?: { cursor: number; top: number } | null
  // other is the same file of the other version of the program, whose lines that differ are
  // marked beside them, and otherLabel what that version is called.
  other?: string | null
  otherLabel?: string
}>()
const emit = defineEmits<{
  'update:modelValue': [string]
  save: []
  format: []
  fix: []
  // help asks for the help on what is at an offset: F1, as CODESYS has it.
  help: [offset: number]
  prepare: [path: string, value: string | null]
  place: [place: { cursor: number; top: number }]
}>()

const host = ref<HTMLDivElement | null>(null)
const view = shallowRef<EditorView | null>(null)
const readOnlyConf = new Compartment()

// --- Values while online, as widgets after the names.

class ValueWidget extends WidgetType {
  constructor(
    readonly m: Monitored,
    readonly prepared: string | undefined,
  ) {
    super()
  }
  eq(o: ValueWidget) {
    return o.m.path === this.m.path && o.m.value === this.m.value && o.m.forced === this.m.forced && o.prepared === this.prepared
  }
  toDOM() {
    const el = document.createElement('span')
    const m = this.m
    el.className = ['cm-value', m.type === 'BOOL' ? (m.value === 'TRUE' ? 'on' : 'off') : '', m.forced ? 'forced' : '', m.writable ? 'writable' : ''].filter(Boolean).join(' ')
    el.textContent = this.prepared === undefined ? m.value : `${m.value} <${this.prepared}>`
    el.dataset.path = m.path
    el.dataset.type = m.type
    el.dataset.value = m.value
    el.title = m.writable ? `${m.path} : ${m.type}. Click to prepare a value, then F7 forces it, Ctrl+F7 writes it once.` : `${m.path} : ${m.type}`
    return el
  }
  ignoreEvent() {
    return false
  }
}

const setValues = StateEffect.define<Range<Decoration>[]>()
const valuesField = StateField.define<DecorationSet>({
  create: () => Decoration.none,
  update(deco, tr) {
    for (const e of tr.effects) if (e.is(setValues)) return Decoration.set(e.value, true)
    return deco.map(tr.changes)
  },
  provide: (f) => EditorView.decorations.from(f),
})

const showValues = ref(true)
watch(
  () => props.downloads,
  () => (showValues.value = true),
)

// Where each value goes: after a name, a dotted one such as t.Q as one; the formal
// parameters of a call, IN := in t(IN := x), have none. It reads the values, so that it
// follows them as they change.
const values = computed(() => {
  if (!props.monitor || !showValues.value) return []
  const src = props.modelValue
  const toks = tokenize(src)
  const significant = (i: number, step: number) => {
    for (let j = i + step; j >= 0 && j < toks.length; j += step) if (toks[j].kind !== 'space' && toks[j].kind !== 'comment') return toks[j]
    return null
  }
  const out: { at: number; m: Monitored; prepared?: string }[] = []
  for (let i = 0; i < toks.length; i++) {
    if (toks[i].kind !== 'ident') continue
    const first = i
    while (toks[i + 1]?.text === '.' && toks[i + 2]?.kind === 'ident') i += 2
    const name = toks
      .slice(first, i + 1)
      .map((x) => x.text)
      .join('')
    const before = significant(first, -1)?.text
    const after = significant(i, 1)?.text
    if (before === '.' || after === '=>' || (after === ':=' && (before === '(' || before === ','))) continue
    const m = props.monitor(name)
    if (m) out.push({ at: toks[i].start + toks[i].text.length, m, prepared: props.prepared?.[m.path] })
  }
  return out
})

watch(values, (list) => {
  const v = view.value
  if (!v) return
  const len = v.state.doc.length
  const deco = list.filter((x) => x.at <= len).map((x) => Decoration.widget({ widget: new ValueWidget(x.m, x.prepared), side: 1 }).range(x.at))
  v.dispatch({ effects: setValues.of(deco) })
})

// The value being prepared in a box, for a variable that is not a BOOL.
const prep = ref<{ path: string; x: number; y: number; text: string } | null>(null)
const prepInput = ref<HTMLInputElement | null>(null)

function clickValue(el: HTMLElement) {
  if (!el.classList.contains('writable')) return
  const path = el.dataset.path!
  const value = el.dataset.value!
  const now = props.prepared?.[path]
  if (el.dataset.type === 'BOOL') {
    // As CODESYS: the other value, then this one, then none.
    const other = value === 'TRUE' ? 'FALSE' : 'TRUE'
    emit('prepare', path, now === undefined ? other : now === other ? value : null)
    return
  }
  const r = el.getBoundingClientRect()
  const c = host.value!.parentElement!.getBoundingClientRect()
  prep.value = { path, x: r.left - c.left, y: r.bottom - c.top + 2, text: now ?? value }
  void nextTick(() => {
    prepInput.value?.focus()
    prepInput.value?.select()
  })
}

function prepareDone(keep: boolean) {
  const p = prep.value
  prep.value = null
  if (keep && p) emit('prepare', p.path, p.text.trim() === '' ? null : p.text.trim())
  view.value?.focus()
}

// --- The lines that differ from the other version, marked beside them.

class OtherMark extends GutterMarker {
  constructor(readonly text: string) {
    super()
  }
  eq(o: OtherMark) {
    return o.text === this.text
  }
  toDOM() {
    const el = document.createElement('span')
    el.className = 'cm-otherMark'
    el.title = this.text
    return el
  }
}

const setOther = StateEffect.define<RangeSet<GutterMarker>>()
const otherField = StateField.define<RangeSet<GutterMarker>>({
  create: () => RangeSet.empty,
  update(marks, tr) {
    for (const e of tr.effects) if (e.is(setOther)) return e.value
    return marks.map(tr.changes)
  },
})
// Tab types a tab where the cursor is, such as between a variable's name and its type, and
// indents the lines only of a selection that spans lines, as VS Code does; Shift+Tab takes the
// indent away.
function tab(view: EditorView) {
  const { state } = view
  if (state.readOnly) return false
  if (state.selection.ranges.some((r) => state.doc.lineAt(r.from).number !== state.doc.lineAt(r.to).number)) return indentMore(view)
  view.dispatch(state.update(state.replaceSelection('\t'), { scrollIntoView: true, userEvent: 'input' }))
  return true
}

// The marker of a block that folds, as VS Code draws it: a chevron that points down while the block
// is open and right when it is folded, centred on its line.
function foldMarker(open: boolean) {
  const el = document.createElement('span')
  el.className = open ? 'cm-foldMarker' : 'cm-foldMarker cm-folded'
  el.title = open ? 'Fold' : 'Unfold'
  el.innerHTML =
    '<svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true"><path d="M4 6l4 4 4-4" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"/></svg>'
  return el
}
const otherGutter = [otherField, gutter({ class: 'cm-otherGutter', markers: (v) => v.state.field(otherField) })]

// otherMarks marks each line of a chunk that differs, with what the other version has there.
function otherMarks(doc: Text) {
  if (props.other == null) return RangeSet.empty
  const theirs = Text.of(props.other.split('\n'))
  const marks: Range<GutterMarker>[] = []
  for (const c of Chunk.build(theirs, doc)) {
    const text = c.fromA < c.toA ? theirs.sliceString(c.fromA, c.endA) : ''
    const mark = new OtherMark(text ? `${props.otherLabel ?? 'The other version'} has here:\n${text}` : `${props.otherLabel ?? 'The other version'} has nothing here`)
    const first = doc.lineAt(Math.min(c.fromB, doc.length)).number
    const last = c.fromB < c.toB ? doc.lineAt(c.endB).number : first
    for (let n = first; n <= last; n++) marks.push(mark.range(doc.line(n).from))
  }
  return RangeSet.of(marks, true)
}

let otherTimer = 0
function markOther() {
  window.clearTimeout(otherTimer)
  otherTimer = window.setTimeout(() => {
    const v = view.value
    if (v) v.dispatch({ effects: setOther.of(otherMarks(v.state.doc)) })
  }, 300)
}
watch(() => props.other, markOther)

// --- Completion, as CODESYS lists components.

const KINDS = ['local', 'member', 'input', 'output', 'io', 'global', 'program', 'fb', 'function', 'type', 'value', 'keyword']

function completions(ctx: CompletionContext): CompletionResult | null {
  if (!props.complete || props.readOnly) return null
  const word = ctx.matchBefore(/[A-Za-z0-9_]*/)
  const afterDot = ctx.state.sliceDoc(ctx.pos - 1, ctx.pos) === '.'
  // After a call's bracket or a comma in it, the list opens with its parameters.
  const afterOpen = !!ctx.matchBefore(/[(,][ \t]*/)
  const typed = !!word && word.from < word.to
  if (!ctx.explicit && !afterDot && !typed && !afterOpen) return null
  const c = props.complete(ctx.state.doc.toString(), ctx.pos)
  if (!c || !c.items.length || (!ctx.explicit && !afterDot && !typed && !c.params)) return null
  return {
    from: c.from,
    filter: false,
    options: c.items.map((it, i) => ({
      label: it.label,
      detail: it.detail,
      info: it.doc || undefined,
      apply: it.apply,
      type: KINDS.includes(it.kind) ? it.kind : undefined,
      boost: -i,
    })),
  }
}

// --- Hover: a variable's value online, or what it is.

const hover = hoverTooltip((v, pos) => {
  const src = v.state.doc.toString()
  const word = wordAt(src, pos)
  if (!word) return null
  let text = ''
  const m = props.monitor?.(word)
  if (m) text = `${word} = ${m.value} : ${m.type}`
  else if (props.complete) {
    let end = pos
    while (/[A-Za-z0-9_]/.test(src[end] ?? '')) end++
    const last = word.split('.').pop()!.toUpperCase()
    const item = props.complete(src, end)?.items.find((it) => it.label.toUpperCase() === last)
    if (item && item.kind !== 'keyword') text = [item.detail ? `${item.label} : ${item.detail}` : item.label, item.doc].filter(Boolean).join('\n')
  }
  if (!text) return null
  let from = pos
  while (from > 0 && /[A-Za-z0-9_.]/.test(src[from - 1])) from--
  return {
    pos: from,
    above: true,
    create: () => {
      const dom = document.createElement('div')
      dom.className = 'cm-hover'
      dom.textContent = text
      return { dom }
    },
  }
})

// --- Mistakes, underlined, with a quick fix to declare a name.

// declare adds a variable to the file's first VAR section, or a new one after the POU's first
// line, as CODESYS's auto declare does.
function declare(v: EditorView, name: string, type: string) {
  const doc = v.state.doc
  let at = -1
  let indent = '\t'
  for (let n = 1; n <= doc.lines; n++) {
    if (!/^\s*VAR\s*(\(\*.*\*\)|\/\/.*)?$/i.test(doc.line(n).text)) continue
    for (let k = n + 1; k <= doc.lines; k++) {
      const l = doc.line(k)
      if (/^\s*END_VAR\b/i.test(l.text)) {
        at = l.from
        indent = /^\s*/.exec(doc.line(n).text)![0] + '\t'
        break
      }
    }
    break
  }
  let insert = `${indent}${name} : ${type};\n`
  if (at < 0) {
    let header = 1
    for (let n = 1; n <= doc.lines; n++)
      if (/^\s*(PROGRAM|FUNCTION_BLOCK|FUNCTION)\b/i.test(doc.line(n).text)) {
        header = n
        break
      }
    at = doc.line(header).to + 1 > doc.length ? doc.length : doc.line(header).to + 1
    insert = `VAR\n\t${name} : ${type};\nEND_VAR\n`
  }
  v.dispatch({ changes: { from: at, insert }, userEvent: 'input' })
}

function diagnostics(): Diagnostic[] {
  const v = view.value
  if (!v) return []
  const doc = v.state.doc
  return (props.marks ?? []).flatMap((m) => {
    if (m.line < 1 || m.line > doc.lines) return []
    const line = doc.line(m.line)
    const from = Math.min(line.to, line.from + Math.max(0, (m.col ?? 1) - 1))
    let to = from
    while (to < line.to && /[A-Za-z0-9_.%#]/.test(doc.sliceString(to, to + 1))) to++
    if (to === from) to = from === line.to ? from : from + 1
    const undeclared = /^(.+) is not declared$/.exec(m.msg)
    const fix = m.fix
    const actions: Action[] = props.readOnly
      ? []
      : fix
        ? [{ name: fix.title, apply: (view: EditorView, at: number) => view.dispatch({ changes: { from: at, to: at + fix.delete, insert: fix.insert }, userEvent: 'input' }) }]
        : undeclared
          ? ['BOOL', 'INT', 'TIME'].map((type) => ({ name: `Declare as ${type}`, apply: (view: EditorView) => declare(view, undeclared[1], type) }))
          : []
    return [{ from, to, severity: m.severity === 'error' ? 'error' : 'warning', message: m.msg, actions }]
  })
}

watch(
  // By their content: the tool hands new lists of the same marks as it redraws, and passing
  // them on would close a mistake's tooltip while it is being read.
  () => JSON.stringify(props.marks ?? []),
  () => view.value?.dispatch(setDiagnostics(view.value.state, diagnostics())),
)

// --- The editor.

let placeTimer = 0
function reportPlace(v: EditorView) {
  window.clearTimeout(placeTimer)
  placeTimer = window.setTimeout(() => emit('place', { cursor: v.state.selection.main.head, top: v.scrollDOM.scrollTop }), 300)
}

onMounted(() => {
  const keys = [
    { key: 'Mod-s', run: () => (emit('save'), true), preventDefault: true },
    { key: 'F1', run: (v: EditorView) => (emit('help', v.state.selection.main.head), true), preventDefault: true },
  ]
  // Keys with Alt go by the key pressed, not the character it makes: on a Mac, Alt+Shift+F types
  // a character of its own, and Alt+Space a space that does not break.
  const byKey = EditorView.domEventHandlers({
    keydown: (e, v) => {
      const plain = !e.metaKey && !e.ctrlKey
      if (e.code === 'KeyF' && e.altKey && e.shiftKey && plain) {
        // Format Document, as VS Code has it.
        e.preventDefault()
        emit('format')
        return true
      }
      if (e.code === 'Period' && e.altKey && e.shiftKey && plain) {
        // Fix mistakes, beside Format Document: what the compiler can mend in the file.
        e.preventDefault()
        emit('fix')
        return true
      }
      if (e.code === 'Digit7' && e.shiftKey && (e.metaKey || e.ctrlKey) && !e.altKey) {
        // Comment the lines in or out with Ctrl+Shift+7 (⌘⇧7), as CODESYS and VS Code on a Swiss or
        // German keyboard have it, where Shift+7 is the slash; Ctrl+/ (⌘/) does the same.
        e.preventDefault()
        return toggleComment(v)
      }
      if (e.code === 'Space' && (e.ctrlKey || e.altKey) && !e.metaKey && !e.shiftKey) {
        // Ctrl+Space as in CODESYS; Alt+Space as well, as macOS may keep Ctrl+Space for itself.
        e.preventDefault()
        return startCompletion(v)
      }
      return false
    },
  })
  const state = EditorState.create({
    doc: props.modelValue,
    selection: props.place ? EditorSelection.cursor(Math.min(props.place.cursor, props.modelValue.length)) : undefined,
    extensions: [
      lineNumbers(),
      foldGutter({ markerDOM: foldMarker }),
      lintGutter(),
      highlightActiveLineGutter(),
      highlightSpecialChars(),
      history(),
      drawSelection(),
      dropCursor(),
      EditorState.allowMultipleSelections.of(true),
      indentOnInput(),
      bracketMatching(),
      closeBrackets(),
      autocompletion({ override: [completions], icons: true }),
      rectangularSelection(),
      crosshairCursor(),
      highlightActiveLine(),
      highlightSelectionMatches(),
      hover,
      EditorState.tabSize.of(4),
      indentUnit.of('\t'),
      structuredText(),
      valuesField,
      otherGutter,
      readOnlyConf.of(EditorState.readOnly.of(!!props.readOnly)),
      Prec.highest(keymap.of(keys)),
      Prec.highest(byKey),
      Prec.high(keymap.of([{ key: 'Enter', run: closeBlock }])),
      keymap.of([
        ...closeBracketsKeymap,
        ...defaultKeymap,
        ...searchKeymap,
        ...historyKeymap,
        ...foldKeymap,
        ...completionKeymap,
        ...lintKeymap,
        { key: 'Tab', run: tab, shift: indentLess },
      ]),
      theme,
      EditorView.contentAttributes.of({ 'aria-label': 'Structured Text', spellcheck: 'false', autocapitalize: 'off', autocorrect: 'off', tabindex: '0' }),
      EditorView.updateListener.of((u) => {
        if (u.docChanged) emit('update:modelValue', u.state.doc.toString())
        if (u.docChanged && props.other != null) markOther()
        if (u.docChanged || u.selectionSet) reportPlace(u.view)
      }),
      EditorView.domEventHandlers({
        mousedown: (e) => {
          const el = (e.target as HTMLElement).closest<HTMLElement>('.cm-value')
          if (!el) return false
          e.preventDefault()
          if (e.detail === 1) clickValue(el)
          return true
        },
        scroll: (_e, v) => reportPlace(v),
      }),
    ],
  })
  const v = new EditorView({ state, parent: host.value! })
  view.value = v
  v.dispatch(setDiagnostics(v.state, diagnostics()))
  if (values.value.length) v.dispatch({ effects: setValues.of(values.value.map((x) => Decoration.widget({ widget: new ValueWidget(x.m, x.prepared), side: 1 }).range(x.at))) })
  if (props.place) requestAnimationFrame(() => (v.scrollDOM.scrollTop = props.place?.top ?? 0))
  if (props.other != null) v.dispatch({ effects: setOther.of(otherMarks(v.state.doc)) })
})

onBeforeUnmount(() => {
  window.clearTimeout(placeTimer)
  window.clearTimeout(otherTimer)
  view.value?.destroy()
})

// A text changed from outside, such as by Format Document or loading the example, replaces
// what is there; the cursor stays where it can.
watch(
  () => props.modelValue,
  (text) => {
    const v = view.value
    if (!v || text === v.state.doc.toString()) return
    const head = Math.min(v.state.selection.main.head, text.length)
    v.dispatch({ changes: { from: 0, to: v.state.doc.length, insert: text }, selection: EditorSelection.cursor(head) })
  },
)

watch(
  () => props.readOnly,
  (ro) => view.value?.dispatch({ effects: readOnlyConf.reconfigure(EditorState.readOnly.of(!!ro)) }),
)

watch(
  () => props.goto?.n,
  () => {
    const v = view.value
    const g = props.goto
    if (!v || !g) return
    const line = v.state.doc.line(Math.min(Math.max(1, g.line), v.state.doc.lines))
    const at = Math.min(line.to, line.from + Math.max(0, g.col - 1))
    v.dispatch({ selection: EditorSelection.cursor(at), effects: EditorView.scrollIntoView(at, { y: 'center' }) })
    v.focus()
  },
)

// area gives where lines of the text are on the screen, brought into sight, for a
// frame that stands 5 pixels off and covers no line beside them.
function area(from: number, to: number): DOMRect | null {
  const v = view.value
  if (!v) return null
  const line = (n: number) => v.state.doc.line(Math.min(Math.max(n, 1), v.state.doc.lines))
  const box = v.scrollDOM.getBoundingClientRect()
  const top = v.documentTop + v.lineBlockAt(line(from).from).top
  const bottom = v.documentTop + v.lineBlockAt(line(to).from).bottom
  if (top < box.top || bottom > box.bottom) v.dispatch({ effects: EditorView.scrollIntoView(line(from).from, { y: 'nearest' }) })
  const left = v.contentDOM.getBoundingClientRect().left
  const y = Math.max(top, box.top)
  return new DOMRect(left + 4, y + 5, box.right - left - 18, Math.max(Math.min(bottom, box.bottom) - y - 10, 0))
}
defineExpose({ focus: () => view.value?.focus(), area })
</script>

<template>
  <div class="relative flex h-full min-h-0 flex-col bg-s0">
    <div v-if="monitor" class="flex h-7 shrink-0 items-center gap-2 border-0 border-b border-solid border-line bg-s1 px-3 text-xs text-muted">
      <span class="size-1.5 rounded-full bg-ok" />
      <span v-if="showValues">Values of <span class="font-mono text-fg">{{ scope || 'the global variables' }}</span></span>
      <span v-else>Online, values hidden</span>
      <span class="flex-1" />
      <UiButton size="sm" :aria-pressed="showValues" @click="showValues = !showValues">{{ showValues ? 'Hide values' : 'Show values' }}</UiButton>
    </div>
    <div ref="host" class="relative min-h-0 flex-1 overflow-hidden focus-within:outline-2 focus-within:-outline-offset-2 focus-within:outline-focus" />
    <div v-if="prep" class="absolute z-10" :style="{ left: `${prep.x}px`, top: `${prep.y}px` }">
      <input
        ref="prepInput"
        v-model="prep.text"
        class="t-input t-input-sm w-36 font-mono"
        aria-label="Prepared value"
        @keydown.enter.prevent="prepareDone(true)"
        @keydown.esc.prevent="prepareDone(false)"
        @blur="prepareDone(false)"
      />
    </div>
  </div>
</template>
