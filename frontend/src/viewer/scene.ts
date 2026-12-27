import * as THREE from 'three'
import { drawPictures } from './pictures'
import { OrbitControls } from 'three/addons/controls/OrbitControls.js'
import { mergeGeometries } from 'three/addons/utils/BufferGeometryUtils.js'
import type { Snapshot } from '../../bindings/github.com/toblu96/taktwin/internal/engine'
import type {
  MarkDef,
  Material,
  PathPiece,
  Point,
  Scene,
  SceneGeometry,
  SceneInstance,
  SceneLabel,
  SceneLamp,
  SceneNode,
  SceneRoute,
  WorkpieceKind,
} from '../../bindings/github.com/toblu96/taktwin/internal/model'
import type { WorkpieceView } from '../../bindings/github.com/toblu96/taktwin/internal/sim'
import { BuildLayer, type BuildEvents } from './build'
import { cavityOf, fillingSide, fillLevel, type Cavity, type Outline } from './cavity'

const DRAG_THRESHOLD = 5
const CAMERA_FOV = 32
const SELECTION_COLOR = 0xffa000
// The first view looks from the front left and a little above, as one stands at a station.
const HOME_DIRECTION = new THREE.Vector3(-0.45, 0.42, 0.79).normalize()
// HOME_MARGIN is how much of the view a station takes, across or up, whichever it fills first,
// and ALONE_MARGIN how much a module or part on its own takes.
const HOME_MARGIN = 0.88
const ALONE_MARGIN = 0.7
// CLOSE_MARGIN is the same for the picture of a project, which is flat: of a tall station it shows
// only a part, up to CLOSE_CUT times as high as the picture.
const CLOSE_MARGIN = 0.94
const CLOSE_CUT = 1.5

const cornersOf = (b: THREE.Box3) => [0, 1, 2, 3, 4, 5, 6, 7].map((i) => new THREE.Vector3(i & 1 ? b.max.x : b.min.x, i & 2 ? b.max.y : b.min.y, i & 4 ? b.max.z : b.min.z))

const v = (p: Point) => new THREE.Vector3(p.x, p.y, p.z)
const rad = (deg: number) => (deg * Math.PI) / 180

export interface StationEvents {
  select(instance: string | null): void
  // A workpiece clicked, by its id, where workpieces can be picked; null for a click beside it.
  pickWorkpiece?(id: number | null): void
  control(name: string, down: boolean, toggle: boolean): void
  // The view changed, so anything anchored to the 3D model must follow.
  rendered(): void
  // In the builder, what the build layer reports.
  build?: BuildEvents
}

function createMaterial(m: Material): THREE.Material {
  const opacity = m.opacity ? { transparent: true, opacity: m.opacity } : {}
  if (m.type === 'MeshPhongMaterial') {
    return new THREE.MeshPhongMaterial({ color: m.color, shininess: m.shininess ?? 30, specular: m.specular ?? '#333333', ...opacity })
  }
  return new THREE.MeshLambertMaterial({ color: m.color, ...opacity })
}

interface LampRange {
  colors: THREE.BufferAttribute
  start: number
  count: number
  on: THREE.Color
  off: THREE.Color
  state: number
  shown: boolean | null
}

// Static nodes are merged per material, and plain lamps into one vertex-coloured
// mesh, to keep draw calls low on integrated GPUs.
class StaticBatch {
  private readonly groups = new Map<string, THREE.BufferGeometry[]>()
  private readonly lamps: { geometry: THREE.BufferGeometry; lamp: SceneLamp }[] = []
  private readonly glows = new Map<number, { center: THREE.Vector3; lamp: SceneLamp }[]>()
  private readonly labels: { label: SceneLabel; matrix: THREE.Matrix4 }[] = []

  add(material: string, geometry: THREE.BufferGeometry, matrix: THREE.Matrix4) {
    const list = this.groups.get(material) ?? []
    list.push(prepared(geometry, matrix))
    this.groups.set(material, list)
  }

  addLamp(lamp: SceneLamp, geometry: THREE.BufferGeometry, matrix: THREE.Matrix4) {
    const flat = prepared(geometry, matrix)
    this.lamps.push({ geometry: flat, lamp })
    this.addGlow(lamp, flat)
  }

  addLabel(label: SceneLabel, matrix: THREE.Matrix4) {
    this.labels.push({ label, matrix })
  }

  // A lit lamp gets a soft halo. One sprite batch per halo size keeps this to a
  // single draw call, however many LEDs a module has.
  addGlow(lamp: SceneLamp, placed: THREE.BufferGeometry) {
    if (!lamp.glow) return
    placed.computeBoundingSphere()
    const list = this.glows.get(lamp.glow) ?? []
    list.push({ center: placed.boundingSphere!.center.clone(), lamp })
    this.glows.set(lamp.glow, list)
  }

  build(parent: THREE.Object3D, materials: Map<string, THREE.Material>, ranges: LampRange[]) {
    for (const [material, geometries] of this.groups) {
      parent.add(new THREE.Mesh(mergeGeometries(geometries), materials.get(material)))
    }
    this.buildGlows(parent, ranges)
    this.buildLabels(parent)
    if (!this.lamps.length) return
    const merged = mergeGeometries(this.lamps.map((l) => l.geometry))
    const colors = new THREE.BufferAttribute(new Float32Array(merged.attributes.position.count * 3), 3)
    merged.setAttribute('color', colors)
    let start = 0
    for (const { geometry, lamp } of this.lamps) {
      const count = geometry.attributes.position.count
      ranges.push({ colors, start, count, on: new THREE.Color(lamp.on), off: new THREE.Color(lamp.off), state: lamp.state, shown: null })
      start += count
    }
    parent.add(new THREE.Mesh(merged, new THREE.MeshBasicMaterial({ vertexColors: true })))
  }

  // All labels of a module share one texture and one draw call.
  private buildLabels(parent: THREE.Object3D) {
    if (!this.labels.length) return
    const atlas = labelAtlas(this.labels.map((l) => l.label))
    const planes = this.labels.map(({ label, matrix }) => {
      const cell = atlas.cells.get(labelKey(label))!
      const plane = new THREE.PlaneGeometry((label.size * cell.width) / LABEL_CELL, label.size)
      const uv = plane.attributes.uv
      for (let i = 0; i < uv.count; i++) {
        uv.setXY(i, (cell.x + uv.getX(i) * cell.width) / atlas.width, 1 - (cell.y + (1 - uv.getY(i)) * LABEL_CELL) / atlas.height)
      }
      return prepared(plane, matrix)
    })
    const mesh = new THREE.Mesh(mergeGeometries(planes), new THREE.MeshBasicMaterial({ map: atlas.texture, transparent: true, depthWrite: false }))
    mesh.userData.noPick = true
    parent.add(mesh)
  }

