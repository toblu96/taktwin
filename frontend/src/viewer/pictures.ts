import { shallowReactive } from 'vue'
import * as THREE from 'three'

// Pictures of workpieces, as the buttons that put them in show them: drawn once by a 3D view
// for each kind of its set, the right way up and upside down, and kept for every page after.
// A picture is kept with what it was drawn from, so that a kind that looks different, as in
// another version of its collection, is drawn again.
const pictures = shallowReactive(new Map<string, { look: string; url: string }>())

const key = (set: string, kind: string, upsideDown: boolean) => `${set}/${kind}/${upsideDown ? 'down' : 'up'}`

// picture is the picture of a workpiece, or empty while none has been drawn.
export function picture(set: string, kind: string, upsideDown = false): string {
  return pictures.get(key(set, kind, upsideDown))?.url ?? ''
}

export function hasPicture(set: string, kind: string, upsideDown: boolean, look: string): boolean {
  return pictures.get(key(set, kind, upsideDown))?.look === look
}

const SIZE = 96
const SCALE = 2

// drawPictures draws workpieces, each made by make standing upright in station coordinates
// (z up), from in front and above, on a clear background.
export function drawPictures(renderer: THREE.WebGLRenderer, set: string, pieces: { kind: string; look: string; make: () => THREE.Object3D }[]) {
  const todo = pieces.flatMap((p) => [false, true].filter((down) => !hasPicture(set, p.kind, down, p.look)).map((down) => ({ ...p, down })))
  if (!todo.length) return
  const big = SIZE * SCALE
  const target = new THREE.WebGLRenderTarget(big, big, { colorSpace: THREE.SRGBColorSpace })
  const scene = new THREE.Scene()
  // The light of the 3D view, brighter, and one from behind that lights the edges, so that a
  // black workpiece shows its shape.
  scene.add(new THREE.HemisphereLight(0xffffff, 0x8a9499, 2.6))
  const light = new THREE.DirectionalLight(0xffffff, 1.9)
  light.position.set(-500, 1600, 900)
  scene.add(light)
  const rim = new THREE.DirectionalLight(0xffffff, 2.2)
  rim.position.set(300, 700, -1600)
  scene.add(rim)
  const camera = new THREE.PerspectiveCamera(24, 1, 1, 20000)
  const holder = new THREE.Group()
  holder.rotation.x = -Math.PI / 2 // z up, as the station's root turns it
  scene.add(holder)
  const pixels = new Uint8ClampedArray(big * big * 4)
  const full = document.createElement('canvas')
  full.width = full.height = big
  const small = document.createElement('canvas')
  small.width = small.height = SIZE
  const fullContext = full.getContext('2d')
  const smallContext = small.getContext('2d')
  if (!fullContext || !smallContext) return
  const before = { target: renderer.getRenderTarget(), color: renderer.getClearColor(new THREE.Color()), alpha: renderer.getClearAlpha() }
  const box = new THREE.Box3()
  const sphere = new THREE.Sphere()
  // From in front and well above, to look into what is open at the top.
  const view = new THREE.Vector3(0.25, 1, 1).normalize()
  try {
    renderer.setRenderTarget(target)
    renderer.setClearColor(0x000000, 0)
    for (const item of todo) {
      const piece = item.make()
      // Upside down is turned over about its length.
      if (item.down) piece.rotation.x = Math.PI
      holder.add(piece)
      holder.updateMatrixWorld(true)
      box.setFromObject(holder).getBoundingSphere(sphere)
      const distance = sphere.radius / Math.sin(THREE.MathUtils.degToRad(camera.fov / 2))
      camera.position.copy(view).multiplyScalar(distance).add(sphere.center)
      camera.lookAt(sphere.center)
      camera.near = distance / 10
      camera.far = distance * 10
      camera.updateProjectionMatrix()
      renderer.clear()
      renderer.render(scene, camera)
      renderer.readRenderTargetPixels(target, 0, 0, big, big, pixels)
      holder.remove(piece)
      // WebGL reads rows from the bottom up.
      const image = fullContext.createImageData(big, big)
      const row = big * 4
      for (let y = 0; y < big; y++) image.data.set(pixels.subarray((big - 1 - y) * row, (big - y) * row), y * row)
      fullContext.putImageData(image, 0, 0)
      smallContext.clearRect(0, 0, SIZE, SIZE)
      smallContext.imageSmoothingQuality = 'high'
      smallContext.drawImage(full, 0, 0, SIZE, SIZE)
      pictures.set(key(set, item.kind, item.down), { look: item.look, url: small.toDataURL('image/png') })
    }
  } finally {
    renderer.setRenderTarget(before.target)
    renderer.setClearColor(before.color, before.alpha)
    target.dispose()
  }
}
