// The colour of a control. Neutral is the default, so that a colour always means something: teal
// is where you are, amber what acts or asks to be noted, red what loses something or has failed.
// theme.css says what each looks like.
export type UiColor = 'neutral' | 'teal' | 'amber' | 'red'

export const colorClass: Record<UiColor, string> = {
  neutral: 't-color-neutral',
  teal: 't-color-teal',
  amber: 't-color-amber',
  red: 't-color-red',
}
