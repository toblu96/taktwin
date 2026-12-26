export type Mood =
  | 'rest'
  | 'idle'
  | 'running'
  | 'asleep'
  | 'plugging'
  | 'startled'
  | 'watching'
  | 'apart'
  | 'looking'
  | 'thinking'
  | 'idea'
  | 'confused'
  | 'calling'
  | 'happy'
  | 'party'
  | 'showing'
  | 'tempted'
  | 'search'
  | 'building'
  | 'playful'
  | 'angry'

/** The moods, with what each one means in the app. */
export const MOODS: Record<Exclude<Mood, 'rest'>, string>

/** Draws the mascot into an element and moves it, or shows it still for those who ask for less motion. */
export function mount(
  element: HTMLElement,
  options?: { mood?: Mood; plate?: boolean; label?: string; sign?: string[]; loops?: boolean; ground?: boolean },
): { set(mood: Mood, sign?: string[]): void; stop(): void }