  private buildGlows(parent: THREE.Object3D, ranges: LampRange[]) {
    for (const [size, list] of this.glows) {
      const geometry = new THREE.BufferGeometry().setFromPoints(list.map((g) => g.center))
      // Four components, so an unlit halo is fully transparent on any background.
      const colors = new THREE.BufferAttribute(new Float32Array(list.length * 4), 4)
      geometry.setAttribute('color', colors)
      list.forEach(({ lamp }, start) => {
        const on = new THREE.Color(lamp.on)
        ranges.push({ colors, start, count: 1, on, off: on, state: lamp.state, shown: null })
      })
      const material = new THREE.PointsMaterial({
        // three.js scales point sizes without the camera's field of view.
        size: size / Math.tan(rad(CAMERA_FOV) / 2),
        map: glowTexture(),
        vertexColors: true,
        transparent: true,
        depthWrite: false,
      })
      // A halo is flat and centred on its lamp, so a surface close behind the lamp
      // would cut through it and fight it for depth. Testing it one radius closer
      // to the camera keeps it whole, while nearer parts still hide it.
      material.onBeforeCompile = (shader) => {
        shader.uniforms.glowBias = { value: size / 2 }
        shader.vertexShader = shader.vertexShader.replace('void main() {', 'uniform float glowBias;\nvoid main() {').replace(
          '#include <project_vertex>',
          `#include <project_vertex>
          vec4 biased = projectionMatrix * vec4(mvPosition.xyz + normalize(-mvPosition.xyz) * glowBias, 1.0);
          gl_Position.z = biased.z / biased.w * gl_Position.w;`,
        )
      }
      const points = new THREE.Points(geometry, material)
      points.raycast = () => {}
      parent.add(points)
    }
  }
}

let sharedGlowTexture: THREE.Texture | null = null

function glowTexture() {
  if (sharedGlowTexture) return sharedGlowTexture
  const canvas = document.createElement('canvas')
  canvas.width = canvas.height = 64
  const context = canvas.getContext('2d')!
  const gradient = context.createRadialGradient(32, 32, 0, 32, 32, 32)
  gradient.addColorStop(0, 'rgba(255,255,255,0.8)')
  gradient.addColorStop(0.4, 'rgba(255,255,255,0.3)')
  gradient.addColorStop(1, 'rgba(255,255,255,0)')
  context.fillStyle = gradient
  context.fillRect(0, 0, 64, 64)
  sharedGlowTexture = new THREE.CanvasTexture(canvas)
  sharedGlowTexture.colorSpace = THREE.SRGBColorSpace
  return sharedGlowTexture
}

function prepared(geometry: THREE.BufferGeometry, matrix: THREE.Matrix4) {
  const flat = geometry.index ? geometry.toNonIndexed() : geometry
  flat.applyMatrix4(matrix)
  return flat
}

function cylinderGeometry(from: THREE.Vector3, to: THREE.Vector3, radius: number, segments: number) {
  const direction = to.clone().sub(from)
  const geometry = new THREE.CylinderGeometry(radius, radius, direction.length(), segments || (radius < 6 ? 12 : 24))
  const rotation = new THREE.Quaternion().setFromUnitVectors(new THREE.Vector3(0, 1, 0), direction.clone().normalize())
  const middle = from.clone().add(to).multiplyScalar(0.5)
  geometry.applyMatrix4(new THREE.Matrix4().compose(middle, rotation, new THREE.Vector3(1, 1, 1)))
  return geometry
}

function sectorGeometry(g: SceneGeometry) {
  const shape = new THREE.Shape()
  shape.absarc(g.center[0], g.center[1], g.outer, rad(g.start), rad(g.end), false)
  shape.absarc(g.center[0], g.center[1], g.inner, rad(g.end), rad(g.innerStart), true)
  return new THREE.ExtrudeGeometry(shape, { depth: g.height, bevelEnabled: false, curveSegments: 16 })
}

function extrudeGeometry(g: SceneGeometry) {
  const outline = (points: number[][]) => points.map(([x, y]) => new THREE.Vector2(x, y))
  const shape = new THREE.Shape(outline(g.points ?? []))
  shape.holes = (g.holes ?? []).map((hole) => new THREE.Path(outline(hole ?? [])))
  return new THREE.ExtrudeGeometry(shape, { depth: g.depth, bevelEnabled: false })
}

function createGeometry(g: SceneGeometry): THREE.BufferGeometry {
  switch (g.type) {
    case 'BoxGeometry':
      return new THREE.BoxGeometry(g.width, g.height, g.depth)
    case 'PlaneGeometry':
      return new THREE.PlaneGeometry(g.width, g.height)
    case 'CylinderGeometry':
      return cylinderGeometry(v(g.from), v(g.to), g.radius, g.radialSegments ?? 0)
    case 'ExtrudeGeometry':
      return extrudeGeometry(g)
    case 'SphereGeometry':
      return new THREE.SphereGeometry(g.radius, 12, 8)
    case 'SectorGeometry':
      return sectorGeometry(g)
  }
  throw new Error(`unknown geometry ${g.type}`)
}

function beltTexture() {
  const canvas = document.createElement('canvas')
  canvas.width = canvas.height = 64
  const context = canvas.getContext('2d')!
  context.fillStyle = '#25292c'
  context.fillRect(0, 0, 64, 64)
  context.fillStyle = '#34393d'
  context.fillRect(0, 0, 6, 64)
  const texture = new THREE.CanvasTexture(canvas)
  texture.wrapS = texture.wrapT = THREE.RepeatWrapping
  texture.colorSpace = THREE.SRGBColorSpace
  return texture
}

const LABEL_CELL = 64

const labelKey = (l: SceneLabel) => `${l.text}|${l.color ?? ''}|${l.background ?? ''}`

// Draws each different label once into a shared canvas.
function labelAtlas(labels: SceneLabel[]) {
  const font = `700 ${LABEL_CELL * 0.72}px system-ui, sans-serif`
  const canvas = document.createElement('canvas')
  const context = canvas.getContext('2d')!
  context.font = font
  const unique = new Map(labels.map((l) => [labelKey(l), l]))
  const width = 1024
  const cells = new Map<string, { x: number; y: number; width: number }>()
  let x = 0
  let y = 0
  for (const [key, label] of unique) {
    const cell = Math.min(width, Math.max(LABEL_CELL, Math.ceil(context.measureText(label.text).width) + 16))
    if (x + cell > width) {
      x = 0
      y += LABEL_CELL
    }
    cells.set(key, { x, y, width: cell })
    x += cell
  }
  canvas.width = width
  canvas.height = y + LABEL_CELL
  context.font = font
  context.textAlign = 'center'
  context.textBaseline = 'middle'
  for (const [key, label] of unique) {
    const cell = cells.get(key)!
    if (label.background) {
      context.fillStyle = label.background
      context.beginPath()
      context.roundRect(cell.x + 2, cell.y + 2, cell.width - 4, LABEL_CELL - 4, 9)
      context.fill()
    }
    context.fillStyle = label.color || '#1d2629'
    context.fillText(label.text, cell.x + cell.width / 2, cell.y + LABEL_CELL / 2 + 2)
  }
  const texture = new THREE.CanvasTexture(canvas)
  texture.colorSpace = THREE.SRGBColorSpace
  texture.anisotropy = 8
  return { texture, cells, width: canvas.width, height: canvas.height }
}

