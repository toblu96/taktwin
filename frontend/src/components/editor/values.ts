import { computed, type Ref } from 'vue'
import type { WatchVar } from '../../../bindings/github.com/toblu96/taktwin/st/models'
import { declared, type Monitored } from './st'

// The values of a running program beside the names of an open file, as CODESYS shows a POU online:
// whose variables the file shows, and what a name in it stands for.
export function useValues(file: Ref<{ name: string; text: string } | null>, vars: Ref<WatchVar[]>) {
  // The variables that have a value of their own, by their path.
  const values = computed(() => {
    const m = new Map<string, WatchVar>()
    const walk = (list: WatchVar[] | null | undefined) => {
      for (const v of list ?? []) {
        if (v.value !== '' && !v.children?.length) m.set(v.path.toUpperCase(), v)
        walk(v.children)
      }
    }
    walk(vars.value)
    return m
  })
  const lists = computed(() => vars.value.filter((v) => v.type === 'GVL').map((v) => v.name))

  // scope is whose variables the file shows: a program's own, or for a function block, those of
  // its first instance.
  const scope = computed(() => {
    const d = file.value ? declared(file.value.text) : null
    if (d?.kind === 'PROGRAM') return d.name
    if (d?.kind === 'FUNCTION_BLOCK') {
      const find = (list: WatchVar[] | null | undefined): string => {
        for (const v of list ?? []) {
          if (v.type.toUpperCase() === d.name.toUpperCase()) return v.path
          const inner = find(v.children)
          if (inner) return inner
        }
        return ''
      }
      return find(vars.value)
    }
    if (d?.kind === 'GVL') return file.value!.name.replace(/\.st$/, '')
    return ''
  })

  function monitor(name: string): Monitored | null {
    const candidates: string[] = []
    if (scope.value) candidates.push(`${scope.value}.${name}`)
    for (const l of lists.value) candidates.push(`${l}.${name}`)
    candidates.push(name)
    for (const c of candidates) {
      const v = values.value.get(c.toUpperCase())
      if (v) return { path: v.path, value: v.value, type: v.type, forced: v.forced, writable: v.writable }
    }
    return null
  }
  return { scope, monitor }
}
