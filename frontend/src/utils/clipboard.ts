import { Clipboard } from '@wailsio/runtime'

// Puts a text on the clipboard: the system's in the app, the browser's in server mode.
export async function copyText(text: string) {
  try {
    await Clipboard.SetText(text)
  } catch {
    await navigator.clipboard?.writeText(text).catch(() => undefined)
  }
}