interface Moving {
  object: THREE.Object3D
  base: THREE.Matrix4
  node: SceneNode
}

export interface CameraView {
  position: number[]
  target: number[]
}

export class StationScene {
  private readonly canvas: HTMLCanvasElement
  private readonly scene = new THREE.Scene()
  private readonly camera = new THREE.PerspectiveCamera(CAMERA_FOV, 1, 20, 8000)
  private readonly controls: OrbitControls
  private readonly root = new THREE.Group()
  private readonly raycaster = new THREE.Raycaster()
  private readonly materials = new Map<string, THREE.Material>()
  private readonly instances = new Map<string, THREE.Group>()
  private readonly moving: Moving[] = []
  // Vehicles, each moved from where it stands at rest along its route.
  private readonly vehicles: { group: THREE.Group; base: THREE.Matrix4; route: SceneRoute }[] = []
  private readonly lamps: { material: THREE.MeshBasicMaterial; state: number; on: number; off: number }[] = []
  private readonly lampRanges: LampRange[] = []
  private readonly belts: { texture: THREE.Texture; state: number }[] = []
  private readonly workpieceMeshes = new Map<number, THREE.Object3D>()
  // Kinds drawn from a model, as a pallet of boards and blocks: built once, cloned for each.
  private readonly workpieceTemplates = new Map<string, THREE.Object3D>()
  private readonly workpieceGeometry = new Map<string, THREE.BufferGeometry>()
  private readonly workpieceMaterials = new Map<string, THREE.Material>()
  private readonly workpieceKinds = new Map<string, WorkpieceKind>()
  private readonly markDefs = new Map<string, MarkDef>()
  private readonly markMaterials = new Map<string, THREE.Material>()
  private readonly holeMaterial = new THREE.MeshBasicMaterial({ color: 0x111314 })
  private workpieceHeight = 0
  private readonly cavities = new Map<string, Cavity>() // the inside of each cup-shaped kind, for a filling
  private workpieceInner = 0 // the radius of a filling in a kind without an inside
  private readonly beltBase = beltTexture()
  private selectionBox: THREE.Box3Helper | null = null
  private selected: string | null = null
  // The workpiece picked, outlined as it moves along, and its outline.
  private picked: number | null = null
  private pickedBox: THREE.Box3Helper | null = null
  private signature = ''
  // stateCount is how many state values a snapshot of this scene's station carries.
  private readonly stateCount: number
  private frame = 0
  private active = true
  // Drawn only once the shaders it needs are compiled, which goes on beside the page.
  private ready = false
  // Settles once they are.
  readonly compiled: Promise<unknown>
  private disposed = false
  private pressed: { name: string; toggle: boolean } | null = null
  private downAt: { x: number; y: number } | null = null
  // What stations stand on, such as a base plate, which the first view leaves out unless
  // vehicles drive on it.
  private readonly stands = new Set<string>()
  // The same, also where vehicles drive on it.
  private readonly floors = new Set<string>()
  // The camera is where the first view put it, which a new size of the view then frames again.
  private framed = false
  private readonly marks = new THREE.Group()
  // In the builder: handles, ghosts and what modules line up with, instead of controls.
  readonly build: BuildLayer | null = null

  // renderer is borrowed: the scene draws with it, and leaves it to the next one.
  constructor(
    private readonly renderer: THREE.WebGLRenderer,
    data: Scene,
    private readonly events: StationEvents,
    private readonly options: { fit?: boolean; view?: CameraView; building?: boolean; workpieces?: boolean } = {},
  ) {
    const canvas = renderer.domElement
    this.canvas = canvas
    this.stateCount = data.states?.length ?? 0
    this.scene.background = new THREE.Color(0xd5dcdc)

    for (const [name, m] of Object.entries(data.materials ?? {})) {
      if (m) this.materials.set(name, createMaterial(m))
    }

    const points = (data.workpieces.points ?? []).map(([r, z]) => new THREE.Vector2(r, z))
    const lathe = (profile: THREE.Vector2[]) => {
      const geometry = new THREE.LatheGeometry(profile, 32).rotateX(Math.PI / 2)
      geometry.computeVertexNormals()
      return geometry
    }
    const base = lathe(points)
    this.workpieceHeight = data.workpieces.height
    this.workpieceInner = data.workpieces.diameter / 2 - 3
    for (const mark of data.workpieces.marks ?? []) {
      this.markDefs.set(mark.id, mark)
      if (mark.material) this.markMaterials.set(mark.id, createMaterial(mark.material))
    }
    for (const kind of data.workpieces.kinds ?? []) {
      this.workpieceKinds.set(kind.id, kind)
      this.workpieceMaterials.set(kind.id, createMaterial(kind.material))
      const model = data.models?.[kind.id]
      if (model?.length) {
        const group = new THREE.Group()
        const batch = new StaticBatch()
        this.buildNodes(model, new THREE.Matrix4(), batch, group)
        batch.build(group, this.materials, this.lampRanges)
        this.workpieceTemplates.set(kind.id, group)
        continue
      }
      if (kind.size?.length === 2) {
        // A block of its size, standing on its base.
        const height = kind.height || data.workpieces.height
        this.workpieceGeometry.set(kind.id, new THREE.BoxGeometry(kind.size[0], kind.size[1], height).translate(0, 0, height / 2))
        continue
      }
      // A kind of its own height is the same shape, with the top where it says.
      const scale = kind.height ? kind.height / data.workpieces.height : 1
      const outline: Outline = kind.points?.length ? kind.points.map(([r, z]) => [r, z]) : (data.workpieces.points ?? []).map(([r, z]) => [r, z * scale])
      const cavity = cavityOf(outline, kind.height || data.workpieces.height)
      if (cavity) this.cavities.set(kind.id, cavity)
      if (kind.points?.length) {
        this.workpieceGeometry.set(kind.id, lathe(kind.points.map(([r, z]) => new THREE.Vector2(r, z))))
        continue
      }
      this.workpieceGeometry.set(kind.id, scale === 1 ? base : base.clone().scale(1, 1, scale))
    }

    this.scene.add(new THREE.HemisphereLight(0xffffff, 0x8a9499, 2.1))
    const key = new THREE.DirectionalLight(0xffffff, 1.7)
    key.position.set(-500, 1600, 900)
    this.scene.add(key)
    const fill = new THREE.DirectionalLight(0xffffff, 0.5)
    fill.position.set(900, 800, -900)
    this.scene.add(fill)

    // Station coordinates are z-up; rotating the root keeps three.js y-up.
    this.root.rotation.x = -Math.PI / 2
    this.scene.add(this.root)
    this.scene.add(this.marks)
    for (const instance of data.instances ?? []) this.buildInstance(instance)
    // Where vehicles drive, the tracks they drive on are part of the machine.
    const driven = data.instances?.some((instance) => instance.route)
    for (const instance of data.instances ?? []) {
      if (instance.role !== 'station' || instance.parent) continue
      this.floors.add(instance.id)
      if (!driven) this.stands.add(instance.id)
    }
    const mounted = new Set((data.instances ?? []).filter((instance) => instance.mountedOn).map((instance) => instance.id))
    for (const instance of data.instances ?? []) this.mount(instance, mounted)
    for (const instance of data.instances ?? []) this.drive(instance, mounted)

    this.controls = new OrbitControls(this.camera, canvas)
    this.controls.maxPolarAngle = Math.PI * 0.62
    this.controls.minDistance = 120
    this.controls.maxDistance = 4000
    this.home(true)
    this.controls.addEventListener('start', () => (this.framed = false))
    this.controls.addEventListener('change', () => this.invalidate())
    if (options.building) {
      this.build = new BuildLayer(
        {
          root: this.root,
          camera: this.camera,
          controls: this.controls,
          canvas,
          raycaster: this.raycaster,
          instances: this.instances,
          invalidate: () => this.invalidate(),
          moduleBox: (id) => this.moduleBox(id),
          pick: (event) => this.pick(event),
          buildInto: (instance, parent) => this.buildInstance(instance, parent),
          fitSelection: () => this.fitSelection(),
        },
        events.build ?? {},
      )
    }

    // The shaders compile without holding up the page; those the renderer compiled for an
    // earlier scene are ready at once.
    this.compiled = this.renderer
      .compileAsync(this.scene, this.camera)
      .catch((error) => console.error(error))
      .finally(() => {
        this.ready = true
        this.invalidate()
        if (this.disposed) return
        // Pictures of the workpieces, for the buttons that put them in.
        const pieces = (data.workpieces.kinds ?? []).map((kind) => ({
          kind: kind.id,
          look: JSON.stringify([kind, data.workpieces.points, data.models?.[kind.id]?.length ?? 0]),
          make: () => this.newPiece(kind.id),
        }))
        drawPictures(this.renderer, data.workpieces.id, pieces)
      })

    // Capture so a press on a control can disable orbiting before it starts.
    canvas.addEventListener('pointerdown', this.onPointerDown, { capture: true })
    canvas.addEventListener('pointermove', this.onPointerMove)
    canvas.addEventListener('dblclick', this.onDoubleClick)
    window.addEventListener('pointerup', this.onPointerUp)
    window.addEventListener('pointercancel', this.onPointerUp)
  }

