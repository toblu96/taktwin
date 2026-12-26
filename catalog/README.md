# Collections and their files

Everything Taktwin knows about a station is in JSON files. The app reads them at startup, so changing a module, or adding a station built from existing modules, needs no code change. The JSON Schemas in [`schema/`](../schema) describe every file and field, with the same descriptions as this guide. Give a file its schema with `"$schema"` for completion and checks in an editor, for example `"$schema": "https://raw.githubusercontent.com/toblu96/taktwin/main/schema/module.schema.json"`. The schemas are generated from the Go types the app reads the files into (`go run ./cmd/taktwin-schema`), and a test keeps them in step.

## Collections

A collection is a folder of these files:

```
collection.json                 its id, name, version, description, the station and workpieces it opens with, and the app it needs
materials.json                  materials, by name
connectors.json                 connector types, by name, with how many inputs and outputs they carry
workpieces/<id>.json            a workpiece set: shape, kinds and their properties
parts/<id>.json                 3D geometry shared between modules, such as a connector
modules/<id>/module.json        a machine
accessories/<id>/module.json    what goes onto machines: sensors, I/O blocks, consoles, PLCs
stations/<id>/station.json      a station: which modules, where, how they are cabled and wired
exercises/<id>/exercise.json    a task on a station, and how a run of it is checked
exercises/<id>/instructions.md  what the exercise asks for, in Markdown, shown beside its check (optional)
exercises/<id>/steps/<n>.st     of a lesson: the program it begins with (0) and the one after each step
connections/<id>.json           how a station's PLC connects to a controller outside the app
```

