import type { Snapshot } from '../../bindings/github.com/toblu96/taktwin/internal/engine'
import type { Scene } from '../../bindings/github.com/toblu96/taktwin/internal/model'
import { borrowRenderer, giveBack } from './renderers'
import { StationScene } from './scene'

// As wide as a project's card shows it on a sharp screen, in the card's shape.
const WIDTH = 640
const HEIGHT = 320

// stationPicture draws a station beside the page, as a JPEG data URL: always in the same size and
// from the same side, close enough to tell stations apart, whatever the window, the screen or the user's camera is like.
// Raise pictureLook in internal/simapp/picture.go when it draws them in another way.
export async function stationPicture(data: Scene, snapshot: Snapshot): Promise<string | null> {
  const renderer = borrowRenderer()
  const ratio = renderer.getPixelRatio()
  let station: StationScene | undefined
  try {
    renderer.setPixelRatio(1)
    station = new StationScene(renderer, data, { select() {}, control() {}, rendered() {} })
    station.setActive(false)
    // Drawn twice as large, for smooth edges.
    station.resize(WIDTH * 2, HEIGHT * 2)
    station.update(snapshot)
    station.frameClosely()
    await station.compiled
    return station.picture(WIDTH, HEIGHT)
  } finally {
    station?.dispose()
    renderer.setPixelRatio(ratio)
    giveBack(renderer)
  }
}