  // Builds a module into the station, or into another group, such as the builder's ghost.
  private buildInstance(instance: SceneInstance, parent?: THREE.Object3D) {
    const group = new THREE.Group()
    group.position.copy(v(instance.at))
    group.rotation.order = 'ZYX'
    group.rotation.x = rad(instance.rotateX)
    group.rotation.y = rad(instance.rotateY)
    group.rotation.z = rad(instance.rotateZ)
    group.userData.instance = instance.selectAs || instance.id
    ;(parent ?? this.root).add(group)
    if (!parent) this.instances.set(instance.id, group)
    const batch = new StaticBatch()
    this.buildNodes(instance.nodes ?? [], new THREE.Matrix4(), batch, group)
    batch.build(group, this.materials, this.lampRanges)
  }

  // Puts a module on the moving node of the one around it, or of the one whose site it is
  // screwed onto, where it stands at rest, or onto that one itself where it rides.
  private mount(instance: SceneInstance, mounted: Set<string>) {
    const owner = instance.carrier || instance.parent
    if (!owner || (!instance.mountedOn && !instance.carrier)) return
    let node: THREE.Object3D | undefined = instance.mountedOn ? undefined : this.instances.get(owner)
    this.instances.get(owner)?.traverse((o) => {
      if (instance.mountedOn && o.userData.node === instance.mountedOn) node = o
    })
    const group = this.instances.get(instance.id)
    if (!group || !node) return
    node.attach(group)
    // Its own parts, such as the reed switches of a cylinder, ride along, unless they ride
    // on a node of their own.
    const prefix = instance.id + '/'
    for (const [id, part] of this.instances) {
      if (id.startsWith(prefix) && part.parent === this.root && !mounted.has(id)) group.attach(part)
    }
  }

  // Lets a vehicle drive along its route with all it has: its own parts, unless they ride on a
  // node of their own.
  private drive(instance: SceneInstance, mounted: Set<string>) {
    const group = this.instances.get(instance.id)
    if (!instance.route || !group) return
    const prefix = instance.id + '/'
    for (const [id, part] of this.instances) {
      if (id.startsWith(prefix) && part.parent === this.root && !mounted.has(id)) group.attach(part)
    }
    group.updateMatrix()
    group.matrixAutoUpdate = false
    this.vehicles.push({ group, base: group.matrix.clone(), route: instance.route })
  }

  private buildNodes(nodes: SceneNode[], parent: THREE.Matrix4, batch: StaticBatch, object: THREE.Object3D) {
    for (const node of nodes) {
      const rotation = new THREE.Euler(rad(node.rotation.x), rad(node.rotation.y), rad(node.rotation.z))
      const matrix = parent
        .clone()
        .multiply(new THREE.Matrix4().makeTranslation(node.position.x, node.position.y, node.position.z))
        .multiply(new THREE.Matrix4().makeRotationFromEuler(rotation))

      if (node.joint) {
        // Everything under a joint moves together, in its own merged group.
        const moving = new THREE.Group()
        moving.matrixAutoUpdate = false
        moving.matrix.copy(matrix)
        // A matrix set by hand: three.js recomputes the world matrix only when told to, and
        // mount() needs it before the first frame, to attach the parts that ride on this node.
        moving.matrixWorldNeedsUpdate = true
        // Anything attached to a pressable part presses it too, like a key's handle.
        moving.userData.press = node.press
        moving.userData.toggle = node.toggle
        moving.userData.node = node.name
        object.add(moving)
        this.moving.push({ object: moving, base: matrix, node })
        const inner = new StaticBatch()
        this.buildLeaf(node, new THREE.Matrix4(), inner, moving)
        this.buildNodes(node.children ?? [], new THREE.Matrix4(), inner, moving)
        inner.build(moving, this.materials, this.lampRanges)
        continue
      }
      this.buildLeaf(node, matrix, batch, object)
      this.buildNodes(node.children ?? [], matrix, batch, object)
    }
  }

