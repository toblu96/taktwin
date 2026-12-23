import { Service } from '../../bindings/github.com/toblu96/taktwin/internal/simapp'

// The picture that the projects page shows of the open project. It is drawn beside the page, shortly
// after the project opens or its station changes, so it is right however the project is left.

const SOON = 1500
// The longest that closing a project waits for its picture; without it the next opening draws it.
const PATIENCE = 4000

let timer = 0
let drawing: Promise<void> = Promise.resolve()

async function draw() {
  try {
    const station = await Service.StationToDraw()
    if (!station) return
    // The 3D view's code loads with the first picture, as other windows have none.
    const { stationPicture } = await import('../viewer/portrait')
    const picture = await stationPicture(station.scene, station.snapshot)
    if (picture) await Service.SaveThumbnail(station.project, station.of, picture)
  } catch (error) {
    // Such as a station that does not load as it is now: the picture stays as it was.
    console.warn('no new picture of the project', error)
  }
}

// One at a time, each from the station as it is by then.
function next() {
  window.clearTimeout(timer)
  timer = 0
  return (drawing = drawing.then(draw))
}

export function pictureSoon() {
  window.clearTimeout(timer)
  timer = window.setTimeout(next, SOON)
}

// Before the project closes: draws the one that waits, and lets the one being drawn finish.
export async function lastPicture() {
  await Promise.race([timer ? next() : drawing, new Promise((resolve) => window.setTimeout(resolve, PATIENCE))])
}
