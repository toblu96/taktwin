<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { ProgramService } from '../../bindings/github.com/toblu96/taktwin/internal/simapp'
import type { Channel } from '../../bindings/github.com/toblu96/taktwin/internal/plcprog/models'
import type { WatchVar } from '../../bindings/github.com/toblu96/taktwin/st/models'
import IconSuggest from '~icons/fluent/arrow-import-16-regular'
import IconDelete from '~icons/fluent/delete-16-regular'
import IconRelease from '~icons/fluent/lock-open-16-regular'
import ValueBadge from './ValueBadge.vue'

// The I/O list of a PLC's program, as CODESYS's I/O mapping shows it: every input and output of
// the PLC by its address, under the connector it is wired to, with the name the program gives
// it. A name typed here is what the program uses; one without a name is read by its address.
// What the station has wired there is shown beside it, greyed: it is the station's, and the
// program cannot change it. Online, each named one shows its value, which a click prepares
// for a BOOL, as in the code, for F7 to force; a forced one can be released on its row, and all
// of them at once above the list.
const props = defineProps<{ plc: string; version: string; vars: WatchVar[]; online: boolean; prepared: Record<string, string> }>()
const emit = defineEmits<{ changed: []; error: [message: string]; release: [path: string] }>()

const rows = ref<Channel[]>([])
// What is being typed, by address, and what is wrong with it.
const draft = reactive<Record<string, string>>({})
const problem = reactive<Record<string, string>>({})

async function load() {
  try {
    rows.value = (await ProgramService.IOList(props.plc, props.version)) ?? []
  } catch (e) {
    emit('error', (e as Error).message ?? String(e))
  }
}
onMounted(load)
watch(() => [props.plc, props.version], load)
defineExpose({ load })

const groups = computed(() => {
  const out: { name: string; rows: Channel[] }[] = []
  for (const r of rows.value) {
    const last = out[out.length - 1]
    if (last?.name === r.group) last.rows.push(r)
    else out.push({ name: r.group, rows: [r] })
  }
  return out
})

// The online values of the I/O list's variables, by name, upper case.
const values = computed(() => {
  const m = new Map<string, WatchVar>()
  for (const v of props.vars.find((l) => l.type === 'GVL' && l.name.toUpperCase() === 'IO')?.children ?? []) m.set(v.name.toUpperCase(), v)
  return m
})
// The variables of the list that are forced now.
const forced = computed(() => (props.online ? [...values.value.values()].filter((v) => v.forced) : []))
const valueOf = (r: Channel) => (props.online && r.variable ? values.value.get(r.variable.toUpperCase()) : undefined)

async function set(r: Channel, name: string) {
  name = name.trim()
  delete problem[r.at]
  if (name === r.variable) {
    delete draft[r.at]
    return
  }
  try {
    await ProgramService.SetIO(props.plc, props.version, r.at, name)
    delete draft[r.at]
    await load()
    emit('changed')
  } catch (e) {
    problem[r.at] = (e as Error).message ?? String(e)
  }
}

function commit(r: Channel) {
  if (draft[r.at] !== undefined) void set(r, draft[r.at])
}

function revert(r: Channel, e: KeyboardEvent) {
  delete draft[r.at]
  delete problem[r.at]
  ;(e.target as HTMLInputElement).blur()
}

// A click on a BOOL's value prepares the other one, and a second click takes it back.
function prepareBool(v: WatchVar) {
  if (props.prepared[v.path] !== undefined) delete props.prepared[v.path]
  else props.prepared[v.path] = v.value === 'TRUE' ? 'FALSE' : 'TRUE'
}

function station(r: Channel) {
  if (r.gone) return 'Not on the station any more'
  if (!r.signal) return 'spare, nothing wired'
  return ''
}
</script>

