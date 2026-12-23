import { Events } from '@wailsio/runtime'
import { ref } from 'vue'
import { SettingsService } from '../../bindings/github.com/toblu96/taktwin/internal/simapp'

// How the app looks: dark, light, or as the system does. The settings keep it. The page remembers it
// too, as index.html has to know it before the first picture, when the settings are not read yet.
export type Look = 'system' | 'dark' | 'light'
const KEY = 'look'

function remembered(): Look {
  try {
    const kept = localStorage.getItem(KEY)
    return kept === 'dark' || kept === 'light' ? kept : 'system'
  } catch {
    return 'system'
  }
}
export const look = ref<Look>(remembered())

const systemDark = window.matchMedia('(prefers-color-scheme: dark)')
function show() {
  document.documentElement.dataset.theme = look.value === 'system' ? (systemDark.matches ? 'dark' : 'light') : look.value
}

function take(now: Look) {
  look.value = now
  try {
    localStorage.setItem(KEY, now)
  } catch {
    // Then only the first moment of the next start may have the other look.
  }
  show()
}

// Gives the window its look, and keeps it as the system and the other windows change it.
export function startLook() {
  show()
  systemDark.addEventListener('change', show)
  Events.On('look:changed', (event) => take(event.data as Look))
  SettingsService.Look()
    .then((now) => take(now as Look))
    .catch(() => undefined)
}

export async function setLook(now: Look) {
  await SettingsService.SetLook(now)
  take(now)
}