  private buildLeaf(node: SceneNode, matrix: THREE.Matrix4, batch: StaticBatch, object: THREE.Object3D) {
    if (node.label) {
      batch.addLabel(node.label, matrix)
      return
    }
    if (!node.geometry) return
    const geometry = createGeometry(node.geometry)

    if (node.belt >= 0) {
      const texture = this.beltBase.clone()
      texture.repeat.set(node.geometry.width / 40, 1)
      const mesh = new THREE.Mesh(geometry, new THREE.MeshLambertMaterial({ map: texture }))
      mesh.applyMatrix4(matrix)
      object.add(mesh)
      this.belts.push({ texture, state: node.belt })
      return
    }
    if (!node.lamp && !node.press && !node.noPick) {
      batch.add(node.material ?? '', geometry, matrix)
      return
    }
    if (node.lamp && !node.press && !node.lamp.opacity && !node.noPick) {
      batch.addLamp(node.lamp, geometry, matrix)
      return
    }
    let material = this.materials.get(node.material ?? '')
    if (node.lamp) {
      batch.addGlow(node.lamp, prepared(geometry.clone(), matrix))
      const opacity = node.lamp.opacity ?? 0
      const lamp = new THREE.MeshBasicMaterial({ color: node.lamp.off, transparent: opacity > 0, opacity: opacity || 1 })
      this.lamps.push({ material: lamp, state: node.lamp.state, on: new THREE.Color(node.lamp.on).getHex(), off: new THREE.Color(node.lamp.off).getHex() })
      material = lamp
    }
    const mesh = new THREE.Mesh(geometry, material)
    mesh.applyMatrix4(matrix)
    mesh.userData.press = node.press
    mesh.userData.toggle = node.toggle
    mesh.userData.noPick = node.noPick
    object.add(mesh)
  }

  private pick(event: { clientX: number; clientY: number }) {
    const rect = this.canvas.getBoundingClientRect()
    const pointer = new THREE.Vector2(((event.clientX - rect.left) / rect.width) * 2 - 1, -((event.clientY - rect.top) / rect.height) * 2 + 1)
    this.raycaster.setFromCamera(pointer, this.camera)
    for (const hit of this.raycaster.intersectObject(this.root, true)) {
      if (hit.object.userData.noPick) continue
      let instance: string | null = null
      let press: string | null = null
      let toggle = false
      for (let o: THREE.Object3D | null = hit.object; o; o = o.parent) {
        if (o.userData.workpiece !== undefined) return { instance: null, press: null, toggle: false, workpiece: o.userData.workpiece as number }
        if (!press && o.userData.press) {
          press = o.userData.press
          toggle = !!o.userData.toggle
        }
        if (o.userData.instance) {
          instance = o.userData.instance
          break
        }
      }
      if (instance) return { instance, press, toggle, workpiece: null }
    }
    return { instance: null, press: null, toggle: false, workpiece: null }
  }

  // Where a module is on the screen, as far as the view shows it, to frame it there.
  areaOf(instance: string): DOMRect | null {
    const box = this.moduleBox(instance)
    if (!box) return null
    const view = this.canvas.getBoundingClientRect()
    const xs: number[] = []
    const ys: number[] = []
    for (let i = 0; i < 8; i++) {
      const p = new THREE.Vector3(i & 1 ? box.max.x : box.min.x, i & 2 ? box.max.y : box.min.y, i & 4 ? box.max.z : box.min.z).project(this.camera)
      xs.push(view.left + ((p.x + 1) / 2) * view.width)
      ys.push(view.top + ((1 - p.y) / 2) * view.height)
    }
    const left = Math.max(Math.min(...xs), view.left + 8)
    const top = Math.max(Math.min(...ys), view.top + 8)
    const right = Math.min(Math.max(...xs), view.right - 8)
    const bottom = Math.min(Math.max(...ys), view.bottom - 8)
    return right > left && bottom > top ? new DOMRect(left, top, right - left, bottom - top) : null
  }

  // Marks what a station check is about: a red box around each module and a dot at the spot.
  highlight(instances: string[], at: { x: number; y: number; z: number } | null) {
    // oxlint-disable-next-line unicorn/no-useless-spread -- a copy, as the loop removes children from the list
    for (const child of [...this.marks.children]) {
      this.marks.remove(child)
      if (child instanceof THREE.Box3Helper) child.dispose()
    }
    for (const id of instances) {
      const box = this.moduleBox(id)
      if (box) this.marks.add(new THREE.Box3Helper(box, 0xe5484d))
    }
    if (at) {
      const dot = new THREE.Mesh(new THREE.SphereGeometry(6, 16, 12), new THREE.MeshBasicMaterial({ color: 0xe5484d, depthTest: false }))
      dot.renderOrder = 11
      dot.position.copy(this.root.localToWorld(new THREE.Vector3(at.x, at.y, at.z)))
      this.marks.add(dot)
    }
    this.invalidate()
  }

  private readonly onPointerDown = (event: PointerEvent) => {
    if (event.button !== 0) return
    this.downAt = { x: event.clientX, y: event.clientY }
    if (this.build?.pointerDown(event)) return
    const { press, toggle } = this.pick(event)
    // In the builder the console's buttons are not pressed, only the module selected.
    if (press && !this.build) {
      this.pressed = { name: press, toggle }
      this.controls.enabled = false
      this.events.control(press, true, toggle)
    }
  }

  private readonly onPointerUp = (event: PointerEvent) => {
    if (this.pressed) {
      this.events.control(this.pressed.name, false, this.pressed.toggle)
      this.pressed = null
      this.controls.enabled = true
      // Pressing a button is not a click on its module: what was selected stays so.
      this.downAt = null
      return
    }
    if (!this.downAt || event.target !== this.canvas) {
      this.downAt = null
      return
    }
    const moved = Math.hypot(event.clientX - this.downAt.x, event.clientY - this.downAt.y)
    this.downAt = null
    if (this.build?.pointerUp(event, moved < DRAG_THRESHOLD)) return
    if (moved >= DRAG_THRESHOLD) return
    const { instance, workpiece } = this.pick(event)
    this.events.pickWorkpiece?.(workpiece)
    if (workpiece === null) this.events.select(instance)
  }

  private readonly onPointerMove = (event: PointerEvent) => {
    if (this.build?.pointerMove(event)) return
    if (this.build) return
    if (event.buttons) return
    this.canvas.style.cursor = this.pick(event).press ? 'pointer' : ''
  }

  // A double click frames a module, or a workpiece where they can be picked, from where the
  // camera looks; beside them it goes back to the view of the whole station.
  private readonly onDoubleClick = (event: MouseEvent) => {
    const { instance, press, workpiece } = this.pick(event)
    if (press) return
    const piece = workpiece === null ? undefined : this.workpieceMeshes.get(workpiece)
    const box = piece ? new THREE.Box3().setFromObject(piece) : instance ? this.moduleBox(instance) : null
    if (!box) {
      this.home()
      this.invalidate()
      return
    }
    const center = box.getCenter(new THREE.Vector3())
    const distance = Math.max(box.getSize(new THREE.Vector3()).length() * 1.7, this.controls.minDistance)
    const direction = this.camera.position.clone().sub(this.controls.target).normalize()
    this.controls.target.copy(center)
    this.camera.position.copy(center).addScaledVector(direction, distance)
    this.controls.update()
    this.invalidate()
  }

