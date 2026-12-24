import { computed, shallowRef, watch } from 'vue'
import type { Example, Help, Part, Table } from '../../../bindings/github.com/toblu96/taktwin/internal/modhelp'
import type { ScenePin } from '../../../bindings/github.com/toblu96/taktwin/internal/model'
import type { Sim } from '../../state/sim'

// The help of a module, as Go works it out by running the module on its own. Its texts name a
// signal by its pin, as {W.down}; here it gets the name it has where the reader is.

/** useModuleHelp loads the help of the module whose id the getter gives, again as its settings change. */
export function useModuleHelp(sim: Sim, instance: () => string | null) {
  const help = shallowRef<Help | null>(null)
  // The module that help is of, so that a page can wait for it rather than change under the reader.
  const loaded = shallowRef<string | null>(null)
  let ticket = 0
  const settings = computed(() => JSON.stringify(sim.snapshot.value?.parameters ?? {}))
  watch(
    [instance, sim.scene, settings],
    async () => {
      const id = instance()
      const mine = ++ticket
      let got: Help | null = null
      try {
        got = id === null ? null : ((await sim.service.ModuleHelp?.(id)) ?? null)
      } catch {
        // A module that does not run on its own has no help, and its signals still show.
      }
      if (mine !== ticket) return
      help.value = got
      loaded.value = id
    },
    { immediate: true },
  )
  return { help, loaded }
}

/** notes reports whether a part's signals say more of themselves, such as what a sensor sees. */
export const notes = (p: Part) => !!p.signals?.some((s) => s.note)

/** says reports whether a part has more to it than its signals. */
export const says = (p: Part) => !!(p.text?.length || tables(p).length || examples(p).length || p.notes?.length || notes(p))

/** tables are a part's tables: the one worked out for it, or those the module's author wrote. */
export const tables = (p: Part): Table[] => [...(p.table ? [p.table] : []), ...(p.tables ?? [])]

/** examples are what a part shows over time: what was recorded, or the examples its author wrote. */
export const examples = (p: Part): Example[] => [...(p.diagram ? [{ name: '', diagram: p.diagram, code: '' }] : []), ...(p.examples ?? [])]

/** pages remembers which page of a module's help was open, also as its files are read again. */
export const pages = new Map<string, string>()

/** useSignals names the signals of a module: as the wiring does, and as its program does. */
export function useSignals(sim: Sim, instance: () => string | null) {
  const pins = computed(() => {
    const out = new Map<string, { pin: ScenePin; own: string }>()
    const connectors = sim.scene.value?.instances?.find((i) => i.id === instance())?.connectors ?? []
    for (const c of connectors) for (const pin of c.pins ?? []) out.set(`${c.id}.${pin.pin}`, { pin, own: c.type === 'wires' ? pin.pin : `${c.id}.${pin.pin}` })
    return out
  })
  const pinOf = (key: string) => pins.value.get(key)?.pin ?? null
  function name(key: string) {
    const p = pins.value.get(key)
    if (!p) return key.slice(key.indexOf('.') + 1)
    return p.pin.plcName ? `${p.pin.invert ? '¬' : ''}${p.pin.plcName}` : p.own
  }
  function variable(key: string) {
    const p = pins.value.get(key)
    if (!p) return name(key)
    const plcs = sim.scene.value?.plcs ?? []
    const plc = plcs.find((x) => x.module === p.pin.plc) ?? plcs[0]
    const signal = [...(plc?.inputs ?? []), ...(plc?.outputs ?? [])].find((s) => p.pin.address && s.address === p.pin.address)
    const own = signal?.variable || signal?.name || p.own
    return `${p.pin.invert ? 'NOT ' : ''}${own.replaceAll(/[^\w]/g, '_')}`
  }
  /** split is a text in pieces, those with a key being signals. */
  const split = (text: string) => text.split(/\{([^{}]+)\}/).map((t, i) => (i % 2 ? { key: t, text: name(t) } : { key: '', text: t }))
  const plain = (text: string) =>
    split(text)
      .map((t) => t.text)
      .join('')
  const program = (code: string) => code.replaceAll(/\{([^{}]+)\}/g, (_, key: string) => variable(key))
  return { pinOf, name, split, plain, program }
}
