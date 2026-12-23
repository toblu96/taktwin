import { onMounted, onUnmounted, ref } from 'vue'
import { Events, System, Window } from '@wailsio/runtime'

// The frame of the app's window, which the page draws itself. On a Mac the system's three
// buttons lie over the start of its bar; on Windows its buttons are the page's own; elsewhere,
// as in a browser, the window has a title bar of its own and the page draws nothing of it. Wails
// says which system it is once its runtime is ready.
type Frame = 'mac' | 'windows' | 'none'
const now = (): Frame => (System.IsMac() ? 'mac' : System.IsWindows() ? 'windows' : 'none')
export const frame = ref<Frame>(now())
window.addEventListener('wails:runtime-config-ready', () => (frame.value = now()), { once: true })

// Whether the window fills the screen, where a Mac hides its buttons, and whether it is
// maximised. Events are the app's, for every window, so each window asks about itself.
export const fullscreen = ref(false)
export const maximised = ref(false)

async function look() {
  if (frame.value === 'none') return
  try {
    ;[fullscreen.value, maximised.value] = await Promise.all([Window.IsFullscreen(), Window.IsMaximised()])
  } catch {
    // The window is closing.
  }
}

export function trackWindow() {
  const { WindowFullscreen, WindowUnFullscreen, WindowMaximise, WindowUnMaximise, WindowRestore } = Events.Types.Common
  let stop: (() => void)[] = []
  onMounted(() => {
    void look()
    stop = [WindowFullscreen, WindowUnFullscreen, WindowMaximise, WindowUnMaximise, WindowRestore].map((name) => Events.On(name, look))
  })
  onUnmounted(() => stop.forEach((off) => off()))
}