  // The first view frames the machine, not the floor it stands on, from the front left. A
  // module or part on its own is framed whole. The same station again, as in the builder after
  // each change, keeps where the camera was, as a preview keeps the view it is given.
  private home(keep = false) {
    this.scene.updateMatrixWorld(true)
    const all = new THREE.Box3().setFromObject(this.root)
    // A part at no number would put the camera nowhere, and orbiting could not bring it back:
    // the camera then stays as it is until the next time.
    if (![...all.min.toArray(), ...all.max.toArray()].every(Number.isFinite)) return
    const size = Math.max(all.getSize(new THREE.Vector3()).length(), 1)
    const view = keep || this.options.fit ? this.options.view : undefined
    let distance: number
    if (view) {
      this.camera.position.fromArray(view.position)
      this.controls.target.fromArray(view.target)
      distance = this.camera.position.distanceTo(this.controls.target)
    } else {
      const corners = (this.machineBoxes() ?? [all]).flatMap(cornersOf)
      const frame = this.frameFor(corners, this.instances.size > 1 ? HOME_MARGIN : ALONE_MARGIN)
      distance = frame.distance
      this.controls.target.copy(frame.target)
      this.camera.position.copy(frame.target).addScaledVector(HOME_DIRECTION, distance)
    }
    this.framed = !view
    this.camera.near = Math.max(0.5, Math.min(20, distance / 200))
    this.camera.far = Math.max(8000, (distance + size) * 4)
    this.camera.updateProjectionMatrix()
    this.controls.minDistance = Math.min(120, size / 8)
    this.controls.maxDistance = Math.max(4000, distance * 4)
    this.controls.update()
  }

  // machineBoxes are the boxes of every module but what the station stands on, null for none.
  private machineBoxes() {
    const boxes: THREE.Box3[] = []
    for (const id of this.instances.keys()) {
      const box = this.stands.has(id) ? null : this.moduleBox(id)
      if (box && !box.isEmpty()) boxes.push(box)
    }
    return boxes.length ? boxes : null
  }

  // Frames the machine from the same side as the first view, but as close as it goes: by what is
  // seen of its modules rather than the boxes around them, and without what they stand on, also
  // where vehicles drive on it.
  frameClosely() {
    this.scene.updateMatrixWorld(true)
    const points: THREE.Vector3[] = []
    const collect = (group: THREE.Object3D) =>
      group.traverseVisible((object) => {
        const at = object instanceof THREE.Mesh ? (object.geometry as THREE.BufferGeometry).attributes.position : undefined
        for (let i = 0; at && i < at.count; i++) points.push(new THREE.Vector3().fromBufferAttribute(at, i).applyMatrix4(object.matrixWorld))
      })
    for (const [id, group] of this.instances) if (!this.floors.has(id)) collect(group)
    if (!points.length) collect(this.root)
    if (!points.length) return
    const { target, distance } = this.frameFor(points, CLOSE_MARGIN, CLOSE_CUT)
    this.controls.target.copy(target)
    this.camera.position.copy(target).addScaledVector(HOME_DIRECTION, distance)
    this.controls.update()
  }

  // frameFor is where the camera looks and how far back it stands along the home direction to
  // see every point inside the view's margin, what it sees in the middle. With a cut, what is that
  // many times as high as the view goes over its top and bottom, and the middle is then where most
  // points are: at the machine's mechanics rather than its legs.
  private frameFor(corners: THREE.Vector3[], margin: number, cut = 1) {
    const { width, height } = this.canvas.getBoundingClientRect()
    const aspect = width > 0 && height > 0 ? width / height : this.camera.aspect
    const up = Math.tan(rad(CAMERA_FOV) / 2) * margin
    const across = up * aspect
    const back = HOME_DIRECTION
    const right = new THREE.Vector3(0, 1, 0).cross(back).normalize()
    const top = back.clone().cross(right)
    const target = new THREE.Box3().setFromPoints(corners).getCenter(new THREE.Vector3())
    let distance = 1
    let lift = 0
    // Each round centres what the camera sees, which perspective pulls towards the near side.
    for (let round = 0; round < 3; round++) {
      distance = 1
      for (const c of corners) {
        const p = c.clone().sub(target)
        const near = p.dot(back)
        distance = Math.max(distance, near + Math.abs(p.dot(right)) / across, near + Math.abs(p.dot(top)) / (up * cut))
      }
      let [left, rightmost, bottom, topmost, sum] = [Infinity, -Infinity, Infinity, -Infinity, 0]
      for (const c of corners) {
        const p = c.clone().sub(target)
        const depth = distance - p.dot(back)
        const x = p.dot(right) / depth
        const y = p.dot(top) / depth
        ;[left, rightmost, bottom, topmost] = [Math.min(left, x), Math.max(rightmost, x), Math.min(bottom, y), Math.max(topmost, y)]
        sum += y
      }
      const middle = (bottom + topmost) / 2
      // Up or down to where most points are, as far as the machine fills the view.
      const room = Math.max(0, (topmost - bottom) / 2 - up)
      lift = Math.min(Math.max(sum / corners.length - middle, -room), room)
      target.addScaledVector(right, ((left + rightmost) / 2) * distance).addScaledVector(top, middle * distance)
    }
    if (cut > 1) target.addScaledVector(top, lift * distance)
    return { target, distance }
  }

  view(): CameraView {
    return { position: this.camera.position.toArray(), target: this.controls.target.toArray() }
  }

  // A hidden view draws nothing, so the simulation costs no GPU behind another page.
  setActive(active: boolean) {
    this.active = active
    if (active) this.invalidate()
  }

  // Shows the selection as a bounding box, which costs one draw call.
  select(id: string | null) {
    this.selected = id
    if (this.selectionBox) {
      this.scene.remove(this.selectionBox)
      this.selectionBox.dispose()
      this.selectionBox = null
    }
    const box = id ? this.moduleBox(id) : null
    if (box) {
      this.selectionBox = new THREE.Box3Helper(box, SELECTION_COLOR)
      this.scene.add(this.selectionBox)
    }
    this.invalidate()
  }

  // Fits the selection's box around the selected module again, where it has moved.
  private fitSelection() {
    if (!this.selectionBox || !this.selected) return
    this.root.updateMatrixWorld(true)
    const box = this.moduleBox(this.selected)
    if (box) this.selectionBox.box.copy(box)
  }

  // A module's box includes the modules it contains.
  private moduleBox(id: string) {
    let box: THREE.Box3 | null = null
    for (const [name, group] of this.instances) {
      if (name === id || name.startsWith(`${id}/`)) {
        const part = new THREE.Box3().setFromObject(group)
        box = box ? box.union(part) : part
      }
    }
    return box
  }

  // newPiece is a workpiece of a kind as drawn: from its model, or its shape in its colour.
  private newPiece(kind: string): THREE.Object3D {
    const template = this.workpieceTemplates.get(kind)
    const piece = template ? template.clone() : new THREE.Mesh(this.workpieceGeometry.get(kind), this.workpieceMaterials.get(kind))
    // Clicks go through workpieces to the modules, unless workpieces can be picked here.
    if (!this.options.workpieces) piece.traverse((o) => (o.userData.noPick = true))
    piece.userData.kind = kind
    return piece
  }