`modules/` and `accessories/` use the same format; the library lists them apart. A module folder can hold more than its `module.json`, such as the Structured Text source of a controller the module brings (see [Programs](#programs)).

The app layers collections. `catalog/base` is always there, with what every collection can use: the standard connector types, materials and shared parts. `catalog/reference` is the app's own collection, a pallet loading line, and the one it opens with. Collections the user imports in Settings are kept in `<user folder>/collections/`, and `TAKTWIN_COLLECTIONS` names collection folders for development. The user's own stations and modules are in the user folder itself, in the same folders. Materials and connector types of all layers add up; a station is taken from the first layer that has it.

Ids of modules, accessories and parts need only be unique within a collection: two collections can each have a `pick-place`. A station looks for what it names in its own collection first, after the user's own folder, and then in the others; its materials follow the same order. Its own collection is the one in its `collection`, or else the first that has a station of its id, as the copy a project keeps has. The builder writes `collection` into a station it copies. To use a module of another collection that has one of the same id, name it with that collection's id in front, such as `"module": "taktwin:pick-place"`. What a module holds and is made of is looked for in its own collection first.

A collection that uses what only a newer version of Taktwin can read says so with `app`, the oldest version that reads it, such as `"app": "0.5.0"`. An older app then refuses to install it, and a project carrying it, rather than replace a version that works; an app from before `app` refuses it as well. Installing a collection also loads everything in it first, its stations, exercises, modules and accessories, and keeps the installed version when something does not load. A file of a newer format than the app reads is refused for its format.

A field that the app does not know is left out, and the file loads without it: a newer version may add one that an older app can do without. The builder and the exercise editor keep such a field when they save the file. As a misspelt field is left out too, the Library names every one it finds, and `-validate` fails on them. Apps up to 0.7.0 refuse a file with a field they do not know.

A collection travels as a zip with the extension `.taktwin` that holds the folders at its root. It holds only JSON and Structured Text, which the app runs in its own simulation, so it cannot run code on the computer.

```sh
cd my-collection && zip -r ../my-collection.taktwin .
go run ./cmd/taktwin-cli -validate ../my-collection.taktwin
```

`-validate` loads every station and every module, prints what the station checks find, and runs the examples in the modules' [help](#help). It fails when something does not load, a module's help has a mistake, or a file has a field that Taktwin does not know, such as a misspelt one.

## module.json

A module is a physical unit you could unscrew from where it stands. Its coordinates are local (mm, z up), so a station can place it anywhere.

| Section | Defines |
|---|---|
| `parameters` | Named numbers a station can override. Those with a `label` are settings people can change, in the builder and the library; the others are the module's own business. A setting says its `kind`: `build` for how the module is put together, such as the length of a conveyor, or `physics` for how it behaves, such as its speed. It has a `description` of what it does, and limits of its own: `min`, `max` and `step`, or `options` with `names`. A value outside them does not load |
| `needs` | Modules it does not work without, such as a conveyor's motor controller: `module`, `min` (default 1) and `why`. They may still be taken off, and the station checks say what is missing |
| `model` | The 3D shape, as a tree of named nodes |
| `joints` | How nodes move |
| `devices` | The working parts: cylinders, axes, sensors, grippers, lamps, buttons, controllers |
| `transport` | Paths that carry workpieces |
| `terminal` | The connectors and pins, and what each pin does |
| `actions` | Functions of the model that people can trigger, such as putting a workpiece on |
| `controls` | What appears when the module is clicked |
| `help` | What the app cannot find out about the module by itself: tables, notes and examples for its page **Help**. See [help](#help) |
| `modules`, `wires`, `cables`, `links` | Modules it contains, and how they join up inside it. A link with `if` is left out when that is false, for optional parts |
| `sites`, `mounts` | Where other modules can be screwed to it, and where it is screwed down itself. See [Mounting](#mounting) |
| `role` | What the module is to the builder beyond something to screw on. See [Roles](#roles) |
| `addresses` | For a PLC: how its program names the variables of its image. See [PLCs](#plcs) |
| `plc` | For a PLC: how it shows its addresses. See [PLCs](#plcs) |
| `group` | Where the library lists an accessory: Sensors, Actuators, PLC and I/O, or Mechanical |

Each device and each transport of a module has an id of its own, and each moving node one joint. Items that `when` switches between, of which only one is there at a time, may share one. A device and a transport of one id do not load where they share a state, such as a sink and a transport that both count with `out.count`.

A `description` on a module is what people read in the library, so say what it is and what it does. Start with one short sentence, of 80 characters at most, that says what it does: the library shows two lines until someone opens the rest with **More**, and a station shows only that sentence, as the tooltip of the module's name. How it is built comes after it. The library previews every entry on its own, without a PLC. It does so with the workpieces its collection names, or with the set the module names in `workpieces` where it handles kinds that set does not have, and offers on each transport only the kinds of the `family` that the module's own `placeWorkpiece` actions on that transport name, such as cartons on a carton conveyor; without one, every kind.

Any number can be an expression over parameters, such as `"length - 47"` or `"radius * sin(45)"`. Angles are degrees. Expressions know `+ - * /`, comparisons, `&&`, `||` and `!` (true is 1, and anything from 0.5 counts as true), and `sin`, `cos`, `asin`, `sqrt`, `abs`, `min` and `max`. Anything with `"when"` only exists if the expression isn't zero. A station can pass text with `texts`, used as `{name}` in text fields.

A module can contain other modules, as a conveyor contains its motor controller. Each stays separately clickable, under the id `parent/child`, and moves with its parent. One with `optional` may be left out by a station, with the module's wires to it. Inside the module, references name a contained module or the module's own connector, such as `io.X1` or `X1`.

### model

Nodes follow three.js `Object3D`, and logic only ever refers to them by `name`. A node's shape can be refined without touching how the module behaves.

```json
{ "name": "arm", "position": [20, -24, 0], "rotation": [0, 0, 45], "children": [] }
{ "position": [23, -38.5, 10], "geometry": { "type": "BoxGeometry", "width": 22, "height": 25, "depth": 24 }, "material": "steel" }
```

| Taken from three.js | Taktwin extension |
|---|---|
| `position`, `children`, `name` | `rotation` is in degrees, and z is up |
| `BoxGeometry`, `PlaneGeometry`, `SphereGeometry` and their parameters | `CylinderGeometry` is given by `from`, `to`, `radius` and optional `radialSegments` |
| `ExtrudeGeometry` with `depth`, along +z | Its shape is given by `points` and `holes` |
| `MeshLambertMaterial`, `MeshPhongMaterial` and their parameters | `SectorGeometry`: a curved plate with `center`, `inner`, `outer`, `start`, `end`, `height` |
| `LatheGeometry` points, for workpieces | `part`, `label`, `belt`, `repeat`, `noPick`, `when` |

A `label` has `text`, `size` and `color`, and a `background` to draw it on a plate.

A node with `"part": "plate-screw"` draws that shared part at its position and rotation. A part is a file with `format`, `id`, `name` and a `model`, so improving it improves every module that uses it. A node in a part with the material `inherit` takes the material of the node that draws it.

Build geometry from functional dimensions and these shapes. Do not convert or trace meshes, textures or logos of a manufacturer.

### joints

A joint maps a state from 0 to 1 onto a movement of a node. `range` is in degrees for `revolute` and mm for `prismatic`. `axis` and `origin` are in the node's own coordinates. A `path` joint moves its node along a `path` of lines and arcs end to end, given as for a transport in the node's own coordinates, `range` in mm along it, as a carriage on a curved track: the node moves as far as the point that far along is from the start, and turns about its z axis as the path turns.

```json
{ "node": "arm", "type": "revolute", "axis": [0, 0, 1], "origin": [20, -24, 0], "range": [0, 45], "driver": "cylinder.position" }
```

### devices

The device types are implemented once in `internal/sim`. Anything built from them is only data.

| `type` | What it does | Inputs | States |
|---|---|---|---|
| `cylinder` | Moves `stroke` mm at `speed` mm/s, and back at `retractSpeed` without it also at `speed`, as its throttles set them. `rest` is its power-off end. A `monostable` valve returns when its coil drops; a `bistable` one holds its position. A 5/3-way valve has two coils too, and with neither on stops the cylinder where it is: `closedCentre` holds it there, `exhaustCentre` lets it go free. `air` names a state, such as a pin, that says it has compressed air: without, or let go free, it does not move and has no force, so jaws it drives let go. `limited` stops it gently on what it presses on; `stop` and `stopAt` hold it part way out | `extend`, `retract`, depending on valve and rest | `position` (0-1), `extended`, `retracted`, `commanded`, `midway`, `pressing`: a `limited` one is driven but stopped by what it presses on, as a pressure switch says |
| `reedSwitch` | End switch on a `cylinder`, at `retracted` or `extended`. A switch anywhere else along a stroke is a `logic` over its `position` | | `on` |
| `axis` | A motor that moves `stroke` mm (or degrees) at `speed` per second while `forward` or `backward` is on. `forward` and `backward` given as names make it follow those states instead. With `wrap` it turns on and on. `factor` names a state that scales its speed while it follows its inputs, such as a motor controller's `factor`, which is half at creep speed. With `targets` (up to 8) it is a positioning axis: as `go` comes on it drives to the target that `record0` to `record2` select in binary. With `setpoint` it drives to the value of its input `setpoint` as `go` comes on. `enable` adds a controller's enable, ready, homed and error. `ramp` is how many seconds it takes to get up to speed and to stop; driving to a target it brakes in time. `limited` gives it a force limit: it stops on what it presses on, as a limited cylinder does. `detent` gives it detent positions, `every` that many mm (or degrees) from its start: once it has stopped within `catch` of one, it runs onto it at its speed, as the cam of an indexing drive settles a dial at a station, so that where it comes to rest does not depend on how quickly a PLC stopped it | `forward`, `backward`; `go`, `record0`-`record2`, `setpoint`, `enable` | `position` (0-1), `value`, `start`, `end`, `moving`; `done`, `ready`, `homed`, `error` |
| `motorController` | DC motor controller. One direction input runs the motor, both brake it and none stops it. `creep` is half speed | `clockwise`, `counterclockwise`, `creep` | `forward`, `backward`, `running`, `factor`, `ready` |
| `sensor` | A ray with `origin`, `direction` and `reach`, which meets workpieces by their real shapes and machine parts by their solids. `detect` is `metal` (inductive: metal within `reach`, scaled by the kind's `inductive`), `reflection` (the first surface it meets reflects at least `threshold` percent of the light), `beam` (less than `threshold` percent gets through all it crosses; a solid lets none through), `capacitive` (any material within `reach`, a body by its outline as if its inside were full, of a relative permittivity of at least `threshold`, and through what has less, as a wall, what was filled into it) or `colour` (the first surface it meets has one of its `colours`, up to eight, as `"#rrggbb"`, within `tolerance` percent, 10 without it). `has` limits it to workpieces with a mark or a joined part. `mirror` folds its beam for a second `reach`. `offDelay` holds it on; `fault` adds a stuck-low fault. It also sees what passed it between two steps of the simulation | | `detected`, `free`; a colour sensor also `value`, the number of the colour it sees, and `colour1` to `colour8` |
| `distanceSensor` | Measures from `origin` along `direction`, straight down without one, between `min` and `reach` mm, and sees `surface` mm when nothing is nearer. It meets a workpiece where its shape is: the profile of a round kind, turned over if it lies upside down, so it sees into an open one, the level of what was filled into it, and what was joined onto it, and a machine part by its solid. With `cone`, in degrees, it is an ultrasonic sensor that measures to the nearest surface within that cone. Its `value` is 0 to 10 V over that range, and it switches within `threshold` mm | | `detected`, `value`, `distance` |
| `lightGrid` | `beams` through-beams (up to 32) from `origin` along `direction`, `reach` mm long, each `pitch` (a vector) on from the one before. Each is broken while less than `threshold` percent of the light gets through, 50 without it | | `detected`, `free`, `count` (how many are broken), `highest` (the number of the highest, 0 for none), `beam1` to `beam32` |
| `encoder` | Counts how far its module's `transport`, or its `axis`, moves: `count` goes up by one each `resolution` mm (or degrees) forward and down backward, and `a` and `b` are its two tracks, a quarter of a count apart, as an incremental encoder gives them | `reset` sets the count to 0 | `count`, `a`, `b` |
| `scale` | Weighs all that its module's `transport` carries, with what stands on it and what was filled into it, by the `mass` of kinds and marks in g. Its `value` is 0 to 10 V up to `max` g, and it switches from `threshold` g, or with anything on it without one | | `mass`, `value`, `detected` |
| `codeReader` | Reads along a ray from `origin` along `direction`, within `reach`, the first workpiece it meets, as a vision sensor or a barcode reader does, unless a machine part is in front of it: the `code` of its kind, or with `"gives": "id"` the workpiece's own id | | `detected`, `value` |
| `rfid` | Reads and writes the RFID tag of the nearest workpiece along its ray within `reach` whose kind has a `tag`, through anything in front of it. Its `data` is the word at `address`, and as `write` comes on it writes `store` there. The words stay with the workpiece, also as it joins another one. A real reader's protocol is a `program` device that drives these | `address`, `store`, `write` | `present`, `tag` (the workpiece's id), `data` |
| `gripper` | Holds a workpiece at its `tip` node: with the jaws of its `cylinder`, or without one as a suction cup or, with `"detect": "metal"`, a magnet, which holds what its tip touches from above within `reach` mm. With `cup`, the diameter of its lip, a suction cup meets the shape of what is below it: coming down empty it stops on the first surface it touches, which is a collision unless its cylinder is `limited`, and it holds what its whole lip lies flat on, within 1 mm. Under its middle there only has to be the workpiece, so it also holds round a bore, as on the flange of a bushing. `buildUp` is how many seconds its vacuum, or a magnet, takes to hold once it is on and touches: only then does it hold and say so, and lifted sooner it leaves the workpiece behind. What a gripper takes when workpieces stand on each other is said under workpiece sets. What it holds follows its tip in all three dimensions: a tool that turns it over turns it upside down, and it is set down so, unless fixed parts are on it. It touches the jaws that hold it without hitting them, also as it is turned between them. A round one set down turned between 45° and 135° lies on its side (see [Workpieces](#workpieces)). A workpiece set down with its middle beyond the edge of what is under it tips over that edge and falls | `on`, without jaws | `holding` |
| `pusher` | Its `cylinder` pushes the lowest workpiece of the `from` transport along the `to` transport, as a magazine does, or without `from` whatever stands at the start of `to`, as an ejector. At the end of `to` it leaves the workpiece on what lies below; past an `open` end it drops it, as a doser pushes a tablet off its plate into a cup | | |
| `solid` | A `box` that moves with its `node`, which workpieces cannot enter (see below). It blocks every sensor beam, sends back its `reflectivity` in percent to a diffuse sensor, none without it, and with `metal` an inductive or capacitive sensor sees it. A solid that holds a sensor's origin, or the end of a through-beam, is where the sensor sits, and does not count | | |
| `fixture` | Holds each workpiece whose middle, half its height up, is in its `box` where it is while it is on, whatever the transport under it does, as a clamp. Its box moves with its `node` | `on` | `holding` |
| `process` | Works on the workpiece under `origin`, within `reach` mm below it: after `time` seconds on, sets its `mark` to `amount`, or with `adds` adds it. With `fixes` it fixes all that rests on the workpiece, as a press does, and pushes home over its `time` what stands proud by its kind's `press`. `becomes` changes its kind, as a press makes a cap of a blank, and it keeps its marks, loads and tag. `{kind}` in it stands for the kind the workpiece is, as in `{kind}-marked`, so that one laser marks each kind its own way; a kind for which the set has no such kind, as one marked already, stays as it is. `word` writes `amount` into that word of its RFID tag, from 0. With `fixes`, `becomes` or `word` it needs no mark | `on` | `busy`, `done` |
| `source` | Puts a new workpiece with its base at `origin`, on its `node`, as `put` comes on, and with `every` one each that many seconds, the first at once. It lands on the transport there, or falls from there onto what is below, as a part a feeder drops into a cup. It waits for room. `kinds` are what it puts, in turn, or with `pick` `random` at random, the same each run; a kind may be a station's text, as `{part}`. `direction` is the way a workpiece with a size points, along the transport without one. `gap` is the room in mm it waits for between a new workpiece and the others, so that a stop further on can part them. With `max` it is empty after that many | `put` | `count`, `waiting`, `empty` |
| `vehicle` | Drives its module along the track it is placed on (see [Mounting](#mounting)) at `speed` mm/s, forward while `forward` is on and back while `backward` is, taking `ramp` seconds to get up to speed and to stop. At the end of a track it goes on onto the track's `next`, or its `branch` while its input `branch` is on, and it stops at the end of one that leads nowhere. Going back, it goes onto the track that leads onto its own at its start, by its `next`, or while `branch` is on onto another one that leads onto it, and it stops where none does. A module with a vehicle that stands on no track, as in the Library, stays where it is. All the module has rides along: its solids, which sensors of the station see, its sensors, which keep its distance, its transports and what is screwed onto it | `forward`, `backward`, `branch` | `track` (its number, from 1, in the order of the floor's sites), `value` (mm along it), `moving` |
| `sink` | Takes away every workpiece whose middle, half its height up, comes into its `box`, on its `node`, resting there or falling through it, with all that is on it and in it, as the end of a line or a bin. Workpieces a gripper holds stay | | `count`, `value` (the code of the kind of the last) |
| `point` | A place the module declares, where the bottom of a workpiece is in the middle when the module does to it what its `kind` says: `stop`, `pick`, `setDown`, `sense`, `work` or `handOn` (hands it on to another module). Its `origin` moves with its `node`, and one on a moving node counts at each end of its joints. The builder marks it, with its `label` or one for its kind. A point that hands workpieces on must lie over another module's transport, which the station check names otherwise, and **Fit** puts the middle of that transport under it, so a module that steers workpieces off a belt, as a gate, declares one where they leave the belt's side | | |
| `button`, `key` | Operated by pressing `node` in 3D. A button follows the pointer; a key flips | | `active` |
| `lamp` | Colours `node` with `on` or `off`. Lit by `state`, by a pin that drives its `on` input, or always with `alwaysOn`. `glow` is the diameter in mm of its halo while lit | `on` | `on` |
| `logic` | A state worked out from others, as a relay circuit would. `expr` is an expression over states of the module and its parts, such as `"gate.extended && !stop.detected"`. Or `set` and `reset` make it a latch, `reset` winning. `onDelay` and `offDelay` hold off a change, in seconds. `drives` sets an input of a device of the module to it, unless a PLC output drives that input | | `on`, `value` |
| `safetyRelay` | The station's safety circuit. It opens while `reset` holds, such as an emergency stop being pressed, and closes again only while `set` holds and `reset` does not. While any safety relay is open, PLC outputs through a `switched` connector are off, and positioning axes stop | | `ok` |
| `program` | A controller of the module's own, in Structured Text. See [Programs](#programs) | its `VAR_INPUT` variables | its `VAR_OUTPUT` variables |
| `plc` | Marks the module as the PLC, so clicking it shows the whole PLC image | | |

A `solid` is a `box` that moves with its `node`, or stays put without one. Workpieces cannot enter it and it cannot move into them, but they can always move away. A workpiece running into it just stops. A solid moving into a workpiece stops too, and that is a collision, which the top bar shows with its `label`, or without one with the name of its module. Its node may only turn about the vertical, while it moves. A box that stands tilted, such as the rail of a slide, meets a round workpiece by their true shapes, also one tilted on the slide itself, and any other by the box around it. Where a box fits a part badly, an `outline` gives its shape from above. With `shoves` it pushes a workpiece back along its transport instead of stopping; on a transport with a `width` it pushes it straight out of the face it meets, or of its `outline`, also across and off a side, and on as it falls from there. It never pushes a workpiece into another solid: where going straight would, as against a rail, the workpiece slides along the transport or across it, and where it can do neither, the solid stops. `steers` is the steepest angle in degrees, to the way a workpiece on a transport with a width moves, at which the solid's faces steer it aside rather than stop it: 60 without it. A smooth plate that turns workpieces off the end of a belt steers at a steeper angle than a rough guide.

Everything else collides without being declared. Each fixed node with a box, cylinder or extruded geometry becomes an obstacle, except with `noPick`. A solid or a carried workpiece that moves into an obstacle or into a solid of another top-level module stops there and reports it. Parts of the same top-level module ignore each other.

### Programs

A module can bring its own controller, as a machine with a built-in control does, written in IEC 61131-3 Structured Text. Such a mechanism needs no new code in the app: the module is complete with its `.st` file.

```json
{
  "type": "program", "id": "ctrl", "source": "controller.st", "program": "Controller", "cycle": 0.002,
  "reads": { "atStart": "x.start", "taken[0..7]": "place{}.count", "beltBusy": "/{belt}.surface.count" },
  "writes": { "xTarget": "x.setpoint", "xGo": "x.go", "grip": "gripper.cylinder.extend" }
}
```

The app compiles `source`, from the module's folder, when it reads the module, and reports a mistake with its file, line and column. It runs the `PROGRAM` named by `program` (the first one without) every `cycle` seconds (0.01 without) on the simulation's clock.

- The program's `VAR_INPUT` variables are inputs of the device that pins can drive, and its `VAR_OUTPUT` variables are states that pins can read, such as `ctrl.busy`.
- `reads` gives variables the values of states of the module before each cycle. A state of the station starts with `/` and uses the names the station passes in `texts`, such as `/{belt}.surface.count`. Where the station names none, the variable keeps its initial value.
- `writes` sets inputs of the module's devices to variables after each cycle.
- A name ending in `[a..b]` binds the elements of an array, with `{}` in the state standing for the index.
- A BOOL is 0 or 1, and a TIME counts seconds.
- A transport's `count` is how many workpieces are on it. Its `before` is on while another transport takes them over at its start, as it runs back: by a link, or for one with a width, as the surface under its open start or a short gap before it does.

### transport

A path is a `line` or an `arc`. `drive` names the state that runs it; without one, gravity always moves it. With `open`, workpieces that run off either end fall. A falling workpiece lands on a straight transport it falls onto. One that reaches the floor is lost, which the top bar reports until someone acknowledges it. `reverse` names the state that runs it backwards, and `factor` one that scales its speed. `shared` means it runs with the drive and speed of another transport. `freeFrom` is the distance from which it keeps moving without its drive. `ramp` is how many seconds it takes to get up to its speed and to stop again, so what it carries runs on a little after its drive goes off.

A transport with a `width`, in mm, carries a workpiece wherever it is across it, and the surface under a workpiece decides where it goes:

- A fixed solid at up to 60° to the way the transport runs, such as a guide or a sorting blade, steers a workpiece across as it is carried on, or up to its own `steers`; a steeper one stops it. Pressed against two faces at once, as against a blade and the end of a rail, or in a narrow channel, it slides along them as far as they let it.
- Where a workpiece's middle leaves the surface, at an `open` end or at a side, the highest transport with a width right under its middle takes it over, from 2 mm higher to 8 mm lower. Over a gap narrower than the workpiece, it goes on as long as its footprint reaches a surface ahead, and over one of less than 25 mm straight ahead in any case, as between the belts of two stations side by side, either way the belt runs. Beyond a side, a surface up to 8 mm lower that its footprint reaches, as a slide just past the edge of a belt, it tips onto, its middle where it rests; and a straight belt there that runs away from that side takes it over at once, its middle still short of its start, as the next belt at a corner pulls a workpiece that a guide pressed against its rail. Otherwise it falls, and lands where it falls onto one, moved across it the least it takes to be clear of solids, as one that comes down partly on a rail slides off it onto the belt.
- A transport with a width that rises under a workpiece by its `node`, as a lift, takes it over, and hands it back as it sinks below the one it came from.

A transport with a `capture`, in mm, is a nest: a workpiece set down or dropped with its middle within that distance of the nearest point of its path goes onto it there, centred on its path, before anything else under it, and stays there while the nest does not move it on. A transport without a `speed`, such as a nest or a slide that a pusher pushes along, carries nothing on by itself, not even onto a transport that starts where it ends. A nest may be a single point, its path a line from a point to itself. A gripper sets a workpiece down into a nest under it first, then onto a workpiece it goes onto, then onto a transport.

Transports without a width carry workpieces along the middle of their path and hand them on by links: end to start, over a short gap straight ahead, or over the side of a belt across the end.

Modules hand workpieces to each other where they are mounted, without station links. A transport with `branch` starts on another module's transport and takes workpieces off it while `branch.when` holds. A transport that ends where another module's transport starts, within 8 mm, goes on onto it. Where an open end stops less than 25 mm short of the start of another module's transport, straight ahead and at the same height, workpieces cross onto it, as between two conveyors side by side.

A transport with `node` rides on that node, such as a lift's platform or a nest on a turntable, and moves with its joints. Where its ends meet another transport is worked out as it moves. An arc with a `width` on a node stays level and turns with it about the upright: a full circle of `sweep` 360 is the ring or the round top of a turntable, which carries round whatever stands on it, takes over what it rises under and gives it back as it lowers.

### terminal

Every module declares its connectors, and every pin is fixed. Pins named `I<n>` carry signals to the PLC and pins named `Q<n>` carry signals from it.

```json
"terminal": { "connectors": [{ "id": "X1", "type": "m23-io", "pins": [
  { "pin": "Q0", "function": "Z axis down", "drives": "z.extend" },
  { "pin": "Q2", "function": "Vacuum on", "drives": "cup.on" },
  { "pin": "I0", "function": "Z axis is up", "reads": "zTop.on" },
  { "pin": "Q3", "spare": true }
]}]}
```

| Pin field | Meaning |
|---|---|
| `drives` | The device input this pin controls |
| `reads` | The state this pin reports. `invert` flips it, as for a normally closed button |
| `constant` | A fixed level |
| `spare` | Deliberately unused |
| `symbol` | The name the PLC gives the signal of this pin, such as `B1`, where the station names none |

- A connector's `type` names an entry of `connectors.json`, which gives its pins. The `wires` type has freely named pins, for parts with loose wires.
- `bridges` connect two connectors inside a module: digital pin n of `a` joins pin n + `offset` of `b`. With `pins` a bridge joins only the named pins, such as an analogue signal.
- A connector type can list `analog` pins. They travel through cables and bridges like digital ones.
- `byte` marks a PLC connector: its pins are the bits of that byte of the image. With `analog` (formerly `analogIn`), its `UE` pins are the PLC's analogue inputs and its `UA` pins its analogue outputs, `UE1` and `UA1` channel 0; the PLC module places them in the image (see [PLCs](#plcs)).
- `internal` leaves a connector out of the pin tables, where it only repeats another's signals.
- `switched` feeds the outputs through it from the safety circuit, as the actuator supply of an I/O block.
- `prefer` names the connector the builder cables it to first.

### actions and controls

An action is a function of the model, and it runs in the simulation. `clearTransport` removes the workpieces on a transport. `placeWorkpiece` adds one `at` a distance, of the given `family` if it has one, refused while `blockedBy` is on, with a message that fits what it names: a belt that runs, or a sensor that still sees a workpiece. Either can name a point of the module with `over` instead of a transport: a workpiece put there goes into a nest at that point first, else onto the transport right under it. A `placeWorkpiece` can say with `capacity` how many workpieces its transport holds, as a magazine's stack: a place for it then shows how full it is, and it is refused once the transport holds that many, even where there would be room for more. With `dock`, the builder offers it in each station it adds the module to: a `placeWorkpiece` as a place with every kind it takes, the right way up, and a `clearTransport` as a button at the bottom, as emptying a feeder's track.

A control is a widget. It opens in a popup on the module when clicked, or in the right-hand panel with `"show": "panel"`. Clicking a module also shows its pins live in the right-hand panel, so a control is for what the pins do not give: something to do, such as a button or a switch, or a state no pin reads, such as how full a magazine is. Leave out a lamp that only repeats a pin. The popup leaves out what is shown elsewhere while the station runs, a pin's state or a widget of the station's places and `docks`, and opens only when something is left.

| `type` | Shows |
|---|---|
| `fill` | Fill level of a `transport`, with `capacity`. `expects` flags wrong workpiece kinds |
| `button` | Runs an `action` with `args`. `disabledWhen` greys it out; `swatch` adds a colour |
| `push` | Holds a `button` device while pressed. `state` lights it |
| `switch` | Sets a `key` device, with two `labels` |
| `lamp` | Shows a `state` |
| `value` | Shows a `state` as a whole number with its `label`, as how many cartons a sink took |
| `group` | Titled set of `widgets` |

### help

The app works out most of a module's help by running it. `help` adds what it cannot find out, and needs `"format": 4`. [Writing help of your own](../docs/authoring.md#writing-help-of-your-own) shows how to go about it.

| Field | Holds |
|---|---|
| `tables` | What signals mean together: a `title`, the `signals`, and `rows` such as `"001": "level 2"`, with a digit for each signal, `0`, `1`, or `-` for either. The rows keep their order |
| `notes` | Sentences that are good to know. `{homed}` is the signal at that pin, by the name it has in the program |
| `examples` | Uses of the module: a `name` and `steps`, and `when` it is there, a formula with the module's parameters, for a module that works another way with other settings |

A step does what it has of these, in this order:

| Field | Does |
|---|---|
| `say` | Tells what the step does, while the example plays and as a comment in the program |
| `place` | Puts a workpiece of a `kind` `on` something: the id of a transport, a sensor, a device that works on workpieces, or a `placeWorkpiece` action. In a contained module it is named with that module, such as `stopper.belt`. With `at` instead of `on`, it stands at a place of its own, such as where a gripper takes it: `[x, y, z]` in mm, numbers or formulas with the module's parameters, for the middle of its bottom. An `at` without a `kind` is an empty place, for the module to set something down |
| `set` | Switches outputs of the PLC on (`true`) or off (`false`). They stay so until a later step switches them |
| `until` | Waits until inputs of the PLC are as given, for up to a minute |
| `for` | Then waits this many seconds, up to 60 |

Signals are named by their pin, such as `homed`, or with the connector, such as `X1.I0`, where two have a pin of that name. Tables and examples take signals that are on or off, not analogue ones; a note can name any.

The app runs each example on the module alone, with its workpieces and default settings, and records it. A wait of more than 2.5 seconds in which nothing changes is cut short in the diagram. A table, note or example with a mistake is left out, and the Library and `-validate` say why; the module loads all the same.

## PLCs

A module with the role `plc` and a `plc` device is a PLC. Its connectors with a `byte` are its I/O, and its `addresses` say how its program names the variables of its image, with `{byte}`, `{bit}` (or `{bit:2}` for two digits) and `{channel}`:

```json
"addresses": { "inputs": "IB{byte}Bit{bit:2}", "outputs": "QB{byte}Bit{bit:2}", "analog": "AI{channel}", "list": "Bits" }
```

The app's connection to CODESYS expects them in the variable list `list` (see [Connections](#connections)), and the soft PLC declares them in `Bits.st` for a program made before the I/O list. A program with the I/O list names the addresses itself, and the station only suggests a name for each signal, its `variable`.

Stations give addresses as IEC 61131-3 direct addresses: `%IX0.3` is bit 3 of input byte 0, `%QX0.3` the same output bit, `%IB2` a byte, `%IW8` a word and `%ID8` a double word, each at its first byte. Words and double words are stored with their low byte first, as CODESYS on a PC stores them. Older station files give the names of `addresses` instead, such as `IB0Bit03` and `AI0`, which still works.

`plc.image` says how many bytes of inputs and of outputs the PLC has, up to 64 each; without it, 16 each. A connector's `byte` must be inside it.

`plc.analog` places the analogue channels in the image and says how their values appear there. Inside the simulation an analogue value is what it is on the wire, such as 7.3 V; the PLC reads and writes it as the INT its range stands for, the way analogue modules give them, or as a REAL holding the value itself:

```json
"plc": {
  "image": { "inputs": 24, "outputs": 16 },
  "analog": {
    "inputs": [
      { "pin": "UE1", "address": "%IW8", "range": [0, 10], "unit": "V", "raw": [0, 27648] },
      { "pin": "UE2", "address": "%ID12", "type": "REAL", "range": [0, 100], "unit": "mm" }
    ],
    "outputs": [ { "pin": "UA1", "address": "%QW8" } ]
  }
}
```

| Field | Meaning |
|---|---|
| `pin` | The PLC's pin, `UE<n>` for an input and `UA<n>` for an output |
| `address` | Its place: a word, as `%IW8`, for an `INT`; a double word, as `%ID12`, for a `REAL` |
| `type` | `INT` (the raw value, without it) or `REAL` (the value itself) |
| `range`, `unit` | The value on the wire, `[0, 10]` V without them |
| `raw` | The INT that stands for `range`, `[0, 27648]` without it, held to the range of an INT |

Without `plc.analog`, channel n is the INT at the word at byte 8 + 2n, after 8 bytes of bits: `UE1` to `UE4` at `%IW8` to `%IW14`, `UA1` to `UA4` at `%QW8` to `%QW14`, with 0 to 27648 for 0 to 10 V. A module that places some channels must place all its connectors have. A channel may not share a byte with a connector's bits or another channel.

How a PLC shows its addresses on screen is up to its module. `plc.addressFormat` has a template for input and output bits, with `{byte}` and `{bit}` (or `{bit:2}`), and for input and output words, with `{byte}` and, for analogue inputs, `{channel}`:

```json
"plc": { "addressFormat": { "input": "E{byte}.{bit}", "output": "A{byte}.{bit}", "inputWord": "EW{byte}" } }
```

Without it, the templates of `addresses` show them, as `IB0Bit03` and `AI0`. An address without a template is shown as it is.

## Connections

A connection says how a PLC of a station is coupled to a controller outside the app, such as a CODESYS PLC or a FluidSIM project: which driver talks to it, how it is reached, and which item of it each signal of the station is exchanged with. The station itself never changes for it. A project keeps one connection for each PLC, made from a kind, and then its own: its form's values and its bindings are kept in the project file. The kinds are the app's own, one to CODESYS and an empty one to any OPC UA server, and the files in `connections/` of the collections that name no `station`, such as the base's FluidSIM input and output ports. A file that names a `station` is a mapping of that station and offered as no kind: such a mapping is made in a project, which is shared as a file.

```json
{
  "id": "fluidsim",
  "name": "FluidSIM project",
  "station": "pallet-loading",
  "driver": "opcua",
  "vars": {
    "type": "object",
    "required": ["host", "port", "project"],
    "properties": {
      "host": { "type": "string", "title": "Computer running FluidSIM", "default": "127.0.0.1" },
      "port": { "type": "integer", "title": "Port of its OPC UA server", "minimum": 1, "maximum": 65535, "default": 4840 },
      "project": { "type": "string", "title": "FluidSIM project name", "default": "Task 2", "minLength": 1 }
    }
  },
  "settings": { "endpoint": "opc.tcp://{host}:{port}" },
  "namespaces": { "fs": "<the namespace URI the server gives for its components>" },
  "bindings": [
    { "signal": "B1", "item": { "nodeId": "nsu={fs};s={project}.B1.state_man" } },
    { "address": "%QX0.0", "item": { "nodeId": "nsu={fs};s={project}.MB3.state" } }
  ],
  "generate": [
    { "signals": "outputs", "item": { "nodeId": "nsu={fs};s={project}.{symbol}.state" } }
  ]
}
```

| Field | Meaning |
|---|---|
| `id`, `name`, `description` | How the panel lists it. An id already taken by a connection listed earlier is left out |
| `station`, `plc` | The station and PLC module instance it fits. Without `station` it fits every station; without `plc`, the first PLC |
| `driver` | `opcua` |
| `vars` | A [JSON Schema](https://json-schema.org/) (draft 2020-12) of an object: one property per value someone fills in, from which the panel makes its form. `title`, `description`, `default`, `examples`, `required`, `minimum`, `maximum`, `multipleOf`, `pattern`, `enum` and `oneOf` with `const` and `title` shape the form; `writeOnly` marks a secret, which the app does not keep. A schema may not refer to another file |
| `settings` | The driver's. Texts may use `{var}` |
| `namespaces` | Names for texts, such as a namespace URI, used as `{name}` like a var |
| `bindings` | One signal each, by its symbol (`signal`) or its `address`, and the driver's `item` for it. `invert` exchanges a bit the other way round; `scale` (`from` and `to`, two numbers each) converts an analogue value. An input may go to more than one item; an output may come from only one |
| `generate` | Makes a binding for each signal of a kind, `inputs` or `outputs` (bits), `analogInputs`, `analogOutputs`, `analog` (both) or `all`, from an item whose texts may also use `{address}`, `{shown}`, `{symbol}`, `{byte}`, `{bit}`, `{bit:2}` and `{channel}` |

Direction comes from the signal: the app writes a PLC input to its item and reads a PLC output from its item. An explicit binding takes the place of a generated one that writes the same: for an input, the same item; for an output, the same signal. In the example, every output comes from the node named like its symbol, except `%QX0.0`, which comes from `MB3`. A signal without a binding is not exchanged, which the panel lists.

A symbol binding (`"signal": "B1"`) follows the signal when an exercise moves it to another pin, as a component of a co-simulation should. An address binding (`"address": "%IX0.3"`) stays with the address, whatever is wired there, as a real PLC's input would.

### opcua

The OPC UA driver is a client of any server. Its settings:

| Setting | Meaning |
|---|---|
| `endpoint` | The server, as `opc.tcp://host:port` |
| `security` | `policy` and `mode`, both `None` so far |
| `auth` | `type`: `anonymous` so far |
| `outputs` | `exchange`: `poll`; `interval` in milliseconds, 5 to 1000, 10 without it |

An item is a node, by `nodeId` or by browse `path`:

- `nodeId` as the server writes it, `ns=<index>;s=<name>`, or with the namespace's URI, `nsu=<URI>;s=<name>`, which holds even if the server puts the namespace at another index. `i=`, `g=` and `b=` identifiers work too.
- `path`, such as `/2:Projects/2:Task 2/2:B1`: browse names with the index of their namespace, followed from the Objects folder, or from the node `from`. With `namespace`, a namespace URI, names without an index are of that namespace, whatever index the server gives it: `{ "path": "/Projects/Task 2/PLC/M1", "namespace": "{fs}" }`. A path finds a node whose NodeId the server numbers as it pleases, such as the outputs of a FluidSIM GRAFCET PLC.

When it connects, the driver checks every node once: that it exists, can be written for an input and read for an output, and holds a Boolean or a number. A node that fails is left out and listed, and the others are exchanged. Values are written and read as the node's own type: a bit as `true` and `false` or `1` and `0`; an analogue value as the PLC has it in its image into an integer, such as 0 to 27648, and as it is on the wire into a float, such as volts, unless the binding scales it. Inputs are written when they change, outputs read on every interval. When the connection is lost, the PLC's outputs go off, and the driver connects again.

## Roles

The builder knows no module by its id. What it does beyond screwing modules on goes by their `role`:

| `role` | Is | The builder |
|---|---|---|
| `station` | What a station stands on, such as the reference collection's base plate | Puts it on the floor, beside others, with the `floor` size `width` and `depth`. One added beside it starts with the settings in `floor.beside`. Everything screwed onto it belongs to that station |
| `plc` | The station's PLC | Allows one per stand. Cables each console, interface and terminal with a socket of a kind the PLC has to a free connector of it |
| `console` | The operator panel | Cables it to the PLC |
| `interface` | Passes the PLC's signals on to terminals | Cables the connectors that fit the PLC to it, and the others to the nearest free socket of the same type |
| `terminal` | Where devices are wired, such as an I/O block | Wires an accessory put onto a module to the connectors of its terminals that are not `internal` |

A new station starts with a module of the `station` role, preferably of the collection it is started from, and a PLC and a console of that collection, each where it first fits on the stand without overlapping another.

## Mounting

A station is put together the way a real one is screwed together. A module offers `sites`, such as the rails of the reference collection's base plate (`floor-rail`), and other modules have `mounts` that are screwed onto sites of the same type.

A site runs from `from` along `dir` (default x), and a position on it counts in mm within `range`. With `repeat` it is several parallel sites, its slots. A module on a site stands on the site's frame: x along `dir`, z towards `up` (default up) and y into the face it is screwed to, turned further about z by the site's `turn`. A site may slope or run upright. The sites of a contained module are named by its id, as `conveyor/frame.side`. A site with `node` moves with that moving node, as the plate of a carriage: a module screwed onto it rides along with all it has, its solids, grippers, sensors and transports, and what is screwed onto it in turn. The site is still given in the module's own frame, where the node is at rest. A module screwed onto a fixed site of a module that rides rides along too. It counts as part of the module that carries it: its solids, and what its grippers hold, never meet that module's fixed or moving parts, as a module's own parts never meet each other.

A site with a `path` of lines and arcs, as a path joint has, is a track over the floor, as a tape that vehicles follow; its module stands level, turned about z only. `next` names the track of the same module it leads on to at its end, and `branch` another one a vehicle takes instead while its input `branch` is on. A module is placed on a track as on a site, `at` mm along it, x along the way it runs there, by a mount of the track's type, and the builder shows the tracks and moves a module along them. One with a `vehicle` drives along the tracks from there.

A module's `mounts` say how it is screwed down: `at` is its point that sits on the site, `turn` how it faces there, `rotateX` and `rotateY` stand it up first, and each of its `screws` must find a site of the same type on the same module, within 0.1 mm. A mount with `when` exists only while that holds. A mount with `span` names a parameter that is set to how far the site lies from the nearest other site of the same type alongside it, as the two heads of a through-beam sensor span a belt. A module can have several mounts, and the first whose screws all fit is used. A mount with `runs` fits only sites that run `level` or `upright`. With `head`, each screw is drawn as the `plate-screw` part.

A station places an instance with `place`: `on` names a module placed before it and one of its sites, `slot` picks a repeat, `at` is the position along it and `turn` turns it further in steps of 90°.

```json
{ "id": "base", "module": "base-plate" },
{ "id": "conveyor", "module": "pallet-conveyor", "place": { "on": "base.rails", "slot": 14, "at": -2400 } }
```

A module's own parts are changed with `parts`, by their ids: `place` puts one elsewhere on the sites of the module, `params` change its settings, and `removed` leaves out an `optional` one. A station can move what a module's own wires join at one of its pins onto another with `rewire`, by references inside the module, such as `"rewire": { "io.T.Q0": "io.T.Q3" }`.

A module with `cutsRails` cuts a gap into every rail it stands in, 3 mm wider than it on each side, so that workpieces can pass. What is left of the rail are pieces with end caps, and a site with `rail` follows that rail, so nothing can be screwed on where the gap is. Only a contained rail with `cut` may be cut.

Moving a module moves everything screwed to it. A transport with `handsOver` has to lead onto another module's transport.

## Workpieces

A workpiece set gives the shape of its workpieces and their `kinds`. Round workpieces share the set's `diameter`, `height` and `points` (a three.js lathe profile); a kind can have its own `height` and `points`. The simulation takes a round kind's outline from its points: it is as wide as they reach, and it meets end stops, other workpieces and sensor beams where it is at the height where they are, as a lid narrower below meets a low stop later than a tall one. A workpiece on a slope counts as the cylinder around it. A kind with a `size` is a rectangular block of that length and width, such as a pallet or a carton, whose length points along its transport, and a `model` draws it from nodes like a module's.

A kind's `metal`, `reflectivity`, `transparency`, `inductive`, `dielectric` and the `color` of its `material` are what sensors see: a diffuse sensor the `reflectivity` of the first workpiece or load its beam meets, a light barrier the light that gets through all it crosses, the percentages of their `transparency` multiplied, an inductive one metal within its range times `inductive` (1 for steel, without it, about 0.4 for aluminium), a capacitive one a `dielectric` (relative permittivity, 3 without it, metal more than any) of at least its threshold, and a colour sensor the colour of the first surface it meets. Its `mass`, in g, is what a scale weighs, its `code` what a code reader reads off it, and `tag` how many words the RFID tag it carries holds. Its `family` tells apart what is not interchangeable, such as pallets and cartons. A kind with `onto` joins a workpiece of that family that it is set down on by a gripper or drops onto, and sinks `depth` mm into it; the one below then carries it. With `free` it may go anywhere on top and stay where it was put, also onto what was put there before, as cartons stacked on a pallet. Without, it only goes onto the middle of the top of a body of that family, as a lid, also of one that went onto another before, so that a stack can grow any number of parts high, each with its own id and marks. It goes on where its middle is within `tolerance` mm of the other one's middle, or without one within the middle half of its width. Set down further off but still over its top, it jams: it stays there on the rim, leaning, and the top bar says so, until a gripper lifts it off. It goes on only the right way round: onto a body that lies upside down or on its side, or itself upside down, it lies flat on top where it was set down, and the top bar says so. A process that `fixes` does not fix it, and a gripper lifts it off again as it lies.

`bond` says how it holds on there: one that `rests` is lifted off again by a gripper, and one that is `fixed` goes along with the other for good, as a cap pressed on. Without it, one with `free` rests and one onto the middle is fixed. A process with `fixes` fixes what rests. With `press`, which needs it to rest, only that many mm of its `depth` are pressed in, as a bushing with an interference fit: set down, it goes in by the rest and stands proud, and a process with `fixes` pushes it home over its `time`, with all that is on it. The `tight` of the kind it goes into is how many mm short of home it then stops, as in a housing whose bore is too tight: it is fixed standing proud by that much. A limited cylinder that drives onto it is stopped and follows it down. A gripper takes the topmost body that rests below where it takes hold, with all that is fixed to it or stands on it, and leaves what that body rests on: a suction cup on a carton lifts the carton off the pallet, and on a cap fixed to a body lifts the body with it. A suction cup that would lie partly on what it does not lift holds nothing.

The set lists its `marks`, what a `process` device can leave on a workpiece: an `id`, a `label`, and how the 3D view shows it, as a filling of `material` that rises `fill` mm per unit from the floor of a cup-shaped kind, up to just below its rim, or a `hole` of that diameter. With `volume` instead, each unit is that many cm³: the filling rises as the shape of the inside holds it, and what goes beyond the rim overflows, so that the mark keeps only what fits. The floor is the last point of the kind's outline, on its axis, and a distance sensor sees the filling's level. A capacitive sensor sees a filling by its `dielectric`, 3 without it, also through the wall of the workpiece, and a colour sensor by the colour of its `material`. A scale weighs each unit as `mass` g. A `sensor` with `has` sees only workpieces with that mark, or with a joined part of that family or kind, also on what was set onto them.

A part that goes onto the middle of a cup-shaped kind and fits through the narrowest of its inside goes into it instead, as a coin: it lies on the floor, kept off the wall, or on what is in there already where it meets that, and sensors see it there. A workpiece that tips over by 90° or more, as one that tumbles as it falls or one a tool turns, spills: what was put into it and what only rests on it falls off, and its fillings pour into a cup-shaped workpiece under its rim, or are lost. A `sink` under it takes them instead, as the drain of a bin that a tipper empties cups over, and what falls off into a sink is not lost either. The top bar says when something is lost.

A round workpiece at least as long as its radius can lie on its side, its axis level: as long as it is high along its axis and as high as it is across, with nothing filled into it. A gripper lays one down so that it sets down turned between 45° and 135°, and one that tips over an edge it was set down on lands in the pose it turned nearest to as it fell: upright, on its side or upside down. A flatter one, as a coin, lands on its base or its top, and a box, or one with parts on it, upright. One on its side spills as it lies down, and a gripper that takes it again holds it lying.

## station.json

A station file says its `format`, which is 7. Modules are format 4 when they have [help](#help) or an axis with a `detent`, and workpiece sets when a kind has `tight`, or `press` in its `onto`. Otherwise both are format 3, so that older apps read them too. Parts are format 3. The app also reads the formats before, stations of format 5 and the others of format 2, which the newer ones only add to, and refuses a newer one, which it might misread. The builder saves a station in the newest.

| Section | Defines |
|---|---|
| `collection` | The collection whose modules, parts and materials it names first, such as the one it was copied from. Left out, the first collection with a station of its id |
| `parameters` | Settings users can change while it runs. Module `params` can use them in expressions |
| `modules` | Instances: `id`, `module` (by its id, or `collection:id` for one of another collection that has one of the same id), `place` or a position `at` with `rotateX`, `rotateZ`, and `params`, `texts`, `parts`. `selectAs` makes clicks select another instance. `mountedOn` puts it on a moving node of the module around it, where it rides along with all it has |
| `links` | Only where modules do not meet by themselves: `continue` at the end, `branch` at a distance while `when` holds, and `shareDrive` |
| `cables` | Join two connectors of the same type, pin by pin |
| `wires` | Join two pins |
| `actions` | Station-wide functions, in the same form as a module's |
| `placing` | Where people put workpieces in while it runs, in the order shown at the bottom: each place names a placeWorkpiece `action`, a `label`, the workpieces it `offer`s, each a `kind` and `upsideDown`, and an `empty` action for a button that empties it. A button shows a picture of its workpiece. One action has one place, and a place that offers nothing is not shown |
| `docks` | Station-wide widgets, at `bottom` or `side`, after the places: switches, values and gauges such as how full a slide is |
| `plc.signals` | Names for the signals of the PLC image, by address, such as `%IX0.0`. A signal the station does not name takes the `symbol` of a pin on its way, or else the name `instance.pin`. A name used for two inputs, two outputs or two analogue channels shows under **Problems**, as `in.B1` could mean either; a digital and an analogue signal of one sensor may share one |
| `plc.counters` | The PLC's fast counters, since format 7. Each counts the pulses on the inputs `a` and `b`, such as `%IX0.1` and `%IX0.2`, in every step of the simulation, however seldom the program scans, as a PLC's high-speed counter does, and the PLC reads the count as a DINT at `address`, a double word of its inputs such as `%ID16` that nothing else uses. With both tracks of an encoder, a quarter of a pulse apart, it counts each edge of both, four counts a pulse, up while `a` is ahead and down while `b` is; with `a` alone it counts up at each rising edge. The signal at its address in `plc.signals` gives it a name and a variable |
| `plc.maps` | No longer used: read and left out. A PLC program written for another wiring gets its bindings in the project's connection, of the kind CODESYS |
| `plcs` | The PLCs besides the first one, of stations side by side, each with its `module` and `signals`. Every PLC has an image of its own, its own program or OPC UA connection, and its own I/O test |

Signals are referenced as `instance.device.state` or `instance.connector.pin`. Everything joined by cables, wires and bridges is one electrical net with one value, so a signal travels from a device through its terminals to the PLC as on a real station.

A PLC bit the station does not name gets the name of the module pin it reaches, as `instance.pin`, with the module's name and the pin's function as its description.

Loading checks every reference, address, node and material. It refuses a signal with two sources, a device input wired to something other than the PLC, and links between transports more than 8 mm apart. A mistake gives an error naming the file instead of a station that misbehaves.

Some things load but do not fit together. The app checks each station when it starts and shows what it finds under Problems while the station is edited: a module that lacks what it `needs`, a `handsOver` transport leading nowhere, a pusher pushing to where no transport is, a gripper coming down at a place without one, an actuator that no PLC output reaches, a sensor that reaches no PLC input, and a part that runs into a fixed part of the station with only one PLC output on.

## exercise.json

An exercise is a task on a station, and the check of a run of it, line by line as a grading sheet does. It has no program: the station runs with whatever PLC is connected. **Check** resets the station and goes through the steps as the station runs, stopping at the first line that fails. Its times (`wait`, `within`, `for`) are the station's time, which stands still while the station is paused. An exercise file says its `format`, which is 3 when it has `unlocks`, and 2 otherwise, so that older apps still read it; format 2 brought `changes.placing`, and the app also reads format 1, whose `changes.docks` held everything put in.

| Field | Meaning |
|---|---|
| `station` | The station it is for |
| `rules` | Where each workpiece belongs, by `kind`, `family` and `upsideDown`: `endsOn` a transport, or `waitsAt` one, `at` mm along it or at its end, to be taken away by hand. `place` names that place for `{place}` in a line. A workpiece follows the first rule it fits |
| `conditions` | Named expressions, used by name in steps and other conditions |
| `steps` | What is done and checked, in order |
| `changes` | How the exercise sets the station up: `params` of its modules or their parts, `pins` swapped on a terminal, and `placing` and `docks` that replace the station's, as places that offer only some of the workpieces |
| `unlocks` | What students may change of the station, each part on its own: `pins` of I/O terminals as `conveyor/io.T.I2`, `cables` by a connector as `cabinet.X1`, `names` of signals by the sensor or actuator pin that reaches them as `conveyor/end.W.out` (or by PLC and address as `:%IX0.5` where none does), and `settings` of modules or their parts as `conveyor.speed` or `belt/mid.speed`. A cable moves at an end that is open. Not with `changes`, which the app folds into the station first |
| `noMentor` | `true` switches the app's mentor off while the exercise is open, as for a test |
| `lesson` | Makes it a lesson, with these steps in place of `steps` (see [Lessons](#lessons)) |
| `order` | Where a lesson stands among the others, the lowest first |

| Step | Does |
|---|---|
| `place` + `kind` | Runs a placeWorkpiece action, such as `"conveyor.put"`; `upsideDown` turns the workpiece over |
| `press`, or `set` + `on` | Presses a button or key for a moment, or turns it |
| `wait` | Lets seconds pass |
| `take` | Takes away by hand what waits where its rule says |
| `until` + `within` | A line: the expression holds within that many seconds |
| `holds` + `for` | A line: the expression keeps holding for that many seconds |
| `repeat` + `steps` | The steps once per kind listed, with `{kind}` and `{place}` filled in |

Expressions in steps know the PLC's signals as `out.M1` and `in.B1`, states such as `gantry.x.position`, `step` (the PLC's step, or -1), `lost`, the conditions, and the functions `count("conveyor.surface")` or `count("conveyor.surface", "pallet")`, `at("conveyor.surface", 53.2, 0.5)`, `hits` (collisions so far), `loads("conveyor.surface")` and `rules()`, which holds when every workpiece placed so far is where its rule wants it. `exercises/` of the reference collection has an example.

### Lessons

A lesson is an exercise with a `lesson`: a list of steps that teach one thing. It has no check and no `steps`. Its program is one file, `PLC_PRG`, and `exercises/<id>/steps/` has it as the lesson begins (`0.st`) and after each step (`1.st` and so on). **Show the solution**, **Start this step again** and the comparison at the end come from these files. Names of the program stand in backticks in the texts.

| Field | Meaning |
|---|---|
| `title`, `why`, `do` | What the step is called, why it is there, and what to do |
| `ask` | A question to think about first: `question`, `answers`, `right` (from 1) and `because`, which is said once the step is done |
| `show` | What **Show me where** frames: `run`, `variables`, `program`, `placing`, `io`, or a module of the station, as `module:console` |
| `until` | What the step waits for |
| `done` | What is said once it is done |
| `alone` | `true` for a step without a solution to look at, as the last one |

| `until` | Waits for |
|---|---|
| `sees` | An expression to hold on the student's own station, as `in.S1`, however short |
| `runs` | The program to be run |
| `uses`, `calls` | A variable of a function block's type, as `BLINK`; or one that is called with all its inputs given |
| `check` | The program to do something once it was run: the steps of an exercise, on a station of its own that the student does not see. `rhythm`, with a `line`, checks how long a signal is on and off: `{"of": "out.P3", "on": 0.5, "off": 0.5}`. `step` is the step of the program's step chain, held in `currentStep` |
| `actionsFirst` | Beside a `check`, once that has passed: in each step of the program's step chain, a `CASE`, the outputs to be switched above the line that says when to go on |

What is missing is worked out from the compiler's messages, from general rules and from the `line` that did not pass, so a lesson has no texts for mistakes. The program after a step has to pass that step, and the one before it must not.
