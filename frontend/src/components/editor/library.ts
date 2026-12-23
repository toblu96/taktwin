// The function blocks and functions the soft PLC brings, as the compiler describes them: for
// the help, completion and hover. They come once from the app and stay.
import { shallowRef } from 'vue'
import { ProgramService } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp'
import type { Entry } from '../../../bindings/github.com/toblu96/taktwin/st/models'
import type { Completion } from './complete'
import { KEYWORDS } from './st'

export type { Entry }

export const library = shallowRef<Entry[]>([])
let loading: Promise<void> | null = null

export function loadLibrary(): Promise<void> {
  loading ??= ProgramService.Library()
    .then((l) => void (library.value = l ?? []))
    .catch(() => void (loading = null))
  return loading
}

// isConversion tells a type conversion such as INT_TO_REAL, TO_REAL or TRUNC_INT.
const isConversion = (up: string) => /^[A-Z]+_TO_[A-Z]+$|^TO_[A-Z]+$/.test(up)

// entryOf finds what the help says of a name: a conversion such as INT_TO_REAL is A_TO_B, and
// TRUNC_INT is TRUNC.
export function entryOf(name: string): Entry | undefined {
  let up = name.trim().toUpperCase()
  if (isConversion(up)) up = 'A_TO_B'
  else if (/^TRUNC_[A-Z]+$/.test(up)) up = 'TRUNC'
  return library.value.find((e) => e.name === up)
}

// blockOf finds a standard function block by its type's name, such as TON.
export const blockOf = (type: string) => {
  const e = entryOf(type)
  return e?.kind === 'fb' ? e : undefined
}

// Topic is what F1 opens: an entry, at one of its pins, or what a name of the program is,
// where the help has nothing on it.
export interface Topic {
  entry?: string
  pin?: string
  word?: string
  about?: string
}

const ELEMENTARY = /^(BOOL|[SDL]?INT|U[SDL]?INT|BYTE|[DL]?WORD|L?REAL|TIME|W?STRING|ARRAY)$/

const article = (t: string) => (/^[AEIOU]/i.test(t) ? 'an' : 'a')
// The type of a variable, without its address.
const typeOf = (detail: string) => detail.replace(/\s+AT\s+.*$/i, '').trim()

// topicAt tells what F1 opens at an offset of a file: the function block of an instance or of
// one of its inputs and outputs, at that pin, a function, or what a name of the program is.
// complete is the editor's completion, which knows the names of the program.
export function topicAt(src: string, offset: number, complete: (text: string, offset: number) => Completion | null, pou: string): Topic {
  const isWord = (c: string | undefined) => !!c && /[A-Za-z0-9_]/.test(c)
  let start = offset
  let end = offset
  while (isWord(src[start - 1])) start--
  while (isWord(src[end])) end++
  const word = src.slice(start, end)
  if (!word || /^[0-9]/.test(word)) return {}
  const item = (at: number, name: string) => complete(src, at)?.items.find((it) => it.label.toUpperCase() === name.toUpperCase())

  // A member, as OUT in blink.OUT: the block of what is before the dot.
  if (src[start - 1] === '.' && isWord(src[start - 2])) {
    let s = start - 1
    while (isWord(src[s - 1])) s--
    const owner = item(start - 1, src.slice(s, start - 1))
    const fb = owner && blockOf(typeOf(owner.detail))
    if (fb) return { entry: fb.name, pin: word.toUpperCase() }
  }
  // An input or output named in a call, as ENABLE in blink(ENABLE := …).
  if (/^\s*(:=|=>)/.test(src.slice(end))) {
    const c = complete(src, end)
    const fb = c?.callType ? blockOf(c.callType) : undefined
    if (fb) return { entry: fb.name, pin: word.toUpperCase() }
  }
  const it = item(end, word)
  if (it && ['local', 'global', 'io', 'member', 'input', 'output'].includes(it.kind)) {
    const t = typeOf(it.detail)
    const fb = blockOf(t)
    if (fb) return { entry: fb.name }
    const where = it.kind === 'io' ? 'a name in the I/O list' : it.kind === 'global' ? 'a global variable' : `a variable of ${pou || 'this POU'}`
    return { word, about: `${word} is ${where}${t ? `, ${article(t)} ${t}` : ''}` }
  }
  const e = entryOf(word)
  if (e) return { entry: e.name }
  if (it?.kind === 'program') return { word, about: `${word} is a program of this PLC` }
  if (it?.kind === 'fb') return { word, about: `${word} is a function block of this PLC` }
  if (it?.kind === 'function') return { word, about: `${word} is a function of this PLC` }
  if (it?.kind === 'type') return { word, about: `${word} is a data type of this PLC` }
  const up = word.toUpperCase()
  if (KEYWORDS.has(up) || up === 'TRUE' || up === 'FALSE') return { word, about: `${word} is a word of the language` }
  if (ELEMENTARY.test(up)) return { word, about: `${word} is a type of the language` }
  return { word }
}