  private syncWorkpieces(snapshot: Snapshot) {
    const seen = new Set<number>()
    const axis = new THREE.Vector3(0, 0, 1)
    const turn = new THREE.Quaternion()
    for (const piece of snapshot.workpieces ?? []) {
      seen.add(piece.id)
      let mesh = this.workpieceMeshes.get(piece.id)
      // A process can make it another kind where it stands, as marking does a housing.
      if (mesh && mesh.userData.kind !== piece.kind) {
        this.root.remove(mesh)
        mesh = undefined
      }
      if (!mesh) {
        mesh = this.newPiece(piece.kind)
        mesh.userData.workpiece = piece.id
        this.workpieceMeshes.set(piece.id, mesh)
        this.root.add(mesh)
      }
      mesh.position.copy(v(piece.at))
      // Upright as its transport tilts it, and turned to its heading.
      mesh.quaternion.setFromUnitVectors(axis, v(piece.up))
      const heading = piece.heading ?? { x: 1, y: 0, z: 0 }
      mesh.quaternion.multiply(turn.setFromAxisAngle(axis, Math.atan2(heading.y, heading.x)))
      const look = JSON.stringify([piece.loads ?? [], piece.marks ?? {}])
      if (mesh.userData.look !== look) {
        mesh.userData.look = look
        this.dressWorkpiece(mesh, piece)
      }
    }
    for (const [id, mesh] of this.workpieceMeshes) {
      if (!seen.has(id)) {
        this.root.remove(mesh)
        this.workpieceMeshes.delete(id)
      }
    }
    this.outlinePicked()
  }

  // Marks the picked workpiece with a box like a module's selection, which follows it.
  pickWorkpiece(id: number | null) {
    this.picked = id
    this.outlinePicked()
    this.invalidate()
  }

  private outlinePicked() {
    const mesh = this.picked === null ? undefined : this.workpieceMeshes.get(this.picked)
    if (!mesh) {
      if (this.pickedBox) {
        this.scene.remove(this.pickedBox)
        this.pickedBox.dispose()
        this.pickedBox = null
      }
      return
    }
    if (!this.pickedBox) {
      this.pickedBox = new THREE.Box3Helper(new THREE.Box3(), SELECTION_COLOR)
      this.scene.add(this.pickedBox)
    }
    this.pickedBox.box.setFromObject(mesh)
  }

  // What was set onto a workpiece, where it was put, such as a cap or boxes on a pallet, leaning
  // where one jammed, and
  // what processes left on it: a filling that rises inside it, and holes into its top.
  private dressWorkpiece(mesh: THREE.Object3D, piece: WorkpieceView) {
    // oxlint-disable-next-line unicorn/no-useless-spread -- a copy, as the loop removes children from the list
    for (const child of [...mesh.children]) {
      if (!child.userData.dressing) continue
      mesh.remove(child)
      if (child instanceof THREE.Mesh && child.userData.own) child.geometry.dispose()
    }
    const heightOf = (kind: string) => this.workpieceKinds.get(kind)?.height || this.workpieceHeight
    const own = heightOf(piece.kind)
    for (const load of piece.loads ?? []) {
      const joined = this.newPiece(load.kind)
      joined.position.set(load.at.x, load.at.y, load.at.z)
      // Leaning where it jammed, and turned to its heading.
      joined.quaternion.setFromUnitVectors(new THREE.Vector3(0, 0, 1), load.up ? v(load.up) : new THREE.Vector3(0, 0, 1))
      joined.quaternion.multiply(new THREE.Quaternion().setFromAxisAngle(new THREE.Vector3(0, 0, 1), Math.atan2(load.heading?.y ?? 0, load.heading?.x ?? 1)))
      joined.userData.dressing = true
      mesh.add(joined)
    }
    for (const [id, amount] of Object.entries(piece.marks ?? {})) {
      const mark = this.markDefs.get(id)
      if (!mark || !amount) continue
      const cavity = this.cavities.get(piece.kind)
      const floor = cavity?.floor ?? 0
      if (mark.fill || mark.volume) {
        // Up to just below its rim, as wide as its inside is there, where sensors see it: by
        // the volume it fills, as the shape of the inside has it, or so many mm per unit.
        const height = mark.volume && cavity ? fillLevel(cavity, amount * mark.volume * 1000, own - 0.5) - floor : Math.min(amount * (mark.fill ?? 0), own - floor - 0.5)
        if (height <= 0) continue
        const material = this.markMaterials.get(id) ?? this.holeMaterial
        if (cavity) {
          // Its side follows the wall of the inside, and its top lies flat at the level.
          const side = fillingSide(cavity, floor + height)
          const top = side[side.length - 1][0]
          const wall = new THREE.LatheGeometry(
            side.map(([r, z]) => new THREE.Vector2(r, z)),
            32,
          ).rotateX(Math.PI / 2)
          const cap = new THREE.CircleGeometry(top, 32).translate(0, 0, floor + height)
          const fill = new THREE.Mesh(mergeGeometries([wall.toNonIndexed(), cap.toNonIndexed()]), material)
          wall.dispose()
          cap.dispose()
          fill.userData = { noPick: true, dressing: true, own: true }
          mesh.add(fill)
        } else {
          const radius = this.workpieceInner
          const geometry = new THREE.CylinderGeometry(radius, radius, height, 32).rotateX(Math.PI / 2)
          const fill = new THREE.Mesh(geometry, material)
          fill.position.z = floor + height / 2
          fill.userData = { noPick: true, dressing: true, own: true }
          mesh.add(fill)
        }
      }
      if (mark.hole && !(piece.loads ?? []).length) {
        const hole = new THREE.Mesh(new THREE.CircleGeometry(mark.hole / 2, 24), this.holeMaterial)
        // Into the floor of a cup-shaped workpiece, or its top.
        hole.position.z = (floor || own) + 0.05
        hole.userData = { noPick: true, dressing: true, own: true }
        mesh.add(hole)
      }
    }
  }

