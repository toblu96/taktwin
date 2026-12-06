import * as THREE from 'three'

// A WebGL renderer is costly to start: it opens a context of its own, and compiles a shader
// program for each kind of material the first time it draws one, which takes a second or
// more for a station. The 3D views borrow a renderer from here and give it back, so that
// another entry in the library, each change in the builder and the next project reuse the
// context and the programs compiled before. There are as many as views open at once: the
// simulation's, kept while another page shows, and that of the page.
const free: THREE.WebGLRenderer[] = []

// borrowRenderer gives a renderer whose canvas is not in the page yet.
export function borrowRenderer(): THREE.WebGLRenderer {
  return free.pop() ?? createRenderer()
}

// giveBack takes the canvas of a renderer out of the page, for the next view to borrow.
export function giveBack(renderer: THREE.WebGLRenderer) {
  renderer.domElement.remove()
  renderer.renderLists.dispose()
  free.push(renderer)
}

function createRenderer(): THREE.WebGLRenderer {
  const canvas = document.createElement('canvas')
  canvas.setAttribute('aria-label', '3D view')
  Object.assign(canvas.style, { position: 'absolute', inset: '0', display: 'block', width: '100%', height: '100%', touchAction: 'none' })
  const renderer = new THREE.WebGLRenderer({ canvas, antialias: true, powerPreference: 'low-power' })
  renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2))
  // Asking whether a shader compiled waits until it has, so only a development build does.
  renderer.debug.checkShaderErrors = import.meta.env.DEV
  return renderer
}
