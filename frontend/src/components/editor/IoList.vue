<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { ProgramService } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp'
import type { Channel } from '../../../bindings/github.com/toblu96/taktwin/internal/plcprog/models'
import type { WatchVar } from '../../../bindings/github.com/toblu96/taktwin/st/models'
import IconSuggest from '~icons/fluent/arrow-import-16-regular'
import IconDelete from '~icons/fluent/delete-16-regular'
import IconRelease from '~icons/fluent/lock-open-16-regular'
import ValueEdit from './ValueEdit.vue'

// The I/O list of a PLC's program, as CODESYS's I/O mapping shows it: every input and output of
// the PLC by its address, under the connector it is wired to, with the name the program gives
// it. A name typed here is what the program uses; one without a name is read by its address.
// What the station has wired there is shown beside it, greyed: it is the station's, and the
// program cannot change it. Online, each named one shows its value, with a new one to prepare
// and write once or force (ValueEdit); above the list, all forces go at once. The heading of the
// columns stands above the list rather than in it, so that it never scrolls.
const props = defineProps<{ plc: string; version: string; vars: WatchVar[]; online: boolean; prepared: Record<string, string> }>()
const emit = defineEmits<{ changed: []; error: [message: string]; write: [path: string]; force: [path: string]; release: [path: string] }>()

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
        v-if="online"
        :disabled="!forced.length"
        class="t-btn h-7 shrink-0 gap-1.5 px-2.5 text-xs"
        title="Let every forced variable go: the program sets them again (Alt+F7)"
        @click="emit('release', '')"
      >
        <IconRelease class="size-4" />Release all forced ({{ forced.length }})
      </button>
    </div>
    <!-- The heading of the columns, on a surface of its own with a line under it, stands above
         the list rather than sticking in it, so that nothing of the list can show above it, as a
         sticky one can while WebKit scrolls. Both keep room for a scrollbar, so that the columns
         line up; the list has the same heading for screen readers. -->
    <div class="shrink-0 [scrollbar-gutter:stable] overflow-y-hidden bg-s1 shadow-[inset_0_-1px_0_var(--t-line)]">
      <table
        class="w-full shrink-0 table-fixed border-collapse bg-s1 text-body shadow-[inset_0_-1px_0_var(--t-line)] [&_td:first-child]:pl-4.5 [&_td:last-child]:pr-4.5 [&_th:first-child]:pl-4.5 [&_th:last-child]:pr-4.5"
        aria-hidden="true"
      >
        <colgroup>
          <col class="w-48" />
          <col class="w-24" />
          <col class="w-16" />
          <col class="w-60" />
          <col />
        </colgroup>
        <thead>
          <tr class="text-left text-xs text-muted">
            <th class="px-1.5 py-2 font-medium">Variable</th>
            <th class="px-1.5 py-2 font-medium">Address</th>
            <th class="px-1.5 py-2 font-medium">Type</th>
            <th class="px-1.5 py-2 font-medium">Value</th>
            <th class="px-1.5 py-2 font-medium">On the station</th>
          </tr>
        </thead>
      </table>
    </div>
    <div class="min-h-0 flex-1 [scrollbar-gutter:stable] overflow-auto pb-4">
      <table
        class="w-full table-fixed border-collapse text-body [&_td:first-child]:pl-4.5 [&_td:last-child]:pr-4.5 [&_th:first-child]:pl-4.5 [&_th:last-child]:pr-4.5"
        aria-label="I/O list"
      >
        <colgroup>
          <col class="w-48" />
          <col class="w-24" />
          <col class="w-16" />
          <col class="w-60" />
          <col />
        </colgroup>
        <thead class="sr-only">
          <tr class="text-left text-xs text-muted">
            <th class="px-1.5 py-2 font-medium">Variable</th>
            <th class="px-1.5 py-2 font-medium">Address</th>
            <th class="px-1.5 py-2 font-medium">Type</th>
            <th class="px-1.5 py-2 font-medium">Value</th>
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
              <td class="truncate px-1.5 py-1 font-mono">{{ r.at }}</td>
              <td class="truncate px-1.5 py-1 font-mono text-muted">{{ r.type }}</td>
              <td class="px-1.5 py-1 whitespace-nowrap">
                <ValueEdit
                  v-if="valueOf(r)"
                  :v="valueOf(r)!"
                  :name="r.variable"
                  :prepared="prepared"
                  @write="emit('write', $event)"
                  @force="emit('force', $event)"
                  @release="emit('release', $event)"
                />
                <span v-else-if="online" class="px-1 text-muted" title="Give it a name to watch it here">—</span>
              </td>
              <td class="truncate px-1.5 py-1 text-muted" :title="r.signal ? `${r.signal}${r.description ? ` · ${r.description}` : ''}` : undefined">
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
