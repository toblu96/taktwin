import type { Directive } from 'vue'

// The tooltip of anything: v-tip="'Stop (Shift+F8): hold the program where it is'". The text is
// written as its name, then the keys that do the same in brackets, then a colon and what it does;
// only the name is needed. UiTooltip, once in each window, shows it: soon after the pointer rests
// there, and at once when Tab gets there. It replaces the title attribute, whose tooltip comes
// late, never for the keyboard, and in the system's look.
export type Tip = { name: string; keys: string[]; detail: string }

const tips = new WeakMap<Element, string>()

// tipOf reads the tooltip of an element with v-tip. None shows for a text that is there in full
// already, such as a name that is only cut off where there is little room, at its end or after
// some lines.
export function tipOf(el: Element): Tip | null {
  const text = tips.get(el)
  if (!text) return null
  if (el.textContent?.trim() === text && el.scrollWidth <= el.clientWidth && el.scrollHeight <= el.clientHeight + 2) return null
  return readTip(text)
}

export function readTip(text: string): Tip {
  const [, name, keys, detail] = text.match(/^(.+?)(?: \(((?:[⌘⇧⌥]|F\d|Esc|Ctrl|Shift|Alt)[^()]*)\))?(?:: (.+))?$/s) ?? [text, text]
  return { name, keys: keys?.split(' or ') ?? [], detail: detail ? detail[0].toUpperCase() + detail.slice(1) : '' }
}

// setTip gives a tooltip to an element made in script; v-tip does it in a template.
export function setTip(el: HTMLElement, text: string | null | undefined) {
  if (text) {
    tips.set(el, text)
    el.dataset.tip = ''
  } else {
    tips.delete(el)
    delete el.dataset.tip
  }
  // For a screen reader it describes what it is on, unless that says the same itself.
  const own = el.getAttribute('aria-label') ?? el.textContent?.trim()
  if (text && own !== text) el.setAttribute('aria-description', text)
  else el.removeAttribute('aria-description')
}

export const vTip: Directive<HTMLElement, string | null | undefined> = {
  mounted: (el, { value }) => setTip(el, value),
  updated: (el, { value }) => setTip(el, value),
}

declare module 'vue' {
  interface GlobalDirectives {
    vTip: typeof vTip
  }
}
