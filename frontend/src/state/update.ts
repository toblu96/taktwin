import { Events } from '@wailsio/runtime'
import { computed, ref } from 'vue'
import { UpdateService } from '../../bindings/github.com/toblu96/taktwin/internal/simapp'
import type { UpdateStatus } from '../../bindings/github.com/toblu96/taktwin/internal/simapp/models'
import { mayLeave } from './sim'

// The app's updates: what About, the update's dialog and the status bar show, kept current by the
// app's status and by the events of Wails' updater, which say how far an installation is.
export const update = ref<UpdateStatus | null>(null)
export const checking = ref(false)

// An update is there: found by a check, or installed and waiting for a restart.
export const updateAvailable = computed(() => !!update.value?.latest)

// What an installation goes through. step is the one it is at, or failed at; at restart it waits
// for the person. null is before it starts.
export const STEPS = ['download', 'verify', 'prepare', 'restart'] as const
export type UpdateStep = (typeof STEPS)[number]
export const step = ref<UpdateStep | null>(null)
export const updateFailed = ref('')
export const restarting = ref(false)
export const installing = computed(() => !!step.value && step.value !== 'restart' && !updateFailed.value)

// The updater's own names for them, as it is asked for them and as its events call them.
const STATES: Record<string, UpdateStep> = { downloading: 'download', verifying: 'verify', installing: 'prepare', ready: 'restart' }
const EVENTS: Record<string, UpdateStep> = { 'download-started': 'download', verifying: 'verify', installing: 'prepare' }

const progress = ref({ written: 0, total: 0 })
const size = computed(() => progress.value.total || update.value?.latest?.size || 0)
const megabytes = (bytes: number) => (bytes / 1e6).toFixed(1)
// How far the download is: as a part of 1, and in words, such as 4.2 of 16.5 MB.
export const downloaded = computed(() => {
  if (!step.value) return 0
  return step.value === 'download' ? (size.value ? Math.min(1, progress.value.written / size.value) : 0) : 1
})
export const amount = computed(() => {
  const all = size.value ? `${megabytes(size.value)} MB` : ''
  if (step.value !== 'download') return all
  return size.value ? `${megabytes(progress.value.written)} of ${all}` : `${megabytes(progress.value.written)} MB`
})

function take(status: UpdateStatus) {
  update.value = status
  if (status.ready) step.value = 'restart'
  else if (installing.value) {
    // It ended without being ready: it failed, or it was cancelled.
    if (status.problem) updateFailed.value = status.problem
    else step.value = null
  }
}

export async function refreshUpdate() {
  update.value = await UpdateService.Status()
}

export async function checkForUpdate() {
  checking.value = true
  try {
    take(await UpdateService.Check())
  } catch {
    // What went wrong is in the status.
    await refreshUpdate()
  } finally {
    checking.value = false
  }
}

// The dialog with what is new and how the installation goes, which can be closed meanwhile.
export const updateOpen = ref(false)
export function showUpdate() {
  // One that failed before starts over.
  if (updateFailed.value) {
    updateFailed.value = ''
    step.value = update.value?.ready ? 'restart' : null
  }
  updateOpen.value = true
}

export async function installUpdate() {
  updateFailed.value = ''
  progress.value = { written: 0, total: 0 }
  step.value = 'download'
  try {
    take(await UpdateService.Install())
  } catch (e) {
    // The status says how it went. Only the answer may have been lost: then it is ready, or it goes on.
    const status = await UpdateService.Status()
    const goesOn = status.state in STATES && !status.ready
    if (!goesOn) take(status)
    if (!goesOn && !status.ready) updateFailed.value = status.problem || (e instanceof Error ? e.message : String(e))
  }
}
export const cancelUpdate = () => UpdateService.CancelInstall()

// Restarting closes the open project, so a page with work that cannot be saved asks first.
export async function restartForUpdate() {
  if (!(await mayLeave())) return
  restarting.value = true
  updateFailed.value = ''
  try {
    await UpdateService.Restart()
  } catch (e) {
    restarting.value = false
    updateFailed.value = e instanceof Error ? e.message : String(e)
  }
}

export async function setAutoCheck(on: boolean) {
  await UpdateService.SetAutoCheck(on)
  await refreshUpdate()
}

export function connectUpdates() {
  // A window that is loaded again finds an installation as far as it is.
  void refreshUpdate().then(() => (step.value ??= STATES[update.value?.state ?? ''] ?? null))
  // A check at the start finds an update without About being open.
  Events.On('update:status', (event) => take(event.data as UpdateStatus))
  for (const [name, at] of Object.entries(EVENTS)) Events.On(`wails:updater:${name}`, () => (step.value = at))
  Events.On('wails:updater:download-progress', (event) => {
    const p = event.data as { written: number; total: number }
    progress.value = { written: p.written, total: p.total }
  })
}
