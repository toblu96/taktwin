export type Mood = 'rest' | 'idle' | 'running' | 'happy' | 'angry' | 'playful' | 'asleep'

/** The length of a beat, in milliseconds: how far Twin is behind Takt. */
export const BEAT: number

/** Draws the mascot into an element and moves it, or shows it still for those who ask for less motion. */
export function mount(element: HTMLElement, options?: { mood?: Mood; plate?: boolean; label?: string }): { set(mood: Mood): void; stop(): void }