<template>
  <div class="flex h-full min-h-0 flex-col">
    <div class="flex shrink-0 items-center gap-3 border-0 border-b border-solid border-line px-4 py-2">
      <p class="m-0 flex-1 text-xs text-muted">
        The PLC's inputs and outputs by address, under the connector they are wired to. Give one a name to use it by that name; one without a name is read by its address, as
        <code>%IX0.5</code>. On the station says what is wired there: it is the station's, and the program cannot change it.
      </p>
      <button
        v-if="forced.length"
        class="t-btn h-7 shrink-0 gap-1.5 px-2.5 text-xs"
        title="Let every forced variable go: the program sets them again (Alt+F7)"
        @click="emit('release', '')"
      >
        <IconRelease class="size-4" />Release all forced ({{ forced.length }})
      </button>
    </div>
    <div class="min-h-0 flex-1 overflow-auto px-3 pb-4">
      <table class="w-full border-collapse text-[13px]" aria-label="I/O list">
        <thead class="sticky top-0 z-10 bg-s0">
          <tr class="text-left text-xs text-muted">
            <th class="w-48 px-1.5 py-2 font-medium">Variable</th>
            <th class="w-24 px-1.5 py-2 font-medium">Address</th>
            <th class="w-16 px-1.5 py-2 font-medium">Type</th>
            <th class="w-36 px-1.5 py-2 font-medium">Value</th>
            <th class="px-1.5 py-2 font-medium">On the station</th>
          </tr>
        </thead>
        <tbody v-for="g in groups" :key="g.name">
          <tr>
            <th colspan="5" scope="colgroup" class="border-0 border-b border-solid border-line px-1.5 pt-3 pb-1 text-left text-xs font-semibold text-muted">{{ g.name }}</th>
          </tr>
          <template v-for="r in g.rows" :key="r.at">
            <tr class="border-0 border-b border-solid border-line">
              <td class="px-1.5 py-1">
                <span class="flex items-center gap-1">
                  <input
                    class="t-input h-7 min-w-0 flex-1 px-1.5 font-mono focus-visible:outline-offset-[-2px]"
                    :value="draft[r.at] ?? r.variable"
                    :placeholder="r.at"
                    :aria-label="`Variable at ${r.at}`"
                    :aria-invalid="problem[r.at] ? 'true' : undefined"
                    spellcheck="false"
                    autocapitalize="off"
                    autocomplete="off"
                    @input="draft[r.at] = ($event.target as HTMLInputElement).value"
                    @keydown.enter="commit(r)"
                    @keydown.esc.stop="revert(r, $event)"
                    @blur="commit(r)"
                  />
                  <button
                    v-if="!r.variable && r.suggested && draft[r.at] === undefined"
                    class="t-icon-btn size-7"
                    :title="`Name from the station: ${r.suggested}`"
                    :aria-label="`Name ${r.at} from the station: ${r.suggested}`"
                    @click="set(r, r.suggested)"
                  >
                    <IconSuggest class="size-4" />
                  </button>
                  <button v-if="r.gone" class="t-icon-btn size-7" :title="`Take the name ${r.variable} away`" :aria-label="`Take the name ${r.variable} away`" @click="set(r, '')">
                    <IconDelete class="size-4" />
                  </button>
                </span>
              </td>
              <td class="px-1.5 py-1 font-mono whitespace-nowrap">{{ r.at }}</td>
              <td class="px-1.5 py-1 font-mono whitespace-nowrap text-muted">{{ r.type }}</td>
              <td class="px-1.5 py-1 font-mono whitespace-nowrap">
                <template v-if="valueOf(r)">
                  <span class="flex items-center gap-1.5">
                    <button
                      v-if="valueOf(r)!.type === 'BOOL' && valueOf(r)!.writable"
                      class="flex h-6 cursor-pointer items-center gap-1.5 rounded-control border-0 bg-transparent px-1 font-mono text-xs text-fg hover:bg-hover"
                      :title="`Prepare the other value for ${r.variable}: F7 forces it, Ctrl+F7 writes it once`"
                      :aria-label="`Value of ${r.variable}: ${valueOf(r)!.value}${valueOf(r)!.forced ? ', forced' : ''}`"
                      @click="prepareBool(valueOf(r)!)"
                    >
                      <ValueBadge :value="valueOf(r)!.value" type="BOOL" :forced="valueOf(r)!.forced" />
                      <span v-if="prepared[valueOf(r)!.path] !== undefined" class="text-muted">→ {{ prepared[valueOf(r)!.path] }}</span>
                    </button>
                    <ValueBadge v-else class="mx-1" :value="valueOf(r)!.value" :type="valueOf(r)!.type" :forced="valueOf(r)!.forced" />
                    <button
                      v-if="valueOf(r)!.forced"
                      class="t-icon-btn size-6"
                      :title="`Release ${r.variable}: the program sets it again`"
                      :aria-label="`Release ${r.variable}`"
                      @click="emit('release', valueOf(r)!.path)"
                    >
                      <IconRelease class="size-4" />
                    </button>
                  </span>
                </template>
                <span v-else-if="online" class="text-muted" title="Give it a name to watch it here">—</span>
              </td>
              <td class="px-1.5 py-1 text-muted">
                <template v-if="r.signal && !r.gone"><span class="text-fg">{{ r.signal }}</span><template v-if="r.description"> · {{ r.description }}</template></template>
                <template v-else>{{ station(r) }}</template>
              </td>
            </tr>
            <tr v-if="problem[r.at]">
              <td colspan="5" class="px-1.5 pb-1.5 text-xs text-danger" role="alert">{{ problem[r.at] }}</td>
            </tr>
          </template>
        </tbody>
      </table>
      <p v-if="!rows.length" class="m-0 p-4 text-muted">The PLC has no inputs or outputs.</p>
    </div>
  </div>
</template>