  // Renders only when something visible changed, so an idle station costs no GPU.
  update(snapshot: Snapshot) {
    const states = snapshot.states ?? []
    // A snapshot of another station, sent just before this one was opened, would move the
    // joints to values it does not have.
    if (states.length !== this.stateCount) return
    const signature = JSON.stringify([states, snapshot.workpieces])
    if (signature === this.signature) return
    this.signature = signature

    this.syncWorkpieces(snapshot)
    for (const belt of this.belts) belt.texture.offset.x = -states[belt.state] / 40
    const step = new THREE.Matrix4()
    for (const { object, base, node } of this.moving) {
      const joint = node.joint!
      const value = joint.from + (joint.to - joint.from) * states[joint.state]
      const o = joint.origin
      const axis = v(joint.axis)
      object.matrix.copy(base)
      if (joint.path?.length) {
        // Along its path, turning as the path turns, from where the path starts.
        const [at, heading] = pathAt(joint.path, value)
        const [start, first] = pathAt(joint.path, 0)
        object.matrix.multiply(step.makeTranslation(at.x - start.x, at.y - start.y, at.z - start.z)).multiply(step.makeRotationZ(heading - first))
      } else if (joint.type === 'revolute') {
        object.matrix
          .multiply(step.makeTranslation(o.x, o.y, o.z))
          .multiply(step.makeRotationAxis(axis.normalize(), rad(value)))
          .multiply(step.makeTranslation(-o.x, -o.y, -o.z))
      } else {
        object.matrix.multiply(step.makeTranslation(axis.x * value, axis.y * value, axis.z * value))
      }
      object.matrixWorldNeedsUpdate = true
    }
    let moved = false
    for (const { group, base, route } of this.vehicles) {
      // From where it stands at rest to where it is on its track, turning as the track turns.
      const tracks = route.route?.tracks ?? []
      const rest = tracks[route.restTrack]
      if (!rest) continue
      const track = tracks[Math.round(states[route.track] ?? 0) - 1] ?? rest
      const [at, heading] = pathAt(track.path ?? [], states[route.value] ?? route.restAt)
      const [from, first] = pathAt(rest.path ?? [], route.restAt)
      const before = group.matrix.clone()
      group.matrix
        .makeTranslation(at.x, at.y, at.z)
        .multiply(step.makeRotationZ(heading - first))
        .multiply(step.makeTranslation(-from.x, -from.y, -from.z))
        .multiply(base)
      group.matrixWorldNeedsUpdate = true
      moved ||= !group.matrix.equals(before)
    }
    // The selection's box goes along with it.
    if (moved) this.fitSelection()
    if (moved) this.build?.follow()
    for (const lamp of this.lamps) lamp.material.color.setHex(lamp.state < 0 || states[lamp.state] >= 0.5 ? lamp.on : lamp.off)
    for (const range of this.lampRanges) {
      const lit = range.state < 0 || states[range.state] >= 0.5
      if (lit === range.shown) continue
      range.shown = lit
      const color = lit ? range.on : range.off
      for (let i = range.start; i < range.start + range.count; i++) {
        range.colors.setXYZ(i, color.r, color.g, color.b)
        if (range.colors.itemSize === 4) range.colors.setW(i, lit ? 1 : 0)
      }
      range.colors.needsUpdate = true
    }
    this.invalidate()
  }

  resize(width: number, height: number) {
    this.renderer.setSize(width, height, false)
    this.camera.aspect = width / height
    this.camera.updateProjectionMatrix()
    // Until someone moves the camera, the first view fits the new size.
    if (this.framed) this.home()
    this.invalidate()
  }

  private invalidate() {
    if (this.frame || !this.active || !this.ready || this.disposed) return
    this.frame = requestAnimationFrame(() => {
      this.frame = 0
      this.build?.beforeRender()
      this.renderer.render(this.scene, this.camera)
      this.events.rendered()
    })
  }

  // A picture of the view as it is, at another size of the same shape, as a JPEG data URL.
  picture(width: number, height: number): string | null {
    // Drawn now, so that the canvas still holds the picture when it is copied.
    this.renderer.render(this.scene, this.camera)
    const out = document.createElement('canvas')
    out.width = width
    out.height = height
    const context = out.getContext('2d')
    if (!context) return null
    context.imageSmoothingQuality = 'high'
    context.drawImage(this.renderer.domElement, 0, 0, width, height)
    return out.toDataURL('image/jpeg', 0.85)
  }

  // Where to anchor a popup: the top of a module, in pixels within the canvas.
  anchor(id: string) {
    const group = this.instances.get(id)
    if (!group) return null
    const box = new THREE.Box3().setFromObject(group)
    const top = box.getCenter(new THREE.Vector3())
    top.y = box.max.y
    const point = top.project(this.camera)
    const rect = this.canvas.getBoundingClientRect()
    return { x: ((point.x + 1) / 2) * rect.width, y: ((1 - point.y) / 2) * rect.height }
  }

  // Screen positions for driving the 3D view in UI tests.
  controlPosition(name: string) {
    let found: THREE.Object3D | null = null
    this.root.traverse((o) => {
      if (o.userData.press === name) found = o
    })
    return found ? this.screenPosition(found) : null
  }

  stationPoint(x: number, y: number, z: number) {
    const point = this.root.localToWorld(new THREE.Vector3(x, y, z)).project(this.camera)
    const rect = this.canvas.getBoundingClientRect()
    return { x: rect.left + ((point.x + 1) / 2) * rect.width, y: rect.top + ((1 - point.y) / 2) * rect.height }
  }

  private screenPosition(object: THREE.Object3D) {
    const center = new THREE.Box3().setFromObject(object).getCenter(new THREE.Vector3()).project(this.camera)
    const rect = this.canvas.getBoundingClientRect()
    return { x: rect.left + ((center.x + 1) / 2) * rect.width, y: rect.top + ((1 - center.y) / 2) * rect.height }
  }

  dispose() {
    cancelAnimationFrame(this.frame)
    this.build?.dispose()
    this.canvas.removeEventListener('pointerdown', this.onPointerDown, { capture: true })
    this.canvas.removeEventListener('pointermove', this.onPointerMove)
    this.canvas.removeEventListener('dblclick', this.onDoubleClick)
    window.removeEventListener('pointerup', this.onPointerUp)
    window.removeEventListener('pointercancel', this.onPointerUp)
    this.controls.dispose()
    this.disposed = true
    this.canvas.style.cursor = ''
    // The renderer goes on to the next scene: what this one put on the graphics card goes,
    // but not its materials, so that the programs compiled for them stay for the next.
    const textures = new Set<THREE.Texture>([this.beltBase])
    this.scene.traverse((object) => {
      const mesh = object as THREE.Mesh
      mesh.geometry?.dispose()
      for (const material of [mesh.material ?? []].flat()) {
        for (const value of Object.values(material)) if (value instanceof THREE.Texture) textures.add(value)
      }
    })
    for (const geometry of this.workpieceGeometry.values()) geometry.dispose()
    for (const belt of this.belts) textures.add(belt.texture)
    for (const texture of textures) texture.dispose()
  }
}

// pathAt gives the point a distance along the path of a path joint, and the way it runs there,
// in radians about z, as the simulation's PathAt does.
function pathAt(path: PathPiece[], s: number): [Point, number] {
  for (let i = 0; i < path.length; i++) {
    const q = path[i]
    if (s > q.length && i < path.length - 1) {
      s -= q.length
      continue
    }
    s = Math.max(0, Math.min(q.length, s))
    if (!q.arc) {
      const f = q.length > 0 ? s / q.length : 0
      const at = { x: q.from.x + (q.to.x - q.from.x) * f, y: q.from.y + (q.to.y - q.from.y) * f, z: q.from.z + (q.to.z - q.from.z) * f }
      return [at, Math.atan2(q.to.y - q.from.y, q.to.x - q.from.x)]
    }
    const turn = q.sweep < 0 ? -1 : 1
    const a = q.start + (turn * s) / q.radius
    return [{ x: q.center.x + q.radius * Math.cos(a), y: q.center.y + q.radius * Math.sin(a), z: q.center.z }, a + (turn * Math.PI) / 2]
  }
  return [{ x: 0, y: 0, z: 0 }, 0]
}
