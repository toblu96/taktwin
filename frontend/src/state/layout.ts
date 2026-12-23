import { stored } from '../ui/stored'

// The sizes of the parts of a page that can be dragged, shared by the pages that have them, such
// as an open project and the library, and kept between starts.
export const treeWidth = stored('layout.tree', 240)
export const detailsWidth = stored('layout.details', 320)
export const panelHeight = stored('layout.panel', 240)

// What the right side of a running exercise shows: its check, or the inputs and outputs.
export const exerciseSide = stored<'check' | 'io'>('layout.exerciseSide', 'check')

// The wiring's details are wider: they hold a PLC's connection and a terminal's pins.
export const wiringDetailsWidth = stored('layout.wiringDetails', 440)

// Whether the exercise editor shows how its parts work, in a column at the right, and how wide.
export const exerciseHelpOpen = stored('layout.exerciseHelp', true)
export const exerciseHelpWidth = stored('layout.exerciseHelpWidth', 340)
